package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/serve"
	gossh "golang.org/x/crypto/ssh"
)

type SSHAuthorizeOptions struct {
	Args    []string `json:"-" args:"true"`
	DataDir string   `flag:"data-dir" help:"Runner data dir holding authorized_keys (default: ~/.gavel, or /var/lib/gavel with --system)"`
	System  bool     `flag:"system" help:"Authorize for the --system runner, whose data is in /var/lib/gavel and owned by its service user"`
	User    string   `flag:"user" help:"Service user of the --system runner that owns the data dir, created when missing (default: gavel)"`
	Check   bool     `flag:"check" help:"Only report whether the key is authorized, writing nothing"`
}

// sshAuthorizeOutput prints the result as a sentence, and as
// remote.AuthorizeResult's fields with --format json.
type sshAuthorizeOutput struct {
	remote.AuthorizeResult
}

func (o sshAuthorizeOutput) Pretty() api.Text {
	switch {
	case o.Added:
		return clicky.Text("authorized " + o.Fingerprint + " in " + o.Path)
	case o.Authorized:
		return clicky.Text(o.Fingerprint + " is already authorized in " + o.Path)
	}
	return clicky.Text(o.Fingerprint + " is not authorized in " + o.Path)
}

func (o SSHAuthorizeOptions) Help() api.Textable {
	return clicky.Text(`Allow an SSH public key to connect to this runner's gavel ssh serve.

Reads one public key line from the file, or from stdin with -, and appends it to
<data-dir>/authorized_keys (created 0600). A key that is already listed is not
added again, whatever its comment. The server re-reads the file on every
connection, so no restart is needed.

--check only reports whether the key is listed, writing nothing. With
--format json the result is {"path", "fingerprint", "authorized", "added"},
which gavel remote add reads to tell a new key from one already authorized.

With --system (run as root) the data dir and file are owned by the service
user (--user, default gavel), which is created when missing, so the service
can read them.

  gavel ssh authorize ~/.ssh/id_ed25519.pub
  ssh builder gavel ssh authorize - < ~/.ssh/id_ed25519.pub`)
}

func init() {
	clicky.AddNamedCommand("authorize", sshCmd, SSHAuthorizeOptions{}, runSSHAuthorize)
}

func runSSHAuthorize(opts SSHAuthorizeOptions) (any, error) {
	if len(opts.Args) != 1 {
		return nil, fmt.Errorf("usage: gavel ssh authorize <pubkey-file|->, got %d arguments", len(opts.Args))
	}
	data, err := readKeyInput(opts.Args[0])
	if err != nil {
		return nil, err
	}
	key, comment, err := serve.ParseAuthorizeInput(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", opts.Args[0], err)
	}
	runnerData, err := serve.NewRunnerData(opts.DataDir, opts.System, opts.User)
	if err != nil {
		return nil, err
	}
	result := remote.AuthorizeResult{Fingerprint: gossh.FingerprintSHA256(key)}
	if opts.Check {
		result.Path, result.Authorized, err = runnerData.KeyAuthorized(key)
	} else {
		result.Path, result.Added, err = runnerData.AuthorizeKey(key, keySource(comment, opts.Args[0]), time.Now())
		result.Authorized = err == nil
	}
	if err != nil {
		return nil, err
	}
	return sshAuthorizeOutput{result}, nil
}

func readKeyInput(arg string) ([]byte, error) {
	if arg == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, fmt.Errorf("read public key from stdin: %w", err)
		}
		return data, nil
	}
	data, err := os.ReadFile(arg)
	if err != nil {
		return nil, fmt.Errorf("read public key: %w", err)
	}
	return data, nil
}

// keySource labels an authorized key: its own comment, else the ssh client
// that piped it in, else the file it came from.
func keySource(comment, arg string) string {
	if comment = strings.Join(strings.Fields(comment), " "); comment != "" {
		return comment
	}
	if client := strings.Fields(os.Getenv("SSH_CLIENT")); len(client) > 0 && net.ParseIP(client[0]) != nil {
		return client[0]
	}
	if arg == "-" {
		return "stdin"
	}
	return filepath.Base(arg)
}
