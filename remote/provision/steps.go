package provision

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
)

// Handshaker asks a runner for its version over the gavel ssh port; it is remote.Handshake outside tests.
type Handshaker func(ctx context.Context, runner verify.RemoteRunner) (remote.RunnerInfo, error)

// RunnerStore reads and edits the runners in ~/.gavel.yaml (verify.HomeRunner,
// UpsertHomeRunner and RemoveHomeRunner).
type RunnerStore interface {
	HomeRunner(name string) (verify.RemoteRunner, bool, error)
	UpsertHomeRunner(name string, runner verify.RemoteRunner) error
	RemoveHomeRunner(name string) error
}

// Provisioner holds the seams every operation goes through.
type Provisioner struct {
	Runner    Runner
	Store     RunnerStore
	Handshake Handshaker
	// HandshakeWait is how long add/update wait for the restarted service to listen.
	HandshakeWait time.Duration
	LocalHome     string // the client's home: ~/.gavel/known_hosts, ~/.ssh, ~/.cache
	LocalVersion  string
	WorkDir       string
	BaseURL       string // release base URL
	HTTPClient    *http.Client
	// Prompter asks before add creates a client key; nil without a terminal.
	Prompter Prompter
	// Stderr receives the messages printed before the steps render, such as why a key is refused.
	Stderr io.Writer
}

func (p *Provisioner) validate() error {
	switch {
	case p.Runner == nil, p.Store == nil, p.Handshake == nil, p.HTTPClient == nil, p.Stderr == nil:
		return errors.New("provisioner: Runner, Store, Handshake, HTTPClient and Stderr are required")
	case p.LocalHome == "" || p.WorkDir == "" || p.BaseURL == "":
		return errors.New("provisioner: LocalHome, WorkDir and BaseURL are required")
	case p.HandshakeWait <= 0:
		return errors.New("provisioner: HandshakeWait must be positive")
	}
	return nil
}

// KnownHostsPath is the known_hosts file runner host keys are trusted in.
func (p *Provisioner) KnownHostsPath() string {
	return filepath.Join(p.LocalHome, ".gavel", "known_hosts")
}

const systemBinary = "/usr/local/bin/gavel"

// The steps add and update converge, in order, selectable with --only and --skip.
const (
	// StepBuild obtains the binary; it runs whenever StepBinary is selected and is not selectable itself.
	StepBuild     = "build"
	StepBinary    = "binary"
	StepAuthorize = "authorize"
	StepHostKey   = "host-key"
	StepInstall   = "install"
	StepConfig    = "config"
	stepUninstall = "uninstall" // rm's, not selectable
)

// StepNames are the selectable steps, in the order they run.
var StepNames = []string{StepBinary, StepAuthorize, StepHostKey, StepInstall, StepConfig}

// StepState is what a step did: changed (in a dry run: would change),
// unchanged (already converged), or skipped (not selected).
type StepState string

const (
	StateChanged   StepState = "changed"
	StateUnchanged StepState = "unchanged"
	StateSkipped   StepState = "skipped"
)

// StepResult is one step's state, why, and the commands it ran (in a dry run: would run) to change things.
type StepResult struct {
	Step     string    `json:"step"`
	Title    string    `json:"title"`
	State    StepState `json:"state"`
	Reason   string    `json:"reason,omitempty"`
	Commands []string  `json:"commands,omitempty"`
	// Output is what gavel-proxy printed.
	Output []string `json:"output,omitempty"`
}

func (r *StepResult) changed(reason string) error {
	r.State, r.Reason = StateChanged, reason
	return nil
}

func (r *StepResult) unchanged(reason string) error {
	r.State, r.Reason = StateUnchanged, reason
	return nil
}

// SelectSteps is defaults, or only's steps, minus skip's; a name that is not
// in StepNames, or only with skip, is an error.
func SelectSteps(defaults, only, skip []string) (map[string]bool, error) {
	if len(only) > 0 && len(skip) > 0 {
		return nil, errors.New("--only and --skip cannot be combined")
	}
	for _, name := range slices.Concat(only, skip) {
		if !slices.Contains(StepNames, name) {
			return nil, fmt.Errorf("unknown step %q: want one of %s", name, strings.Join(StepNames, ", "))
		}
	}
	picked := defaults
	if len(only) > 0 {
		picked = only
	}
	selected := map[string]bool{}
	for _, name := range picked {
		if !slices.Contains(skip, name) {
			selected[name] = true
		}
	}
	return selected, nil
}

