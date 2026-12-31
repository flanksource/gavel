package provision

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/service"
	"github.com/flanksource/gavel/verify"
)

const (
	strictFlag = "--strict"
	// stepRestore puts the previous gavel back after a failed update; it is not selectable.
	stepRestore = "restore"
	// stopAgentScript stops a user's service on a Mac, in whichever of the user's domains launchd runs it.
	stopAgentScript = `for domain in user gui; do target=$domain/$(id -u)/` + systemDaemon + `; if launchctl print "$target" >/dev/null 2>&1; then launchctl bootout "$target" || exit 1; fi; done`
)

// previous is where the runner keeps the gavel that the last upload replaced.
func (s *session) previous() string { return s.bin + ".previous" }

// installs whether the uploaded gavel is installed as the service, so that a failure can and must be undone.
func (s *session) installs() bool { return s.selected[StepInstall] }

// swap replaces the runner's gavel with the uploaded one, after the uploaded one has checked that its own
// install will work, and keeps the replaced one.
func (s *session) swap(ctx context.Context, staged string) error {
	if s.installs() {
		if err := s.checkStaged(ctx, staged); err != nil {
			return fmt.Errorf("%s was not replaced, its service would not install: %w", s.bin, err)
		}
	}
	var commands [][]string
	// A Mac with Apple silicon has no /usr/local/bin until something makes it.
	if s.system && s.platform.OS == "darwin" {
		commands = append(commands, s.sudo("mkdir", "-p", path.Dir(s.bin)))
	}
	if s.hadGavel {
		commands = append(commands, s.sudo("cp", "-p", s.bin, s.previous()))
	}
	for _, argv := range commands {
		if _, err := s.ssh.Exec(ctx, argv, nil); err != nil {
			return err
		}
	}
	replace := []string{"mv", "-f", staged, s.bin}
	if s.system {
		replace = s.sudo("install", "-m", "0755", staged, s.bin)
	}
	s.kept = s.hadGavel && !s.dryRun
	if _, err := s.ssh.Exec(ctx, replace, nil); err != nil {
		return err
	}
	s.binaryChanged = true
	return nil
}

func (s *session) checkStaged(ctx context.Context, staged string) error {
	argv := s.sudo(slices.Concat([]string{staged}, s.installArgs(true), []string{"--binary", s.bin})...)
	var result service.InstallResult
	if err := s.checkInstall(ctx, argv, s.change, &result); err != nil {
		return err
	}
	s.wasRunning = result.WasRunning
	return nil
}

// checkInstall runs an install argv with --check, and with --strict unless a later step authorizes the first key.
func (s *session) checkInstall(ctx context.Context, argv []string, run func(context.Context, []string, string, any) error, result *service.InstallResult) error {
	argv = slices.Concat(argv, []string{"--check"})
	format := []string{"--format", "json"}
	if s.selected[StepAuthorize] {
		return run(ctx, slices.Concat(argv, format), "", result)
	}
	err := run(ctx, slices.Concat(argv, []string{strictFlag}, format), "", result)
	if err == nil || !strings.Contains(err.Error(), "unknown flag: "+strictFlag) {
		return err
	}
	s.log("this gavel is older than " + strictFlag + ", so its check leaves out authorized keys and linger")
	return run(ctx, slices.Concat(argv, format), "", result)
}

// undo puts the previous gavel back when the operation failed after replacing it, and adds to failed what the
// runner has now.
func (s *session) undo(ctx context.Context, runner *verify.RemoteRunner, failed error) error {
	if failed == nil || !s.kept || !s.installs() {
		return failed
	}
	s.aborted.Store(false)
	s.selected[stepRestore] = true
	target := s.ssh.Target.String()
	// Interrupting the update must not leave the runner between two versions.
	err := s.run(context.WithoutCancel(ctx), "restore the previous gavel on "+target, []step{s.restoreStep(runner)})
	if err != nil {
		return fmt.Errorf("%w\n%w", failed, err)
	}
	return fmt.Errorf("%w\nUndone on %s: %s", failed, target, s.steps[len(s.steps)-1].Reason)
}

