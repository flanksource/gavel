package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path"
	"strings"
	"sync"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/serve"
)

// noRelease is the release of a stable workspace, which outlives its user.
func noRelease(context.Context) error { return nil }

// Validate refuses a key that names no workspace.
func (k WorkspaceKey) Validate() error {
	if err := validateWorkspaceRepo(k.Repo); err != nil {
		return fmt.Errorf("workspace %s: %w", k, err)
	}
	if owner, _, ok := strings.Cut(k.Repo, "/"); ok && owner == serve.NoOwnerDir {
		return fmt.Errorf("repository path %q: the owner %q is reserved for repositories without an owner", k.Repo, serve.NoOwnerDir)
	}
	if !serve.WorkspaceNamePattern.MatchString(k.Name) {
		return fmt.Errorf("workspace name %q: must match %s", k.Name, serve.WorkspaceNamePattern)
	}
	return nil
}

// validateWorkspaceRepo refuses a repository path a runner cannot hold,
// uppercase included: runners key repositories lowercased.
func validateWorkspaceRepo(repo string) error {
	if err := provision.ValidateRepo(repo); err != nil {
		return err
	}
	if lower := strings.ToLower(repo); repo != lower {
		return fmt.Errorf("repository path %q: must be lowercase (%q)", repo, lower)
	}
	return nil
}

// Workspace returns this runner bound to the workspace req selects: its
// SourceDir is the workspace's src. A stable workspace (req.Job false) is
// one per origin and branch and outlives every call, so release does
// nothing; on an ssh runner its src exists once a sync checked a snapshot
// out into it. A job workspace is a worktree leased to the job alone, holding
// req.Ref's snapshot and the node_modules earlier jobs left; release, which
// the caller must call once the job ends, frees it for the next one. Only the
// git syncers have job workspaces (Job runs an rsync runner's jobs in turn).
func (t *Remote) Workspace(ctx context.Context, req WorkspaceRequest) (*Remote, func(context.Context) error, error) {
	if err := req.Key.Validate(); err != nil {
		return nil, nil, fmt.Errorf("remote runner %s: %w", t.Name(), err)
	}
	if req.Job {
		return t.jobWorkspace(ctx, req)
	}
	ssh := t.ssh()
	if ssh == nil {
		return t.bind(req.Key, path.Join(workspaceDir(t.transport.Root, req.Key), "src")), noRelease, nil
	}
	src, err := openSSHWorkspace(ctx, ssh, t.Name(), req.Key)
	if err != nil {
		return nil, nil, err
	}
	return t.bindSSH(&sshWorkspace{key: req.Key, src: src}), noRelease, nil
}

func (t *Remote) jobWorkspace(ctx context.Context, req WorkspaceRequest) (*Remote, func(context.Context) error, error) {
	if req.Ref == "" {
		return nil, nil, fmt.Errorf("remote runner %s: a job workspace needs the pushed ref to check out", t.Name())
	}
	if ssh := t.ssh(); ssh != nil {
		ws, lease, err := sshJobWorkspace(ctx, ssh, t.Name(), req)
		if err != nil {
			return nil, nil, err
		}
		bound := t.bindSSH(ws)
		bound.lease = lease
		return bound, lease.release, nil
	}
	if _, ok := t.syncer.(gitSyncer); !ok {
		return nil, nil, fmt.Errorf("remote runner %s syncs with %s: job workspaces need the git syncer", t.Name(), t.syncer.Name())
	}
	gavel := containerGavel{t: t.transport, gavel: t.gavel}
	src, lease, err := gavel.job(ctx, req)
	if err != nil {
		return nil, nil, err
	}
	bound := t.bind(req.Key, src)
	bound.driver, bound.lease = heldDriver{Driver: t.driver, gavel: gavel, src: src}, lease
	return bound, lease.release, nil
}

// heldBy is the lease of a job workspace, nil for a stable one.
func (t *Remote) heldBy() *workspaceLease { return t.lease }

func (t *Remote) bind(key WorkspaceKey, src string) *Remote {
	bound := *t
	bound.key, bound.sourceDir, bound.up, bound.syncedTree, bound.lease = key, src, &sync.Mutex{}, "", nil
	return &bound
}

func (t *Remote) bindSSH(ws *sshWorkspace) *Remote {
	bound := t.bind(ws.key, ws.src)
	bound.syncer = sshSyncer{t: t.transport, cfg: *t.cfg.SSH, ws: ws}
	return bound
}

// snapshotPusher is a git syncer: it pushes a working-tree snapshot into a
// repository's shared repository on the runner.
type snapshotPusher interface {
	push(ctx context.Context, localRoot, repo string, snapshot remote.WorkingTreeSnapshot) (pushedSnapshot, error)
}

