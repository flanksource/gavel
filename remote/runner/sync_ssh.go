package runner

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/verify"
)

// workspaceReleaseTimeout is the longest releasing a job workspace may take
// (releaseContext).
const workspaceReleaseTimeout = time.Minute

// sshWorkspace is the workspace an ssh runner's syncer is bound to: the
// server picks where it lives (serve.WorkspaceCommand), so its src is known
// before anything moves. job is the leased worktree's id on a job workspace,
// "" on a stable one.
type sshWorkspace struct {
	key      WorkspaceKey
	src, job string
}

// sshSyncer syncs an ssh runner's workspace: a snapshot commit pushed over
// the runner's git-receive-pack into the origin's repository and checked out
// by its gavel; files move with its gavel's TarCommand. Unbound (ws nil) it
// refuses to move anything.
type sshSyncer struct {
	t   Transport
	cfg verify.SSHRunner
	ws  *sshWorkspace
}

func (sshSyncer) Name() string { return "git" }

func (s sshSyncer) bound() error {
	if s.ws == nil {
		return fmt.Errorf("remote runner %s: an ssh runner syncs into a workspace, and none was opened", s.t.Runner)
	}
	return nil
}

// workspace runs `gavel __workspace <args...>` with no Dir, as the server
// requires, and returns its trimmed stdout.
func workspace(ctx context.Context, e Execer, runner string, args ...string) (string, error) {
	out, err := run(ctx, e, append([]string{sshGavel, serve.WorkspaceCommand}, args...), nil)
	if err != nil {
		return "", fmt.Errorf("remote runner %s: %w", runner, err)
	}
	return strings.TrimSpace(out), nil
}

// srcPrinted checks that out is the absolute src directory the server printed.
func srcPrinted(runner, out string) (string, error) {
	if !path.IsAbs(out) || path.Base(out) != "src" {
		return "", fmt.Errorf("remote runner %s: %s printed %q, not an absolute src directory", runner, serve.WorkspaceCommand, out)
	}
	return out, nil
}

// openSSHWorkspace returns the src of key's stable workspace on the runner,
// which exists once a sync has checked a snapshot out into it.
func openSSHWorkspace(ctx context.Context, e Execer, runner string, key WorkspaceKey) (string, error) {
	out, err := workspace(ctx, e, runner, "open", key.Repo, key.Name)
	if err != nil {
		return "", err
	}
	return srcPrinted(runner, out)
}

// sshJobWorkspace checks req.Ref out into a worktree leased to this job and
// returns it with the lease that holds it.
func sshJobWorkspace(ctx context.Context, e Execer, runner string, req WorkspaceRequest) (*sshWorkspace, *workspaceLease, error) {
	src, lease, err := leaseWorkspace(ctx, e, runner, runnerapi.ExecRequest{
		Argv: append([]string{sshGavel, serve.WorkspaceCommand, "lease", req.Key.Repo, req.Ref}, baseArgs(req.Base)...)})
	if err != nil {
		return nil, nil, err
	}
	return &sshWorkspace{key: req.Key, src: src, job: path.Base(path.Dir(src))}, lease, nil
}

// workspaceLease is a running `gavel __workspace lease`, which holds its
// worktree until its stdin closes.
type workspaceLease struct {
	runner string
	stdin  *os.File
	stop   context.CancelFunc
	exited chan struct{}
	// err is why the process ended, valid once exited is closed.
	err error
}

// leaseWorkspace runs the lease command req and returns the src it prints
// once the worktree is ready. The lease outlives ctx: its release, called
// whatever the job's outcome, ends it.
func leaseWorkspace(ctx context.Context, e Execer, runner string, req runnerapi.ExecRequest) (string, *workspaceLease, error) {
	// Not an io.Pipe: exec.Cmd copies from one, and would wait for its end
	// after a lease that failed has already exited.
	stdin, stdinW, err := os.Pipe()
	if err != nil {
		return "", nil, fmt.Errorf("remote runner %s: lease a job workspace: %w", runner, err)
	}
	run, stop := context.WithCancel(context.WithoutCancel(ctx))
	giveUp := context.AfterFunc(ctx, stop)
	stdout, stdoutW := io.Pipe()
	lease := &workspaceLease{runner: runner, stdin: stdinW, stop: stop, exited: make(chan struct{})}
	req.Stdin, req.Stdout = stdin, stdoutW
	go func() {
		defer close(lease.exited)
		lease.err = execLease(run, e, req)
		_, _, _ = stdin.Close(), stdinW.Close(), stdoutW.Close()
	}()
	out := bufio.NewReader(stdout)
	line, err := out.ReadString('\n')
	if !giveUp() {
		stop()
		<-lease.exited
		return "", nil, fmt.Errorf("remote runner %s: lease a job workspace: %w", runner, context.Cause(ctx))
	}
	if err != nil {
		stop()
		<-lease.exited
		return "", nil, fmt.Errorf("remote runner %s: lease a job workspace: %w", runner, cmp.Or(lease.err, err))
	}
	go func() { _, _ = io.Copy(io.Discard, out) }()
	src, err := srcPrinted(runner, strings.TrimSpace(line))
	if err != nil {
		return "", nil, errors.Join(err, lease.release(ctx))
	}
	return src, lease, nil
}

