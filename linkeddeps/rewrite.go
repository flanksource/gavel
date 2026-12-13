package linkeddeps

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"
	"gopkg.in/yaml.v3"
)

// rewriteAbsolute returns the manifest at rel (relative to gitRoot) with each
// absolute local path it names replaced by that path relative to where it
// resolves from, so it resolves on a runner where the checkouts keep their
// relative layout. It returns nil when the manifest names no absolute path.
func rewriteAbsolute(gitRoot, rel string, blob []byte) ([]byte, error) {
	dir := filepath.Join(gitRoot, filepath.Dir(rel))
	switch filepath.Base(rel) {
	case "go.mod":
		f, err := modfile.Parse(rel, blob, nil)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", rel, err)
		}
		return rewriteTokens(blob, dir, replacePaths(f.Replace))
	case "go.work":
		f, err := modfile.ParseWork(rel, blob, nil)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", rel, err)
		}
		paths := replacePaths(f.Replace)
		for _, u := range f.Use {
			paths = append(paths, u.Path)
		}
		return rewriteTokens(blob, dir, paths)
	case "package.json":
		return rewritePackageJSON(rel, blob, dir)
	case "pnpm-lock.yaml":
		return rewritePnpmLock(rel, blob, dir)
	}
	return nil, nil
}

func replacePaths(replaces []*modfile.Replace) []string {
	var paths []string
	for _, r := range replaces {
		if IsLocalReplaceTarget(r.New.Path) {
			paths = append(paths, r.New.Path)
		}
	}
	return paths
}

// relativeTo is abs relative to base, with the ./ prefix go.mod and
// package.json need to read it as a path. base is symlink-resolved, so abs
// is too when it exists; a missing target keeps its cleaned spelling.
func relativeTo(base, abs string) (string, error) {
	target := filepath.Clean(abs)
	if resolved, err := filepath.EvalSymlinks(target); err == nil {
		target = resolved
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return "", err
	}
	rel = filepath.ToSlash(rel)
	if rel != "." && rel != ".." && !strings.HasPrefix(rel, "../") {
		rel = "./" + rel
	}
	return rel, nil
}

// rewriteTokens replaces each absolute path in paths where it stands as a
// whole token: bounded by whitespace, quotes or the ends of blob.
func rewriteTokens(blob []byte, base string, paths []string) ([]byte, error) {
	out, changed := blob, false
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			continue
		}
		rel, err := relativeTo(base, p)
		if err != nil {
			return nil, err
		}
		out, changed = replaceToken(out, p, rel), true
	}
	if !changed {
		return nil, nil
	}
	return out, nil
}

func replaceToken(blob []byte, old, replacement string) []byte {
	var out bytes.Buffer
	for rest := blob; ; {
		i := bytes.Index(rest, []byte(old))
		if i < 0 {
			out.Write(rest)
			return out.Bytes()
		}
		end := i + len(old)
		if tokenBoundary(rest, i-1) && tokenBoundary(rest, end) {
			out.Write(rest[:i])
			out.WriteString(replacement)
		} else {
			out.Write(rest[:end])
		}
		rest = rest[end:]
	}
}

func tokenBoundary(blob []byte, i int) bool {
	return i < 0 || i >= len(blob) || strings.ContainsRune(" \t\r\n\"'`", rune(blob[i]))
}

func rewritePackageJSON(rel string, blob []byte, dir string) ([]byte, error) {
	var pkg pkgJSON
	if err := json.Unmarshal(blob, &pkg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", rel, err)
	}
	out, changed := blob, false
	for _, deps := range []map[string]string{pkg.Dependencies, pkg.DevDependencies, pkg.PeerDependencies, pkg.OptionalDependencies} {
		for _, raw := range deps {
			_, p, ok := ClassifyPkgDep(raw)
			if !ok || !filepath.IsAbs(p) {
				continue
			}
			rel, err := relativeTo(dir, p)
			if err != nil {
				return nil, err
			}
			replacement := strings.TrimSuffix(raw, p) + rel
			out, changed = bytes.ReplaceAll(out, []byte(`"`+raw+`"`), []byte(`"`+replacement+`"`)), true
		}
	}
	if !changed {
		return nil, nil
	}
	return out, nil
}

// rewritePnpmLock rewrites absolute file:/link:/portal: refs against the base
// each one resolves from: importer-relative or lockfile-relative.
func rewritePnpmLock(rel string, blob []byte, lockDir string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(blob, &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", rel, err)
	}
	var walkErr error
	changed := false
	walkPnpmLockNode(&doc, nil, func(node *yaml.Node, path []string) {
		kind, _, refPath, ok := classifyPnpmLockRef(node.Value)
		if !ok || !filepath.IsAbs(refPath) || walkErr != nil {
			return
		}
		relPath, err := relativeTo(pnpmLockRefBaseDir(lockDir, kind, path), refPath)
		if err != nil {
			walkErr = err
			return
		}
		node.Value, changed = strings.Replace(node.Value, refPath, relPath, 1), true
	})
	if walkErr != nil || !changed {
		return nil, walkErr
	}
	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := encoder.Encode(&doc); err != nil {
		return nil, fmt.Errorf("write %s: %w", rel, err)
	}
	return out.Bytes(), encoder.Close()
}
