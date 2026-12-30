package runner

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

type proxyTarget struct {
	defaults verify.RemoteConfig
	name     string
	cfg      verify.RemoteRunner
}

func (t proxyTarget) Syncer() string { return verify.SyncGit }
func (t proxyTarget) Job(ctx context.Context, source JobSource) (runnerapi.Runner, func(context.Context) error, error) {
	p, err := t.open(ctx, source)
	if err != nil {
		return nil, nil, err
	}
	return p, p.release, nil
}

// Load is refused: a proxy leases a sandbox per job, which has no slots.
func (t proxyTarget) Load(context.Context) (serve.RunnerStatus, error) {
	return serve.RunnerStatus{}, fmt.Errorf("proxy runner %s does not report free slots", t.name)
}

// Close does nothing: each job's sandbox has a connection of its own.
func (t proxyTarget) Close() error { return nil }

type proxyRunner struct {
	proxyTarget
	root, local string
	platform    runnerapi.Platform
	ports       []int
	client      *ssh.Client
	control     *ssh.Session
	stdin       io.WriteCloser
	mu          sync.Mutex
	closed      atomic.Bool
}

func (p *proxyRunner) WorkerEnv() (map[string]string, error) {
	return p.defaults.ResolveEnv("remote runner "+p.name, p.cfg.Env, os.LookupEnv, os.Environ())
}
func (p *proxyRunner) Name() string                 { return p.name }
func (p *proxyRunner) SourceDir() string            { return p.root + "/src" }
func (p *proxyRunner) PrivateDir() string           { return p.root + "/private" }
func (p *proxyRunner) Platform() runnerapi.Platform { return p.platform }
func (p *proxyRunner) GavelPath() string            { return sshGavel }

type workerRequest struct {
	Op, Repo, Name string
	Argv           []string
	Worker         *workerBinding `json:"worker,omitempty"`
}
type workerBinding struct {
	Run, Runner, SHA string
	Sticky           bool
}

func (r workerRequest) command() (string, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	return "workspace-v1 " + base64.RawURLEncoding.EncodeToString(b), nil
}

func (t proxyTarget) open(ctx context.Context, source JobSource) (*proxyRunner, error) {
	if err := t.cfg.Validate(); err != nil {
		return nil, err
	}
	local, err := filepath.Abs(source.Root)
	if err != nil {
		return nil, err
	}
	cfg := t.cfg.Proxy
	_, _, repo, err := cfg.Parse()
	if err != nil {
		return nil, err
	}
	snapshot, err := source.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	binding := workerBinding{Run: uuid.NewString(), Runner: t.name, SHA: snapshot.SHA, Sticky: cfg.Workspace != ""}
	name := cfg.Workspace
	if name == "" {
		name = "job-" + binding.Run
	}
	client, err := remote.DialRunner(ctx, cfg.SSHRunner)
	if err != nil {
		return nil, gone(err)
	}
	p := &proxyRunner{proxyTarget: t, local: local, client: client}
	stop := context.AfterFunc(ctx, func() { _ = client.Close() })
	defer stop()
	if err = p.start(workerRequest{Op: "worker", Repo: repo, Name: name, Worker: &binding}); err != nil {
		_ = client.Close()
		return nil, gone(fmt.Errorf("lease proxy runner %s: %w", t.name, err))
	}
	if err = p.checkout(ctx, snapshot.SHA); err != nil {
		return nil, gone(errors.Join(err, p.release(ctx)))
	}
	return p, nil
}

