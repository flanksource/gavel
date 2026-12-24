package gitstate

import (
	"slices"
	"strings"
	"time"

	"github.com/flanksource/commons-db/git/watch"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/properties"
)

// PropertyWorktreeEvents (-P git.worktreeEvents=false) turns off the recursive
// file-event watch of the worktrees, leaving every status scan to the clock.
const PropertyWorktreeEvents = "git.worktreeEvents"

// watchedRoot is a worktree the file-event stream covers.
type watchedRoot struct {
	watch.Folder
	repo *trackedRepo
}

// liveRoots lists the live worktrees of every tracked repository, by path.
func (t *Tracker) liveRoots() []watchedRoot {
	t.mu.Lock()
	defer t.mu.Unlock()
	var roots []watchedRoot
	for _, repo := range t.repos {
		for _, path := range repo.worktrees {
			roots = append(roots, watchedRoot{repo: repo, Folder: watch.Folder{Path: path}})
		}
	}
	slices.SortFunc(roots, func(a, b watchedRoot) int { return strings.Compare(a.Path, b.Path) })
	return roots
}

// syncWorktreeEvents makes the file-event stream cover the live worktrees,
// replacing it when they changed or one of them moved. While a new stream
// cannot be started the old one keeps running, the worktrees it does not cover
// are polled, and the start is tried again an idle interval later.
func (t *Tracker) syncWorktreeEvents(now time.Time) {
	var roots []watchedRoot
	if watch.Available && properties.On(true, PropertyWorktreeEvents) {
		roots = t.liveRoots()
	}
	wanted := make([]string, len(roots))
	for i, root := range roots {
		wanted[i] = root.Path
	}
	t.mu.Lock()
	moved := t.rewatch
	t.mu.Unlock()
	if !moved && t.folders.Wanted(wanted) {
		t.adoptRepos(roots)
		return
	}
	if now.Before(t.foldersRetryAt) {
		return
	}
	folders, err := t.folders.Replace(wanted)
	if err != nil {
		t.foldersRetryAt = now.Add(t.idle)
		logger.Warnf("git state: file events not started for %d worktrees, which are polled until a retry in %s: %v", len(wanted), t.idle, err)
		return
	}
	t.foldersRetryAt = time.Time{}
	repos := make(map[string]*trackedRepo, len(roots))
	for _, root := range roots {
		repos[root.Path] = root.repo
	}
	watched := make([]watchedRoot, 0, len(folders))
	for _, folder := range folders {
		watched = append(watched, watchedRoot{Folder: folder, repo: repos[folder.Path]})
	}
	t.setWatched(watched)
}

// setWatched records the worktrees the stream now covers. One it did not cover
// before may have changed since its last scan, so it starts dirty.
func (t *Tracker) setWatched(roots []watchedRoot) {
	t.mu.Lock()
	defer t.mu.Unlock()
	covered := make(map[string]bool, len(t.watched))
	for _, root := range t.watched {
		covered[root.Path] = true
	}
	for _, root := range roots {
		if !covered[root.Path] {
			root.repo.schedule(root.Path).dirty = true
		}
	}
	t.watched, t.rewatch = roots, false
	watchedWorktrees.Set(float64(len(roots)))
}

// adoptRepos points the watched worktrees at the repositories tracking them
// now: one untracked and tracked again between two ticks is a new trackedRepo
// at the same paths, and its schedules are the ones events must mark.
func (t *Tracker) adoptRepos(roots []watchedRoot) {
	repos := make(map[string]*trackedRepo, len(roots))
	for _, root := range roots {
		repos[root.Path] = root.repo
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for i, root := range t.watched {
		if repo := repos[root.Path]; repo != nil {
			t.watched[i].repo = repo
		}
	}
}

// fileEvents marks the worktrees each event may have changed, for the cadence
// to scan.
func (t *Tracker) fileEvents(events []watch.Event) {
	var moved []string
	t.mu.Lock()
	for _, event := range events {
		if !event.Rescan && !event.RootChanged {
			changed := t.changedRootsLocked(event.Path)
			kind := eventChange
			if len(changed) == 0 {
				kind = eventIgnored
			}
			fileEventsReceived.WithLabelValues(kind).Inc()
			for _, root := range changed {
				root.repo.schedule(root.Path).dirty = true
			}
			continue
		}
		fileEventsReceived.WithLabelValues(eventRescan).Inc()
		for _, root := range t.watched {
			if !watch.Within(root.Resolved, event.Path) && !watch.Within(event.Path, root.Resolved) {
				continue
			}
			root.repo.schedule(root.Path).dirty = true
			if event.RootChanged {
				// The stream may now be watching a path that leads elsewhere.
				moved, t.rewatch = append(moved, root.repo.root), true
			}
		}
	}
	t.mu.Unlock()
	// A worktree that moved is no longer where its repository lists it.
	for _, root := range moved {
		t.enqueue(jobKey{root: root}, sourceEvents)
	}
}

// changedRootsLocked lists the watched worktrees whose status a change at path
// may have altered: the deepest one containing it, since a change in a worktree
// nested inside another checkout is that worktree's.
//
// A change under that worktree's .git is left to the metadata watcher, which
// knows the files that move refs or an index, but for the places watch.ReachOf
// names.
func (t *Tracker) changedRootsLocked(path string) []watchedRoot {
	var deepest watchedRoot
	for _, root := range t.watched {
		if watch.Within(path, root.Resolved) && len(root.Resolved) > len(deepest.Resolved) {
			deepest = root
		}
	}
	if deepest.repo == nil {
		return nil
	}
	switch watch.ReachOf(deepest.Resolved, path) {
	case watch.ReachWorktree:
		return []watchedRoot{deepest}
	case watch.ReachRepository:
		var roots []watchedRoot
		for _, root := range t.watched {
			if root.repo == deepest.repo {
				roots = append(roots, root)
			}
		}
		return roots
	}
	return nil
}
