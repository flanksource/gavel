package gitstate

import (
	"errors"
	"path/filepath"
)

// Untrack forgets dir. When no other tracked directory names the same
// repository, the repository itself is dropped: the cadence stops scheduling
// it, its focus leases and job records go, and its .git metadata is no longer
// watched. Its stored rows stay; they are simply not refreshed or read.
func (t *Tracker) Untrack(dir string) error {
	dir = filepath.Clean(dir)
	t.mu.Lock()
	repo := t.byDir[dir]
	if repo == nil {
		t.mu.Unlock()
		return nil
	}
	delete(t.byDir, dir)
	for _, other := range t.byDir {
		if other == repo {
			t.mu.Unlock()
			return nil
		}
	}
	delete(t.repos, repo.root)
	trackedRepos.Set(float64(len(t.repos)))
	for key := range t.jobs {
		if key.root == repo.root {
			delete(t.jobs, key)
		}
	}
	for key := range t.scans {
		if key.root == repo.root {
			delete(t.scans, key)
		}
	}
	for _, wt := range repo.worktrees {
		delete(t.focus, wt)
	}
	watcher, worktrees := t.watcher, repo.worktrees
	t.mu.Unlock()
	// The repository is already forgotten: each cleanup runs whatever became
	// of the others.
	var errs []error
	if t.shadow != nil {
		for _, wt := range worktrees {
			errs = append(errs, t.shadow.remove(t.ctx, wt))
		}
	}
	if watcher != nil {
		errs = append(errs, watcher.remove(repo))
	}
	return errors.Join(errs...)
}
