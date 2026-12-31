package serve

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
)

// WorkspaceInfo is one stable workspace, as `gavel __workspace list` prints it.
type WorkspaceInfo struct {
	Repo     string    `json:"repo"`
	Name     string    `json:"name"`
	Path     string    `json:"path"`
	LastUsed time.Time `json:"lastUsed"`
	Busy     bool      `json:"busy"`
	Synced   bool      `json:"synced"`
}

// workspaceSync checks the offload ref Ref out into Repo's stable workspace Name.
type workspaceSync struct {
	Repo, Name, Ref string
	// Base, when set, is the snapshot's committed base, retained as an offload base.
	Base *job.SourceBase
	// Links are checked out beside src (checkoutLinks).
	Links []job.Link
}

// workspaceJob checks the offload ref Ref out into a new job of Repo, with
// Base and Links as workspaceSync has them.
type workspaceJob struct {
	Repo, Ref string
	Base      *job.SourceBase
	Links     []job.Link
}

// checkedWorkspace validates a stable workspace's repository and name,
// returning the clean repository path.
func checkedWorkspace(repo, name string) (string, error) {
	repo, err := checkedRepo(repo)
	if err != nil {
		return "", err
	}
	if !WorkspaceNamePattern.MatchString(name) {
		return "", fmt.Errorf("workspace name %q: must match %s", name, WorkspaceNamePattern)
	}
	return repo, nil
}

func checkedOffloadRef(ref string) error {
	if id, ok := strings.CutPrefix(ref, remote.OffloadRefPrefix); !ok || !offloadIDPattern.MatchString(id) {
		return fmt.Errorf("ref %q: want %s<id>", ref, remote.OffloadRefPrefix)
	}
	return nil
}

// open creates repo's stable workspace name, marks it used and returns its
// src directory, which only sync checks out.
func (w workspaces) open(repo, name string) (string, error) {
	repo, err := checkedWorkspace(repo, name)
	if err != nil {
		return "", err
	}
	dir := w.workspaceDir(repo, name)
	return filepath.Join(dir, "src"), markWorkspace(dir, repo, time.Now())
}

// sync checks req.Ref out into the stable workspace's worktree, adding it
// the first time and otherwise updating it in place: detached, forced and
// cleaned of untracked files, keeping ignored ones (syncWorktree). Running
// gavel-exec children do not hold it up; another sync of it does, for up to
// w.wait.
func (w workspaces) sync(ctx context.Context, req workspaceSync) (string, error) {
	repo, err := checkedWorkspace(req.Repo, req.Name)
	if err != nil {
		return "", err
	}
	if err := checkedOffloadRef(req.Ref); err != nil {
		return "", err
	}
	dir := w.workspaceDir(repo, req.Name)
	release, err := w.lockForSync(dir)
	if err != nil {
		return "", err
	}
	defer release()
	if err := markWorkspace(dir, repo, time.Now()); err != nil {
		return "", err
	}
	src := filepath.Join(dir, "src")
	err = w.withOffloadRef(ctx, repo, req.Ref, req.Base, func(bare, sha string) error {
		if !isWorktree(src) {
			_, err := offloadRepoGit(ctx, bare, "worktree", "add", "--detach", src, sha)
			return err
		}
		return syncWorktree(ctx, bare, src, sha)
	})
	if err != nil {
		return "", err
	}
	if err := w.checkoutLinks(ctx, repo, dir, req.Links); err != nil {
		return "", err
	}
	return src, markWorkspace(dir, repo, time.Now())
}

// lockForSync takes dir's sync lock, then its use lock shared so rm and GC
// leave it alone, each waiting up to w.wait.
func (w workspaces) lockForSync(dir string) (release func(), err error) {
	name := filepath.Base(dir)
	syncing, held, err := lockWorkspace(dir, syncExclusive, w.wait)
	switch {
	case err != nil:
		return nil, fmt.Errorf("lock workspace %s: %w", name, err)
	case !held:
		return nil, fmt.Errorf("workspace %s is being synced by another client: still after %s", name, w.wait)
	}
	using, held, err := lockWorkspace(dir, useShared, w.wait)
	if err != nil || !held {
		unlockWorkspace(syncing)
		return nil, errors.Join(fmt.Errorf("workspace %s is being removed by gavel %s rm or GC: still after %s", name, WorkspaceCommand, w.wait), err)
	}
	return func() {
		unlockWorkspace(using)
		unlockWorkspace(syncing)
	}, nil
}

