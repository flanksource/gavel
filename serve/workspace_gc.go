package serve

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/flanksource/commons/logger"
)

const (
	// workspaceJobLifetime is how long an unreleased job worktree is kept.
	workspaceJobLifetime = 48 * time.Hour
	// workspaceLifetime is how long an unused stable workspace or pool
	// worktree is kept.
	workspaceLifetime = 14 * 24 * time.Hour
)

// oneShotJob reports whether dir is a job of its own, not a pool worktree or
// a stable workspace.
func (w workspaces) oneShotJob(dir string) bool {
	return isWithin(filepath.Join(w.workRoot, jobsDir), dir) && !poolIDPattern.MatchString(filepath.Base(dir))
}

// collect removes every job unused for workspaceJobLifetime and every stable
// workspace and pool worktree unused for workspaceLifetime, skipping any a
// gavel-exec child or lease holds, then prunes the worktree records of each
// repository it touched.
func (w workspaces) collect(ctx context.Context, now time.Time) error {
	var errs []error
	touched := map[string]bool{}
	for _, kind := range []struct {
		dir     string
		pattern *regexp.Regexp
	}{{jobsDir, jobIDPattern}, {workspacesDir, WorkspaceNamePattern}} {
		dirs, err := markedDirs(filepath.Join(w.workRoot, kind.dir), kind.pattern, "")
		errs = append(errs, err)
		for _, dir := range dirs {
			lifetime := workspaceLifetime
			if w.oneShotJob(dir) {
				lifetime = workspaceJobLifetime
			}
			repo, removed, err := w.expire(ctx, dir, now.Add(-lifetime))
			if err != nil {
				errs = append(errs, fmt.Errorf("expire %s: %w", dir, err))
			}
			touched[repo] = touched[repo] || removed
		}
	}
	for repo, removed := range touched {
		if _, err := os.Stat(w.bareRepo(repo)); removed && err == nil {
			errs = append(errs, pruneWorktrees(ctx, w.bareRepo(repo)))
		}
	}
	return errors.Join(errs...)
}

// expire removes dir when its marker was last touched before cutoff and no
// gavel-exec child, lease or sync holds it, with a one-shot job's locks.
func (w workspaces) expire(ctx context.Context, dir string, cutoff time.Time) (repo string, removed bool, err error) {
	repo, _ = workspaceRepo(dir)
	if expired, err := usedBefore(dir, cutoff); err != nil || !expired {
		return repo, false, err
	}
	lock, held, err := lockWorkspace(dir, useExclusive, 0)
	if err != nil || !held {
		return repo, false, err
	}
	defer unlockWorkspace(lock)
	// A lease may have marked it since, about to hold it.
	if expired, err := usedBefore(dir, cutoff); err != nil || !expired {
		return repo, false, err
	}
	if err := w.removeWorkspace(ctx, repo, dir, true); err != nil {
		return repo, true, err
	}
	if w.oneShotJob(dir) {
		return repo, true, removeJobLocks(dir)
	}
	return repo, true, nil
}

func usedBefore(dir string, cutoff time.Time) (bool, error) {
	marker, err := os.Stat(filepath.Join(dir, workspaceMarker))
	return err == nil && marker.ModTime().Before(cutoff), err
}

// startWorkspaceGC collects workspaces now and every offload GC interval
// until the returned stop is called.
func startWorkspaceGC(repoDir, workRoot string) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	w := workspaces{repoDir: repoDir, workRoot: workRoot}
	go func() {
		ticker := time.NewTicker(offloadGCInterval)
		defer ticker.Stop()
		for {
			if err := w.collect(ctx, time.Now()); err != nil {
				logger.Warnf("workspace maintenance in %s: %v", workRoot, err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return cancel
}
