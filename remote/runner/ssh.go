package runner

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
	"golang.org/x/crypto/ssh"
)

// sshGavel is an ssh runner's gavel: the server runs its own binary, so
// nothing is provisioned (gavel remote add/update does that).
const sshGavel = "gavel"

// sshDriver drives a `gavel ssh serve` runner. Each call dials its own
// connection: the driver holds none between calls.
type sshDriver struct {
	name          string
	cfg           verify.SSHRunner
	clientVersion string
	// host is the ssh host; repo the url's repository path, "" when it has
	// none: the repository of a checkout without a git origin.
	host, repo string
}

func newSSH(name string, cfg verify.SSHRunner, clientVersion string) (*sshDriver, error) {
	if clientVersion == "" {
		return nil, fmt.Errorf("remote runner %s: Options.Binary.LocalVersion is required for ssh runners, whose gavel must match this one", name)
	}
	host, _, repo, err := cfg.Parse()
	if err != nil {
		return nil, fmt.Errorf("remote runner %s: %w", name, err)
	}
	return &sshDriver{name: name, cfg: cfg, clientVersion: clientVersion, host: host, repo: repo}, nil
}

func (d *sshDriver) Name() string { return d.name }

// Ensure handshakes: an ssh runner is a service that is either up and of this
// gavel's version, or an error.
func (d *sshDriver) Ensure(ctx context.Context) (Status, error) {
	return d.Status(ctx)
}

func (d *sshDriver) Status(ctx context.Context) (Status, error) {
	info, err := d.handshake(ctx)
	if err != nil {
		return Status{}, err
	}
	return Status{Name: d.name, Runtime: verify.RunnerSSH, State: StateRunning, Ref: info.Version}, nil
}

func (d *sshDriver) Start(context.Context, StartOptions) error { return d.isService() }
func (d *sshDriver) Stop(context.Context) error                { return d.isService() }

func (d *sshDriver) isService() error {
	if d.cfg.Proxy {
		return fmt.Errorf("ssh runner %s is managed by gavel-proxy", d.name)
	}
	return fmt.Errorf("ssh runner %s is a service: use gavel remote update %s or gavel ssh install", d.name, d.name)
}

// Capabilities are an ssh runner's, from its handshake: it syncs by git push
// and moves files with its own gavel, never rsync.
func (d *sshDriver) Capabilities(ctx context.Context) (Capabilities, error) {
	info, err := d.handshake(ctx)
	if err != nil {
		return Capabilities{}, err
	}
	return Capabilities{Platform: runnerapi.Platform{OS: info.OS, Arch: info.Arch}, HasGit: true, HasTar: true, GavelServer: true}, nil
}

// handshake asks the runner for its RunnerInfo and refuses one whose protocol
// differs from this client's; another gavel version of the same protocol
// only warns, as a dev build differs from the runner's on every rebuild.
func (d *sshDriver) handshake(ctx context.Context) (remote.RunnerInfo, error) {
	info, err := remote.Handshake(ctx, verify.RemoteRunner{SSH: &d.cfg})
	if err != nil {
		return remote.RunnerInfo{}, fmt.Errorf("remote runner %s: %w", d.name, err)
	}
	if info.Protocol != job.ProtocolVersion {
		return remote.RunnerInfo{}, fmt.Errorf("remote runner %s runs gavel %s (protocol %d), this is %s (protocol %d): %s",
			d.name, info.Version, info.Protocol, d.clientVersion, job.ProtocolVersion, d.cfg.UpdateHint(d.name))
	}
	if info.Version != d.clientVersion {
		logger.Warnf("remote runner %s runs gavel %s, this is %s (both protocol %d), to match, %s",
			d.name, info.Version, d.clientVersion, job.ProtocolVersion, d.cfg.UpdateHint(d.name))
	}
	return info, nil
}

func (d *sshDriver) dial(ctx context.Context) (*ssh.Client, error) {
	client, err := remote.DialRunner(ctx, d.cfg)
	if err != nil {
		return nil, fmt.Errorf("remote runner %s: %w", d.name, err)
	}
	return client, nil
}

// Exec runs one of the runner's allowlisted gavel subcommands through a
// gavel-exec session; env travels in the request, never in argv.
func (d *sshDriver) Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
	if req.TTY {
		return 0, fmt.Errorf("ssh runner %s: a terminal is not supported: ssh runners run gavel subcommands only", d.name)
	}
	header := remote.ExecRequest{Argv: req.Argv, Env: req.Env, Dir: req.Dir}
	if err := header.Validate(); err != nil {
		return 0, fmt.Errorf("ssh runner %s: %w", d.name, err)
	}
	client, err := d.dial(ctx)
	if err != nil {
		return 0, err
	}
	defer client.Close()
	stop := context.AfterFunc(ctx, func() { client.Close() })
	defer stop()
	return d.runSession(client, header, req)
}

func (d *sshDriver) runSession(client *ssh.Client, header remote.ExecRequest, req runnerapi.ExecRequest) (int, error) {
	session, err := client.NewSession()
	if err != nil {
		return 0, fmt.Errorf("ssh runner %s: open session: %w", d.name, err)
	}
	defer session.Close()
	stdin, err := session.StdinPipe()
	if err != nil {
		return 0, err
	}
	session.Stdout, session.Stderr = req.Stdout, req.Stderr
	if err := session.Start(remote.ExecCommand); err != nil {
		return 0, fmt.Errorf("ssh runner %s: start %s: %w", d.name, remote.ExecCommand, err)
	}
	if err := remote.WriteExecRequest(stdin, header); err != nil {
		return 0, fmt.Errorf("ssh runner %s: %w", d.name, err)
	}
	go func() {
		if req.Stdin != nil {
			_, _ = io.Copy(stdin, req.Stdin)
		}
		_ = stdin.Close()
	}()
	var exitErr *ssh.ExitError
	switch err := session.Wait(); {
	case err == nil:
		return 0, nil
	case errors.As(err, &exitErr):
		return exitErr.ExitStatus(), nil
	default:
		return 0, fmt.Errorf("ssh runner %s: %s session: %w", d.name, remote.ExecCommand, err)
	}
}
