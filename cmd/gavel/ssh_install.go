package main

import (
	"os"
	"slices"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/service"
)

type SSHInstallOptions struct {
	Port             int    `flag:"port" help:"SSH server port" default:"2222"`
	Host             string `flag:"host" help:"Listen address" default:"0.0.0.0"`
	System           bool   `flag:"system" help:"Install a service that starts at boot, before anyone logs in, instead of a user-level one: a root systemd unit, or a macOS LaunchDaemon (requires root)"`
	User             string `flag:"user" help:"User to run the --system service as (default: gavel, or on macOS whoever runs sudo)"`
	UnitPath         string `flag:"unit-path" help:"Path of the --system unit (default: /etc/systemd/system/gavel-ssh.service, or on macOS /Library/LaunchDaemons/com.flanksource.gavel-ssh.plist)"`
	DataDir          string `flag:"data-dir" help:"Directory for the host key, authorized_keys and cached repos (default: ~/.gavel, or on Linux /var/lib/gavel with --system)"`
	RepoCacheMaxSize string `flag:"repo-cache-max-size" help:"Git object cache size target per offload repository (e.g. 1GiB, 0 uses age-based cleanup)"`
	BinaryPath       string `flag:"binary" help:"Path to the gavel binary (defaults to the current executable)"`
	EnableLinger     bool   `flag:"enable-linger" help:"Run 'sudo loginctl enable-linger $USER' when linger is off (Linux user-level service)"`
	Uninstall        bool   `flag:"uninstall" help:"Stop and remove the service instead of installing it"`
	DryRun           bool   `flag:"dry-run" help:"Print actions and the rendered service file without writing anything"`
	Force            bool   `flag:"force" help:"With --system, overwrite an existing unit file with different content (a user-level service file is always converged)"`
	Restart          bool   `flag:"restart" help:"Restart the service even when its file is unchanged and it is running, so a new binary takes effect"`
	Check            bool   `flag:"check" help:"Report whether the service file would be written and the service restarted, changing nothing"`
	Strict           bool   `flag:"strict" help:"With --check, also fail on what would stop the install itself: missing authorized_keys, linger that is off, or --system without root"`
	Dependencies     bool   `flag:"dependencies" help:"First upgrade this host's git when it is older than gavel needs (Debian and Ubuntu: git-core PPA or backports via sudo apt-get)"`
}

// sshInstallOutput prints what the install did (or with --check would do),
// and service.InstallResult's fields with --format json.
type sshInstallOutput struct {
	service.InstallResult
}

func (o sshInstallOutput) Pretty() api.Text {
	file, run := o.Path+" is up to date", "the service is running"
	if o.Wrote {
		file = "wrote " + o.Path
	}
	switch {
	case o.Restarted && o.WasRunning:
		run = "restarted the service"
	case o.Restarted:
		run = "started the service"
	}
	text := clicky.Text(strings.Join(append(slices.Clone(o.Dependencies), file, run), "; "))
	if o.Checked {
		text = clicky.Text("check only, nothing changed: ").Add(text)
	}
	return text
}

func (o SSHInstallOptions) Help() api.Textable {
	return clicky.Text(`Install and start a service that runs the gavel SSH git-push backend.

By default this installs a user-level service with its data in ~/.gavel (no
root): a LaunchAgent com.flanksource.gavel-ssh on macOS, or a systemd --user
unit gavel-ssh on Linux. On Linux the user needs linger so the service keeps
running after logout; install fails with the command to run when it is off,
or runs it with --enable-linger.

--system installs a service that starts at boot, before anyone logs in, and
requires root. On Linux it is a systemd unit
/etc/systemd/system/gavel-ssh.service, run as a dedicated system user with its
data in /var/lib/gavel. On macOS it is a LaunchDaemon
/Library/LaunchDaemons/com.flanksource.gavel-ssh.plist, run as the user who ran
sudo with the same ~/.gavel, and it replaces that user's LaunchAgent.

The service runs: gavel ssh serve --host H --port P --host-key <data>/ssh_host_key
--repo-dir <data>/repos --authorized-keys <data>/authorized_keys

Install converges: it writes the service file only when its content differs,
and restarts the service only when the file changed, the service is not
running, or --restart is given (pass it after replacing the binary). A
user-level service file is rewritten whenever it differs; a --system unit file
with different content needs --force. --check reports what would change
without changing anything, and fails when another service owns the port; with
--strict it also fails on missing authorized keys, linger that is off, and
--system without root. --format json prints {"path", "wrote", "wasRunning",
"restarted"}. --uninstall stops and removes the service. Use --dry-run to
print the rendered service file.

A gavel-proxy builder has its own service, gavel-proxy-ssh. Update its gavel
with gavel remote update from a client, or gavel-proxy install --update.`)
}

func init() {
	clicky.AddNamedCommand("install", sshCmd, SSHInstallOptions{}, runSSHInstall)
}

func runSSHInstall(opts SSHInstallOptions) (any, error) {
	maxBytes, err := parseRepoCacheMaxSize(opts.RepoCacheMaxSize)
	if err != nil {
		return nil, err
	}
	install := serve.InstallOptions{
		Port:              opts.Port,
		Host:              opts.Host,
		DataDir:           opts.DataDir,
		RepoCacheMaxBytes: maxBytes,
		BinaryPath:        opts.BinaryPath,
		System:            opts.System,
		User:              opts.User,
		UnitPath:          opts.UnitPath,
		EnableLinger:      opts.EnableLinger,
		DryRun:            opts.DryRun,
		Out:               os.Stdout,
		Force:             opts.Force,
		Restart:           opts.Restart,
		Check:             opts.Check,
		Strict:            opts.Strict,
		Dependencies:      opts.Dependencies,
	}
	if opts.Uninstall {
		return nil, serve.Uninstall(install)
	}
	result, err := serve.Install(install)
	if err != nil || opts.DryRun {
		return nil, err
	}
	return sshInstallOutput{result}, nil
}
