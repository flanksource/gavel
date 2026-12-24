package workspacefiles

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sync"
	"time"

	git "github.com/flanksource/commons-db/git"
	gitwatch "github.com/flanksource/commons-db/git/watch"
	"github.com/flanksource/commons/logger"
)

// DefaultFilesystemIdle is how long a repository nobody reads stays watched.
const DefaultFilesystemIdle = 5 * time.Minute

var errServiceClosed = errors.New("workspace files service is closed")

// filesystems holds one watched filesystem per repository root, shared by the
// root's folders and event streams. One is opened on first use and closed when
// it has been idle, or access to it is revoked.
type filesystems struct {
	watcher git.WorktreeWatcher
	idle    time.Duration
	tasks   sync.WaitGroup

	mu     sync.Mutex
	open   map[string]*openFilesystem
	closed bool
}

// openFilesystem is opened, and closed once ctx ends, by its serve goroutine.
type openFilesystem struct {
	ctx    context.Context
	cancel context.CancelCauseFunc
	// ready is closed once visible or err is set.
	ready   chan struct{}
	visible *git.VisibleFilesystem
	err     error

	// users and idleSince are guarded by filesystems.mu.
	users     int
	idleSince time.Time
}

func newFilesystems(idle time.Duration) *filesystems {
	return &filesystems{watcher: gitwatch.New(gitwatch.Options{}), idle: idle, open: map[string]*openFilesystem{}}
}

// usable reports whether the filesystem still follows the disk.
func (o *openFilesystem) usable() bool {
	select {
	case <-o.ready:
		return o.err == nil && o.ctx.Err() == nil && o.visible.Err() == nil
	default:
		return o.ctx.Err() == nil
	}
}

// acquire returns root's filesystem, which stays open until release is called
// unless watchAccess returns first.
func (f *filesystems) acquire(ctx context.Context, root string, watchAccess func(context.Context, string) error) (entry *openFilesystem, release func(), err error) {
	f.mu.Lock()
	if f.closed {
		f.mu.Unlock()
		return nil, nil, errServiceClosed
	}
	entry = f.open[root]
	if entry != nil && !entry.usable() {
		entry.cancel(errors.New("workspace filesystem was replaced"))
		entry = nil
	}
	if entry == nil {
		entry = &openFilesystem{ready: make(chan struct{})}
		entry.ctx, entry.cancel = context.WithCancelCause(context.Background())
		f.open[root] = entry
		f.tasks.Go(func() { f.serve(root, entry, watchAccess) })
	}
	entry.users++
	f.mu.Unlock()
	release = sync.OnceFunc(func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		entry.users--
		entry.idleSince = time.Now()
	})
	select {
	case <-entry.ready:
		err = entry.err
	case <-ctx.Done():
		err = ctx.Err()
	}
	if err != nil {
		release()
		return nil, nil, err
	}
	return entry, release, nil
}

func (f *filesystems) serve(root string, entry *openFilesystem, watchAccess func(context.Context, string) error) {
	entry.visible, entry.err = git.OpenVisibleFilesystem(entry.ctx, git.VisibleOptions{Directory: root}, git.WithWatcher(f.watcher))
	close(entry.ready)
	if entry.err == nil {
		if watchAccess != nil {
			entry.cancel(endOfAccess(root, watchAccess(entry.ctx, root)))
		}
		<-entry.ctx.Done()
		if err := entry.visible.Close(); err != nil {
			logger.Warnf("close workspace filesystem %s: %v", root, err)
		}
	}
	entry.cancel(entry.err)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.open[root] == entry {
		delete(f.open, root)
	}
}

// endOfAccess is why access to root stopped being followed.
func endOfAccess(root string, err error) error {
	if err == nil {
		return fmt.Errorf("access to workspace %s is no longer followed", root)
	}
	return err
}

// expire closes the filesystems unused since idle before now.
func (f *filesystems) expire(now time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for root, entry := range f.open {
		if entry.users == 0 && now.Sub(entry.idleSince) >= f.idle {
			delete(f.open, root)
			entry.cancel(errors.New("workspace filesystem was idle"))
		}
	}
}

func (f *filesystems) close() {
	f.mu.Lock()
	f.closed = true
	for _, entry := range f.open {
		entry.cancel(errServiceClosed)
	}
	f.mu.Unlock()
	f.tasks.Wait()
}

func (f *filesystems) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.open)
}

// FilesRequest selects the folder at Path. Overrides are ordered ignore
// patterns relative to OverrideDirectory, as in EntriesRequest.
type FilesRequest struct {
	FileRequest
	Overrides         []string `json:"overrides"`
	OverrideDirectory string   `json:"overrideDirectory,omitempty"`
}

// view is the requested folder as the repository's filesystem shows it, until
// release is called.
func (s *Service) view(ctx context.Context, input FilesRequest) (*git.VisibleFilesystem, func(), error) {
	if !validPath(input.Path) {
		return nil, nil, fmt.Errorf("invalid repository path %q", input.Path)
	}
	repo, err := s.Repository(ctx, input.Root)
	if err != nil {
		return nil, nil, err
	}
	entry, release, err := s.filesystems.acquire(ctx, repo.Root, s.options.WatchAccess)
	if err != nil {
		return nil, nil, err
	}
	view, err := entry.visible.View(ctx, git.VisibleViewOptions{Directory: input.Path, Overrides: input.Overrides, OverrideDirectory: input.OverrideDirectory})
	if err != nil {
		release()
		return nil, nil, err
	}
	return view, release, nil
}

// Files lists every visible Markdown file at or below the folder, by path.
func (s *Service) Files(ctx context.Context, input FilesRequest) ([]DirectoryEntry, error) {
	if input.Path == "" {
		input.Path = "."
	}
	view, release, err := s.view(ctx, input)
	if err != nil {
		return nil, err
	}
	defer release()
	files := []DirectoryEntry{}
	err = fs.WalkDir(view, ".", func(name string, entry fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && name != "." {
			// The folder was removed while its parent was being walked.
			return nil
		}
		if err != nil || entry.IsDir() || !markdown(name) {
			return err
		}
		files = append(files, DirectoryEntry{Path: path.Join(input.Path, name), Name: entry.Name(), Visible: true})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sortByPath(files)
	return files, nil
}

// visibleEntries lists the folder's own visible folders and Markdown files. A
// folder holding no visible file is not listed.
func (s *Service) visibleEntries(ctx context.Context, input EntriesRequest) ([]DirectoryEntry, error) {
	view, release, err := s.view(ctx, FilesRequest{FileRequest: input.FileRequest, Overrides: input.Overrides, OverrideDirectory: input.OverrideDirectory})
	if err != nil {
		return nil, err
	}
	defer release()
	children, err := view.ReadDir(".")
	if err != nil {
		return nil, err
	}
	entries := make([]DirectoryEntry, 0, len(children))
	for _, child := range children {
		if child.IsDir() || markdown(child.Name()) {
			entries = append(entries, DirectoryEntry{Path: path.Join(input.Path, child.Name()), Name: child.Name(), Directory: child.IsDir(), Visible: true})
		}
	}
	return entries, nil
}