// bound is ctx ended by the lease too. stop must be called.
func (l *workspaceLease) bound(ctx context.Context) (bound context.Context, stop func()) {
	ctx, cancel := context.WithCancelCause(ctx)
	go func() {
		select {
		case <-l.exited:
			cancel(l.ended())
		case <-ctx.Done():
		}
	}()
	return ctx, func() { cancel(nil) }
}

// ended is why a lease that has exited no longer holds its worktree.
func (l *workspaceLease) ended() error {
	return gone(fmt.Errorf("the lease of its workspace ended: %w", cmp.Or(l.err, errors.New("its command exited"))))
}

// execLease runs the lease command to its end.
func execLease(ctx context.Context, e Execer, req runnerapi.ExecRequest) error {
	var stderr bytes.Buffer
	req.Stderr = &stderr
	code, err := e.Exec(ctx, req)
	message := strings.TrimSpace(stderr.String())
	switch {
	case err != nil:
		return err
	case strings.Contains(message, "usage: gavel "+serve.WorkspaceCommand):
		return fmt.Errorf("the runner's gavel is too old to lease workspaces: update it (gavel remote update for an ssh runner): %s", message)
	case code != 0:
		return fmt.Errorf("%s exited %d: %s", strings.Join(req.Argv, " "), code, message)
	}
	return nil
}

// releaseContext bounds releasing a workspace with workspaceReleaseTimeout and
// ctx's deadline. Cancelling ctx, which often is why the job ended, does not
// cut the release short.
func releaseContext(ctx context.Context) (context.Context, context.CancelFunc) {
	latest := time.Now().Add(workspaceReleaseTimeout)
	if deadline, ok := ctx.Deadline(); ok && deadline.Before(latest) {
		latest = deadline
	}
	return context.WithDeadline(context.WithoutCancel(ctx), latest)
}

// release closes the lease's stdin and waits for it to end, and stops it once
// releaseContext is over.
func (l *workspaceLease) release(ctx context.Context) error {
	ctx, cancel := releaseContext(ctx)
	defer cancel()
	defer l.stop()
	_ = l.stdin.Close()
	select {
	case <-l.exited:
	case <-ctx.Done():
		return fmt.Errorf("remote runner %s: the job workspace's lease did not end in time and was stopped: %w", l.runner, ctx.Err())
	}
	if l.err != nil {
		return fmt.Errorf("remote runner %s: the job workspace's lease ended: %w", l.runner, l.err)
	}
	return nil
}

func baseArgs(base job.SourceBase) []string {
	var args []string
	if base.SHA != "" {
		args = append(args, "--base", base.SHA)
	}
	if base.Main != "" {
		args = append(args, "--main", base.Main)
	}
	return args
}

// listSSHWorkspaces lists the runner's stable workspaces, of repo alone when set.
func listSSHWorkspaces(ctx context.Context, e Execer, runner, repo string) ([]WorkspaceInfo, error) {
	args := []string{"list"}
	if repo != "" {
		args = append(args, repo)
	}
	out, err := workspace(ctx, e, runner, args...)
	if err != nil {
		return nil, err
	}
	var infos []WorkspaceInfo
	decoder := json.NewDecoder(strings.NewReader(out))
	for {
		var info WorkspaceInfo
		if err := decoder.Decode(&info); errors.Is(err, io.EOF) {
			return infos, nil
		} else if err != nil {
			return nil, fmt.Errorf("remote runner %s: decode %s list: %w", runner, serve.WorkspaceCommand, err)
		}
		infos = append(infos, info)
	}
}

// pushedSnapshot is a working-tree snapshot pushed to a runner's repository.
type pushedSnapshot struct {
	ref, sha string
	base     job.SourceBase
}

// newOffloadRef is a fresh offload ref for sha: unique, so concurrent pushes
// of one commit never delete each other's ref.
func newOffloadRef(sha string) (string, error) {
	id := make([]byte, 6)
	if _, err := rand.Read(id); err != nil {
		return "", fmt.Errorf("offload ref id: %w", err)
	}
	return remote.OffloadRefPrefix + hex.EncodeToString(id) + "-" + sha[:12], nil
}

// repoURL is the runner's url with its path set to repo: the origin decides
// the repository pushed to, whatever path the configured url has.
func repoURL(cfg verify.SSHRunner, repo string) (verify.SSHRunner, error) {
	u, err := url.Parse(cfg.URL)
	if err != nil {
		return cfg, fmt.Errorf("remote runner url %q: %w", cfg.URL, err)
	}
	u.Path = "/" + repo
	cfg.URL = u.String()
	return cfg, nil
}

