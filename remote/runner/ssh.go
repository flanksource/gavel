package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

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

// execStopGrace is how long a runner has to end a cancelled command on a
// connection other commands share. One that does not is taken to be gone.
const execStopGrace = 5 * time.Second

// sshDriver drives a `gavel ssh serve` runner. Each call dials its own
// connection, unless the driver holds one (connect).
type sshDriver struct {
	name          string
	cfg           verify.SSHRunner
	clientVersion string
	// host is the ssh host; repo the url's repository path, "" when it has
	// none: the repository of a checkout without a git origin.
	host, repo string
	// info is what the runner last answered about itself, once Capabilities has
	// asked it.
	info remote.RunnerInfo
	// conn, when set, carries every call. It is never dialed again: once it
	// breaks, every call fails.
	conn *ssh.Client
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
	return fmt.Errorf("ssh runner %s is a service: use gavel remote update %s or gavel ssh install", d.name, d.name)
}

// Capabilities are an ssh runner's, from its handshake: it syncs by git push
// and moves files with its own gavel, never rsync.
func (d *sshDriver) Capabilities(ctx context.Context) (Capabilities, error) {
	info, err := d.handshake(ctx)
	if err != nil {
		return Capabilities{}, err
	}
	d.info = info
	return Capabilities{Platform: runnerapi.Platform{OS: info.OS, Arch: info.Arch}, HasGit: true, HasTar: true, GavelServer: true}, nil
}

// handshake asks the runner for its RunnerInfo and refuses one whose protocol
// differs from this client's; another gavel version of the same protocol
// only warns, as a dev build differs from the runner's on every rebuild.
func (d *sshDriver) handshake(ctx context.Context) (remote.RunnerInfo, error) {
	client, hangUp, err := d.client(ctx)
	if err != nil {
		return remote.RunnerInfo{}, err
	}
	defer hangUp()
	info, err := remote.ClientHandshake(client)
	if err != nil {
		return remote.RunnerInfo{}, gone(fmt.Errorf("remote runner %s: %w", d.name, err))
	}
	if info.Protocol != job.ProtocolVersion {
		return remote.RunnerInfo{}, gone(fmt.Errorf("remote runner %s runs gavel %s (protocol %d), this is %s (protocol %d): %s",
			d.name, info.Version, info.Protocol, d.clientVersion, job.ProtocolVersion, info.UpdateAdvice(d.name)))
	}
	if info.Version != d.clientVersion {
		logger.Warnf("remote runner %s runs gavel %s, this is %s (both protocol %d); to match, %s",
			d.name, info.Version, d.clientVersion, job.ProtocolVersion, info.UpdateAdvice(d.name))
	}
	return info, nil
}

func (d *sshDriver) dial(ctx context.Context) (*ssh.Client, error) {
	client, err := remote.DialRunner(ctx, d.cfg)
	if err == nil {
		return client, nil
	}
	err = fmt.Errorf("remote runner %s: %w", d.name, err)
	var unreachable *remote.ConnectError
	if errors.As(err, &unreachable) {
		return nil, gone(err)
	}
	return nil, err
}

// connect is this driver on one connection of its own, which the caller closes.
func (d *sshDriver) connect(ctx context.Context) (*sshDriver, error) {
	conn, err := d.dial(ctx)
	if err != nil {
		return nil, err
	}
	connected := *d
	connected.conn = conn
	return &connected, nil
}

// client is the connection to make a call on, until release: the driver's own,
// closed only if the call outlasts ctx by execStopGrace, else a fresh one,
// closed as soon as ctx ends.
func (d *sshDriver) client(ctx context.Context) (client *ssh.Client, release func(), err error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, fmt.Errorf("remote runner %s: %w", d.name, context.Cause(ctx))
	}
	if d.conn != nil {
		return d.conn, closeAfter(ctx, d.conn, execStopGrace), nil
	}
	if client, err = d.dial(ctx); err != nil {
		return nil, nil, err
	}
	stop := closeAfter(ctx, client, 0)
	return client, func() {
		stop()
		_ = client.Close()
	}, nil
}

// closeAfter closes client once ctx has been over for grace, unless stop is
// called first.
func closeAfter(ctx context.Context, client *ssh.Client, grace time.Duration) (stop func()) {
	stopped := make(chan struct{})
	unwatch := context.AfterFunc(ctx, func() {
		select {
		case <-stopped:
		case <-time.After(grace):
			_ = client.Close()
		}
	})
	return func() {
		unwatch()
		close(stopped)
	}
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
	client, release, err := d.client(ctx)
	if err != nil {
		return 0, err
	}
	defer release()
	code, err := d.runSession(ctx, client, header, req)
	if err != nil && ctx.Err() != nil {
		return 0, fmt.Errorf("ssh runner %s: %s: %w", d.name, remote.ExecCommand, context.Cause(ctx))
	}
	return code, err
}

// runSession runs one session on client. A ctx that ends closes the session,
// which ends its command's stdin: the server stops a command itself only once
// the whole connection is gone.
func (d *sshDriver) runSession(ctx context.Context, client *ssh.Client, header remote.ExecRequest, req runnerapi.ExecRequest) (int, error) {
	session, err := client.NewSession()
	if err != nil {
		return 0, fmt.Errorf("ssh runner %s: open session: %w", d.name, err)
	}
	defer session.Close()
	defer context.AfterFunc(ctx, func() { _ = session.Close() })()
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
