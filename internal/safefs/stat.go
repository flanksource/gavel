package safefs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrEscapesWorkspace marks a path that leaves its workspace, lexically or
// through a symlink.
var ErrEscapesWorkspace = errors.New("path escapes workspace")

// LocalPath accepts relative paths and absolute paths contained by directory.
func LocalPath(directory, path string) (string, error) {
	if directory == "" || path == "" {
		return "", fmt.Errorf("path containment requires a workspace and path")
	}
	if filepath.IsAbs(path) {
		root, err := filepath.Abs(directory)
		if err != nil {
			return "", err
		}
		path, err = filepath.Rel(root, path)
		if err != nil {
			return "", err
		}
	}
	if !filepath.IsLocal(path) {
		return "", fmt.Errorf("path %q: %w %q", path, ErrEscapesWorkspace, directory)
	}
	return filepath.Clean(path), nil
}

// Stat confines traversal, including symlinks, to directory.
func Stat(directory, path string) (os.FileInfo, error) {
	local, err := LocalPath(directory, path)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Stat(local)
	if err != nil && !errors.Is(err, os.ErrNotExist) && symlinkEscapes(directory, local) {
		return nil, fmt.Errorf("path %q: %w %q: %w", path, ErrEscapesWorkspace, directory, err)
	}
	if err != nil {
		return nil, fmt.Errorf("inspect %q in workspace %q: %w", path, directory, err)
	}
	return info, nil
}

// symlinkEscapes reports whether the nearest resolvable ancestor of local
// resolves outside directory.
func symlinkEscapes(directory, local string) bool {
	root, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return false
	}
	for current := local; ; current = filepath.Dir(current) {
		if real, err := filepath.EvalSymlinks(filepath.Join(directory, current)); err == nil {
			rel, err := filepath.Rel(root, real)
			return err != nil || !filepath.IsLocal(rel)
		}
		if current == "." {
			return false
		}
	}
}
