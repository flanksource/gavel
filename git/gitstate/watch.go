package gitstate

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/commons/logger"
)

// metadataPollInterval is how often the watched .git metadata is stat'ed.
const metadataPollInterval = 500 * time.Millisecond

// metadataWatcher polls the small set of .git metadata that moves when refs or
// an index change — the common dir's HEAD, index, packed-refs and FETCH_HEAD,
// the loose refs and directories under refs/heads, the worktrees directory and each linked
// worktree's HEAD and index — never the working trees themselves: their content
// edits are reported by the recursive file-event stream where the build has
// one (see syncWorktreeEvents), and found by the clock's status scans where it
// does not.
//
// It stats those paths rather than watching their directories: kqueue holds a
// descriptor for every entry of a watched directory, so watching .git cost one
// for each of objects/, hooks/, logs/ and every other file there, and leaked
// the descriptors of refs directories deleted and created again. git replaces
// a ref, HEAD or index by renaming a lock file over it, which moves the
// replaced file's identity and its directory's modification time.
type metadataWatcher struct {
	tracker *Tracker

	mu     sync.Mutex
	repos  map[*trackedRepo]map[string]os.FileInfo // repo → stamp per path relative to its common dir
	timers map[jobKey]*time.Timer
}

func newMetadataWatcher(t *Tracker) *metadataWatcher {
	return &metadataWatcher{tracker: t, repos: map[*trackedRepo]map[string]os.FileInfo{}, timers: map[jobKey]*time.Timer{}}
}

// add starts polling repo's metadata from its current stamps.
func (w *metadataWatcher) add(repo *trackedRepo) error {
	stamps, err := stampMetadata(repo)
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

// metadataPaths lists the metadata paths polled for repo, relative to its
// common dir.
func metadataPaths(repo *trackedRepo) ([]string, error) {
	paths := []string{"HEAD", "index", "packed-refs", "FETCH_HEAD", "worktrees"}
	heads := filepath.Join(repo.commonDir, "refs", "heads")
	err := filepath.WalkDir(heads, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".lock") {
			return nil
		}
		rel, err := filepath.Rel(repo.commonDir, path)
		if err != nil {
			return err
		}
		paths = append(paths, filepath.ToSlash(rel))
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("list refs of %s: %w", repo.root, err)
	}
	entries, err := os.ReadDir(filepath.Join(repo.commonDir, "worktrees"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("list worktrees of %s: %w", repo.root, err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			paths = append(paths, "worktrees/"+entry.Name()+"/HEAD", "worktrees/"+entry.Name()+"/index")
		}
	}
	return paths, nil
}

// stampMetadata stats each of repo's metadata paths; a missing one is nil.
func stampMetadata(repo *trackedRepo) (map[string]os.FileInfo, error) {
	paths, err := metadataPaths(repo)
	if err != nil {
		return nil, err
	}
	stamps := make(map[string]os.FileInfo, len(paths))
	for _, rel := range paths {
		info, err := os.Stat(filepath.Join(repo.commonDir, filepath.FromSlash(rel)))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("stat %s of %s: %w", rel, repo.root, err)
		}
		stamps[rel] = info
	}
	return stamps, nil
}

// sameStamp reports whether a path is unchanged between two stats. Only what a
// write moves counts: a read that updates an index's access time, or a change
// of its mode, is no change.
func sameStamp(before, after os.FileInfo) bool {
	if before == nil || after == nil {
		return before == nil && after == nil
	}
	return os.SameFile(before, after) && before.Size() == after.Size() && before.ModTime().Equal(after.ModTime())
}

// changedMetadata lists the paths whose stamp differs between before and
// after, including those only one of them has.
func changedMetadata(before, after map[string]os.FileInfo) []string {
	var changed []string
	for rel, info := range after {
		if !sameStamp(before[rel], info) {
			changed = append(changed, rel)
		}
	}
	for rel, info := range before {
		if _, ok := after[rel]; !ok && info != nil {
			changed = append(changed, rel)
		}
	}
	return changed
}

func (w *metadataWatcher) run(ctx context.Context) {
	ticker := time.NewTicker(metadataPollInterval)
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
	repos := make(map[*trackedRepo]map[string]os.FileInfo, len(w.repos))
	for repo, stamps := range w.repos {
		repos[repo] = stamps
	}
	w.mu.Unlock()
	for repo, before := range repos {
		after, err := stampMetadata(repo)
		if err != nil {
			logger.Warnf("git metadata watcher: %v", err)
			continue
		}
		w.mu.Lock()
		if _, ok := w.repos[repo]; ok {
			w.repos[repo] = after
		}
		w.mu.Unlock()
		for _, rel := range changedMetadata(before, after) {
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
		worktree, err := linkedWorktreePath(repo.commonDir, parts[1])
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

// linkedWorktreePath reads the working tree a linked worktree's admin dir
// belongs to from its gitdir file, which names the worktree's .git file.
func linkedWorktreePath(commonDir, name string) (string, error) {
	gitdir, err := os.ReadFile(filepath.Join(commonDir, "worktrees", name, "gitdir"))
	if err != nil {
		return "", err
	}
	return filepath.Dir(strings.TrimSpace(string(gitdir))), nil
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
