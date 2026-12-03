package preview

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const facetPackage = "@flanksource/facet"
const clickyPackage = "@flanksource/clicky-ui"

var runtimeName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
var runtimeVersion = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.+_-]*$`)
var runtimeID = regexp.MustCompile(`^[a-f0-9]{8}-(?:[a-f0-9]{4}-){3}[a-f0-9]{12}$`)

type NamedRuntime struct {
	Name           string
	Version        string
	ID             string
	Build          BuildInfo
	Links          []RuntimeLink
	Packages       map[string]map[string]string
	Versions       map[string]string
	BrowserCatalog json.RawMessage
	leases         []string
}

type BuildInfo struct {
	BuiltAt *time.Time `json:"builtAt,omitempty"`
	Git     *BuildGit  `json:"git,omitempty"`
}

type BuildGit struct {
	Commit string `json:"commit,omitempty"`
	Dirty  bool   `json:"dirty"`
}

func (r *NamedRuntime) Label() string { return r.Name + "@" + r.Version }

func (r *NamedRuntime) Close() error {
	var err error
	for _, lease := range r.leases {
		err = errors.Join(err, os.Remove(lease))
	}
	r.leases = nil
	return err
}

func runtimeStore(cwd string) (string, error) {
	cache := os.Getenv("FACET_CACHE_DIR")
	if cache == "" {
		xdg := os.Getenv("XDG_CACHE_HOME")
		if xdg == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			xdg = filepath.Join(home, ".cache")
		}
		cache = filepath.Join(xdg, "facet")
	}
	if !filepath.IsAbs(cache) {
		cache = filepath.Join(cwd, cache)
	}
	store := filepath.Join(cache, "named-runtimes")
	canonical, err := filepath.EvalSymlinks(store)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	return canonical, err
}

// InstalledRuntime is the current build of an installed name@version.
type InstalledRuntime struct {
	Selector string        `json:"selector"`
	ID       string        `json:"-"`
	Build    BuildInfo     `json:"build"`
	Links    []RuntimeLink `json:"links,omitempty"`
}

// ListNamedRuntimes lists the installed runtime builds, most recently built first.
func ListNamedRuntimes(cwd string) ([]InstalledRuntime, error) {
	store, err := runtimeStore(cwd)
	if err != nil {
		return nil, err
	}
	dirs, err := os.ReadDir(store)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var builds []InstalledRuntime
	for _, dir := range dirs {
		if !dir.IsDir() || !runtimeName.MatchString(dir.Name()) {
			continue
		}
		entries, err := readRuntimeIndex(filepath.Join(store, dir.Name()))
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			build, library, err := readInstalledRuntime(filepath.Join(store, dir.Name(), entry.Version, entry.ID))
			if err != nil {
				return nil, err
			}
			if !library {
				builds = append(builds, build)
			}
		}
	}
	slices.SortFunc(builds, func(a, b InstalledRuntime) int {
		if order := b.Build.BuiltAt.Compare(*a.Build.BuiltAt); order != 0 {
			return order
		}
		return strings.Compare(a.Selector, b.Selector)
	})
	return builds, nil
}

// readInstalledRuntime reads an installed build, and whether it is a single
// library's runtime that only previews as part of the chain.
func readInstalledRuntime(dir string) (InstalledRuntime, bool, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return InstalledRuntime{}, false, fmt.Errorf("open installed Facet runtime: %w", err)
	}
	defer root.Close()
	manifest, err := readRuntimeManifest(root, dir)
	if err != nil {
		return InstalledRuntime{}, false, err
	}
	if manifest.BuiltAt == nil {
		return InstalledRuntime{}, false, fmt.Errorf("installed Facet runtime in %s has no build time", dir)
	}
	return InstalledRuntime{Selector: manifest.Name + "@" + manifest.Version, ID: manifest.ID, Build: manifest.BuildInfo, Links: manifest.Links}, manifest.isLibraryRuntime(), nil
}

type runtimeManifest struct {
	BuildInfo
	Schema          int
	Name, Version   string
	ID              string
	Links           []RuntimeLink
	BrowserPackages map[string]browserPackage
}

type browserPackage struct {
	Name, Version, Path string
	Direct              bool
}

// isLibraryRuntime reports a runtime that publishes one of Facet and Clicky UI
// alone: a part of a chain, not a runtime that previews on its own.
func (m runtimeManifest) isLibraryRuntime() bool {
	direct := map[string]bool{}
	for _, entry := range m.BrowserPackages {
		direct[entry.Name] = direct[entry.Name] || entry.Direct
	}
	return direct[facetPackage] != direct[clickyPackage]
}

func readRuntimeManifest(root *os.Root, dir string) (runtimeManifest, error) {
	var manifest runtimeManifest
	data, err := root.ReadFile("facet-runtime.json")
	if err != nil {
		return manifest, fmt.Errorf("read built Facet runtime in %s: %w", dir, err)
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, fmt.Errorf("decode Facet runtime in %s: %w", dir, err)
	}
	if manifest.Schema != 1 || !runtimeName.MatchString(manifest.Name) || !runtimeVersion.MatchString(manifest.Version) || !runtimeID.MatchString(manifest.ID) {
		return manifest, fmt.Errorf("invalid Facet runtime manifest in %s", dir)
	}
	if err := validateLinks(manifest.Links); err != nil {
		return manifest, fmt.Errorf("facet runtime %s@%s: %w", manifest.Name, manifest.Version, err)
	}
	return manifest, nil
}

// OpenNamedRuntime opens a runtime by name, name@version or folder; the bare
// ChainSelector is the chain the facet CLI renders with.
func OpenNamedRuntime(ctx context.Context, selector, cwd string) (*NamedRuntime, error) {
	if selector == ChainSelector {
		chain, err := ResolveRuntimeChain(ctx, cwd)
		if err != nil {
			return nil, err
		}
		return OpenRuntimeChain(chain)
	}
	store, err := runtimeStore(cwd)
	if err != nil {
		return nil, err
	}
	if selector == "." || selector == ".." || strings.ContainsAny(selector, `/\`) || filepath.IsAbs(selector) {
		return openRuntimeFolder(ctx, store, cwd, selector)
	}
	name, version, exact := strings.Cut(selector, "@")
	if !runtimeName.MatchString(name) || (exact && !runtimeVersion.MatchString(version)) {
		return nil, fmt.Errorf("invalid Facet runtime name or name@version %q", selector)
	}
	dir := filepath.Join(store, name)
	if err := checkRuntimeDirectory(dir); errors.Is(err, os.ErrNotExist) {
		return nil, runtimeMissing(selector)
	} else if err != nil {
		return nil, err
	}
	unlock, err := lockRuntime(ctx, dir)
	if err != nil {
		return nil, err
	}
	defer unlock()
	return openRuntimeVersion(dir, name, version, selector)
}

func runtimeMissing(selector string) error {
	return fmt.Errorf("facet runtime %s is not installed; run facet runtime build first", selector)
}

type runtimeIndexEntry struct {
	Version string
	ID      string
	BuiltAt time.Time
}

func readRuntimeIndex(dir string) ([]runtimeIndexEntry, error) {
	path := filepath.Join(dir, "index.json")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []runtimeIndexEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("read Facet runtime index %s: %w", path, err)
	}
	if entries == nil {
		return nil, fmt.Errorf("invalid Facet runtime index %s", path)
	}
	for _, entry := range entries {
		if !runtimeVersion.MatchString(entry.Version) || !runtimeID.MatchString(entry.ID) || entry.BuiltAt.IsZero() {
			return nil, fmt.Errorf("invalid Facet runtime index %s", path)
		}
	}
	return entries, nil
}

func openRuntimeVersion(dir, name, version, selector string) (*NamedRuntime, error) {
	entries, err := readRuntimeIndex(dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if version == "" || version == entry.Version {
			return loadRuntime(filepath.Join(dir, entry.Version, entry.ID), []string{name, entry.Version, entry.ID})
		}
	}
	return nil, runtimeMissing(selector)
}

func openRuntimeFolder(ctx context.Context, store, cwd, selector string) (*NamedRuntime, error) {
	root := selector
	if !filepath.IsAbs(root) {
		root = filepath.Join(cwd, root)
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("open Facet runtime folder %s: %w", selector, err)
	}
	rel, err := filepath.Rel(store, root)
	if err != nil {
		return loadRuntime(root, nil)
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) != 3 {
		return loadRuntime(root, nil)
	}
	name, version, id := parts[0], parts[1], parts[2]
	if !runtimeName.MatchString(name) || !runtimeVersion.MatchString(version) || !runtimeID.MatchString(id) {
		return loadRuntime(root, nil)
	}
	unlock, err := lockRuntime(ctx, filepath.Join(store, name))
	if err != nil {
		return nil, err
	}
	defer unlock()
	return loadRuntime(root, []string{name, version, id})
}

func checkRuntimeDirectory(path string) error {
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	if canonical != path {
		return fmt.Errorf("invalid Facet runtime directory %s", path)
	}
	return nil
}

func lockRuntime(ctx context.Context, dir string) (func(), error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	path := filepath.Join(dir, ".lock")
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			return func() { _ = file.Close(); _ = os.Remove(path) }, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting for Facet runtime lock %s: %w", path, ctx.Err())
		case <-ticker.C:
		}
	}
}

func loadRuntime(dir string, managed []string) (*NamedRuntime, error) {
	if err := checkRuntimeDirectory(dir); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	manifest, err := readRuntimeManifest(root, dir)
	if err != nil {
		return nil, err
	}
	runtime := &NamedRuntime{Name: manifest.Name, Version: manifest.Version, ID: manifest.ID, Build: manifest.BuildInfo, Links: manifest.Links, Packages: map[string]map[string]string{}, Versions: map[string]string{}}
	if err := checkLinkCheckouts(runtime.Links); err != nil {
		return nil, fmt.Errorf("facet runtime %s: %w", runtime.Label(), err)
	}
	if err := runtime.addBrowserPackages(root, dir, manifest.BrowserPackages, func(browserPackage) bool { return true }); err != nil {
		return nil, fmt.Errorf("facet runtime %s: %w", runtime.Label(), err)
	}
	if runtime.Versions[facetPackage] == "" || runtime.Versions[clickyPackage] == "" {
		return nil, fmt.Errorf("facet runtime %s is missing Facet or Clicky UI browser packages; rebuild it", runtime.Label())
	}
	if err := runtime.loadBrowserCatalog(root); err != nil {
		return nil, err
	}
	if len(managed) == 0 {
		return runtime, nil
	}
	if managed[0] != manifest.Name || managed[1] != manifest.Version || managed[2] != manifest.ID {
		return nil, fmt.Errorf("facet runtime manifest does not match its cache entry in %s", dir)
	}
	return runtime, runtime.createLease(root)
}

// addBrowserPackages validates and adds the browser packages of the runtime in
// dir that accept takes; a direct one sets its package's version.
func (r *NamedRuntime) addBrowserPackages(root *os.Root, dir string, entries map[string]browserPackage, accept func(browserPackage) bool) error {
	for key, entry := range entries {
		if key != entry.Name+"@"+entry.Version || !packageName.MatchString(entry.Name) || !fs.ValidPath(entry.Path) || entry.Path == "." || strings.Contains(entry.Path, `\`) {
			return fmt.Errorf("invalid browser package %s in %s", key, dir)
		}
		if !accept(entry) {
			continue
		}
		if err := validateRuntimePackage(root.FS(), entry.Name, entry.Version, entry.Path); err != nil {
			return err
		}
		path := filepath.Join(dir, filepath.FromSlash(entry.Path))
		if err := checkRuntimeDirectory(path); err != nil {
			return err
		}
		if r.Packages[entry.Name] == nil {
			r.Packages[entry.Name] = map[string]string{}
		}
		r.Packages[entry.Name][entry.Version] = path
		if entry.Direct {
			if _, exists := r.Versions[entry.Name]; exists {
				return fmt.Errorf("more than one direct version of %s", entry.Name)
			}
			r.Versions[entry.Name] = entry.Version
		}
	}
	return nil
}

func (r *NamedRuntime) loadBrowserCatalog(root *os.Root) error {
	data, err := root.ReadFile("runtime-layers.json")
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var layers struct {
		BrowserCatalog json.RawMessage
	}
	if err := json.Unmarshal(data, &layers); err != nil {
		return fmt.Errorf("decode Facet runtime %s layers: %w", r.Label(), err)
	}
	var catalog struct {
		Versions map[string]string
	}
	if err := json.Unmarshal(layers.BrowserCatalog, &catalog); err != nil || catalog.Versions == nil {
		return fmt.Errorf("facet runtime %s has an invalid browser export catalog", r.Label())
	}
	for name, version := range catalog.Versions {
		if _, ok := r.Packages[name][version]; !ok {
			return fmt.Errorf("facet runtime %s browser exports reference missing package %s@%s", r.Label(), name, version)
		}
		r.Versions[name] = version
	}
	r.BrowserCatalog = layers.BrowserCatalog
	return nil
}

func validateRuntimePackage(root fs.FS, name, version, directory string) error {
	data, err := fs.ReadFile(root, directory+"/package.json")
	if err != nil {
		return err
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return err
	}
	if version == "" || manifest.Name != name || manifest.Version != version {
		return fmt.Errorf("browser package %s@%s does not match its manifest", name, version)
	}
	if name != facetPackage && name != clickyPackage {
		return nil
	}
	for _, file := range []string{"importmap.json", "barrels.json"} {
		data, err := fs.ReadFile(root, directory+"/dist/runtime/"+file)
		if err != nil {
			return err
		}
		if !json.Valid(data) {
			return fmt.Errorf("browser package %s@%s has invalid %s", name, version, file)
		}
	}
	return nil
}

func (r *NamedRuntime) createLease(root *os.Root) error {
	if err := root.MkdirAll(".leases", 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Join(root.Name(), ".leases"), fmt.Sprintf("%d-", os.Getpid()))
	if err != nil {
		return err
	}
	r.leases = append(r.leases, file.Name())
	return file.Close()
}

func (c *Cache) pinnedMetadata(name string) (Metadata, error) {
	packages := c.Pinned.Packages[name]
	if len(packages) == 0 {
		return Metadata{}, fmt.Errorf("package %s is absent from Facet runtime %s; add the dependency and run facet runtime build", name, c.Pinned.Label())
	}
	result := Metadata{Versions: map[string]Manifest{}, Time: map[string]string{}, Tags: map[string]string{}}
	for version, path := range packages {
		data, err := os.ReadFile(filepath.Join(path, "package.json"))
		if err != nil {
			return Metadata{}, err
		}
		var manifest Manifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			return Metadata{}, err
		}
		result.Versions[version] = manifest
		result.Time[version] = "2020-01-01T00:00:00Z"
	}
	if version := c.Pinned.Versions[name]; version != "" {
		result.Tags["latest"] = version
	}
	return result, nil
}
