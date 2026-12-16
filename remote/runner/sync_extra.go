package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func validateExtraUpload(localRoot string, entries []string) error {
	if len(entries) == 0 {
		return nil
	}
	root, err := os.OpenRoot(localRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, entry := range entries {
		if !filepath.IsLocal(filepath.FromSlash(entry)) || path.Clean(entry) == "." || strings.ContainsAny(entry, "*?[{\\\r\n\x00") {
			return fmt.Errorf("sync.up %q must name a file or directory inside the workspace", entry)
		}
		info, err := root.Lstat(entry)
		if err != nil {
			return fmt.Errorf("sync.up %q: %w", entry, err)
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("sync.up %q must be a regular file or directory", entry)
		}
	}
	return nil
}

type extraUpload struct {
	exec                 Execer
	local, remote, gavel string
	paths                []string
}

func uploadExtra(ctx context.Context, up extraUpload) error {
	if len(up.paths) == 0 {
		return nil
	}
	reader, writer := io.Pipe()
	packed := make(chan error, 1)
	go func() {
		err := createTar(up.local, up.paths, writer)
		_ = writer.CloseWithError(err)
		packed <- err
	}()
	_, err := run(ctx, up.exec, []string{up.gavel, TarCommand, "extract", up.remote}, reader)
	_ = reader.Close()
	if err := errors.Join(err, <-packed); err != nil {
		return fmt.Errorf("upload extra paths: %w", err)
	}
	return nil
}
