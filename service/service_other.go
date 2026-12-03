//go:build !darwin && !linux

package service

import "errors"

const needsLinger = false

var errUnsupportedPlatform = errors.New("service management is only supported on macOS (launchd) and Linux (systemd --user)")

func installService(_ Spec, _ invocation, _ InstallOptions) (InstallResult, error) {
	return InstallResult{}, errUnsupportedPlatform
}

// Uninstall returns an error on unsupported platforms.
func Uninstall(_ Spec) error { return errUnsupportedPlatform }

// IsInstalled always returns false on unsupported platforms so the Start/
// Stop/ReadStatus dispatch falls through to the pidfile-based path.
func IsInstalled(_ Spec) (bool, error) { return false, nil }

func serviceStart(_ Spec) error { return errUnsupportedPlatform }

func serviceStop(_ Spec) error { return errUnsupportedPlatform }

func serviceStatus(_ Spec) (Status, error) { return Status{}, errUnsupportedPlatform }