// ParseStepList splits a comma-separated --only/--skip value; "" is no steps.
func ParseStepList(raw string) []string {
	var steps []string
	for _, name := range strings.Split(raw, ",") {
		if name = strings.TrimSpace(name); name != "" {
			steps = append(steps, name)
		}
	}
	return steps
}

// step is one re-runnable step. An implicit step (no name) is a read-only
// probe or handshake that always runs and is not reported.
type step struct {
	name  string
	title string
	run   func(ctx context.Context, res *StepResult) error
}

// session is one operation's state, filled in step by step.
type session struct {
	p *Provisioner
	// read runs read-only checks, for real even in a dry run.
	read SSH
	// ssh runs changes, recording each command in the current step; a dry run only records them.
	ssh      SSH
	system   bool
	dryRun   bool
	port     int // the runner's gavel ssh port
	selected map[string]bool
	steps    []StepResult
	// current and task are the running step's result and task.
	current *StepResult
	task    *clickytask.Task
	// aborted is a failed step: the steps after it cancel themselves.
	aborted  atomic.Bool
	platform Platform
	binary   Binary
	bin      string // the runner's installed gavel
	// binaryChanged is an uploaded (in a dry run: to be uploaded) binary, so the service restarts onto it.
	binaryChanged bool
	// before is what the runner answered before its steps ran, nil when it did not.
	before *remote.RunnerInfo
	// hadGavel is whether the runner had a gavel before the upload, and kept whether its copy is there to restore.
	hadGavel, kept bool
	// wasRunning is whether the service ran before the binary was replaced.
	wasRunning bool
	// started is whether the install step started a service that did not run before it.
	started bool
	// stale says why the service has to restart onto a gavel that is already installed.
	stale string
	// dependencies passes --dependencies to the install, so the runner upgrades its git.
	dependencies bool
	// unchecked says why a dry run plans the runner's steps statically instead of checking them.
	unchecked string
}

func (p *Provisioner) newSession(bootstrap SSH, system, dryRun bool, selected map[string]bool) *session {
	selected[StepBuild] = selected[StepBinary]
	s := &session{p: p, read: bootstrap, ssh: bootstrap, system: system, dryRun: dryRun, selected: selected}
	s.read.Runner = p.Runner
	next := p.Runner
	if dryRun {
		next = nil
	}
	s.ssh.Runner = recorder{s: s, next: next}
	return s
}

// recorder records each command in the current step, then runs it with next,
// logging it and streaming its output lines on the step's task; a nil next is a dry run.
type recorder struct {
	s    *session
	next Runner
}

// An ssh call's last argument is already the remote shell command, so it is recorded as is.
func (r recorder) Run(ctx context.Context, cmd Command) ([]byte, error) {
	line := shellJoin(append([]string{cmd.Name}, cmd.Args...))
	if cmd.Name == "ssh" && len(cmd.Args) > 0 {
		line = shellJoin(append([]string{cmd.Name}, cmd.Args[:len(cmd.Args)-1]...)) + " " + cmd.Args[len(cmd.Args)-1]
	}
	if r.s.current == nil {
		panic("provision: command recorded outside a step: " + line)
	}
	r.s.current.Commands = append(r.s.current.Commands, line)
	if r.next == nil {
		return nil, nil
	}
	r.s.log("$ " + line)
	// An interactive command's output is on the terminal, not streamed.
	if !cmd.Interactive {
		cmd.OnLine = r.s.log
	}
	return r.next.Run(ctx, cmd)
}

// probeStep learns the runner's platform. A dry run of an unreachable runner
// plans the runner's steps statically instead of failing.
func (s *session) probeStep() step {
	return step{title: "probe " + s.ssh.Target.String(), run: func(ctx context.Context, _ *StepResult) error {
		platform, err := probeSSHHost(ctx, s.read)
		switch {
		case err != nil && s.dryRun:
			s.unchecked = "the runner is unreachable: " + err.Error()
			platform = Platform{OS: "<os>", Arch: "<arch>", Home: "<home>", HasGit: true}
			s.task.SetDescription("unreachable: planning statically")
		case err != nil:
			return err
		case s.system && !platform.CanSudo:
			return fmt.Errorf("--system needs passwordless sudo on %s (sudo -n true failed)", s.ssh.Target)
		default:
			s.task.SetDescription(platform.OS + "/" + platform.Arch)
		}
		s.platform = platform
		s.bin = s.installedBinary()
		return s.requireRunnerGavel(ctx)
	}}
}