func (p *proxyRunner) start(r workerRequest) error {
	command, err := r.command()
	if err != nil {
		return err
	}
	p.control, err = p.client.NewSession()
	if err != nil {
		return err
	}
	p.stdin, err = p.control.StdinPipe()
	if err != nil {
		return err
	}
	out, err := p.control.StdoutPipe()
	if err != nil {
		return err
	}
	if err = p.control.Start(command); err != nil {
		return err
	}
	var ready struct {
		Root, Arch string
		Ports      []int
	}
	if err = json.NewDecoder(io.LimitReader(out, 4096)).Decode(&ready); err != nil {
		return fmt.Errorf("read workspace lease: %w", err)
	}
	id, err := uuid.Parse(strings.TrimPrefix(ready.Root, "/tmp/gavel-"))
	if err != nil || ready.Root != "/tmp/gavel-"+id.String() || ready.Arch == "" {
		return errors.New("invalid workspace lease")
	}
	p.root, p.ports = ready.Root, ready.Ports
	p.platform = runnerapi.Platform{OS: "linux", Arch: ready.Arch}
	return nil
}
func (p *proxyRunner) release(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 90*time.Second)
	defer cancel()
	defer p.client.Close()
	defer context.AfterFunc(ctx, func() { _ = p.client.Close() })()
	_, err := p.stdin.Write([]byte{1})
	if err != nil {
		return err
	}
	return p.control.Wait()
}
func (p *proxyRunner) checkout(ctx context.Context, sha string) error {
	r, w := io.Pipe()
	sent := make(chan error, 1)
	go func() {
		err := writeSnapshot(ctx, p.local, sha, w)
		_ = w.CloseWithError(err)
		sent <- err
	}()
	_, err := run(ctx, p, []string{sshGavel, TarCommand, "checkout", p.root, sha}, r)
	_ = r.Close()
	return errors.Join(err, <-sent)
}
func (p *proxyRunner) Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
	if req.TTY || len(req.Env) != 0 || req.Dir != "" && req.Dir != p.SourceDir() || len(req.Argv) < 2 || req.Argv[0] != sshGavel {
		return 1, errors.New("unsupported hosted worker request")
	}
	command, err := (workerRequest{Op: "channel", Name: path.Base(p.root), Argv: req.Argv[1:]}).command()
	if err != nil {
		return 1, err
	}
	if err := ctx.Err(); err != nil {
		return 1, err
	}
	stop := context.AfterFunc(ctx, func() { _ = p.client.Close() })
	sess, err := p.client.NewSession()
	if !stop() {
		p.closed.Store(true)
		return 1, ctx.Err()
	}
	if err != nil {
		return 1, err
	}
	defer sess.Close()
	defer context.AfterFunc(ctx, func() { _ = sess.Signal(ssh.SIGTERM); _ = sess.Close() })()
	sess.Stdout, sess.Stderr = req.Stdout, req.Stderr
	in, err := sess.StdinPipe()
	if err != nil {
		return 1, err
	}
	if err = sess.Start(command); err != nil {
		return 1, err
	}
	sent := make(chan error, 1)
	go func() {
		var copyErr error
		if req.Stdin != nil {
			_, copyErr = io.Copy(in, req.Stdin)
		}
		sent <- errors.Join(copyErr, in.Close())
	}()
	err = sess.Wait()
	if ctx.Err() != nil {
		return 1, ctx.Err()
	}
	var status *ssh.ExitError
	if errors.As(err, &status) {
		return status.ExitStatus(), nil
	}
	if err == nil && req.Argv[1] == TarCommand && req.Stdin != nil {
		err = <-sent
	}
	return 0, err
}
func (p *proxyRunner) SyncUp(ctx context.Context, dir string, extra []string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if filepath.Clean(dir) != p.local {
		return fmt.Errorf("proxy runner already bound to %s, cannot sync %s", p.local, dir)
	}
	if err := validateWorkspaceInput(ctx, runnerapi.WorkspaceInput{Root: dir, Up: extra}); err != nil {
		return err
	}
	return uploadExtra(ctx, extraUpload{exec: p, local: dir, remote: p.SourceDir(), gavel: p.GavelPath(), paths: extra})
}
func (p *proxyRunner) files(dir string) sshSyncer {
	return sshSyncer{t: Transport{Runner: p.name, Exec: p}, ws: &sshWorkspace{src: dir}}
}
func (p *proxyRunner) SyncDown(ctx context.Context, dir string, paths []string) error {
	if filepath.Clean(dir) != p.local {
		return errors.New("download outside bound workspace")
	}
	if paths == nil {
		paths = p.cfg.DownPaths()
	}
	for _, pattern := range paths {
		if err := verify.ValidateDownPattern(pattern); err != nil {
			return err
		}
	}
	return p.files(p.SourceDir()).Down(ctx, SyncDown{LocalRoot: dir, RemoteRoot: p.SourceDir(), Paths: paths})
}
func (p *proxyRunner) fileRoot(dest string) string {
	if strings.HasPrefix(dest, p.PrivateDir()+"/") {
		return p.PrivateDir()
	}
	return p.SourceDir()
}
func (p *proxyRunner) CopyFile(ctx context.Context, local, dest string, mode os.FileMode) error {
	info, err := os.Lstat(local)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > 1<<30 {
		return errors.New("worker upload must be a regular file up to 1 GiB")
	}
	return p.files(p.fileRoot(dest)).CopyFile(ctx, local, dest, mode)
}
func (p *proxyRunner) RemoveAll(ctx context.Context, dest string) error {
	return p.files(p.fileRoot(dest)).RemoveAll(ctx, dest)
}
func (p *proxyRunner) Dial(ctx context.Context, port int) (net.Conn, error) {
	if !slices.Contains(p.ports, port) {
		return nil, fmt.Errorf("port %d is outside this workspace grant", port)
	}
	return DialOverExec(ctx, p, sshGavel, port)
}
