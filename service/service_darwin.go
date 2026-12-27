//go:build darwin

package service

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
)

// needsLinger is false: launchd LaunchAgents have no linger setting.
const needsLinger = false

// launchAgentPath returns ~/Library/LaunchAgents/<label>.plist — the per-user
// LaunchAgents directory, which doesn't require root and loads at login.
func launchAgentPath(label string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir: %w", err)
	}
	return filepath.Join(home, "Library", "LaunchAgents", label+".plist"), nil
}

// cleanupLegacyService removes spec's pre-rename LaunchAgent if present.
// Failures are logged but not returned: a half-removed legacy agent is
// better than a failed install.
func cleanupLegacyService(spec Spec) {
	if spec.LegacyName == "" {
		return
	}
	path, err := launchAgentPath("com.flanksource." + spec.LegacyName)
	if err != nil {
		return
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return
	}
	logger.Infof("Removing legacy LaunchAgent %s", path)
	_ = launchctl("unload", path)
	if err := os.Remove(path); err != nil {
		logger.Warnf("remove legacy plist %s: %v", path, err)
	}
}

func installService(spec Spec, inv invocation, opts InstallOptions) (InstallResult, error) {
	plist, err := renderPlist(spec, inv)
	if err != nil {
		return InstallResult{}, err
	}
	path, err := launchAgentPath(spec.Label)
	if err != nil {
		return InstallResult{}, err
	}
	if opts.DryRun {
		return InstallResult{}, printDryRun(opts.Out, []string{
			"would write LaunchAgent " + path + " when it differs",
			"would load it into " + launchDomains(spec)[0] + ", replacing a running copy, when it was written",
			"would run: launchctl kickstart -k " + serviceTarget(spec) + " when it is not running or --restart is set",
		}, plist)
	}
	status, err := serviceStatus(spec)
	if err != nil {
		return InstallResult{}, err
	}
	result, err := PlanInstall(path, plist, status.Running, opts)
	if err != nil || opts.Check {
		return result, err
	}
	cleanupLegacyService(spec)
	return result, applyLaunchAgent(spec, path, plist, result)
}

// applyLaunchAgent writes and reloads a changed plist, which restarts the
// agent, or else restarts it in place when the plan says to.
func applyLaunchAgent(spec Spec, path, plist string, result InstallResult) error {
	if result.Wrote {
		if err := writeServiceFile(path, plist); err != nil {
			return err
		}
		logger.Infof("Wrote LaunchAgent to %s", path)
		if err := loadAgent(spec, path); err != nil {
			return err
		}
		logger.Infof("Loaded LaunchAgent %s into %s", spec.Label, launchDomains(spec)[0])
		return nil
	}
	if !result.Restarted {
		logger.Infof("LaunchAgent %s is up to date and running", spec.Label)
		return nil
	}
	if err := serviceStart(spec); err != nil {
		return err
	}
	logger.Infof("Restarted LaunchAgent %s", spec.Label)
	return nil
}

// Uninstall stops the LaunchAgent and removes the plist file, along with
// spec's legacy (pre-rename) plist.
func Uninstall(spec Spec) error {
	cleanupLegacyService(spec)
	path, err := launchAgentPath(spec.Label)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		logger.Infof("No LaunchAgent at %s; nothing to uninstall", path)
		return nil
	}
	if spec.WithoutDesktop {
		if err := bootout(spec); err != nil {
			return err
		}
	} else if err := launchctl("unload", path); err != nil {
		logger.Warnf("launchctl unload %s: %v", path, err)
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	logger.Infof("Removed LaunchAgent %s", path)
	return nil
}

// loadAgent stops a running copy and starts the agent from the plist at path.
// `launchctl load` cannot start an agent from an ssh session while nobody is
// logged in to the desktop, so a WithoutDesktop agent is bootstrapped by domain.
func loadAgent(spec Spec, path string) error {
	if !spec.WithoutDesktop {
		_ = launchctl("unload", path)
		return launchctl("load", "-w", path)
	}
	if err := bootout(spec); err != nil {
		return err
	}
	if err := launchctl("enable", serviceTarget(spec)); err != nil {
		return err
	}
	return launchctl("bootstrap", launchDomains(spec)[0], path)
}

// bootout removes the agent from every domain it is loaded in and waits until
// launchd has let go of it, because bootstrap fails before that.
func bootout(spec Spec) error {
	for _, domain := range launchDomains(spec) {
		if err := bootoutTarget(domain + "/" + spec.Label); err != nil {
			return err
		}
	}
	return nil
}

func bootoutTarget(target string) error {
	if !isLoaded(target) {
		return nil
	}
	if err := launchctl("bootout", target); err != nil && isLoaded(target) {
		return err
	}
	for deadline := time.Now().Add(bootoutWait); isLoaded(target); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			return fmt.Errorf("launchd still runs %s %s after bootout", target, bootoutWait)
		}
	}
	return nil
}

