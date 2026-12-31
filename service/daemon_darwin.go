//go:build darwin

package service

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/flanksource/commons/logger"
)

// LookupAccount reads an account's home and login shell.
func LookupAccount(name string) (Account, error) {
	u, err := user.Lookup(name)
	if err != nil {
		return Account{}, fmt.Errorf("lookup user %q: %w", name, err)
	}
	out, err := exec.Command("dscl", ".", "-read", "/Users/"+name, "UserShell").Output()
	if err != nil {
		return Account{}, fmt.Errorf("read the login shell of %q: %w", name, err)
	}
	shell := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(out)), "UserShell:"))
	if !filepath.IsAbs(shell) {
		return Account{}, fmt.Errorf("the login shell of %q is %q, not an absolute path", name, shell)
	}
	return Account{Name: name, UID: u.Uid, Home: u.HomeDir, Shell: shell}, nil
}

// daemonSpec is spec as launchd has to run it for account. A daemon gets none
// of the environment that a login sets, which the account's shell and Xcode need.
func daemonSpec(spec Spec, account Account) Spec {
	env := map[string]string{"HOME": account.Home, "USER": account.Name, "LOGNAME": account.Name, "SHELL": account.Shell}
	for name, value := range spec.Env {
		env[name] = value
	}
	spec.Env, spec.WithoutDesktop = env, false
	return spec
}

// renderDaemonPlist is a LaunchDaemon that runs spec as account.
func renderDaemonPlist(spec Spec, account Account, binary string) (string, error) {
	return executePlist(daemonSpec(spec, account), invocation{Shell: account.Shell, Binary: binary, Home: account.Home}, account.Name)
}

func daemonTarget(spec Spec) string { return "system/" + spec.Label }

// agentTargets are where the account's own LaunchAgent for spec may be loaded.
func agentTargets(spec Spec, account Account) []string {
	return []string{"user/" + account.UID + "/" + spec.Label, "gui/" + account.UID + "/" + spec.Label}
}

func agentPlist(spec Spec, account Account) string {
	return filepath.Join(account.Home, "Library", "LaunchAgents", spec.Label+".plist")
}

// ReadDaemonState asks launchd what it runs of spec, which needs no root.
func ReadDaemonState(spec Spec, account Account) (DaemonState, error) {
	var state DaemonState
	if out, err := launchctlOutput("print", daemonTarget(spec)); err == nil {
		state.Running, _ = parseLaunchctlPrint(out)
	}
	for _, target := range agentTargets(spec, account) {
		state.AgentLoaded = state.AgentLoaded || isLoaded(target)
	}
	return state, nil
}

// InstallDaemon converges the LaunchDaemon at path, which launchd starts at boot
// and runs as account. It replaces the account's own LaunchAgent for spec, since
// both would serve one port. It needs root, except with Check or DryRun.
func InstallDaemon(path string, spec Spec, account Account, opts InstallOptions) (InstallResult, error) {
	if err := spec.Validate(); err != nil {
		return InstallResult{}, err
	}
	plist, err := renderDaemonPlist(spec, account, opts.BinaryPath)
	if err != nil {
		return InstallResult{}, err
	}
	agent := agentPlist(spec, account)
	if opts.DryRun {
		return InstallResult{}, printDryRun(opts.Out, []string{
			"would write LaunchDaemon " + path + " when it differs",
			"would stop and remove " + account.Name + "'s LaunchAgent " + agent + " when there is one",
			"would load the daemon into the system domain when it was written, it is not running or --restart is set",
		}, plist)
	}
	state, err := ReadDaemonState(spec, account)
	if err != nil {
		return InstallResult{}, err
	}
	result, err := PlanInstall(path, plist, state.Running, opts)
	if err != nil {
		return result, err
	}
	// A leftover agent would come back at the next login and fight over the port.
	if _, err := os.Stat(agent); err == nil || state.AgentLoaded {
		result.Restarted = true
	} else if !errors.Is(err, fs.ErrNotExist) {
		return result, fmt.Errorf("stat %s: %w", agent, err)
	}
	if opts.Check || !result.Wrote && !result.Restarted {
		return result, nil
	}
	return result, loadDaemon(path, plist, spec, account, result)
}

func loadDaemon(path, plist string, spec Spec, account Account, result InstallResult) error {
	if result.Wrote {
		if err := writeServiceFile(path, plist); err != nil {
			return err
		}
		logger.Infof("Wrote LaunchDaemon to %s", path)
	}
	for _, target := range append(agentTargets(spec, account), daemonTarget(spec)) {
		if err := bootoutTarget(target); err != nil {
			return err
		}
	}
	if err := launchctl("enable", daemonTarget(spec)); err != nil {
		return err
	}
	if err := launchctl("bootstrap", "system", path); err != nil {
		return err
	}
	// Only now, so that a daemon that launchd refuses leaves the agent's file.
	agent := agentPlist(spec, account)
	if err := os.Remove(agent); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove the LaunchAgent that the daemon replaces: %w", err)
	}
	logger.Infof("Loaded LaunchDaemon %s; it runs as %s, from now and from each boot", spec.Label, account.Name)
	return nil
}

// UninstallDaemon stops the LaunchDaemon and removes its plist.
func UninstallDaemon(path string, spec Spec) error {
	if err := bootoutTarget(daemonTarget(spec)); err != nil {
		return err
	}
	if err := os.Remove(path); errors.Is(err, fs.ErrNotExist) {
		logger.Infof("No LaunchDaemon at %s; nothing to uninstall", path)
		return nil
	} else if err != nil {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	logger.Infof("Removed LaunchDaemon %s", path)
	return nil
}
