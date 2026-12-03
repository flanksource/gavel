package gitstate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gofrs/flock"
)

const (
	// shadowLockRetry is how often a scan waiting for another process's scan of
	// the same worktree looks again.
	shadowLockRetry = 20 * time.Millisecond
	// shadowRemoveWait bounds how long removing a copy waits for a scan that
	// holds it. A copy left behind is refreshed or removed the next time its
	// worktree is tracked.
	shadowRemoveWait = 5 * time.Second
	// gitlinkMode is the mode `git ls-files --stage` prints for a submodule or
	// any other nested repository recorded in the index.
	gitlinkMode = "160000 "
)

// shadowIndexes keeps, under dir, a private copy of each worktree's index for
// its status scans to read and write in the worktree's own index's place.
//
// A scan of the worktree's own index must not take index.lock, which a
// person's or an agent's git add needs, so it can never write back what it
// worked out: the stat of each file it had to re-read, and git's untracked
// cache, without which every scan opens every directory. Against a copy, git
// locks and writes only the copy. On 2026-11-27 `go run
// hack/git_shadow_index_probe.go` over 196 worktrees measured 21.0s of git
// status on their own indexes and 7.6s on warm copies, printing the same bytes.
//
// A scan told of an index that is missing, or another worktree's, reports
// every tracked file deleted, so the copy is remade whenever the worktree's own
// index, found afresh on every scan, is not the file the copy was made from.
type shadowIndexes struct {
	dir string
}

// shadowCopy is a worktree's index copy, held for one scan. index is "" when
// the worktree must be scanned against its own index.
type shadowCopy struct {
	index string
	lock  *flock.Flock
}

// release ends the scan's hold on the copy. A copy git failed on is forgotten,
// so that the next scan starts from the worktree's own index again instead of
// failing on the same file for as long as that index stays as it is.
func (c shadowCopy) release(scanErr error) error {
	if c.lock == nil {
		return nil
	}
	var forget error
	if scanErr != nil {
		forget = removeIfExists(c.index + ".source")
	}
	return errors.Join(forget, c.lock.Unlock())
}

// copyDir is the directory holding worktree's copy.
func (s *shadowIndexes) copyDir(worktree string) string {
	sum := sha256.Sum256([]byte(worktree))
	return filepath.Join(s.dir, hex.EncodeToString(sum[:16]))
}

func (s *shadowIndexes) index(worktree string) string {
	return filepath.Join(s.copyDir(worktree), "index")
}

// validate refuses a directory git would not find the copies in. Git resolves
// a relative GIT_INDEX_FILE against the worktree it runs in, finds no index
// there and reports every tracked file deleted and every file on disk
// untracked.
func (s *shadowIndexes) validate() error {
	if !filepath.IsAbs(s.dir) {
		return fmt.Errorf("index copy directory %q must be an absolute path", s.dir)
	}
	return nil
}

// acquire brings worktree's copy up to date and returns it, held until its
// release is called. Every gavel process shares the copies, and git reads an
// index before it locks it: two scans of one worktree overlapping could leave
// the older scan's index written over a copy made since, so they take turns.
//
// A worktree whose index records a nested repository is not given its copy:
// git runs that repository's status in a child process, which reads, and
// without --no-optional-locks would lock and rewrite, the nested repository's
// own index whichever index the parent was given.
func (s *shadowIndexes) acquire(ctx context.Context, worktree string) (shadowCopy, error) {
	lock, err := s.hold(ctx, worktree)
	if err != nil {
		return shadowCopy{}, err
	}
	index := s.index(worktree)
	nested, err := s.sync(ctx, worktree, index)
	if err != nil {
		return shadowCopy{}, errors.Join(fmt.Errorf("copy index of %s: %w", worktree, err), lock.Unlock())
	}
	if nested {
		return shadowCopy{}, lock.Unlock()
	}
	return shadowCopy{index: index, lock: lock}, nil
}

// hold takes worktree's copy for the caller alone, across processes.
func (s *shadowIndexes) hold(ctx context.Context, worktree string) (*flock.Flock, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	// Writing a copy inside the worktree it is a copy for would change that
	// worktree's status with every scan.
	if pathWithin(s.dir, worktree) {
		return nil, fmt.Errorf("index copy directory %s is inside worktree %s", s.dir, worktree)
	}
	dir := s.copyDir(worktree)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create index copy directory of %s: %w", worktree, err)
	}
	lock := flock.New(filepath.Join(dir, "lock"))
	if _, err := lock.TryLockContext(ctx, shadowLockRetry); err != nil {
		return nil, fmt.Errorf("lock index copy of %s: %w", worktree, err)
	}
	return lock, nil
}

