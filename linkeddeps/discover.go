package linkeddeps

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/utils"
)

// LinkedRepo is a git work tree outside the root that the root links to.
type LinkedRepo struct {
	// Root is the linked checkout's git root, absolute.
	Root string `json:"root"`
	// Rel is Root relative to the main root, slash-separated: "../clicky".
	Rel string `json:"rel"`
	// Rewrite is the content its snapshot carries for each Root-relative
	// manifest that names an absolute path (see Links.Rewrite).
	Rewrite map[string][]byte `json:"rewrite,omitempty"`
}

// NodeLink is a node_modules symlink of the root into a linked repo, which a
// fresh install does not reproduce.
type NodeLink struct {
	// Dir is the root-relative package directory holding node_modules ("." for the root).
	Dir string `json:"dir"`
	// Package is the package name: "@flanksource/clicky-ui".
	Package string `json:"package"`
	// Target is the link's target relative to the main root: "../clicky-ui/packages/ui".
	Target string `json:"target"`
}

// Links are the sibling checkouts a git root links to.
type Links struct {
	Repos []LinkedRepo `json:"repos,omitempty"`
	Node  []NodeLink   `json:"node,omitempty"`
	// Include are root-relative files that wire the links but that the
	// working-tree snapshot leaves out, being ignored or untracked: go.work.
	Include []string `json:"include,omitempty"`
	// Rewrite is the content the snapshot carries, in place of the working
	// tree's, for each root-relative manifest that names an absolute path: the
	// paths relative instead, so they resolve on a runner.
	Rewrite map[string][]byte `json:"rewrite,omitempty"`
}

// Empty reports whether nothing links outside the root.
func (l Links) Empty() bool { return len(l.Repos) == 0 }

// goWorkFiles are the root files that make the go command use the links.
var goWorkFiles = []string{"go.work", "go.work.sum"}

// DiscoverOptions shape what Discover treats as a link.
type DiscoverOptions struct {
	// GoWorkOff is set when the go command runs with GOWORK=off: the root's
	// go.work wires nothing, so it is neither included, rewritten nor followed.
	GoWorkOff bool
}

// Discover finds the checkouts gitRoot's working tree links to: its root
// go.work, its go.mod replaces, its package.json and pnpm-lock.yaml refs
// (followed into each linked repo's own), and its node_modules symlinks into
// git work trees. Each linked repo must be a git work tree under gitRoot's
// parent, so it keeps its path relative to the root on a runner whose root is
// renamed; anything else is an error naming the reference.
func Discover(gitRoot string, opts DiscoverOptions) (Links, error) {
	root, err := filepath.Abs(gitRoot)
	if err == nil {
		root, err = filepath.EvalSymlinks(root)
	}
	if err != nil {
		return Links{}, fmt.Errorf("linked dependencies of %s: %w", gitRoot, err)
	}
	d := discovery{root: root, parent: filepath.Dir(root), goWorkOff: opts.GoWorkOff, repos: map[string]LinkedRepo{}, rewrites: map[string]map[string][]byte{}}
	if err := d.scanRoot(); err != nil {
		return Links{}, err
	}
	for i := 0; i < len(d.queue); i++ {
		if err := d.scanLinkedRepo(d.queue[i]); err != nil {
			return Links{}, err
		}
	}
	for _, repo := range d.repos {
		repo.Rewrite = d.rewrites[repo.Root]
		d.links.Repos = append(d.links.Repos, repo)
	}
	d.links.Rewrite = d.rewrites[root]
	slices.SortFunc(d.links.Repos, func(a, b LinkedRepo) int { return strings.Compare(a.Rel, b.Rel) })
	slices.SortFunc(d.links.Node, func(a, b NodeLink) int {
		return strings.Compare(a.Dir+"\x00"+a.Package, b.Dir+"\x00"+b.Package)
	})
	return d.links, nil
}

