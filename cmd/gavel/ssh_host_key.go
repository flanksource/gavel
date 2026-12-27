package main

import (
	"fmt"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/serve"
)

type SSHHostKeyOptions struct {
	DataDir string `flag:"data-dir" help:"Runner data dir holding ssh_host_key (default: ~/.gavel, or /var/lib/gavel with --system)"`
	System  bool   `flag:"system" help:"Print the --system runner's host key, which its service user owns (on Linux in /var/lib/gavel)"`
	User    string `flag:"user" help:"Service user of the --system runner that owns the data dir, created when missing (default: gavel)"`
	Check   bool   `flag:"check" help:"Print the host key only when it exists, printing nothing instead of generating one"`
}

func (o SSHHostKeyOptions) Help() api.Textable {
	return clicky.Text(`Print this runner's SSH host public key in authorized_keys format.

The key is <data-dir>/ssh_host_key, the one gavel ssh serve presents; it is
generated when missing; with --system it is owned by the service user
(--user, default gavel). Clients add it to their known_hosts as
[host]:<port> <key>; gavel remote add does this over the bootstrap ssh.

--check never generates the key: it prints nothing when there is none yet,
which gavel remote add --dry-run reads as a key still to be trusted.`)
}

func init() {
	clicky.AddNamedCommand("host-key", sshCmd, SSHHostKeyOptions{}, runSSHHostKey)
}

func runSSHHostKey(opts SSHHostKeyOptions) (any, error) {
	data, err := serve.NewRunnerData(opts.DataDir, opts.System, opts.User)
	if err != nil {
		return nil, err
	}
	read := data.HostPublicKey
	if opts.Check {
		read = data.ExistingHostPublicKey
	}
	line, err := read()
	if err != nil {
		return nil, err
	}
	// Printed raw: callers parse it as a known_hosts key.
	fmt.Print(line)
	return nil, nil
}
