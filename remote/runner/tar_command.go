package runner

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/flanksource/gavel/internal/safefs"
)

// TarCommand is the hidden gavel command an ssh runner moves workspace files
// with, in place of sh and tar:
//
//	gavel __tar create <dir> <pattern>...          tar of the sync.down matches on stdout
//	gavel __tar extract <dir>                      extract the tar on stdin into dir
//	gavel __tar extract <dir> --file <rel> --mode <octal>   write stdin to dir/rel
//	gavel __tar remove <dir> <rel>                 remove dir/rel
//
// No path may leave dir.
const TarCommand = "__tar"

// RunTarCommand is TarCommand: args follow it.
func RunTarCommand(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: gavel %s create|extract|remove <dir> [args]", TarCommand)
	}
	verb, dir, rest := args[0], args[1], args[2:]
	switch {
	case verb == "checkout" && len(rest) == 1:
		return checkoutSnapshot(dir, rest[0], stdin)
	case verb == "create":
		return createTar(dir, rest, stdout)
	case verb == "extract" && len(rest) == 0:
		return extractTar(stdin, dir)
	case verb == "extract" && len(rest) == 4 && rest[0] == "--file" && rest[2] == "--mode":
		return extractFile(stdin, dir, rest[1], rest[3])
	case verb == "remove" && len(rest) == 1:
		return removeInside(dir, rest[0])
	}
	return fmt.Errorf("usage: gavel %s create <dir> <pattern>... | extract <dir> [--file <rel> --mode <octal>] | remove <dir> <rel>; got %q", TarCommand, args)
}

// createTar writes what patterns match under dir (GlobDown) as a tar stream:
// directories recursively, files and symlinks, without following links.
func createTar(dir string, patterns []string, stdout io.Writer) error {
	paths, err := GlobDown(dir, patterns)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	archive := tar.NewWriter(stdout)
	for _, p := range paths {
		info, err := root.Lstat(p)
		if err != nil {
			return fmt.Errorf("tar %s: %w", p, err)
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			if err := addTarEntry(archive, root, p, fs.FileInfoToDirEntry(info)); err != nil {
				return fmt.Errorf("tar %s: %w", p, err)
			}
			continue
		}
		err = fs.WalkDir(root.FS(), p, func(file string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			return addTarEntry(archive, root, file, entry)
		})
		if err != nil {
			return fmt.Errorf("tar %s: %w", p, err)
		}
	}
	return archive.Close()
}

func addTarEntry(archive *tar.Writer, root *os.Root, file string, entry fs.DirEntry) error {
	info, err := entry.Info()
	if err != nil {
		return err
	}
	var link string
	if info.Mode()&fs.ModeSymlink != 0 {
		if link, err = root.Readlink(file); err != nil {
			return err
		}
	}
	header, err := tar.FileInfoHeader(info, link)
	if err != nil {
		return err
	}
	header.Name = file
	if info.IsDir() {
		header.Name += "/"
	}
	if err := archive.WriteHeader(header); err != nil || !info.Mode().IsRegular() {
		return err
	}
	f, err := root.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(archive, f)
	return err
}

// extractFile writes stdin to rel under dir with mode, through a temporary
// file beside it, so a reader never sees a partial file. Every path is
// resolved through an os.Root: a symlink cannot lead it out of dir.
func extractFile(stdin io.Reader, dir, rel, mode string) error {
	perm, err := strconv.ParseUint(mode, 8, 32)
	if err != nil || perm > 0o777 {
		return fmt.Errorf("--mode %q: want an octal permission such as 0644", mode)
	}
	if _, err := insideRoot(dir, rel); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := extractRegular(stdin, root, filepath.Clean(filepath.FromSlash(rel)), os.FileMode(perm)); err != nil {
		return fmt.Errorf("write %s: %w", rel, err)
	}
	return nil
}

// removeInside removes rel under dir through an os.Root, so a symlink cannot
// lead it out of dir; dir itself cannot be removed this way.
func removeInside(dir, rel string) error {
	if _, err := insideRoot(dir, rel); err != nil {
		return err
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." {
		return fmt.Errorf("remove %q: refuse to remove %s itself", rel, dir)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if _, err := root.Lstat(clean); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return fmt.Errorf("remove %s: %w", rel, err)
	}
	if err := safefs.SafeRemove(filepath.Join(dir, clean), safefs.RemoveContext{AllowedRoot: dir}); err != nil {
		return fmt.Errorf("remove %s: %w", rel, err)
	}
	return nil
}