type discovery struct {
	root, parent string
	goWorkOff    bool
	repos        map[string]LinkedRepo
	queue        []string
	links        Links
	// rewrites holds each repo root's rewritten manifests by relative path.
	rewrites map[string]map[string][]byte
}

func (d *discovery) scanRoot() error {
	files, err := listFiles(d.root)
	if err != nil {
		return err
	}
	if d.goWorkOff {
		files = slices.DeleteFunc(files, func(rel string) bool { return slices.Contains(goWorkFiles, rel) })
		return d.scanRootFiles(files)
	}
	tracked, err := trackedFiles(d.root, goWorkFiles)
	if err != nil {
		return err
	}
	for _, name := range goWorkFiles {
		if _, err := os.Stat(filepath.Join(d.root, name)); err == nil && !slices.Contains(tracked, name) {
			d.links.Include = append(d.links.Include, name)
		}
	}
	if slices.Contains(d.links.Include, "go.work") {
		files = append(files, "go.work")
	}
	return d.scanRootFiles(files)
}

func (d *discovery) scanRootFiles(files []string) error {
	for _, rel := range files {
		if err := d.scanManifest(d.root, rel, true); err != nil {
			return err
		}
		if filepath.Base(rel) == "package.json" {
			if err := d.scanNodeModules(filepath.Dir(rel)); err != nil {
				return err
			}
		}
	}
	return nil
}

// scanLinkedRepo follows a linked repo's own node refs: pnpm resolves them on
// install, so the repos they name must reach the runner too. Its go.mod
// replaces are rewritten but not followed: only the root's go.work names the
// modules a build uses.
func (d *discovery) scanLinkedRepo(repoRoot string) error {
	files, err := listFiles(repoRoot)
	if err != nil {
		return err
	}
	for _, rel := range files {
		base := filepath.Base(rel)
		if base != "package.json" && base != "pnpm-lock.yaml" && base != "go.mod" {
			continue
		}
		if err := d.scanManifest(repoRoot, rel, base != "go.mod"); err != nil {
			return err
		}
	}
	return nil
}

// scanManifest records the manifest's rewrite, if it names absolute paths,
// and, when follow is set, the linked repos its refs leave repoRoot for.
func (d *discovery) scanManifest(repoRoot, rel string, follow bool) error {
	if !IsManifest(rel) || inFixtureDir(rel) {
		return nil
	}
	blob, err := os.ReadFile(filepath.Join(repoRoot, rel))
	if errors.Is(err, fs.ErrNotExist) {
		return nil // listed but deleted in the working tree
	} else if err != nil {
		return err
	}
	rewritten, err := rewriteAbsolute(repoRoot, rel, blob)
	if err != nil {
		return err
	}
	if rewritten != nil {
		if d.rewrites[repoRoot] == nil {
			d.rewrites[repoRoot] = map[string][]byte{}
		}
		d.rewrites[repoRoot][filepath.ToSlash(rel)] = rewritten
	}
	if !follow {
		return nil
	}
	refs, err := ParseManifest(repoRoot, rel, blob)
	if err != nil {
		return err
	}
	for _, ref := range refs {
		if _, err := d.addRepo(ref, repoRoot); err != nil {
			return err
		}
	}
	return nil
}

// scanNodeModules records dir's node_modules symlinks into git work trees
// outside the root. Links into a package store (any path through a
// node_modules directory) are the package manager's and are skipped.
func (d *discovery) scanNodeModules(dir string) error {
	modules := filepath.Join(d.root, dir, "node_modules")
	entries, err := os.ReadDir(modules)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	for _, entry := range entries {
		names := []string{entry.Name()}
		if strings.HasPrefix(entry.Name(), "@") && entry.IsDir() {
			scoped, err := os.ReadDir(filepath.Join(modules, entry.Name()))
			if err != nil {
				return err
			}
			names = names[:0]
			for _, s := range scoped {
				names = append(names, entry.Name()+"/"+s.Name())
			}
		}
		for _, name := range names {
			if err := d.scanNodeLink(dir, modules, name); err != nil {
				return err
			}
		}
	}
	return nil
}