// OriginRunner is cfg with its url's path set to workDir's repository: the
// git origin's <owner>/<repo>, else cfg's own path, else the directory name.
// gavel-doctor pushes to and checks the repository it names.
func OriginRunner(ctx context.Context, cfg verify.SSHRunner, workDir string) (verify.SSHRunner, error) {
	_, _, fallback, err := cfg.Parse()
	if err != nil {
		return cfg, err
	}
	repo, err := workspaceRepo(ctx, workDir, fallback)
	if err != nil {
		return cfg, fmt.Errorf("repository of %s: %w", workDir, err)
	}
	return repoURL(cfg, repo)
}

// push pushes localRoot's snapshot into repo's repository on the runner.
func (s sshSyncer) push(ctx context.Context, localRoot, repo string, snapshot remote.WorkingTreeSnapshot) (pushedSnapshot, error) {
	ref, err := newOffloadRef(snapshot.SHA)
	if err != nil {
		return pushedSnapshot{}, err
	}
	target, err := repoURL(s.cfg, repo)
	if err != nil {
		return pushedSnapshot{}, err
	}
	var output bytes.Buffer
	if err := remote.PushSSH(ctx, remote.SSHPush{Runner: target, GitRoot: localRoot, SHA: snapshot.SHA, Ref: ref, Output: &output}); err != nil {
		return pushedSnapshot{}, fmt.Errorf("remote runner %s: %w: %s", s.t.Runner, err, strings.TrimSpace(output.String()))
	}
	return pushedSnapshot{ref: ref, sha: snapshot.SHA, base: snapshot.Base}, nil
}

// Up syncs the bound stable workspace: push, then `__workspace sync`.
func (s sshSyncer) Up(ctx context.Context, up SyncUp) error {
	if err := s.bound(); err != nil {
		return err
	}
	if s.ws.job != "" {
		return fmt.Errorf("remote runner %s: job workspace %s holds its snapshot from the start; it is never synced", s.t.Runner, s.ws.job)
	}
	snapshot, err := up.snapshot(s.t.Runner)
	if err != nil {
		return err
	}
	pushed, err := s.push(ctx, up.LocalRoot, s.ws.key.Repo, snapshot)
	if err != nil {
		return err
	}
	out, err := workspace(ctx, s.t.Exec, s.t.Runner, append([]string{"sync", s.ws.key.Repo, s.ws.key.Name, pushed.ref}, baseArgs(pushed.base)...)...)
	if err != nil {
		return err
	}
	if out != s.ws.src {
		return fmt.Errorf("remote runner %s: synced into %s, not the workspace %s", s.t.Runner, out, s.ws.src)
	}
	return nil
}

// relative is remotePath relative to the bound workspace's src; a path
// outside it is refused.
func (s sshSyncer) relative(remotePath string) (string, error) {
	if err := s.bound(); err != nil {
		return "", err
	}
	clean := path.Clean(remotePath)
	rel, ok := strings.CutPrefix(clean, s.ws.src+"/")
	if !path.IsAbs(clean) || !ok {
		return "", fmt.Errorf("remote runner %s: %q is outside the workspace %s", s.t.Runner, remotePath, s.ws.src)
	}
	return rel, nil
}

func (s sshSyncer) Down(ctx context.Context, down SyncDown) error {
	if err := s.bound(); err != nil || len(down.Paths) == 0 {
		return err
	}
	argv := append([]string{sshGavel, TarCommand, "create", down.RemoteRoot}, down.Paths...)
	return execExtract(ctx, s.t, runnerapi.ExecRequest{Argv: argv}, down.LocalRoot)
}

func (s sshSyncer) CopyFile(ctx context.Context, local, remotePath string, mode os.FileMode) error {
	rel, err := s.relative(remotePath)
	if err != nil {
		return err
	}
	file, err := os.Open(local)
	if err != nil {
		return fmt.Errorf("remote runner %s: copy %s: %w", s.t.Runner, local, err)
	}
	defer file.Close()
	argv := []string{sshGavel, TarCommand, "extract", s.ws.src, "--file", rel, "--mode", fmt.Sprintf("%04o", mode.Perm())}
	if _, err := run(ctx, s.t.Exec, argv, file); err != nil {
		return fmt.Errorf("remote runner %s: copy %s to %s: %w", s.t.Runner, local, remotePath, err)
	}
	return nil
}

func (s sshSyncer) RemoveAll(ctx context.Context, remotePath string) error {
	rel, err := s.relative(remotePath)
	if err != nil {
		return err
	}
	_, err = run(ctx, s.t.Exec, []string{sshGavel, TarCommand, "remove", s.ws.src, rel}, nil)
	return err
}
