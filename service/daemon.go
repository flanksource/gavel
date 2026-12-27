package service

import "path/filepath"

// Account is the macOS account a LaunchDaemon runs as.
type Account struct {
	Name  string
	UID   string
	Home  string
	Shell string
}

// DaemonState is what launchd runs of a Spec on this Mac.
type DaemonState struct {
	// Running is whether the LaunchDaemon runs.
	Running bool
	// AgentLoaded is whether the account's own LaunchAgent for the same Spec is
	// loaded, which InstallDaemon replaces.
	AgentLoaded bool
}

// DaemonPath is the plist of the LaunchDaemon with a label. launchd loads
// everything there at boot, before anybody logs in.
func DaemonPath(label string) string {
	return filepath.Join("/Library/LaunchDaemons", label+".plist")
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
