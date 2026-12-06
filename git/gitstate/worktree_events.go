package gitstate

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/properties"
)

// PropertyWorktreeEvents (-P git.worktreeEvents=false) turns off the recursive
// file-event watch of the worktrees, leaving every status scan to the clock.
const PropertyWorktreeEvents = "git.worktreeEvents"

// fileEvent is a change the file-event stream reported at path. rescan means
// events were lost, so anything at or under path may have changed; rootChanged
// means a watched worktree's own directory was moved or replaced.
type fileEvent struct {
	path                string
	rescan, rootChanged bool
}

// watchedRoot is a worktree the file-event stream covers. Events name files by
// resolved path, which is not the worktree's when a symlink leads to it.
type watchedRoot struct {
	repo     *trackedRepo
	worktree string
	resolved string
	info     os.FileInfo // the directory at resolved when the stream started
}

// worktreeStream is the running file-event stream, the worktrees it was started
// for, and when a start that failed may be tried again. Only the cadence
// goroutine touches it.
type worktreeStream struct {
	wanted   []string
	stop     func()
	retryAt  time.Time
	observed map[string]os.FileInfo // last reported identity, nil when the root was missing
}

// liveRoots lists the live worktrees of every tracked repository, by path.
func (t *Tracker) liveRoots() []watchedRoot {
	t.mu.Lock()
	defer t.mu.Unlock()
	var roots []watchedRoot
	for _, repo := range t.repos {
		for _, path := range repo.worktrees {
			roots = append(roots, watchedRoot{repo: repo, worktree: path})
		}
	}
	slices.SortFunc(roots, func(a, b watchedRoot) int { return strings.Compare(a.worktree, b.worktree) })
	return roots
}

// syncWorktreeEvents makes the file-event stream cover the live worktrees,
// replacing it when they changed or one of them moved: an FSEvents stream
// cannot be given new paths. The new stream starts before the old one is
// flushed and stopped, so a change is reported by at least one of them. While
// a new stream cannot be started the old one keeps running, the worktrees it
// does not cover are polled, and the start is tried again an idle interval
// later.
func (t *Tracker) syncWorktreeEvents(now time.Time) {
	var roots []watchedRoot
	if worktreeEventsAvailable && properties.On(true, PropertyWorktreeEvents) {
		roots = t.liveRoots()
	}
	wanted := make([]string, len(roots))
	for i, root := range roots {
		wanted[i] = root.worktree
	}
	t.mu.Lock()
	moved := t.rewatch
	t.mu.Unlock()
	if !moved && slices.Equal(wanted, t.stream.wanted) {
		t.adoptRepos(roots)
		return
	}
	if now.Before(t.stream.retryAt) {
		return
	}
	watched, paths := watchableRoots(roots)
	var stop func()
	if len(paths) > 0 {
		var err error
		if stop, err = startWorktreeStream(paths, t.fileEvents); err != nil {
			t.stream.retryAt = now.Add(t.idle)
			logger.Warnf("git state: file events not started for %d worktrees, which are polled until a retry in %s: %v", len(paths), t.idle, err)
			return
		}
	}
	if t.stream.stop != nil {
		t.stream.stop()
	}
	t.stream = worktreeStream{wanted: wanted, stop: stop}
	t.setWatched(watched)
}

// watchableRoots resolves the worktrees a stream can cover, with the paths to
// give it. A worktree whose directory is gone has nothing to watch, and one on
// a volume that is not local reports no change another machine makes: both are
// left to the clock.
func watchableRoots(roots []watchedRoot) ([]watchedRoot, []string) {
	watched := make([]watchedRoot, 0, len(roots))
	paths := make([]string, 0, len(roots))
	for _, root := range roots {
		resolved, err := filepath.EvalSymlinks(root.worktree)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		local := false
		if err == nil {
			local, err = localVolume(resolved)
		}
		if err == nil {
			root.info, err = os.Stat(resolved)
		}
		if err != nil {
			logger.Warnf("git state: no file events for worktree %s, which is polled: %v", root.worktree, err)
			continue
		}
		if !local {
			continue
		}
		root.resolved = resolved
		watched = append(watched, root)
		paths = append(paths, resolved)
	}
	return watched, paths
}