// Job gives its caller a workspace holding source's snapshot; release, which
// the caller must call once its jobs end, whatever their outcome, frees it. On
// the git syncers the snapshot is pushed and checked out into a worktree
// leased to the caller, so callers run side by side. An rsync runner has no
// worktrees: its callers take turns in the stable workspace, synced first, and
// Job waits for the one before to release it, or for ctx. A container
// runner's long unused worktrees are swept first. A failed push or lease is
// marked gone.
func (t *Remote) Job(ctx context.Context, source JobSource) (JobWorkspace, func(context.Context) error, error) {
	pusher, ok := t.syncer.(snapshotPusher)
	if !ok {
		return t.serializedJob(ctx, source.Root)
	}
	key, err := t.Key(ctx)
	if err != nil {
		return nil, nil, err
	}
	snapshot, err := source.snapshot(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("remote runner %s: %w", t.Name(), err)
	}
	if _, ok := t.syncer.(gitSyncer); ok {
		containerGavel{t: t.transport, gavel: t.gavel}.sweep(ctx)
	}
	pushed, err := pusher.push(ctx, source.Root, key.Repo, snapshot)
	if err != nil {
		return nil, nil, gone(err)
	}
	leased, release, err := t.Workspace(ctx, WorkspaceRequest{Key: key, Job: true, Ref: pushed.ref, Base: pushed.base})
	if err != nil {
		return nil, nil, gone(err)
	}
	return leased, release, nil
}

// Load is how much room the runner has for jobs of the work dir's repository;
// Slots is always set. It returns as soon as ctx ends, and marks every other
// failure gone but that of naming the repository.
func (t *Remote) Load(ctx context.Context) (serve.RunnerStatus, error) {
	key, err := t.Key(ctx)
	if err != nil {
		return serve.RunnerStatus{}, err
	}
	status, err := within(ctx, func() (serve.RunnerStatus, error) { return t.slotStatus(ctx, key.Repo) })
	if err != nil {
		return serve.RunnerStatus{}, gone(fmt.Errorf("remote runner %s: read its free slots: %w", t.Name(), err))
	}
	return status, nil
}

func (t *Remote) slotStatus(ctx context.Context, repo string) (serve.RunnerStatus, error) {
	args := []string{"status", serve.StatusSlotsFlag, repo}
	req := runnerapi.ExecRequest{Argv: append([]string{t.gavel, serve.WorkspaceCommand}, args...)}
	if t.ssh() == nil {
		req = containerGavel{t: t.transport, gavel: t.gavel}.request(args...)
	}
	out, err := runRequest(ctx, t.transport.Exec, req)
	if err != nil && (strings.Contains(err.Error(), `"`+serve.StatusSlotsFlag+`" needs a value or is unknown`) || strings.Contains(err.Error(), "usage: gavel "+serve.WorkspaceCommand)) {
		return serve.RunnerStatus{}, fmt.Errorf("its gavel is too old to report them: run gavel remote update %s: %w", t.Name(), err)
	}
	if err != nil {
		return serve.RunnerStatus{}, err
	}
	var status serve.RunnerStatus
	if err := json.Unmarshal([]byte(out), &status); err != nil {
		return serve.RunnerStatus{}, fmt.Errorf("decode %s status %q: %w", serve.WorkspaceCommand, out, err)
	}
	if status.Slots == nil {
		return serve.RunnerStatus{}, fmt.Errorf("the runner could not count them: %s", status.SlotsError)
	}
	return status, nil
}

// Close ends the connection of a runner that holds one (Resolver.JobRunner),
// and with it every command still running there.
func (t *Remote) Close() error {
	ssh := t.ssh()
	if ssh == nil || ssh.conn == nil {
		return nil
	}
	if err := ssh.conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("remote runner %s: close the connection: %w", t.Name(), err)
	}
	return nil
}

func (t *Remote) serializedJob(ctx context.Context, localRoot string) (JobWorkspace, func(context.Context) error, error) {
	select {
	case t.jobs <- struct{}{}:
	case <-ctx.Done():
		return nil, nil, fmt.Errorf("remote runner %s: wait for the job running on it: %w", t.Name(), context.Cause(ctx))
	}
	var once sync.Once
	release := func(context.Context) error { once.Do(func() { <-t.jobs }); return nil }
	stable, err := t.Stable(ctx)
	if err == nil {
		err = gone(stable.SyncUp(ctx, localRoot, nil))
	}
	if err != nil {
		return nil, nil, errors.Join(err, release(ctx))
	}
	return stable, release, nil
}

// Workspaces lists the runner's stable workspaces, of repo alone when set.
func (t *Remote) Workspaces(ctx context.Context, repo string) ([]WorkspaceInfo, error) {
	if repo != "" {
		if err := validateWorkspaceRepo(repo); err != nil {
			return nil, err
		}
	}
	if ssh := t.ssh(); ssh != nil {
		return listSSHWorkspaces(ctx, ssh, t.Name(), repo)
	}
	return listContainerWorkspaces(ctx, t.transport, repo)
}

// RemoveWorkspace removes key's stable workspace; an ssh runner refuses one
// a command is running in.
func (t *Remote) RemoveWorkspace(ctx context.Context, key WorkspaceKey) error {
	if err := key.Validate(); err != nil {
		return fmt.Errorf("remote runner %s: %w", t.Name(), err)
	}
	if ssh := t.ssh(); ssh != nil {
		_, err := workspace(ctx, ssh, t.Name(), "rm", key.Repo, key.Name)
		return err
	}
	script := gitRemoveWorktreeScript(repoPath(t.transport.Root, key.Repo), workspaceDir(t.transport.Root, key))
	if _, err := runScript(ctx, t.transport.Exec, script, nil); err != nil {
		return fmt.Errorf("remote runner %s: remove workspace %s: %w", t.Name(), key, err)
	}
	return nil
}
