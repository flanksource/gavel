package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote/job"
	"github.com/gofrs/flock"
)

// WorktreeLock is the file in a bare repository whose flock serializes changes
// to its worktrees. A container runner's git sync takes it too.
const WorktreeLock = "gavel-worktree.lock"

// lockWorktrees takes the bare repository's offload lease, so ref
// maintenance waits, and its exclusive worktree lock, which serializes
// adding, removing and pruning its worktrees.
func lockWorktrees(ctx context.Context, bare string) (unlock func(), err error) {
	if _, err := os.Stat(filepath.Join(bare, "HEAD")); err != nil {
		return nil, fmt.Errorf("repository %s: push to it first: %w", bare, err)
	}
	lease, err := leaseOffloadRepo(ctx, bare, false, 0)
	if err != nil {
		return nil, err
	}
	lock := flock.New(filepath.Join(bare, WorktreeLock))
	if _, err := lock.TryLockContext(ctx, 50*time.Millisecond); err != nil {
		releaseOffloadRepo(lease)
		return nil, fmt.Errorf("lock the worktrees of %s: %w", bare, err)
	}
	return func() {
		if err := lock.Unlock(); err != nil {
			logger.Warnf("unlock the worktrees of %s: %v", bare, err)
		}
		releaseOffloadRepo(lease)
	}, nil
}

// withOffloadRef resolves repo's offload ref, retains base, runs checkout
// with the bare repository and the ref's commit, then deletes the ref whatever
// the outcome, all under the repository's worktree lock.
func (w workspaces) withOffloadRef(ctx context.Context, repo, ref string, base *job.SourceBase, checkout func(bare, sha string) error) error {
	bare := w.bareRepo(repo)
	unlock, err := lockWorktrees(ctx, bare)
	if err != nil {
		return err
	}
	defer unlock()
	sha, err := offloadRepoGit(ctx, bare, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return fmt.Errorf("ref %s not found in %s: push it first: %w", ref, repo, err)
	}
	if err = retainOffloadBase(ctx, bare, sha, base, time.Now()); err == nil {
		err = checkout(bare, sha)
	}
	_, deleteErr := offloadRepoGit(context.WithoutCancel(ctx), bare, "update-ref", "-d", ref)
	return errors.Join(err, deleteErr)
}

// errGitRunning is a worktree's index lock too young to be a dead process's.
var errGitRunning = errors.New("another git process is running")

// syncWorktree detaches the worktree src of bare at sha, removing untracked
// files but keeping ignored ones, as rsync's .gitignore filter does. A
// worktree that already holds sha's tree with no changes or untracked files
// is left as it is. The caller holds the workspace's sync lock.
func syncWorktree(ctx context.Context, bare, src, sha string) error {
	if err := removeStaleIndexLock(ctx, src, time.Now()); err != nil {
		return err
	}
	want, err := offloadRepoGit(ctx, bare, "rev-parse", sha+"^{tree}")
	if err != nil {
		return err
	}
	have, err := worktreeGit(ctx, src, "rev-parse", "HEAD^{tree}")
	if err != nil {
		return err
	}
	status, err := worktreeGit(ctx, src, "status", "--porcelain")
	if err != nil {
		return err
	}
	if have == want && status == "" {
		logger.V(1).Infof("workspace %s already holds the tree of %s", filepath.Base(filepath.Dir(src)), sha)
		return nil
	}
	if _, err := worktreeGit(ctx, src, "checkout", "--quiet", "--detach", "--force", sha); err != nil {
		return err
	}
	_, err = worktreeGit(ctx, src, "clean", "-fdq")
	return err
}

// removeStaleIndexLock removes the worktree src's git index lock when it is
// older than job.ChildStopGrace, left by a git process that died, and refuses
// a younger one: a git process may still be running in src.
func removeStaleIndexLock(ctx context.Context, src string, now time.Time) error {
	path, err := worktreeGit(ctx, src, "rev-parse", "--path-format=absolute", "--git-path", "index.lock")
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("git index lock of %s: %w", src, err)
	}
	name := filepath.Base(filepath.Dir(src))
	if age := now.Sub(info.ModTime()); age < job.ChildStopGrace {
		return fmt.Errorf("%w in workspace %s: its index lock %s is %s old; remove it once that process is gone",
			errGitRunning, name, path, age.Round(time.Second))
	}
	logger.Warnf("workspace %s: removing the stale git index lock %s, last modified %s", name, path, info.ModTime().Format(time.RFC3339))
	return os.Remove(path)
}

// worktreeGit runs git in the worktree src and returns its trimmed output.
func worktreeGit(ctx context.Context, src string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", src}, args...)...)
	cmd.Env = withoutGitEnv(os.Environ())
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s in %s: %w: %s", strings.Join(args, " "), src, err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// removeWorktree removes the worktree src of bare and prunes bare's
// worktree records.
func removeWorktree(ctx context.Context, bare, src string) error {
	unlock, err := lockWorktrees(ctx, bare)
	if err != nil {
		return err
	}
	defer unlock()
	if _, err := offloadRepoGit(ctx, bare, "worktree", "remove", "--force", src); err != nil {
		return err
	}
	_, err = offloadRepoGit(ctx, bare, "worktree", "prune")
	return err
}

// pruneWorktrees drops bare's records of worktrees whose directory is gone.
func pruneWorktrees(ctx context.Context, bare string) error {
	unlock, err := lockWorktrees(ctx, bare)
	if err != nil {
		return err
	}
	defer unlock()
	_, err = offloadRepoGit(ctx, bare, "worktree", "prune")
	return err
}