// movedRoots reports changes to the identity of watched worktree directories,
// including disappearance and return while the stream is being restarted. The
// stream is not asked to watch the roots itself
// (FSEvents' WatchRoot), which holds a descriptor on every ancestor of every
// watched path.
func (t *Tracker) movedRoots() []fileEvent {
	t.mu.Lock()
	watched := slices.Clone(t.watched)
	t.mu.Unlock()
	var moved []fileEvent
	for _, root := range watched {
		info, err := os.Stat(root.resolved)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			logger.Warnf("git state: stat watched worktree %s: %v", root.worktree, err)
		}
		previous, reported := t.stream.observed[root.worktree]
		if !reported {
			previous = root.info
		}
		if (previous == nil && info == nil) || os.SameFile(previous, info) {
			continue
		}
		if t.stream.observed == nil {
			t.stream.observed = make(map[string]os.FileInfo)
		}
		t.stream.observed[root.worktree] = info
		moved = append(moved, fileEvent{path: root.resolved, rootChanged: true})
	}
	return moved
}

// setWatched records the worktrees the stream now covers. One it did not cover
// before may have changed since its last scan, so it starts dirty.
func (t *Tracker) setWatched(roots []watchedRoot) {
	t.mu.Lock()
	defer t.mu.Unlock()
	covered := make(map[string]bool, len(t.watched))
	for _, root := range t.watched {
		covered[root.worktree] = true
	}
	for _, root := range roots {
		if !covered[root.worktree] {
			root.repo.schedule(root.worktree).dirty = true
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
		repos[root.worktree] = root.repo
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for i, root := range t.watched {
		if repo := repos[root.worktree]; repo != nil {
			t.watched[i].repo = repo
		}
	}
}

// fileEvents marks the worktrees each event may have changed, for the cadence
// to scan.
func (t *Tracker) fileEvents(events []fileEvent) {
	var moved []string
	t.mu.Lock()
	for _, event := range events {
		if !event.rescan && !event.rootChanged {
			changed := t.changedRootsLocked(event.path)
			kind := eventChange
			if len(changed) == 0 {
				kind = eventIgnored
			}
			fileEventsReceived.WithLabelValues(kind).Inc()
			for _, root := range changed {
				root.repo.schedule(root.worktree).dirty = true
			}
			continue
		}
		fileEventsReceived.WithLabelValues(eventRescan).Inc()
		for _, root := range t.watched {
			if !pathWithinFold(root.resolved, event.path) && !pathWithinFold(event.path, root.resolved) {
				continue
			}
			root.repo.schedule(root.worktree).dirty = true
			if event.rootChanged {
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
// knows the files that move refs or an index; a fetch or a gc writing objects
// changes no status. Two places there do change it and are not the metadata
// watcher's: info, whose exclude and sparse-checkout patterns apply to every
// worktree of the repository, and modules, where a submodule's commits land.
func (t *Tracker) changedRootsLocked(path string) []watchedRoot {
	var deepest watchedRoot
	for _, root := range t.watched {
		if pathWithinFold(path, root.resolved) && len(root.resolved) > len(deepest.resolved) {
			deepest = root
		}
	}
	if deepest.repo == nil {
		return nil
	}
	gitDir := filepath.Join(deepest.resolved, ".git")
	switch {
	case !pathWithinFold(path, gitDir), pathWithinFold(path, filepath.Join(gitDir, "modules")):
		return []watchedRoot{deepest}
	case pathWithinFold(path, filepath.Join(gitDir, "info")):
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

// pathWithinFold reports whether path is root or below it, ignoring case: the
// usual macOS volume does, and the stream reports a file under the name on
// disk, which need not be the case git recorded the worktree with. On a
// case-sensitive volume a wrong match costs one scan that finds nothing.
func pathWithinFold(path, root string) bool {
	if root == string(filepath.Separator) {
		return true
	}
	if len(path) < len(root) || !strings.EqualFold(path[:len(root)], root) {
		return false
	}
	return len(path) == len(root) || path[len(root)] == filepath.Separator
}
