package serve

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/user"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/service"
)

// daemonAccount is whose account a macOS --system runner runs as: owner, or who
// ran sudo. It is never root, since a runner runs what clients push to it.
func daemonAccount(owner string) (service.Account, error) {
	name := cmp.Or(owner, os.Getenv("SUDO_USER"))
	if name == "" {
		current, err := user.Current()
		if err != nil {
			return service.Account{}, fmt.Errorf("find who runs gavel: %w", err)
		}
		name = current.Username
	}
	if name == "root" {
		return service.Account{}, errors.New("a macOS --system runner runs as a person's account, not as root: run it with sudo from that account, or pass --user")
	}
	return service.LookupAccount(name)
}

// installDaemon converges the LaunchDaemon as installSystem does the systemd
// unit, in place of the account's LaunchAgent.
func installDaemon(opts InstallOptions) (service.InstallResult, error) {
	account, err := daemonAccount(opts.User)
	if err != nil {
		return service.InstallResult{}, err
	}
	spec := userSpec(opts)
	if !opts.DryRun {
		state, err := service.ReadDaemonState(spec, account)
		if err != nil {
			return service.InstallResult{}, err
		}
		if err := requirePortFree(opts, state.Running || state.AgentLoaded); err != nil {
			return service.InstallResult{}, err
		}
	}
	if !opts.DryRun && !opts.Check {
		if err := ensureRoot(); err != nil {
			return service.InstallResult{}, err
		}
		uid, gid, err := osOwnership.ensureUser(account.Name, opts.DataDir)
		if err != nil {
			return service.InstallResult{}, err
		}
		if err := osOwnership.chownAll(uid, gid, opts.DataDir); err != nil {
			return service.InstallResult{}, err
		}
	}
	result, err := service.InstallDaemon(opts.UnitPath, spec, account, service.InstallOptions{
		BinaryPath: opts.BinaryPath, DryRun: opts.DryRun, Out: opts.Out, Force: opts.Force, Restart: opts.Restart, Check: opts.Check,
	})
	if err == nil && !opts.DryRun && !opts.Check {
		logger.Infof("gavel ssh runner listening on %s:%d as %s (data in %s)", opts.Host, opts.Port, account.Name, opts.DataDir)
	}
	return result, err
}