// job adds a new job worktree of req.Repo at req.Ref's commit, with its
// links beside it, and returns its id and src directory. A job that fails to
// check out is removed.
func (w workspaces) job(ctx context.Context, req workspaceJob) (id, src string, err error) {
	repo, err := checkedRepo(req.Repo)
	if err != nil {
		return "", "", err
	}
	if err := checkedOffloadRef(req.Ref); err != nil {
		return "", "", err
	}
	id = newJobID()
	dir := w.jobDir(repo, id)
	if err := markWorkspace(dir, repo, time.Now()); err != nil {
		return "", "", err
	}
	src = filepath.Join(dir, "src")
	err = w.withOffloadRef(ctx, repo, req.Ref, req.Base, func(bare, sha string) error {
		_, err := offloadRepoGit(ctx, bare, "worktree", "add", "--detach", src, sha)
		return err
	})
	if err == nil {
		err = w.checkoutLinks(ctx, repo, dir, req.Links)
	}
	if err != nil {
		return "", "", errors.Join(err, w.removeWorkspace(ctx, repo, dir, true))
	}
	return id, src, nil
}

// newJobID is a job id that sorts by creation time.
func newJobID() string {
	random := make([]byte, 4)
	_, _ = rand.Read(random) // crypto/rand.Read never fails
	return time.Now().UTC().Format("20060102-150405") + "-" + hex.EncodeToString(random)
}

// release removes repo's job id once its run has ended, waiting up to w.wait
// for running gavel-exec children; anything but a job of repo is refused.
func (w workspaces) release(ctx context.Context, repo, id string) error {
	repo, err := checkedRepo(repo)
	if err != nil {
		return err
	}
	dir := w.jobDir(repo, id)
	if !jobIDPattern.MatchString(id) || !markedDir(filepath.Join(w.workRoot, jobsDir), dir, jobIDPattern) {
		return fmt.Errorf("%s is not a job of %s", id, repo)
	}
	lock, held, err := lockWorkspace(dir, useExclusive, w.wait)
	switch {
	case err != nil:
		return fmt.Errorf("lock job %s: %w", id, err)
	case !held:
		return fmt.Errorf("job %s is still in use after %s", id, w.wait)
	}
	defer unlockWorkspace(lock)
	if err := w.removeWorkspace(ctx, repo, dir, false); err != nil {
		return err
	}
	return removeJobLocks(dir)
}

// remove removes repo's stable workspace name, refusing while a gavel-exec
// child runs in it.
func (w workspaces) remove(ctx context.Context, repo, name string) error {
	repo, err := checkedWorkspace(repo, name)
	if err != nil {
		return err
	}
	dir := w.workspaceDir(repo, name)
	if !markedDir(filepath.Join(w.workRoot, workspacesDir), dir, WorkspaceNamePattern) {
		return fmt.Errorf("%s is not a workspace of %s", name, repo)
	}
	lock, held, err := lockWorkspace(dir, useExclusive, 0)
	switch {
	case err != nil:
		return fmt.Errorf("lock workspace %s: %w", name, err)
	case !held:
		return fmt.Errorf("workspace %s is busy: a gavel-exec child runs in it", name)
	}
	defer unlockWorkspace(lock)
	return w.removeWorkspace(ctx, repo, dir, false)
}

// list is every stable workspace, or repo's when it is set, leaving out one
// removed meanwhile.
func (w workspaces) list(repo string) ([]WorkspaceInfo, error) {
	if repo != "" {
		var err error
		if repo, err = checkedRepo(repo); err != nil {
			return nil, err
		}
	}
	dirs, err := markedDirs(filepath.Join(w.workRoot, workspacesDir), WorkspaceNamePattern, repo)
	if err != nil {
		return nil, err
	}
	infos := make([]WorkspaceInfo, 0, len(dirs))
	for _, dir := range dirs {
		info, err := workspaceInfo(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}

// workspaceInfo describes the workspace in dir, failing with fs.ErrNotExist
// once it is removed.
func workspaceInfo(dir string) (WorkspaceInfo, error) {
	repo, used, err := readMarker(dir)
	if err != nil {
		return WorkspaceInfo{}, err
	}
	busy, err := workspaceBusy(dir)
	if err != nil {
		return WorkspaceInfo{}, err
	}
	src := filepath.Join(dir, "src")
	return WorkspaceInfo{
		Repo: repo, Name: filepath.Base(dir), Path: src, LastUsed: used,
		Busy: busy, Synced: isWorktree(src),
	}, nil
}

// removeWorkspace removes dir, a workspace or job of repo whose lock the
// caller holds, with its worktree and its links' worktrees, pruning the
// links' repositories after. salvage removes the directory even when git
// cannot remove a broken worktree; GC prunes it afterwards.
func (w workspaces) removeWorkspace(ctx context.Context, repo, dir string, salvage bool) error {
	linked, err := linkedRepos(dir)
	if err != nil {
		return err
	}
	if src := filepath.Join(dir, "src"); isWorktree(src) {
		err := removeWorktree(ctx, w.bareRepo(repo), src)
		if err != nil && !salvage {
			return err
		}
		if err != nil {
			logger.Warnf("workspace %s: %v; removing its directory instead", dir, err)
		}
	}
	if err := safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: filepath.Dir(dir)}); err != nil {
		return err
	}
	return w.pruneLinkedRepos(ctx, linked)
}
