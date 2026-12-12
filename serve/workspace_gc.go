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
	// workspaceLifetime is how long an unused stable workspace is kept.
	workspaceLifetime = 14 * 24 * time.Hour
)

// collect removes every job unused for workspaceJobLifetime and every stable
// workspace unused for workspaceLifetime, skipping any a gavel-exec child
// holds, then prunes the worktree records of each repository it touched.
func (w workspaces) collect(ctx context.Context, now time.Time) error {
	var errs []error
	touched := map[string]bool{}
	for _, kind := range []struct {
		dir      string
		pattern  *regexp.Regexp
		lifetime time.Duration
	}{{jobsDir, jobIDPattern, workspaceJobLifetime}, {workspacesDir, WorkspaceNamePattern, workspaceLifetime}} {
		dirs, err := markedDirs(filepath.Join(w.workRoot, kind.dir), kind.pattern, "")
		errs = append(errs, err)
		for _, dir := range dirs {
			repo, removed, err := w.expire(ctx, dir, now.Add(-kind.lifetime))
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
// gavel-exec child or sync holds it, with a job's locks.
func (w workspaces) expire(ctx context.Context, dir string, cutoff time.Time) (repo string, removed bool, err error) {
	repo, _ = workspaceRepo(dir)
	marker, err := os.Stat(filepath.Join(dir, workspaceMarker))
	if err != nil || !marker.ModTime().Before(cutoff) {
		return repo, false, err
	}
	lock, held, err := lockWorkspace(dir, useExclusive, 0)
	if err != nil || !held {
		return repo, false, err
	}
	defer unlockWorkspace(lock)
	if err := w.removeWorkspace(ctx, repo, dir, true); err != nil {
		return repo, true, err
	}
	if isWithin(filepath.Join(w.workRoot, jobsDir), dir) {
		return repo, true, removeJobLocks(dir)
	}
	return repo, true, nil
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