func (d *discovery) scanNodeLink(dir, modules, name string) error {
	link := filepath.Join(modules, filepath.FromSlash(name))
	if info, err := os.Lstat(link); err != nil || info.Mode()&fs.ModeSymlink == 0 {
		return err
	}
	target, err := filepath.EvalSymlinks(link)
	if err != nil || utils.IsWithin(target, d.root) || throughNodeModules(target) || utils.FindGitRoot(target) == "" {
		return nil // dangling, in-repo, store or plain-directory links are the install's
	}
	ref := Ref{File: filepath.ToSlash(filepath.Join(dir, "node_modules", name)), Kind: KindNodeSymlink, Name: name, Target: target, Resolved: target}
	if _, err := d.addRepo(ref, d.root); err != nil {
		return err
	}
	rel, err := filepath.Rel(d.root, target)
	if err != nil {
		return err
	}
	d.links.Node = append(d.links.Node, NodeLink{Dir: filepath.ToSlash(dir), Package: name, Target: filepath.ToSlash(rel)})
	return nil
}

// inFixtureDir reports a manifest under testdata/ or vendor/: test inputs and
// vendored copies, never a build's own wiring.
func inFixtureDir(rel string) bool {
	segments := strings.Split(filepath.ToSlash(rel), "/")
	return slices.Contains(segments, "testdata") || slices.Contains(segments, "vendor")
}

func throughNodeModules(path string) bool {
	return slices.Contains(strings.Split(filepath.ToSlash(path), "/"), "node_modules")
}

// addRepo records the git work tree ref resolves into, refusing one that is
// missing, not in a git work tree, or not under the root's parent. A ref back
// into the root itself (a linked repo naming it) is not a link.
func (d *discovery) addRepo(ref Ref, from string) (LinkedRepo, error) {
	where := fmt.Sprintf("%s %q in %s", ref.Kind, ref.Target, filepath.Join(from, ref.File))
	resolved, err := filepath.EvalSymlinks(ref.Resolved)
	if err != nil {
		return LinkedRepo{}, fmt.Errorf("%s: link target %s: %w", where, ref.Resolved, err)
	}
	repoRoot := utils.FindGitRoot(resolved)
	switch {
	case repoRoot == "":
		return LinkedRepo{}, fmt.Errorf("%s: link target %s is not in a git work tree", where, resolved)
	case repoRoot == d.root:
		return LinkedRepo{}, nil
	case !utils.IsWithin(repoRoot, d.parent) || repoRoot == d.parent || utils.IsWithin(d.root, repoRoot):
		return LinkedRepo{}, fmt.Errorf("%s: linked checkout %s must sit beside %s, under %s", where, repoRoot, d.root, d.parent)
	}
	if repo, ok := d.repos[repoRoot]; ok {
		return repo, nil
	}
	rel, err := filepath.Rel(d.root, repoRoot)
	if err != nil {
		return LinkedRepo{}, err
	}
	repo := LinkedRepo{Root: repoRoot, Rel: filepath.ToSlash(rel)}
	d.repos[repoRoot] = repo
	d.queue = append(d.queue, repoRoot)
	return repo, nil
}

// listFiles lists dir's tracked and unignored files, root-relative.
func listFiles(dir string) ([]string, error) {
	out, err := git(dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	return splitNul(out), nil
}

func trackedFiles(dir string, names []string) ([]string, error) {
	out, err := git(dir, append([]string{"ls-files", "-z", "--"}, names...)...)
	if err != nil {
		return nil, err
	}
	return splitNul(out), nil
}

func splitNul(out string) []string {
	var files []string
	for _, f := range strings.Split(out, "\x00") {
		if f != "" {
			files = append(files, filepath.FromSlash(f))
		}
	}
	return files
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s in %s: %w: %s", strings.Join(args, " "), dir, err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}
