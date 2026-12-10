package target

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/remote/targetapi"
	"github.com/flanksource/gavel/utils"
)

// tarDownArgv streams the src-relative paths listed on stdin as a tar on
// stdout.
func tarDownArgv(src string) []string {
	return []string{"sh", "-c", "cd " + utils.ShellQuote(src) + " && exec tar -cf - -T -"}
}

// tarDown copies what down.Paths match on the target into down.LocalRoot as
// one tar stream over Exec stdout; no match brings nothing back.
func tarDown(ctx context.Context, t Transport, down SyncDown) error {
	paths, err := downList(ctx, t, down)
	if err != nil || len(paths) == 0 {
		return err
	}
	reader, writer := io.Pipe()
	extracted := make(chan error, 1)
	go func() {
		err := extractTar(reader, down.LocalRoot)
		if err == nil {
			// tar pads past its end-of-archive marker; drain so the writer finishes.
			_, err = io.Copy(io.Discard, reader)
		}
		_ = reader.CloseWithError(err)
		extracted <- err
	}()
	var stderr bytes.Buffer
	code, err := t.Exec.Exec(ctx, targetapi.ExecRequest{
		Argv: tarDownArgv(down.RemoteRoot), Stdin: pathList(paths), Stdout: writer, Stderr: &stderr})
	_ = writer.Close()
	if extractErr := <-extracted; extractErr != nil {
		return fmt.Errorf("remote target %s: sync down: %w", t.Target, extractErr)
	}
	if err != nil {
		return fmt.Errorf("remote target %s: sync down: %w", t.Target, err)
	}
	if code != 0 {
		return fmt.Errorf("remote target %s: sync down: tar exited %d: %s", t.Target, code, strings.TrimSpace(stderr.String()))
	}
	return nil
}

// extractTar writes a tar stream's directories, files and symlinks under
// root. An entry or a symlink that would land outside root is an error.
func extractTar(r io.Reader, root string) error {
	archive := tar.NewReader(r)
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read tar: %w", err)
		}
		if _, err := insideRoot(root, header.Name); err != nil {
			return err
		}
		if err := extractEntry(archive, header, root, filepath.Clean(filepath.FromSlash(header.Name))); err != nil {
			return fmt.Errorf("extract %s: %w", header.Name, err)
		}
	}
}

func extractEntry(archive *tar.Reader, header *tar.Header, root, rel string) error {
	target := filepath.Join(root, rel)
	switch header.Typeflag {
	case tar.TypeXGlobalHeader:
		return nil
	case tar.TypeDir:
		return os.MkdirAll(target, 0o755)
	case tar.TypeReg:
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode).Perm())
		if err != nil {
			return err
		}
		if _, err := io.Copy(file, archive); err != nil {
			_ = file.Close()
			return err
		}
		return file.Close()
	case tar.TypeSymlink:
		if _, err := insideRoot(root, filepath.Join(filepath.Dir(rel), header.Linkname)); err != nil || filepath.IsAbs(header.Linkname) {
			return fmt.Errorf("symlink to %q leaves the workspace", header.Linkname)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return os.Symlink(header.Linkname, target)
	}
	return fmt.Errorf("unsupported tar entry type %q", header.Typeflag)
}

// insideRoot joins a relative entry name to root, refusing one that escapes.
func insideRoot(root, name string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(name))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("tar entry %q leaves the workspace", name)
	}
	return filepath.Join(root, clean), nil
}
