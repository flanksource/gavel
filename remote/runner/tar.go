package runner

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/utils"
)

// tarDownArgv streams the src-relative paths listed on stdin as a tar on
// stdout.
func tarDownArgv(src string) []string {
	return []string{"sh", "-c", "cd " + utils.ShellQuote(src) + " && exec tar -cf - -T -"}
}

// tarDown copies what down.Paths match on the runner into down.LocalRoot as
// one tar stream over Exec stdout; no match brings nothing back.
func tarDown(ctx context.Context, t Transport, down SyncDown) error {
	paths, err := downList(ctx, t, down)
	if err != nil || len(paths) == 0 {
		return err
	}
	return execExtract(ctx, t, runnerapi.ExecRequest{Argv: tarDownArgv(down.RemoteRoot), Stdin: pathList(paths)}, down.LocalRoot)
}

// execExtract runs req, which writes a tar stream on stdout, and extracts
// that stream into localRoot.
func execExtract(ctx context.Context, t Transport, req runnerapi.ExecRequest, localRoot string) error {
	reader, writer := io.Pipe()
	extracted := make(chan error, 1)
	go func() {
		err := extractTar(reader, localRoot)
		if err == nil {
			// tar pads past its end-of-archive marker; drain so the writer finishes.
			_, err = io.Copy(io.Discard, reader)
		}
		_ = reader.CloseWithError(err)
		extracted <- err
	}()
	var stderr bytes.Buffer
	req.Stdout, req.Stderr = writer, &stderr
	code, err := t.Exec.Exec(ctx, req)
	_ = writer.Close()
	if extractErr := <-extracted; extractErr != nil {
		return fmt.Errorf("remote runner %s: sync down: %w", t.Runner, extractErr)
	}
	if err != nil {
		return fmt.Errorf("remote runner %s: sync down: %w", t.Runner, err)
	}
	if code != 0 {
		return fmt.Errorf("remote runner %s: sync down: tar exited %d: %s", t.Runner, code, strings.TrimSpace(stderr.String()))
	}
	return nil
}

// extractTar writes a tar stream's directories, files and symlinks under
// root. An entry or a symlink that would land outside root is an error.
func extractTar(r io.Reader, root string) error {
	dir, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	archive := tar.NewReader(r)
	type directoryMode struct {
		name string
		mode os.FileMode
	}
	var directories []directoryMode
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("read tar: %w", err)
		}
		if _, err := insideRoot(root, header.Name); err != nil {
			return err
		}
		relative := filepath.Clean(filepath.FromSlash(header.Name))
		if err := extractEntry(archive, header, dir, relative); err != nil {
			return fmt.Errorf("extract %s: %w", header.Name, err)
		}
		if header.Typeflag == tar.TypeDir && relative != "." {
			directories = append(directories, directoryMode{relative, os.FileMode(header.Mode).Perm()})
		}
	}
	for i := len(directories) - 1; i >= 0; i-- {
		if err := dir.Chmod(directories[i].name, directories[i].mode); err != nil {
			return fmt.Errorf("restore directory mode: %w", err)
		}
	}
	return nil
}

func extractEntry(archive *tar.Reader, header *tar.Header, root *os.Root, rel string) error {
	switch header.Typeflag {
	case tar.TypeXGlobalHeader:
		return nil
	case tar.TypeDir:
		if rel == "." {
			return nil
		}
		mode := os.FileMode(header.Mode).Perm() | 0o700
		if err := root.MkdirAll(rel, mode); err != nil {
			return err
		}
		return root.Chmod(rel, mode)
	case tar.TypeReg:
		return extractRegular(archive, root, rel, os.FileMode(header.Mode).Perm())
	case tar.TypeSymlink:
		if _, err := insideRoot(root.Name(), filepath.Join(filepath.Dir(rel), header.Linkname)); err != nil || filepath.IsAbs(header.Linkname) {
			return fmt.Errorf("symlink to %q leaves the workspace", header.Linkname)
		}
		if err := root.MkdirAll(filepath.Dir(rel), 0o700); err != nil {
			return err
		}
		if err := root.Remove(rel); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return root.Symlink(header.Linkname, rel)
	}
	return fmt.Errorf("unsupported tar entry type %q", header.Typeflag)
}

func extractRegular(input io.Reader, root *os.Root, relative string, mode os.FileMode) error {
	parent := filepath.Dir(relative)
	if err := root.MkdirAll(parent, 0o700); err != nil {
		return err
	}
	temporary := filepath.Join(parent, ".gavel-"+rand.Text())
	file, err := root.OpenFile(temporary, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = root.Remove(temporary) }()
	_, copyErr := io.Copy(file, input)
	if err := errors.Join(copyErr, file.Chmod(mode), file.Close()); err != nil {
		return err
	}
	return root.Rename(temporary, relative)
}

// insideRoot joins a relative entry name to root, refusing one that escapes.
func insideRoot(root, name string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(name))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("tar entry %q leaves the workspace", name)
	}
	return filepath.Join(root, clean), nil
}
