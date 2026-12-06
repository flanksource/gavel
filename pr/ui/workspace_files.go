package ui

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/flanksource/gavel/projects"
)

// workspaceConfigPollInterval is how often the workspace configuration files
// are checked for edits.
const workspaceConfigPollInterval = time.Second

// configFileStamps polls the few files whose edits change workspace data: the
// projects catalog and each .gavel.yaml in $HOME and the workspace roots.
// Polling replaces a directory watch, which under kqueue holds a descriptor for
// every entry of every watched directory: thousands, for $HOME and each root,
// to learn of edits to one file in each.
type configFileStamps struct {
	mu     sync.Mutex
	stamps map[string]fileStamp
}

type fileStamp struct {
	present  bool
	size     int64
	modified int64
}

func statConfigFile(path string) (fileStamp, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return fileStamp{}, nil
	}
	if err != nil {
		return fileStamp{}, fmt.Errorf("stat workspace configuration %s: %w", path, err)
	}
	return fileStamp{present: true, size: info.Size(), modified: info.ModTime().UnixNano()}, nil
}

// track makes paths the polled files. A file not polled before is stamped now,
// so an edit made after track returns is reported as a change.
func (c *configFileStamps) track(paths []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	next := make(map[string]fileStamp, len(paths))
	for _, path := range paths {
		stamp, ok := c.stamps[path]
		if !ok {
			var err error
			if stamp, err = statConfigFile(path); err != nil {
				return err
			}
		}
		next[path] = stamp
	}
	c.stamps = next
	return nil
}

// changed restamps every polled file and lists those whose stamp moved.
func (c *configFileStamps) changed() ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var changed []string
	var errs []error
	for path, before := range c.stamps {
		stamp, err := statConfigFile(path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if stamp != before {
			c.stamps[path] = stamp
			changed = append(changed, path)
		}
	}
	slices.Sort(changed)
	return changed, errors.Join(errs...)
}

// workspaceConfigFiles lists the configuration files polled whatever the
// workspaces: the projects catalog and $HOME's .gavel.yaml.
func workspaceConfigFiles() (home string, files []string, err error) {
	projectsPath, err := projects.FilePath()
	if err != nil {
		return "", nil, err
	}
	if home, err = os.UserHomeDir(); err != nil {
		return "", nil, err
	}
	return home, []string{projectsPath, filepath.Join(home, ".gavel.yaml")}, nil
}

func (s *Server) startWorkspaceFiles(ctx context.Context) error {
	d := s.workspaceData
	home, files, err := workspaceConfigFiles()
	if err != nil {
		return err
	}
	d.configFiles = &configFileStamps{}
	if err := d.configFiles.track(files); err != nil {
		return err
	}
	d.workers.Add(1)
	go func() {
		defer d.workers.Done()
		select {
		case <-ctx.Done():
			return
		case <-d.ready:
		}
		ticker := time.NewTicker(workspaceConfigPollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.pollWorkspaceFiles(ctx, home)
			}
		}
	}()
	return nil
}

func (s *Server) pollWorkspaceFiles(ctx context.Context, home string) {
	d := s.workspaceData
	changed, pollErr := d.configFiles.changed()
	var errs []error
	for _, path := range changed {
		errs = append(errs, s.workspaceFileChanged(ctx, path, home))
	}
	if err := errors.Join(errs...); err != nil {
		d.fail(err)
	}
	d.setPollError(pollErr)
}

func (s *Server) workspaceFileChanged(ctx context.Context, path, home string) error {
	d := s.workspaceData
	projectsPath, err := projects.FilePath()
	if err != nil {
		return err
	}
	if filepath.Clean(path) == filepath.Clean(projectsPath) {
		if err := s.reloadWorkspaceData(ctx); err != nil {
			return err
		}
		if err := s.prepareWorkspaceDiffs(ctx); err != nil {
			return err
		}
		return d.refresh(ctx)
	}
	if filepath.Base(path) != ".gavel.yaml" {
		return nil
	}
	d.mu.RLock()
	entries := d.entries
	d.mu.RUnlock()
	for dir, entry := range entries {
		if filepath.Dir(path) != entry.Options.RootPath && filepath.Dir(path) != home {
			continue
		}
		var content []byte
		for _, root := range []string{home, entry.Options.RootPath} {
			encoded, err := os.ReadFile(filepath.Join(root, ".gavel.yaml"))
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			content = append(content, encoded...)
			content = append(content, 0)
		}
		d.mu.Lock()
		d.configChanges[dir] = fmt.Sprintf("%x", sha256.Sum256(content))
		d.mu.Unlock()
	}
	return d.refresh(ctx)
}

func (d *workspaceData) watchWorkspaceRoots(entries map[string]workspaceEntry) error {
	if d.configFiles == nil {
		return nil
	}
	_, files, err := workspaceConfigFiles()
	if err != nil {
		return err
	}
	for dir, entry := range entries {
		info, err := os.Stat(entry.Options.RootPath)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			entry.Err = fmt.Errorf("inspect workspace %s: %w", entry.Options.RootPath, err)
			entries[dir] = entry
			continue
		}
		if info.IsDir() {
			files = append(files, filepath.Join(entry.Options.RootPath, ".gavel.yaml"))
		}
	}
	return d.configFiles.track(files)
}
