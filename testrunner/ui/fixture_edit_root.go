package testui

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
)

// inRoot runs do on dir through an os.Root, so neither a path nor a symlink
// swapped in after the path was authorized can lead outside dir.
func inRoot[T any](dir string, do func(*os.Root) (T, error)) (result T, err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return do(root)
}

func (f FixtureEditFile) local() string { return filepath.FromSlash(f.Rel) }

func (f FixtureEditFile) read() ([]byte, error) {
	return inRoot(f.Root, func(root *os.Root) ([]byte, error) { return root.ReadFile(f.local()) })
}

func (f FixtureEditFile) remove() error {
	_, err := inRoot(f.Root, func(root *os.Root) (struct{}, error) { return struct{}{}, root.Remove(f.local()) })
	return err
}

func (f FixtureEditFile) rename(local string) error {
	_, err := inRoot(f.Root, func(root *os.Root) (struct{}, error) {
		if err := root.MkdirAll(filepath.Dir(local), 0o755); err != nil {
			return struct{}{}, err
		}
		return struct{}{}, root.Rename(f.local(), local)
	})
	return err
}

// write replaces the file's text in one step, keeping its permissions.
func (f FixtureEditFile) write(data []byte) error {
	if err := checkFixtureSize(f.Rel, data); err != nil {
		return err
	}
	_, err := inRoot(f.Root, func(root *os.Root) (struct{}, error) {
		return struct{}{}, writeFileAtomic(root, f.local(), data)
	})
	return err
}

func writeFileAtomic(root *os.Root, local string, data []byte) error {
	info, err := root.Stat(local)
	if err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(local), "."+filepath.Base(local)+"."+rand.Text()+".tmp")
	if err := writeNewFile(root, newFixtureFile{local: tmp, data: data, mode: 0o600}); err != nil {
		return err
	}
	defer root.Remove(tmp) //nolint:errcheck
	if err := root.Chmod(tmp, info.Mode().Perm()); err != nil {
		return err
	}
	return root.Rename(tmp, local)
}

type newFixtureFile struct {
	local string
	data  []byte
	mode  fs.FileMode
}

// writeNewFile writes a file that must not exist yet.
func writeNewFile(root *os.Root, file newFixtureFile) error {
	out, err := root.OpenFile(file.local, os.O_WRONLY|os.O_CREATE|os.O_EXCL, file.mode)
	if err != nil {
		return err
	}
	if _, err := out.Write(file.data); err != nil {
		return errors.Join(err, out.Close(), root.Remove(file.local))
	}
	return out.Close()
}

func createFile(dir, local string, data []byte) (int, error) {
	if err := checkFixtureSize(local, data); err != nil {
		return http.StatusBadRequest, err
	}
	_, err := inRoot(dir, func(root *os.Root) (struct{}, error) {
		if err := root.MkdirAll(filepath.Dir(local), 0o755); err != nil {
			return struct{}{}, err
		}
		return struct{}{}, writeNewFile(root, newFixtureFile{local: local, data: data, mode: 0o644})
	})
	switch {
	case errors.Is(err, fs.ErrExist):
		return http.StatusConflict, fmt.Errorf("%s already exists", filepath.Base(local))
	case err != nil:
		return http.StatusInternalServerError, err
	}
	return http.StatusCreated, nil
}

func checkFixtureSize(name string, data []byte) error {
	if len(data) > maxFixtureFileBytes {
		return fmt.Errorf("%s: %d bytes is over the editor's %d byte limit", name, len(data), maxFixtureFileBytes)
	}
	return nil
}
