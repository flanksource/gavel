package gitstate

import (
	"context"
	"path/filepath"
	"sort"
	"time"

	"github.com/flanksource/commons-db/git/watch"
)

// Rescan runs the scans the background would, synchronously: the refs of the
// repository containing dir and then the status of each of its worktrees.
func (t *Tracker) Rescan(ctx context.Context, dir string) error {
	if _, err := t.Track(ctx, dir); err != nil {
		return err
	}
	t.mu.Lock()
	repo := t.byDir[filepath.Clean(dir)]
	t.mu.Unlock()
	return t.scanRepo(ctx, repo)
}

// HotWorktrees lists, sorted, the worktrees the cadence rescans at the hot
// interval right now.
func (t *Tracker) HotWorktrees() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	hot := t.hotLocked(time.Now())
	paths := make([]string, 0, len(hot))
	for path := range hot {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// HoldSlot takes one of the tracker's concurrency slots until release is
// called, keeping background scans queued.
func (t *Tracker) HoldSlot() (release func()) {
	t.sem <- struct{}{}
	return func() { <-t.sem }
}

// IdleIntervals records one scan per entry of changed on a fresh schedule and
// returns how long after each its idle interval ends.
func IdleIntervals(changed []bool, idle, maxIdle time.Duration) []time.Duration {
	var schedule pollSchedule
	now := time.Now()
	intervals := make([]time.Duration, 0, len(changed))
	for _, c := range changed {
		schedule.record(now, c, idle, maxIdle)
		intervals = append(intervals, schedule.next.Sub(now))
		now = schedule.next
	}
	return intervals
}

var (
	PorcelainPaths = porcelainPaths
	Backoff        = backoff
	Jitter         = jitter
)

// PollGitArgs are the global git options of a status scan that reads the
// worktree's own index.
func PollGitArgs() []string {
	return currentPollConfig().git("").args
}

// ShadowIndex is where the copy of worktree's index is kept under dir.
func ShadowIndex(dir, worktree string) string {
	return (&shadowIndexes{dir: dir}).index(worktree)
}

// DueWorktrees lists, sorted, the worktrees whose status the cadence would
// scan at now.
func (t *Tracker) DueWorktrees(now time.Time) []string {
	var paths []string
	for _, scan := range t.due(now) {
		if scan.key.worktree != "" {
			paths = append(paths, scan.key.worktree)
		}
	}
	sort.Strings(paths)
	return paths
}

// DueRoots lists, sorted and deduplicated, the repository roots the cadence
// would scan at now.
func (t *Tracker) DueRoots(now time.Time) []string {
	seen := map[string]bool{}
	var roots []string
	for _, scan := range t.due(now) {
		if !seen[scan.key.root] {
			seen[scan.key.root] = true
			roots = append(roots, scan.key.root)
		}
	}
	sort.Strings(roots)
	return roots
}

// WorktreeEventsAvailable is whether this build can watch worktrees for file
// events.
const WorktreeEventsAvailable = watch.Available

// WatchWorktrees covers every live worktree with file events, as a running
// stream does, without starting one and without marking any worktree dirty.
func (t *Tracker) WatchWorktrees() {
	roots := t.liveRoots()
	for i := range roots {
		roots[i].Resolved = roots[i].Path
	}
	t.mu.Lock()
	t.watched = roots
	t.mu.Unlock()
}

// UnwatchWorktrees ends the cover WatchWorktrees gave, as a stream that
// stopped does.
func (t *Tracker) UnwatchWorktrees() {
	t.mu.Lock()
	t.watched = nil
	t.mu.Unlock()
}

// FileChanged delivers the file event of a change at path.
func (t *Tracker) FileChanged(path string) {
	t.fileEvents([]watch.Event{{Path: path}})
}

// EventsDropped delivers the event sent once the changes at or under path were
// lost.
func (t *Tracker) EventsDropped(path string) {
	t.fileEvents([]watch.Event{{Path: path, Rescan: true}})
}

// WatchedWorktrees lists, sorted, the worktrees file events cover.
func (t *Tracker) WatchedWorktrees() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	paths := make([]string, 0, len(t.watched))
	for _, root := range t.watched {
		paths = append(paths, root.Path)
	}
	sort.Strings(paths)
	return paths
}

// DirtyWorktrees lists, sorted, the worktrees a file event marked changed
// since their last scan started.
func (t *Tracker) DirtyWorktrees() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	var paths []string
	for _, repo := range t.repos {
		for path, schedule := range repo.status {
			if schedule.dirty {
				paths = append(paths, path)
			}
		}
	}
	sort.Strings(paths)
	return paths
}
