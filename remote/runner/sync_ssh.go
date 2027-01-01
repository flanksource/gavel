package runner

import (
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
	"slices"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/verify"
)

// workspaceReleaseTimeout bounds releasing a job workspace, which runs after
// the job's context may already be cancelled.
const workspaceReleaseTimeout = time.Minute

// sshWorkspace is the workspace an ssh runner's syncer is bound to: the
// server picks where it lives (serve.WorkspaceCommand), so its src is known
// before anything moves. job is the job's id on a job workspace, "" on a
// stable one.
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

// sshJobWorkspace checks req.Ref out into a job workspace of its own and
// returns its src with the release that removes it.
func sshJobWorkspace(ctx context.Context, e Execer, runner string, req WorkspaceRequest) (*sshWorkspace, func(context.Context) error, error) {
	args := slices.Concat([]string{"job", req.Key.Repo, req.Ref}, baseArgs(req.Base), linkArgs(req.Links), req.Select.Args())
	out, err := workspace(ctx, e, runner, args...)
	if err != nil {
		return nil, nil, err
	}
	id, src, ok := strings.Cut(out, "\t")
	if !ok || id == "" {
		return nil, nil, fmt.Errorf("remote runner %s: %s job printed %q, want <id>\\t<src>", runner, serve.WorkspaceCommand, out)
	}
	if src, err = srcPrinted(runner, src); err != nil {
		return nil, nil, err
	}
	release := func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), workspaceReleaseTimeout)
		defer cancel()
		_, err := workspace(ctx, e, runner, "release", req.Key.Repo, id)
		return err
	}
	return &sshWorkspace{key: req.Key, src: src, job: id}, release, nil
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

// push pushes req's snapshot into its repository on the runner; a stored
// snapshot carries remote.PushOptionStore.
func (s sshSyncer) push(ctx context.Context, req pushRequest) (pushedSnapshot, error) {
	ref, err := newOffloadRef(req.Snapshot.SHA)
	if err != nil {
		return pushedSnapshot{}, err
	}
	target, err := repoURL(s.cfg, req.Repo)
	if err != nil {
		return pushedSnapshot{}, err
	}
	push := remote.SSHPush{Runner: target, GitRoot: req.LocalRoot, SHA: req.Snapshot.SHA, Ref: ref}
	if req.Store {
		push.Options = []string{remote.PushOptionStore + "=true"}
	}
	if err := runGitPush(ctx, req.Repo, nil, func(out io.Writer) error {
		push.Output = out
		return remote.PushSSH(ctx, push)
	}); err != nil {
		return pushedSnapshot{}, fmt.Errorf("remote runner %s: %w", s.t.Runner, err)
	}
	return pushedSnapshot{ref: ref, sha: req.Snapshot.SHA, base: req.Snapshot.Base}, nil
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
	pushed, err := s.push(ctx, pushRequest{LocalRoot: up.LocalRoot, Repo: s.ws.key.Repo, Snapshot: snapshot})
	if err != nil {
		return err
	}
	links, err := pushLinks(ctx, s, up.LinkSnapshots)
	if err != nil {
		return err
	}
	args := append([]string{"sync", s.ws.key.Repo, s.ws.key.Name, pushed.ref}, baseArgs(pushed.base)...)
	out, err := workspace(ctx, s.t.Exec, s.t.Runner, append(args, linkArgs(links)...)...)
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
