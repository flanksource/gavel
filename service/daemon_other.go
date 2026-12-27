//go:build !darwin

package service

import "errors"

var errNoLaunchd = errors.New("a LaunchDaemon needs macOS")

// LookupAccount fails: only macOS runs LaunchDaemons.
func LookupAccount(string) (Account, error) { return Account{}, errNoLaunchd }

// ReadDaemonState fails: only macOS runs LaunchDaemons.
func ReadDaemonState(Spec, Account) (DaemonState, error) { return DaemonState{}, errNoLaunchd }

// InstallDaemon fails: only macOS runs LaunchDaemons.
func InstallDaemon(string, Spec, Account, InstallOptions) (InstallResult, error) {
	return InstallResult{}, errNoLaunchd
}

// UninstallDaemon fails: only macOS runs LaunchDaemons.
func UninstallDaemon(string, Spec) error { return errNoLaunchd }
