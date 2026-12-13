// Package linkeddeps finds local dependency references that leave a git work
// tree: go.mod/go.work replace and use directives, package.json file:/link:/
// portal: refs and their pnpm-lock.yaml entries, and node_modules symlinks
// into sibling checkouts.
package linkeddeps

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/utils"
	"golang.org/x/mod/modfile"
	"gopkg.in/yaml.v3"
)

// Kind names the manifest construct a Ref came from.
type Kind string

const (
	KindGoModReplace   Kind = "go.mod replace"
	KindGoWorkUse      Kind = "go.work use"
	KindPkgJSONFile    Kind = "package.json file:"
	KindPkgJSONLink    Kind = "package.json link:"
	KindPkgJSONPortal  Kind = "package.json portal:"
	KindPkgJSONRelPath Kind = "package.json relative path"
	KindPnpmLockFile   Kind = "pnpm-lock.yaml file:"
	KindPnpmLockLink   Kind = "pnpm-lock.yaml link:"
	KindPnpmLockPortal Kind = "pnpm-lock.yaml portal:"
	KindNodeSymlink    Kind = "node_modules symlink"
)

// Ref is one local dependency reference whose target leaves the git root.
type Ref struct {
	File       string // path relative to git root, e.g. "services/api/go.mod"
	Kind       Kind   // what produced the reference
	Name       string // module or dep name
	Target     string // raw right-hand side as written by the user
	Resolved   string // absolutized target
	OldVersion string // go.mod replace Old.Version, "" when unpinned; only set for KindGoModReplace
}

// RefKey identifies a Ref regardless of the manifest file it was read from.
type RefKey struct {
	Kind     Kind
	Name     string
	Target   string
	Resolved string
}

func (r Ref) Key() RefKey {
	return RefKey{Kind: r.Kind, Name: r.Name, Target: r.Target, Resolved: r.Resolved}
}

// IsManifest reports whether path is a manifest ParseManifest reads.
func IsManifest(path string) bool {
	switch filepath.Base(path) {
	case "go.mod", "go.work", "package.json", "pnpm-lock.yaml":
		return true
	default:
		return false
	}
}

// ParseManifest returns the local dependency references in blob, the content
// of the manifest at rel (relative to gitRoot), whose targets leave gitRoot.
// A file that is not a manifest yields nothing.
func ParseManifest(gitRoot, rel string, blob []byte) ([]Ref, error) {
	refs, err := parseLocalRefs(gitRoot, rel, blob)
	return slices.DeleteFunc(refs, func(ref Ref) bool { return utils.IsWithin(ref.Resolved, gitRoot) }), err
}

// parseLocalRefs returns every local filesystem reference in the manifest,
// inside gitRoot or not.
func parseLocalRefs(gitRoot, rel string, blob []byte) ([]Ref, error) {
	switch filepath.Base(rel) {
	case "go.mod":
		return parseGoMod(gitRoot, rel, blob)
	case "go.work":
		return parseGoWork(gitRoot, rel, blob)
	case "package.json":
		return parsePackageJSON(gitRoot, rel, blob)
	case "pnpm-lock.yaml":
		return parsePnpmLock(gitRoot, rel, blob)
	default:
		return nil, nil
	}
}

func parseGoMod(gitRoot, rel string, blob []byte) ([]Ref, error) {
	f, err := modfile.Parse(rel, blob, nil)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", rel, err)
	}
	manifestDir := filepath.Join(gitRoot, filepath.Dir(rel))
	var out []Ref
	for _, r := range f.Replace {
		if !IsLocalReplaceTarget(r.New.Path) {
			continue
		}
		resolved := ResolveFrom(manifestDir, r.New.Path)
		out = append(out, Ref{File: rel, Kind: KindGoModReplace, Name: r.Old.Path, Target: r.New.Path, Resolved: resolved, OldVersion: r.Old.Version})
	}
	return out, nil
}

