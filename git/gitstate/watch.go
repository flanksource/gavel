package gitstate

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/commons-db/git/watch"
	"github.com/flanksource/commons/logger"
)

// metadataWatcher polls the small set of .git metadata that moves when refs or
// an index change — the common dir's HEAD, index, packed-refs and FETCH_HEAD,
// the loose refs and directories under refs/heads, the worktrees directory and each linked
// worktree's HEAD and index — never the working trees themselves: their content
// edits are reported by the recursive file-event stream where the build has
// one (see syncWorktreeEvents), and found by the clock's status scans where it
// does not.
type metadataWatcher struct {
	tracker *Tracker

	mu     sync.Mutex
	repos  map[*trackedRepo]watch.Stamps // by path relative to its common dir
	timers map[jobKey]*time.Timer
}

func newMetadataWatcher(t *Tracker) *metadataWatcher {
	return &metadataWatcher{tracker: t, repos: map[*trackedRepo]watch.Stamps{}, timers: map[jobKey]*time.Timer{}}
}

// add starts polling repo's metadata from its current stamps.
func (w *metadataWatcher) add(repo *trackedRepo) error {
	stamps, err := repo.metadata().StampMetadata()
	if err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.repos[repo] = stamps
	return nil
}

// remove stops polling repo's metadata.
func (w *metadataWatcher) remove(repo *trackedRepo) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.repos, repo)
}

func (r *trackedRepo) metadata() watch.Repository {
	return watch.Repository{Root: r.root, CommonDir: r.commonDir}
}

func (w *metadataWatcher) run(ctx context.Context) {
	ticker := time.NewTicker(watch.MetadataInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.poll()
		}
	}
}

// poll restamps every watched repository and schedules the scans its changes
// call for. A repository removed while it was stat'ed is not restored.
func (w *metadataWatcher) poll() {
	w.mu.Lock()
	repos := make(map[*trackedRepo]watch.Stamps, len(w.repos))
	for repo, stamps := range w.repos {
		repos[repo] = stamps
	}
	w.mu.Unlock()
	for repo, before := range repos {
		after, err := repo.metadata().StampMetadata()
		if err != nil {
			logger.Warnf("git metadata watcher: %v", err)
			continue
		}
		w.mu.Lock()
		if _, ok := w.repos[repo]; ok {
			w.repos[repo] = after
		}
		w.mu.Unlock()
		for _, rel := range before.Changed(after) {
			for _, key := range metadataJobs(repo, rel) {
				w.schedule(key)
			}
		}
	}
}

// metadataJobs maps a changed path under the common dir to the scans it
// calls for: a ref or HEAD change rescans refs (and the status of the
// worktree whose HEAD moved), an index change rescans that worktree's status.
// Remote refs are not watched; a fetch writing FETCH_HEAD stands in for them,
// so a moved upstream is noticed.
func metadataJobs(repo *trackedRepo, rel string) []jobKey {
	refs := jobKey{root: repo.root}
	switch {
	case rel == "HEAD":
		return []jobKey{refs, {root: repo.root, worktree: repo.root}}
	case rel == "index":
		return []jobKey{{root: repo.root, worktree: repo.root}}
	case rel == "packed-refs" || rel == "FETCH_HEAD" || rel == "worktrees" || strings.HasPrefix(rel, "refs/heads"):
		return []jobKey{refs}
	case strings.HasPrefix(rel, "worktrees/"):
		parts := strings.Split(rel, "/")
		if len(parts) == 2 {
			return []jobKey{refs}
		}
		worktree, err := repo.metadata().LinkedWorktree(parts[1])
		if err != nil {
			return []jobKey{refs}
		}
		switch parts[2] {
		case "HEAD":
			return []jobKey{refs, {root: repo.root, worktree: worktree}}
		case "index":
			return []jobKey{{root: repo.root, worktree: worktree}}
		}
	}
	return nil
}

// schedule enqueues key once events for it have been quiet for the debounce.
func (w *metadataWatcher) schedule(key jobKey) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if timer, ok := w.timers[key]; ok {
		timer.Reset(w.tracker.debounce)
		return
	}
	w.timers[key] = time.AfterFunc(w.tracker.debounce, func() {
		w.mu.Lock()
		delete(w.timers, key)
		w.mu.Unlock()
		w.tracker.enqueue(key, sourceWatch)
	})
}