func (s *session) restoreStep(runner *verify.RemoteRunner) step {
	return step{name: stepRestore, title: "restore the previous gavel", run: func(ctx context.Context, res *StepResult) error {
		target := s.ssh.Target.String()
		back := s.sudo("mv", "-f", s.previous(), s.bin)
		s.dependencies = false
		restart := s.gavel(s.installArgs(true)...)
		if _, err := s.ssh.Exec(ctx, back, nil); err != nil {
			state := "is the new gavel"
			if !s.binaryChanged {
				state = "may be incomplete"
			}
			return fmt.Errorf("%w\nOn %s, %s %s and %s is the previous one. Restore it there with:\n  %s\n  %s",
				err, target, s.bin, state, s.previous(), shellJoin(back), shellJoin(restart))
		}
		switch {
		case s.started:
			return s.stopStarted(ctx, res)
		case !s.wasRunning || !s.binaryChanged:
			return res.changed(s.bin + " is the previous gavel again and its service was left as it was")
		}
		var result service.InstallResult
		if err := s.change(ctx, slices.Concat(restart, []string{"--format", "json"}), "", &result); err != nil {
			return fmt.Errorf("%w\nOn %s, %s is the previous gavel again, but its service did not restart. Restart it there with:\n  %s", err, target, s.bin, shellJoin(restart))
		}
		if s.before != nil {
			if _, err := s.p.awaitHandshake(ctx, *runner, s.task); err != nil {
				return fmt.Errorf("%w\nOn %s, %s is the previous gavel again and its service restarted, but it does not answer", err, target, s.bin)
			}
		}
		return res.changed(s.bin + " is the previous gavel again and its service restarted")
	}}
}

// stopStarted stops the service that the install step started, which still runs the new gavel. What the step wrote
// for it stays.
func (s *session) stopStarted(ctx context.Context, res *StepResult) error {
	stop := s.sudo("systemctl", "stop", systemUnit)
	switch {
	case s.system && s.platform.OS == "darwin":
		stop = s.sudo("launchctl", "bootout", "system/"+systemDaemon)
	case s.platform.OS == "darwin":
		stop = []string{"sh", "-c", stopAgentScript}
	case !s.system:
		stop = []string{"systemctl", "--user", "stop", systemUnit}
	}
	if _, err := s.ssh.Exec(ctx, stop, nil); err != nil {
		return fmt.Errorf("%w\nOn %s, %s is the previous gavel again, but its service, which was stopped before, still runs the new one. Stop it there with:\n  %s",
			err, s.ssh.Target.String(), s.bin, shellJoin(stop))
	}
	return res.changed(s.bin + " is the previous gavel again and its service, which this update had started, is stopped again")
}

// findStale sets stale when the service still runs another build than the installed gavel, as after a
// replacement that never got to restart it.
func (s *session) findStale(ctx context.Context, runner *verify.RemoteRunner) error {
	if s.binaryChanged || s.unchecked != "" {
		return nil
	}
	running := s.before
	if running == nil {
		var err error
		if running, err = s.p.ask(ctx, *runner); err != nil {
			s.log("the service does not say which build it runs: " + err.Error())
			// A dry run has not trusted the host key yet, and a refused key says nothing about the build.
			if !s.dryRun && !errors.Is(err, remote.ErrNotAuthorized) {
				s.stale = "it did not answer"
			}
			return nil
		}
	}
	installed, err := s.installedBuild(ctx)
	if err != nil {
		return err
	}
	if !sameBuild(*running, installed) {
		s.stale = "it still ran " + buildText(*running).String()
	}
	return nil
}

var versionOutput = regexp.MustCompile(`(?m)^gavel (\S+) \(commit: (\S+), built: (\S+),`)

func (s *session) installedBuild(ctx context.Context) (remote.RunnerInfo, error) {
	argv := []string{s.bin, "version"}
	out, err := s.read.Exec(ctx, argv, nil)
	if err != nil {
		return remote.RunnerInfo{}, err
	}
	match := versionOutput.FindSubmatch(out)
	if match == nil {
		return remote.RunnerInfo{}, fmt.Errorf("unexpected output of %s: %q", shellJoin(argv), out)
	}
	return remote.RunnerInfo{Version: string(match[1]), Commit: string(match[2]), Built: string(match[3])}, nil
}

// sameBuild compares what a runner answers with its installed gavel. Older runners answer only their version.
func sameBuild(running, installed remote.RunnerInfo) bool {
	if running.Commit == "" && running.Built == "" {
		return running.Version == installed.Version
	}
	return running.Version == installed.Version && running.Commit == installed.Commit && running.Built == installed.Built
}
