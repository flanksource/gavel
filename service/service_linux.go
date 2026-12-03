//go:build linux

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

	"github.com/flanksource/commons/logger"
)

// needsLinger is true: systemd stops --user services at logout unless linger
// is enabled for the user.
const needsLinger = true

// userUnitPath returns ~/.config/systemd/user/<name>.service — a user-level
// systemd unit so install doesn't require root.
func userUnitPath(name string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir: %w", err)
	}
	return filepath.Join(home, ".config", "systemd", "user", name+".service"), nil
}

// cleanupLegacyService disables and removes spec's pre-rename unit if
// present. Swallows errors — an upgraded machine with a half-removed legacy
// unit is still better off than one where install hard-fails.
func cleanupLegacyService(spec Spec) {
	if spec.LegacyName == "" {
		return
	}
	path, err := userUnitPath(spec.LegacyName)
	if err != nil {
		return
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return
	}
	logger.Infof("Removing legacy systemd unit %s", path)
	if err := systemctlUser("disable", "--now", spec.LegacyName+".service"); err != nil {
		logger.Warnf("systemctl --user disable legacy unit: %v", err)
	}
	if err := os.Remove(path); err != nil {
		logger.Warnf("remove legacy unit %s: %v", path, err)
	}
	_ = systemctlUser("daemon-reload")
}

func installService(spec Spec, inv invocation, opts InstallOptions) (InstallResult, error) {
	unit, err := renderUserUnit(spec, inv)
	if err != nil {
		return InstallResult{}, err
	}
	path, err := userUnitPath(spec.Name)
	if err != nil {
		return InstallResult{}, err
	}
	unitName := spec.Name + ".service"
	if opts.DryRun {
		return InstallResult{}, printDryRun(opts.Out, []string{
			"would write user unit " + path + " when it differs, then run: systemctl --user daemon-reload && systemctl --user enable " + unitName,
			"would run: systemctl --user restart " + unitName + " when the unit was written, it is not running or --restart is set",
		}, unit)
	}
	status, err := serviceStatus(spec)
	if err != nil {
		return InstallResult{}, err
	}
	result, err := PlanInstall(path, unit, status.Running, opts)
	if err != nil || opts.Check {
		return result, err
	}
	cleanupLegacyService(spec)
	return result, applyUserUnit(path, unit, unitName, result)
}

// applyUserUnit writes, reloads and enables a changed unit, then restarts it
// (not enable --now, so an active unit picks up a new file and binary) when
// the plan says to.
func applyUserUnit(path, unit, unitName string, result InstallResult) error {
	var commands [][]string
	if result.Wrote {
		if err := writeServiceFile(path, unit); err != nil {
			return err
		}
		logger.Infof("Wrote systemd user unit to %s", path)
		commands = append(commands, []string{"daemon-reload"}, []string{"enable", unitName})
	}
	if result.Restarted {
		commands = append(commands, []string{"restart", unitName})
	}
	for _, args := range commands {
		if err := systemctlUser(args...); err != nil {
			return err
		}
	}
	logger.Infof("%s is installed and running (user scope); check it with: systemctl --user status %s", unitName, unitName)
	return nil
}

// Uninstall stops + disables spec's unit and removes the unit file, along
// with spec's legacy (pre-rename) unit.
func Uninstall(spec Spec) error {
	cleanupLegacyService(spec)
	path, err := userUnitPath(spec.Name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		logger.Infof("No unit at %s; nothing to uninstall", path)
		return nil
	}
	if err := systemctlUser("disable", "--now", spec.Name+".service"); err != nil {
		logger.Warnf("systemctl --user disable: %v", err)
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	if err := systemctlUser("daemon-reload"); err != nil {
		logger.Warnf("systemctl --user daemon-reload: %v", err)
	}
	logger.Infof("Removed systemd user unit %s", path)
	return nil
}

func systemctlUser(args ...string) error {
	full := append([]string{"--user"}, args...)
	cmd := exec.Command("systemctl", full...)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	logger.V(1).Infof("running: systemctl %v", full)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("systemctl %v: %w", full, err)
	}
	return nil
}

// systemctlUserOutput runs systemctl --user and returns captured stdout. Used
// by the status parser which needs to inspect `systemctl show` output.
func systemctlUserOutput(args ...string) (string, error) {
	full := append([]string{"--user"}, args...)
	cmd := exec.Command("systemctl", full...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stdout
	logger.V(1).Infof("running: systemctl %v", full)
	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Errorf("systemctl %v: %w", full, err)
	}
	return stdout.String(), nil
}

// IsInstalled reports whether spec's user-level systemd unit file exists on
// disk. A unit file on disk is sufficient evidence that the service dispatch
// should be used; whether the unit is currently enabled/active is a separate
// query.
func IsInstalled(spec Spec) (bool, error) {
	path, err := userUnitPath(spec.Name)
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

// serviceStart asks systemd to (re)start the unit. `restart` stops any running
// copy first, matching Start()'s "tear down then spawn" contract.
func serviceStart(spec Spec) error {
	return systemctlUser("restart", spec.Name+".service")
}

// serviceStop stops the unit without disabling it (uninstall is what removes
// the unit file and disables autostart).
func serviceStop(spec Spec) error {
	return systemctlUser("stop", spec.Name+".service")
}

// serviceStatus queries systemd for the unit's state. `systemctl show` with
// explicit properties emits deterministic KEY=VALUE lines, so we don't need
// to parse the verbose `status` output.
func serviceStatus(spec Spec) (Status, error) {
	st := Status{LogFile: spec.LogPath}
	out, err := systemctlUserOutput("show", spec.Name+".service", "--property=ActiveState,MainPID")
	if err != nil {
		logger.V(1).Infof("systemctl show %s: %v", spec.Name, err)
		return st, nil
	}
	st.Running, st.PID = parseSystemctlShow(out)
	return st, nil
}

// parseSystemctlShow extracts (running, pid) from `systemctl show
// --property=ActiveState,MainPID` output. ActiveState=active with a non-zero
// MainPID is the only state we call "running" — `activating` and
// `deactivating` are treated as not-running because the pid may be 0 or
// about to change. Exposed unexported for testing.
func parseSystemctlShow(out string) (bool, int) {
	var activeState string
	var mainPID int
	for line := range strings.SplitSeq(out, "\n") {
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "ActiveState":
			activeState = strings.TrimSpace(v)
		case "MainPID":
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				mainPID = n
			}
		}
	}
	return activeState == "active" && mainPID > 0, mainPID
}
