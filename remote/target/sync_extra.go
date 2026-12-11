package target

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

func (t *Remote) uploadExtra(ctx context.Context, localRoot string, entries []string) error {
	if len(entries) == 0 {
		return nil
	}
	root, err := filepath.EvalSymlinks(localRoot)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !filepath.IsLocal(filepath.FromSlash(entry)) || path.Clean(entry) == "." || strings.ContainsAny(entry, "*?[{\\\r\n\x00") {
			return fmt.Errorf("sync.up %q must name a file or directory inside the workspace", entry)
		}
		local := filepath.Join(root, filepath.FromSlash(entry))
		resolved, err := filepath.EvalSymlinks(local)
		if err != nil {
			return fmt.Errorf("sync.up %q: %w", entry, err)
		}
		if resolved != local {
			return fmt.Errorf("sync.up %q traverses a symbolic link", entry)
		}
		if err := t.uploadPath(ctx, root, local); err != nil {
			return fmt.Errorf("sync.up %q: %w", entry, err)
		}
	}
	return nil
}

func (t *Remote) uploadPath(ctx context.Context, root, local string) error {
	return filepath.WalkDir(local, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		remote := path.Join(t.SourceDir(), filepath.ToSlash(relative))
		if entry.IsDir() {
			_, err := run(ctx, t.transport.Exec, []string{"mkdir", "-p", "--", remote}, nil)
			return err
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s must be a regular file or directory", relative)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		return t.CopyFile(ctx, file, remote, info.Mode().Perm())
	})
}
