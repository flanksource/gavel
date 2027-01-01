package runner

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/flanksource/gavel/linkeddeps"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/provision"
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
// out into it. A job workspace holds req.Ref's snapshot alone and release,
// which the caller must call once the job ends, removes it. Only the git
// syncers have job workspaces (Job runs an rsync runner's jobs in turn).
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
		ws, release, err := sshJobWorkspace(ctx, ssh, t.Name(), req)
		if err != nil {
			return nil, nil, err
		}
		return t.bindSSH(ws), release, nil
	}
	if _, ok := t.syncer.(gitSyncer); !ok {
		return nil, nil, fmt.Errorf("remote runner %s syncs with %s: job workspaces need the git syncer", t.Name(), t.syncer.Name())
	}
	src, release, err := containerJobWorkspace(ctx, t.transport, req)
	if err != nil {
		return nil, nil, err
	}
	return t.bind(req.Key, src), release, nil
}

func (t *Remote) bind(key WorkspaceKey, src string) *Remote {
	bound := *t
	bound.key, bound.sourceDir, bound.up, bound.syncedTree = key, src, &sync.Mutex{}, ""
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
	push(ctx context.Context, req pushRequest) (pushedSnapshot, error)
}

// pushRequest is one snapshot push: LocalRoot's Snapshot into Repo's shared
// repository. Store marks a linked checkout's snapshot, which the runner
// keeps for a later checkout and runs nothing for (remote.PushOptionStore).
type pushRequest struct {
	LocalRoot, Repo string
	Snapshot        remote.WorkingTreeSnapshot
	Store           bool
}

// Job gives one job a workspace holding localRoot's snapshot, prepared for
// what selection names where the runner prepares workspaces, with its
// linked checkouts beside it (sync.links); its Release, which the caller
// must call once the job ends, whatever its outcome, frees it. On the git
// syncers the snapshots are pushed and checked out into a job workspace of
// its own, so jobs run side by side. An rsync runner has no worktrees: its
// jobs run one at a time in the stable workspace, synced first, and Job
// waits for the job before to be released, or for ctx. A container runner's
// job workspaces older than containerJobLifetime are swept first.
func (t *Remote) Job(ctx context.Context, localRoot string, selection *job.Selection) (JobWorkspace, error) {
	links, err := discoverLinks(t.Name(), t.cfg, localRoot, t.env)
	if err != nil {
		return JobWorkspace{}, err
	}
	pusher, ok := t.syncer.(snapshotPusher)
	if !ok {
		return t.serializedJob(ctx, localRoot, links)
	}
	key, err := t.Key(ctx)
	if err != nil {
		return JobWorkspace{}, err
	}
	if _, ok := t.syncer.(gitSyncer); ok {
		sweepContainerJobs(ctx, t.transport)
	}
	snapshot, err := remote.SnapshotCommit(ctx, remote.SnapshotOptions{GitRoot: localRoot, Include: links.Include, Rewrite: links.Rewrite})
	if err != nil {
		return JobWorkspace{}, fmt.Errorf("remote runner %s: %w", t.Name(), err)
	}
	checkouts, err := snapshotLinks(ctx, t.Name(), links.Repos)
	if err != nil {
		return JobWorkspace{}, err
	}
	planGitPushes(ctx, key.Repo, checkouts)
	pushed, err := pusher.push(ctx, pushRequest{LocalRoot: localRoot, Repo: key.Repo, Snapshot: snapshot})
	if err != nil {
		return JobWorkspace{}, err
	}
	linked, err := pushLinks(ctx, pusher, checkouts)
	if err != nil {
		return JobWorkspace{}, fmt.Errorf("remote runner %s: %w", t.Name(), err)
	}
	r, release, err := t.Workspace(ctx, WorkspaceRequest{Key: key, Job: true, Ref: pushed.ref, Base: pushed.base,
		Links: linked, Alias: filepath.Base(localRoot), Select: selection})
	return JobWorkspace{Runner: r, Release: release, NodeLinks: links.Node}, err
}

func (t *Remote) serializedJob(ctx context.Context, localRoot string, links linkeddeps.Links) (JobWorkspace, error) {
	select {
	case t.jobs <- struct{}{}:
	case <-ctx.Done():
		return JobWorkspace{}, fmt.Errorf("remote runner %s: wait for the job running on it: %w", t.Name(), context.Cause(ctx))
	}
	var once sync.Once
	release := func(context.Context) error { once.Do(func() { <-t.jobs }); return nil }
	stable, err := t.Stable(ctx)
	if err == nil {
		err = stable.syncUp(ctx, localRoot, links, nil)
	}
	if err != nil {
		return JobWorkspace{}, errors.Join(err, release(ctx))
	}
	return JobWorkspace{Runner: stable, Release: release, NodeLinks: links.Node}, nil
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
	script := gitRemoveWorktreeScript(repoPath(t.transport.Root, key.Repo), workspaceDir(t.transport.Root, key), nil)
	if _, err := runScript(ctx, t.transport.Exec, script, nil); err != nil {
		return fmt.Errorf("remote runner %s: remove workspace %s: %w", t.Name(), key, err)
	}
	return nil
}
