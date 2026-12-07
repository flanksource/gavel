package prepare

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/internal/safefs"
)

func restoreArtifact(entry string, step Step) (string, error) {
	data, err := os.ReadFile(filepath.Join(entry, "digest"))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	outputs := step.cache.Outputs
	digest, err := outputsDigest(step.dir, step.cache)
	if err == nil && digest == string(data) {
		return "reused", nil
	}
	for _, path := range outputs {
		if err := checkParents(step.dir, path); err != nil {
			return "", err
		}
		_, err := os.Lstat(filepath.Join(step.dir, path))
		if err == nil {
			return "", nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	stored := filepath.Join(entry, "outputs")
	if digest, err := outputsDigest(stored, step.cache); err != nil || digest != string(data) {
		return "", nil
	}
	return "restored", installArtifact(stored, step.dir, step.cache)
}

func installArtifact(source, dir string, spec *artifactSpec) (err error) {
	stage, err := os.MkdirTemp(dir, ".gavel-prepare-")
	if err != nil {
		return err
	}
	guard := safefs.RemoveContext{AllowedRoot: dir}
	defer func() { err = errors.Join(err, safefs.SafeRemove(stage, guard)) }()
	for _, path := range spec.Outputs {
		if err := copyOutput(source, stage, path, spec.Node, func(rel, content string) string {
			if spec.Node && nodeShim(rel) {
				return strings.ReplaceAll(content, nodeWorkspaceToken, dir)
			}
			return content
		}); err != nil {
			return err
		}
	}
	var installed []string
	defer func() {
		if err != nil {
			for _, path := range installed {
				err = errors.Join(err, safefs.SafeRemove(path, guard))
			}
		}
	}()
	for _, path := range spec.Outputs {
		target := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(stage, path), target); err != nil {
			return err
		}
		installed = append(installed, target)
	}
	return nil
}

func saveArtifact(entry string, step Step) (err error) {
	digest, err := outputsDigest(step.dir, step.cache)
	if err != nil {
		return fmt.Errorf("verify outputs of %s: %w", step.Name, err)
	}
	tmp, err := os.MkdirTemp(filepath.Dir(entry), ".prepare-")
	if err != nil {
		return err
	}
	guard := safefs.RemoveContext{AllowedRoot: filepath.Dir(entry)}
	defer func() { err = errors.Join(err, safefs.SafeRemove(tmp, guard)) }()
	for _, path := range step.cache.Outputs {
		if err := copyOutput(step.dir, filepath.Join(tmp, "outputs"), path, step.cache.Node, func(rel, content string) string {
			if step.cache.Node && nodeShim(rel) {
				return strings.ReplaceAll(content, step.dir, nodeWorkspaceToken)
			}
			return content
		}); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(tmp, "digest"), []byte(digest), 0o600); err != nil {
		return err
	}
	if err := safefs.SafeRemove(entry, guard); err != nil {
		return err
	}
	return os.Rename(tmp, entry)
}

func copyOutput(src, dst, path string, node bool, normalize func(string, string) string) error {
	return filepath.WalkDir(filepath.Join(src, path), func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, name)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			if node && nodeTransient(rel) {
				return fs.SkipDir
			}
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 {
			link, err := os.Readlink(name)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported preparation output %s", name)
		}
		file, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
		if err != nil {
			return err
		}
		if node && nodeShim(rel) {
			data, err := os.ReadFile(name)
			if err != nil {
				return errors.Join(err, file.Close())
			}
			_, err = io.WriteString(file, normalize(rel, string(data)))
			return errors.Join(err, file.Close())
		}
		return errors.Join(readHashFile(file, name), file.Close())
	})
}