func parseGoWork(gitRoot, rel string, blob []byte) ([]Ref, error) {
	f, err := modfile.ParseWork(rel, blob, nil)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", rel, err)
	}
	manifestDir := filepath.Join(gitRoot, filepath.Dir(rel))
	var out []Ref
	for _, u := range f.Use {
		resolved := ResolveFrom(manifestDir, u.Path)
		out = append(out, Ref{File: rel, Kind: KindGoWorkUse, Name: u.Path, Target: u.Path, Resolved: resolved})
	}
	for _, r := range f.Replace {
		if !IsLocalReplaceTarget(r.New.Path) {
			continue
		}
		resolved := ResolveFrom(manifestDir, r.New.Path)
		out = append(out, Ref{File: rel, Kind: KindGoModReplace, Name: r.Old.Path, Target: r.New.Path, Resolved: resolved})
	}
	return out, nil
}

// IsLocalReplaceTarget reports whether a go.mod replace right-hand side is a
// filesystem path rather than a module@version pair.
func IsLocalReplaceTarget(target string) bool {
	if target == "" {
		return false
	}
	return strings.HasPrefix(target, ".") || strings.HasPrefix(target, "/") || filepath.IsAbs(target)
}

type pkgJSON struct {
	Dependencies         map[string]string `json:"dependencies"`
	DevDependencies      map[string]string `json:"devDependencies"`
	PeerDependencies     map[string]string `json:"peerDependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
}

func parsePackageJSON(gitRoot, rel string, blob []byte) ([]Ref, error) {
	var pkg pkgJSON
	if err := json.Unmarshal(blob, &pkg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", rel, err)
	}
	manifestDir := filepath.Join(gitRoot, filepath.Dir(rel))
	var out []Ref
	for _, deps := range []map[string]string{pkg.Dependencies, pkg.DevDependencies, pkg.PeerDependencies, pkg.OptionalDependencies} {
		for name, raw := range deps {
			kind, path, ok := ClassifyPkgDep(raw)
			if !ok {
				continue
			}
			resolved := ResolveFrom(manifestDir, path)
			out = append(out, Ref{File: rel, Kind: kind, Name: name, Target: raw, Resolved: resolved})
		}
	}
	return out, nil
}

// ClassifyPkgDep returns the kind of local reference and the path portion if
// raw is a local filesystem reference; the boolean is false for anything else
// (semver, git+ssh, workspace:*, etc.).
func ClassifyPkgDep(raw string) (Kind, string, bool) {
	switch {
	case strings.HasPrefix(raw, "file:"):
		return KindPkgJSONFile, strings.TrimPrefix(raw, "file:"), true
	case strings.HasPrefix(raw, "link:"):
		return KindPkgJSONLink, strings.TrimPrefix(raw, "link:"), true
	case strings.HasPrefix(raw, "portal:"):
		return KindPkgJSONPortal, strings.TrimPrefix(raw, "portal:"), true
	case strings.HasPrefix(raw, "./") || strings.HasPrefix(raw, "../"):
		return KindPkgJSONRelPath, raw, true
	case filepath.IsAbs(raw):
		return KindPkgJSONRelPath, raw, true
	}
	return "", "", false
}

func parsePnpmLock(gitRoot, rel string, blob []byte) ([]Ref, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(blob, &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", rel, err)
	}
	lockDir := filepath.Join(gitRoot, filepath.Dir(rel))
	seen := map[RefKey]struct{}{}
	var out []Ref
	walkPnpmLockNode(&doc, nil, func(node *yaml.Node, path []string) {
		raw := node.Value
		kind, target, refPath, ok := classifyPnpmLockRef(raw)
		if !ok {
			return
		}
		resolved := ResolveFrom(pnpmLockRefBaseDir(lockDir, kind, path), refPath)
		ref := Ref{File: rel, Kind: kind, Name: pnpmLockRefName(raw, path), Target: target, Resolved: resolved}
		if _, ok := seen[ref.Key()]; ok {
			return
		}
		seen[ref.Key()] = struct{}{}
		out = append(out, ref)
	})
	return out, nil
}

// pnpmLockRefBaseDir returns the directory a pnpm-lock reference resolves
// against. Verified against pnpm 10 output: within `importers.<dir>` the
// `specifier` is copied verbatim from that package.json and `link:`/`portal:`
// versions stay importer-relative, while `file:` versions are rewritten
// relative to the lockfile because they double as keys into the global
// `packages` map. Everything outside `importers` — `packages`/`snapshots` keys
// and `resolution.directory` — is lockfile-relative.
func pnpmLockRefBaseDir(lockDir string, kind Kind, path []string) string {
	importerDir, ok := pnpmLockImporterDir(path)
	if !ok {
		return lockDir
	}
	if kind == KindPnpmLockFile && path[len(path)-1] == "version" {
		return lockDir
	}
	return filepath.Join(lockDir, importerDir)
}

// pnpmLockImporterDir reports the importer directory owning a `specifier` or
// `version` scalar, e.g. ["importers", "apps/web", "dependencies", "x",
// "version"] yields "apps/web".
func pnpmLockImporterDir(path []string) (string, bool) {
	if len(path) < 3 || path[0] != "importers" {
		return "", false
	}
	switch path[len(path)-1] {
	case "specifier", "version":
		return path[1], true
	}
	return "", false
}

func walkPnpmLockNode(node *yaml.Node, path []string, visit func(node *yaml.Node, path []string)) {
	if node == nil {
		return
	}
	switch node.Kind {
	case yaml.DocumentNode:
		for _, child := range node.Content {
			walkPnpmLockNode(child, path, visit)
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			key := node.Content[i]
			visit(key, path)
			walkPnpmLockNode(node.Content[i+1], appendPathSegment(path, key.Value), visit)
		}
	case yaml.SequenceNode:
		for i, child := range node.Content {
			walkPnpmLockNode(child, appendPathSegment(path, fmt.Sprintf("[%d]", i)), visit)
		}
	case yaml.ScalarNode:
		visit(node, path)
	}
}

func appendPathSegment(path []string, segment string) []string {
	next := make([]string, 0, len(path)+1)
	next = append(next, path...)
	return append(next, segment)
}

func classifyPnpmLockRef(raw string) (Kind, string, string, bool) {
	schemes := []struct {
		prefix string
		kind   Kind
	}{
		{prefix: "file:", kind: KindPnpmLockFile},
		{prefix: "link:", kind: KindPnpmLockLink},
		{prefix: "portal:", kind: KindPnpmLockPortal},
	}
	for _, scheme := range schemes {
		offset := 0
		for {
			idx := strings.Index(raw[offset:], scheme.prefix)
			if idx < 0 {
				break
			}
			idx += offset
			if idx != 0 && raw[idx-1] != '@' {
				offset = idx + len(scheme.prefix)
				continue
			}
			refPath := trimPnpmLockRefPath(raw[idx+len(scheme.prefix):])
			if refPath == "" {
				offset = idx + len(scheme.prefix)
				continue
			}
			return scheme.kind, scheme.prefix + refPath, refPath, true
		}
	}
	return "", "", "", false
}

func trimPnpmLockRefPath(path string) string {
	path = strings.TrimSpace(path)
	cut := len(path)
	for _, marker := range []string{"(", ")"} {
		if i := strings.Index(path, marker); i >= 0 && i < cut {
			cut = i
		}
	}
	return strings.TrimSpace(path[:cut])
}

func pnpmLockRefName(raw string, path []string) string {
	if len(path) >= 2 {
		switch path[len(path)-1] {
		case "specifier", "version":
			return path[len(path)-2]
		}
	}
	for _, marker := range []string{"@file:", "@link:", "@portal:"} {
		if idx := strings.Index(raw, marker); idx > 0 {
			if name := strings.TrimPrefix(raw[:idx], "/"); name != "" {
				return name
			}
		}
	}
	if len(path) > 0 {
		return path[len(path)-1]
	}
	return raw
}

// ResolveFrom absolutizes target against manifestDir.
func ResolveFrom(manifestDir, target string) string {
	if filepath.IsAbs(target) {
		return filepath.Clean(target)
	}
	return filepath.Clean(filepath.Join(manifestDir, target))
}