// requireRunnerGavel fails when a selected step runs the runner's gavel while
// the binary step, which would put it there, is not selected.
func (s *session) requireRunnerGavel(ctx context.Context) error {
	runsGavel := s.selected[StepAuthorize] || s.selected[StepHostKey] || s.selected[StepInstall]
	if s.selected[StepBinary] || s.unchecked != "" || !runsGavel {
		return nil
	}
	sum, err := s.runnerSHA256(ctx)
	if err != nil {
		return err
	}
	if sum == "" {
		return fmt.Errorf("runner has no gavel at %s; include the binary step", s.bin)
	}
	return nil
}

// installedBinary is where the runner's gavel lives once uploaded.
func (s *session) installedBinary() string {
	if s.system {
		return systemBinary
	}
	return path.Join(s.platform.Home, ".gavel", "bin", "gavel")
}

// sudo prefixes argv with `sudo -n` for a --system runner.
func (s *session) sudo(argv ...string) []string {
	if s.system {
		return append([]string{"sudo", "-n"}, argv...)
	}
	return argv
}

// gavel is the argv of a runner gavel command, run as root for a --system runner.
func (s *session) gavel(args ...string) []string {
	return s.sudo(append([]string{s.bin}, args...)...)
}

// systemArgs selects the --system runner's data dir, written as its service user; the user default is ~/.gavel.
func (s *session) systemArgs() []string {
	if s.system {
		return []string{"--system"}
	}
	return nil
}

// did is the past tense of a change in a real run, the imperative in a dry run.
func (s *session) did(past, imperative string) string {
	if s.dryRun {
		return imperative
	}
	return past
}

// notChecked explains a dry run's static plan for a step it could not check.
func (s *session) notChecked() string {
	if s.unchecked == "" {
		return ""
	}
	return " (not checked: " + s.unchecked + ")"
}

// handshakeStep stores the runner's answer in info; check, when set, then judges it.
func (s *session) handshakeStep(name string, runner *verify.RemoteRunner, info *remote.RunnerInfo, check func() error) step {
	return step{title: "handshake with runner " + name, run: func(ctx context.Context, _ *StepResult) error {
		if s.dryRun {
			s.skip("dry run")
			return nil
		}
		got, err := s.p.awaitHandshake(ctx, *runner, s.task)
		if err != nil {
			return err
		}
		*info = got
		s.task.SetDescription("gavel " + got.Version)
		if check == nil {
			return nil
		}
		return check()
	}}
}

// handshakePoll is how often awaitHandshake retries a refused connection.
const handshakePoll = 250 * time.Millisecond

// awaitHandshake handshakes with a just-(re)started runner service, which
// takes a moment to listen: a refused connection is retried, each attempt
// shown on t, until HandshakeWait passes; any other error fails at once.
func (p *Provisioner) awaitHandshake(ctx context.Context, runner verify.RemoteRunner, t *clickytask.Task) (remote.RunnerInfo, error) {
	deadline := time.Now().Add(p.HandshakeWait)
	for attempt := 1; ; attempt++ {
		info, err := p.Handshake(ctx, runner)
		if !errors.Is(err, syscall.ECONNREFUSED) {
			return info, err
		}
		left := time.Until(deadline)
		if left <= 0 {
			return remote.RunnerInfo{}, fmt.Errorf("runner service not listening after %s: %w", p.HandshakeWait, err)
		}
		t.SetDescription(fmt.Sprintf("waiting for runner service (attempt %d, %s left)", attempt, left.Round(100*time.Millisecond)))
		select {
		case <-ctx.Done():
			return remote.RunnerInfo{}, ctx.Err()
		case <-time.After(handshakePoll):
		}
	}
}

// runnerURL is ssh://[user@]host:port, without a repository path: each
// checkout's git origin names the repository its workspaces use.
func runnerURL(target Target, port int) string {
	userInfo := ""
	if target.User != "" {
		userInfo = target.User + "@"
	}
	return "ssh://" + userInfo + net.JoinHostPort(target.Host, strconv.Itoa(port))
}