// bootoutWait covers a runner that finishes its connections before it exits.
const bootoutWait = 30 * time.Second

func isLoaded(target string) bool {
	_, err := launchctlOutput("print", target)
	return err == nil
}

func launchctl(args ...string) error {
	cmd := exec.Command("launchctl", args...)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	logger.V(1).Infof("running: launchctl %v", args)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("launchctl %v: %w", args, err)
	}
	return nil
}

// launchctlOutput runs launchctl and returns captured stdout. Used by the
// status parser which needs to inspect `launchctl print` output.
func launchctlOutput(args ...string) (string, error) {
	cmd := exec.Command("launchctl", args...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stdout
	logger.V(1).Infof("running: launchctl %v", args)
	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Errorf("launchctl %v: %w", args, err)
	}
	return stdout.String(), nil
}

// launchDomains are the launchd domains spec's agent may be loaded in, the one
// it is loaded into first. A WithoutDesktop agent may still run in the desktop
// domain, where gavel versions before WithoutDesktop loaded it.
func launchDomains(spec Spec) []string {
	desktop := fmt.Sprintf("gui/%d", os.Getuid())
	if spec.WithoutDesktop {
		return []string{fmt.Sprintf("user/%d", os.Getuid()), desktop}
	}
	return []string{desktop}
}

// serviceTarget is the launchctl domain target for the user-level agent. The
// gui/<uid>/<label> form is the modern launchctl addressing scheme — the older
// "<label>" alone works with list/load/unload but not with kickstart/bootout.
func serviceTarget(spec Spec) string {
	return launchDomains(spec)[0] + "/" + spec.Label
}

// IsInstalled reports whether spec's LaunchAgent plist exists on disk. It
// does not check whether launchd has the agent currently loaded — a plist on
// disk is sufficient evidence that the service dispatch should be used.
func IsInstalled(spec Spec) (bool, error) {
	path, err := launchAgentPath(spec.Label)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, fmt.Errorf("stat %s: %w", path, err)
}

// serviceStart asks launchd to (re)start the agent. `kickstart -k` terminates
// any running copy first, matching Start()'s "tear down then spawn" contract.
// An agent that isn't loaded yet is loaded, which also starts it.
func serviceStart(spec Spec) error {
	if err := launchctl("kickstart", "-k", serviceTarget(spec)); err != nil {
		path, perr := launchAgentPath(spec.Label)
		if perr != nil {
			return err
		}
		if loadErr := loadAgent(spec, path); loadErr != nil {
			return fmt.Errorf("kickstart and load both failed: %v; %w", err, loadErr)
		}
	}
	return nil
}

// serviceStop removes the agent from launchd. `bootout` is the modern verb
// and stops the running process; treat a "not bootstrapped" exit as success.
func serviceStop(spec Spec) error {
	if spec.WithoutDesktop {
		return bootout(spec)
	}
	if err := launchctl("bootout", serviceTarget(spec)); err != nil {
		// bootout exits non-zero when the service is not bootstrapped. We
		// can't reliably distinguish that from other failures by exit code
		// alone, so log and swallow — the effect we want (no running agent)
		// is already the state.
		logger.V(1).Infof("launchctl bootout %s: %v (treating as already-stopped)", serviceTarget(spec), err)
	}
	return nil
}

// serviceStatus queries launchd for the agent's current state. We parse
// `launchctl print <target>` which emits lines like:
//
//	state = running
//	pid = 12345
//
// Missing `pid = N` (or pid = 0) means launchd knows about the service but it
// isn't currently running.
func serviceStatus(spec Spec) (Status, error) {
	st := Status{LogFile: spec.LogPath}
	for _, domain := range launchDomains(spec) {
		target := domain + "/" + spec.Label
		out, err := launchctlOutput("print", target)
		if err != nil {
			// print exits non-zero when the service isn't bootstrapped; that's a
			// valid "not running" answer, not an error to propagate.
			logger.V(1).Infof("launchctl print %s: %v", target, err)
			continue
		}
		if st.Running, st.PID = parseLaunchctlPrint(out); st.Running {
			break
		}
	}
	return st, nil
}

// parseLaunchctlPrint extracts (running, pid) from `launchctl print` output.
// Running is true when the `state = running` line is present AND a non-zero
// pid is set. Exposed unexported for testing.
func parseLaunchctlPrint(out string) (bool, int) {
	var state string
	var pid int
	for line := range strings.SplitSeq(out, "\n") {
		// launchctl indents service fields once. Nested coalitions have their own state.
		if strings.HasPrefix(line, "\t\t") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		switch key {
		case "state":
			state = val
		case "pid":
			if n, err := strconv.Atoi(val); err == nil {
				pid = n
			}
		}
	}
	return state == "running" && pid > 0, pid
}
