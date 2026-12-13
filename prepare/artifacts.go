package prepare

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/gofrs/flock"
)

type artifactSpec struct {
	Inputs  []string
	Outputs []string
	Env     []string
	Node    bool
}

func runArtifact(ctx context.Context, cache, scope string, step Step, env []string, out io.Writer) (string, error) {
	if step.ready != nil {
		if ready, err := step.ready(ctx, step, env); err != nil || ready {
			return "reused", err
		}
	}
	if step.cache == nil {
		return "ran", step.run(ctx, env, out)
	}
	key, err := artifactKey(scope, step, env)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(cache, 0o700); err != nil {
		return "", err
	}
	entry := filepath.Join(cache, key)
	lock := flock.New(entry + ".lock")
	if acquired, err := lock.TryLockContext(ctx, 100*time.Millisecond); err != nil {
		return "", err
	} else if !acquired {
		return "", fmt.Errorf("unable to acquire preparation cache lock %s", key)
	}
	defer lock.Close()
	if status, err := restoreArtifact(entry, step); err != nil || status != "" {
		return status, err
	}
	if err := step.run(ctx, env, out); err != nil {
		return "", err
	}
	if after, err := artifactKey(scope, step, env); err != nil || after != key {
		if err != nil {
			return "", err
		}
		return "", fmt.Errorf("inputs changed while preparing %s", step.Name)
	}
	return "ran", saveArtifact(entry, step)
}

func artifactKey(scope string, step Step, env []string) (string, error) {
	if len(step.cache.Inputs) == 0 || len(step.cache.Outputs) == 0 {
		return "", fmt.Errorf("preparation step %q must declare both inputs and outputs", step.Name)
	}
	if err := validateOutputPaths(step.cache.Outputs); err != nil {
		return "", err
	}
	h := sha256.New()
	encodeHash(h, "gavel-prepare-v1", scope, runtime.GOOS, runtime.GOARCH, step.Command, step.cache, step.toolID)
	if step.cache.Node {
		// Older pnpm artifacts can restore an unconstrained system Node from .gavel-tools.json.
		encodeHash(h, "node-toolchain-v2")
	}
	if env == nil {
		env = os.Environ()
	}
	for _, key := range step.cache.Env {
		for _, pair := range env {
			if strings.HasPrefix(pair, key+"=") {
				encodeHash(h, pair)
			}
		}
	}
	inputs, err := matchingInputs(step.dir, step.cache)
	if err != nil {
		return "", err
	}
	for _, input := range inputs {
		if err := hashPaths(h, step.dir, input, false); err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func matchingInputs(dir string, spec *artifactSpec) ([]string, error) {
	var inputs []string
	for _, pattern := range spec.Inputs {
		if !filepath.IsLocal(pattern) || !doublestar.ValidatePattern(pattern) {
			return nil, fmt.Errorf("invalid preparation input %q", pattern)
		}
		matches, err := doublestar.Glob(os.DirFS(dir), filepath.ToSlash(pattern), doublestar.WithNoFollow(), doublestar.WithFilesOnly(), doublestar.WithFailOnIOErrors())
		if err != nil {
			return nil, err
		}
		for _, match := range matches {
			if within(".git", match) || within(".gavel", match) {
				continue
			}
			if err := checkParents(dir, match); err != nil {
				return nil, err
			}
			if !slices.ContainsFunc(spec.Outputs, func(output string) bool { return within(output, match) }) {
				inputs = append(inputs, match)
			}
		}
	}
	slices.Sort(inputs)
	return slices.Compact(inputs), nil
}

func validateOutputPaths(paths []string) error {
	for i, path := range paths {
		if !filepath.IsLocal(path) || path != filepath.Clean(path) || path == "." || within(".git", path) || within(".gavel", path) {
			return fmt.Errorf("invalid preparation output %q", path)
		}
		for _, previous := range paths[:i] {
			if within(previous, path) || within(path, previous) {
				return fmt.Errorf("overlapping preparation outputs %q and %q", previous, path)
			}
		}
	}
	return nil
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && filepath.IsLocal(rel)
}

func encodeHash(h hash.Hash, fields ...any) {
	enc := json.NewEncoder(h)
	for _, field := range fields {
		if err := enc.Encode(field); err != nil {
			panic(err)
		}
	}
}

func outputsDigest(dir string, spec *artifactSpec) (string, error) {
	h := sha256.New()
	for _, output := range spec.Outputs {
		if err := checkParents(dir, output); err != nil {
			return "", err
		}
		if err := hashPaths(h, dir, output, spec.Node); err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func hashPaths(h hash.Hash, dir, path string, node bool) error {
	return filepath.WalkDir(filepath.Join(dir, path), func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		if node && entry.IsDir() && nodeTransient(rel) {
			return fs.SkipDir
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		encodeHash(h, filepath.ToSlash(rel), info.Mode().Type(), info.Mode().Perm()&0o111)
		switch {
		case info.Mode().IsRegular():
			if node && nodeShim(rel) {
				data, err := os.ReadFile(name)
				if err != nil {
					return err
				}
				encodeHash(h, strings.ReplaceAll(string(data), dir, nodeWorkspaceToken))
				return nil
			}
			encodeHash(h, info.Size())
			return readHashFile(h, name)
		case entry.IsDir():
			return nil
		case info.Mode()&os.ModeSymlink != 0:
			link, err := os.Readlink(name)
			if err != nil {
				return err
			}
			if filepath.IsAbs(link) || !within(dir, filepath.Join(filepath.Dir(name), link)) {
				return fmt.Errorf("preparation path %s has a link outside %s", name, dir)
			}
			encodeHash(h, link)
			return nil
		default:
			return fmt.Errorf("unsupported preparation path %s", name)
		}
	})
}

func readHashFile(out io.Writer, name string) error {
	file, err := os.Open(name)
	if err != nil {
		return err
	}
	_, readErr := io.Copy(out, file)
	return errors.Join(readErr, file.Close())
}

func checkParents(root, path string) error {
	for dir := filepath.Dir(path); dir != "."; dir = filepath.Dir(dir) {
		info, err := os.Lstat(filepath.Join(root, dir))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("preparation output parent %s is not a directory", filepath.Join(root, dir))
		}
	}
	return nil
}