// sync makes index a copy of worktree's own index unless it was made from the
// file that is there now, and reports whether that index records a nested
// repository. The caller holds the copy.
func (s *shadowIndexes) sync(ctx context.Context, worktree, index string) (nested bool, err error) {
	// A git killed while writing the copy leaves its lock file, and git skips
	// the write, silently, for as long as one exists. No scan is running: the
	// caller holds the copy.
	if err := removeIfExists(index + ".lock"); err != nil {
		return false, err
	}
	source, err := ownIndex(worktree)
	if err != nil {
		return false, err
	}
	file, err := os.Open(source)
	if errors.Is(err, fs.ErrNotExist) {
		// A repository with nothing added yet has no index; neither may its
		// copy. Only with its git directory there is that what a missing index
		// means.
		if _, err := os.Stat(filepath.Dir(source)); err != nil {
			return false, err
		}
		return false, errors.Join(removeIfExists(index), removeIfExists(index+".source"))
	}
	if err != nil {
		return false, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return false, err
	}
	// Git replaces an index by renaming a new file over it, so one open file is
	// one whole index, and a new index is a new inode.
	origin := fmt.Sprintf("%d %d %d", info.Sys().(*syscall.Stat_t).Ino, info.Size(), info.ModTime().UnixNano())
	if _, err := os.Stat(index); err == nil {
		// An unreadable record is a copy of unknown origin: made again below.
		if recorded, err := os.ReadFile(index + ".source"); err == nil {
			if made, kind, _ := strings.Cut(string(recorded), "\n"); made == origin {
				return kind == sourceNested, nil
			}
		}
	}
	if err := copyIndex(file, info.ModTime(), index); err != nil {
		return false, err
	}
	if nested, err = recordsNestedRepo(ctx, worktree, index); err != nil {
		return false, err
	}
	kind := sourcePlain
	if nested {
		kind = sourceNested
	}
	return nested, os.WriteFile(index+".source", []byte(origin+"\n"+kind), 0o644)
}

// The second line of a copy's .source record: whether the index it was made
// from records a nested repository.
const (
	sourcePlain  = "plain"
	sourceNested = "nested"
)

// copyIndex writes the index open as file to index, dated when the original
// was. Git treats a file modified no earlier than its index as possibly
// changed since, and re-reads it; a copy dated later than the original would
// have it trust a file edited in the same instant the original was written.
func copyIndex(file io.Reader, modified time.Time, index string) error {
	content, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	fresh := index + ".new"
	if err := os.WriteFile(fresh, content, 0o644); err != nil {
		return err
	}
	if err := os.Chtimes(fresh, modified, modified); err != nil {
		return err
	}
	return os.Rename(fresh, index)
}

// recordsNestedRepo reports whether the index copy at index has an entry for a
// nested repository: a submodule, or any repository added without one being
// declared in .gitmodules.
func recordsNestedRepo(ctx context.Context, worktree, index string) (bool, error) {
	list := scanGit{args: []string{"--no-optional-locks"}, env: []string{"GIT_INDEX_FILE=" + index}}
	entries, err := list.run(ctx, worktree, "ls-files", "--stage")
	if err != nil {
		return false, err
	}
	return bytes.HasPrefix(entries, []byte(gitlinkMode)) || bytes.Contains(entries, []byte("\n"+gitlinkMode)), nil
}

// ownIndex is the path of worktree's own index: in .git when that is a
// directory, else, as for a linked worktree, in the git directory the .git
// file names. It is read on every scan: the same path can become another
// worktree, whose index is elsewhere.
func ownIndex(worktree string) (string, error) {
	dotGit := filepath.Join(worktree, ".git")
	info, err := os.Stat(dotGit)
	if err != nil {
		return "", fmt.Errorf("find the git directory of worktree %s: %w", worktree, err)
	}
	if info.IsDir() {
		return filepath.Join(dotGit, "index"), nil
	}
	content, err := os.ReadFile(dotGit)
	if err != nil {
		return "", err
	}
	gitDir, ok := strings.CutPrefix(strings.TrimSpace(string(content)), "gitdir: ")
	if !ok {
		return "", fmt.Errorf("%s does not name a git directory", dotGit)
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(worktree, gitDir)
	}
	return filepath.Join(gitDir, "index"), nil
}

// remove deletes worktree's copy: the worktree is gone or no longer tracked.
// It waits, up to shadowRemoveWait, for a scan holding the copy, in this or
// another process, so git is never left reading an index that is being
// deleted; the directory and its lock file stay for a scan waiting on them.
func (s *shadowIndexes) remove(ctx context.Context, worktree string) error {
	if _, err := os.Stat(s.copyDir(worktree)); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, shadowRemoveWait)
	defer cancel()
	lock, err := s.hold(ctx, worktree)
	if err != nil {
		return err
	}
	index := s.index(worktree)
	return errors.Join(
		removeIfExists(index), removeIfExists(index+".source"), removeIfExists(index+".lock"), removeIfExists(index+".new"),
		lock.Unlock(),
	)
}

func removeIfExists(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
