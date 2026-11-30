// Package pageruntime hosts the clicky-ui page runtime on a loopback origin:
// the frame bootstrap, service worker and package registry a PageFrame embeds.
// `gavel edit` previews and the test UI's runtime forms and page exports share it.
package pageruntime

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/flanksource/gavel/editor/preview"
)

// Managed are the libraries every stock runtime frame loads, at the versions
// a profile pins when no named runtime supplies them.
// Facet 0.1.80 is the first release declaring its clicky-ui peer, which Resolve requires.
var Managed = map[string]string{"@flanksource/facet": "0.1.80", "@flanksource/clicky-ui": "^0.3.57"}

// Options configure the runtime hosts a process starts.
type Options struct {
	// HostOrigin is the origin of the page embedding the frame (a profile embedder).
	HostOrigin string
	// SameOrigin embeds the frame from a page the runtime serves itself (Routes),
	// the page-runtime's same-origin-local mode; HostOrigin must then be empty.
	SameOrigin bool
	// CacheRoot holds the npm package cache under page-runtime/.
	CacheRoot string
	// Directory resolves named runtime folders and the runtime store.
	Directory string
	// Local serves these packages from local checkouts (`gavel edit --dev`).
	Local map[string]string
	// Assets are the page-runtime static files (bootstrap.html, sw.js, boot.js…).
	Assets fs.FS
	// Sources serves GET /sources/{id}/{path...} for frames' source providers.
	Sources http.Handler
	// Routes are extra handlers on the runtime origin, by ServeMux pattern.
	Routes map[string]http.Handler
}

func (o Options) embedder(origin string) (string, error) {
	switch {
	case o.SameOrigin && o.HostOrigin != "":
		return "", fmt.Errorf("page runtime: SameOrigin and HostOrigin %s are exclusive", o.HostOrigin)
	case o.SameOrigin:
		return origin, nil
	case o.HostOrigin == "":
		return "", fmt.Errorf("page runtime: HostOrigin is required unless SameOrigin")
	}
	return o.HostOrigin, nil
}

// Host is one running runtime origin with its package profile.
type Host struct {
	Origin string
	Cache  *preview.Cache
	close  func() error
}

// Start serves a runtime origin for selector: a named Facet runtime (name,
// name@version or folder, see preview.OpenNamedRuntime), or "" for the stock
// runtime resolving packages from npm.
func Start(ctx context.Context, opts Options, selector string) (*Host, error) {
	if opts.Assets == nil {
		return nil, fmt.Errorf("page runtime: static assets are not configured")
	}
	cache := &preview.Cache{Root: filepath.Join(opts.CacheRoot, "page-runtime"), Local: opts.Local}
	if selector != "" {
		runtime, err := preview.OpenNamedRuntime(ctx, selector, opts.Directory)
		if err != nil {
			return nil, err
		}
		cache.Pinned = runtime
	} else if err := freezeLocal(ctx, cache); err != nil {
		return nil, err
	}
	host, err := serve(opts, cache)
	if cache.Pinned != nil {
		if err != nil {
			return nil, errors.Join(err, cache.Pinned.Close())
		}
		stop := host.close
		host.close = func() error { return errors.Join(stop(), cache.Pinned.Close()) }
	}
	return host, err
}

func freezeLocal(ctx context.Context, cache *preview.Cache) error {
	if len(cache.Local) == 0 {
		return nil
	}
	frozen := map[string]string{}
	for name := range cache.Local {
		root, err := cache.Package(ctx, name, "latest")
		if err != nil {
			return err
		}
		frozen[name] = root
	}
	cache.Local, cache.LocalFrozen = frozen, true
	return nil
}

// Close stops the origin and releases a named runtime's lease.
func (h *Host) Close() error { return h.close() }

// Runtime is the pinned named runtime's label, or "" for the stock runtime.
func (h *Host) Runtime() string {
	if h.Cache.Pinned == nil {
		return ""
	}
	return h.Cache.Pinned.Label()
}

func (h *Host) profile(embedder string) map[string]any {
	managed := map[string]string{}
	for name, version := range Managed {
		managed[name] = version
	}
	policy := map[string]any{"dependencies": "any"}
	if runtime := h.Cache.Pinned; runtime != nil {
		for name := range managed {
			managed[name] = runtime.Versions[name]
		}
		allowed := make([]string, 0, len(runtime.Packages))
		for name := range runtime.Packages {
			allowed = append(allowed, name)
		}
		sort.Strings(allowed)
		policy = map[string]any{"dependencies": "strict", "allow": allowed}
	}
	profile := map[string]any{
		"runtimeDomain": "127.0.0.1", "embedders": []string{embedder},
		"packageOrigin": h.Origin + "/packages", "registry": h.Origin + "/registry",
		"managed": managed, "policy": policy, "minReleaseAgeDays": 0,
		"network": map[string]any{"allow": []string{"https://fonts.googleapis.com/*", "https://fonts.gstatic.com/*"}},
		"csp":     map[string]any{"wasm": true, "add": map[string][]string{"style-src": {"https://fonts.googleapis.com"}, "font-src": {"'self'", "data:", "https://fonts.gstatic.com"}}},
		"links":   "deny", "sources": []string{"host"}, "readinessTimeoutMs": 30000,
	}
	if runtime := h.Cache.Pinned; runtime != nil && len(runtime.BrowserCatalog) > 0 {
		profile["runtimeExports"] = true
	}
	return profile
}

func serve(opts Options, cache *preview.Cache) (*Host, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	host := &Host{Origin: "http://" + listener.Addr().String(), Cache: cache}
	embedder, err := opts.embedder(host.Origin)
	if err != nil {
		return nil, errors.Join(err, listener.Close())
	}
	mux := host.mux(opts, embedder)
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != listener.Addr().String() {
			http.Error(w, "invalid runtime host", http.StatusForbidden)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", embedder)
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})}
	go func() { _ = server.Serve(listener) }()
	host.close = func() error {
		// The listener is already bound even if Serve has yet to register it.
		err := server.Close()
		if closeErr := listener.Close(); !errors.Is(closeErr, net.ErrClosed) {
			err = errors.Join(err, closeErr)
		}
		return err
	}
	return host, nil
}

func (h *Host) mux(opts Options, embedder string) *http.ServeMux {
	profile := h.profile(embedder)
	mux := http.NewServeMux()
	if runtime := h.Cache.Pinned; runtime != nil && len(runtime.BrowserCatalog) > 0 {
		mux.HandleFunc("GET /runtime-exports.json", func(w http.ResponseWriter, r *http.Request) {
			respond(w, runtime.BrowserCatalog, nil)
		})
	}
	mux.HandleFunc("GET /profile.json", func(w http.ResponseWriter, r *http.Request) { respond(w, profile, nil) })
	if opts.Sources != nil {
		mux.Handle("GET /sources/{id}/{path...}", opts.Sources)
	}
	for pattern, handler := range opts.Routes {
		mux.Handle(pattern, handler)
	}
	mux.HandleFunc("GET /registry/{name...}", func(w http.ResponseWriter, r *http.Request) {
		metadata, err := h.Cache.Metadata(r.Context(), preview.MetadataRequest{Name: r.PathValue("name")})
		respond(w, metadata, err)
	})
	mux.HandleFunc("GET /packages/{path...}", h.servePackage)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) { serveAsset(w, r, opts.Assets) })
	return mux
}

func serveAsset(w http.ResponseWriter, r *http.Request, assets fs.FS) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if strings.HasPrefix(name, "frame/") {
		name = "bootstrap.html"
	}
	if !fs.ValidPath(name) || strings.Contains(name, "/") {
		http.NotFound(w, r)
		return
	}
	if name == "sw.js" {
		w.Header().Set("Service-Worker-Allowed", "/frame/")
	}
	r.URL.Path = "/" + name
	http.FileServerFS(assets).ServeHTTP(w, r)
}

func (h *Host) servePackage(w http.ResponseWriter, r *http.Request) {
	identity, name, err := splitPackagePath(r.PathValue("path"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	versionAt := strings.LastIndex(identity, "@")
	if versionAt <= 0 {
		http.Error(w, "package requires exact version", http.StatusBadRequest)
		return
	}
	root, err := h.Cache.Package(r.Context(), identity[:versionAt], identity[versionAt+1:])
	if err != nil {
		respond(w, nil, err)
		return
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer dir.Close()
	packageFS := dir.FS()
	if r.URL.Query().Has("meta") {
		files, err := packageIntegrity(packageFS)
		respond(w, map[string]any{"files": files}, err)
		return
	}
	if !fs.ValidPath(name) {
		http.Error(w, "invalid package file", http.StatusBadRequest)
		return
	}
	http.ServeFileFS(w, r, packageFS, name)
}

// splitPackagePath splits "<name>@<version>/<file>" (name possibly scoped).
func splitPackagePath(value string) (string, string, error) {
	separator := strings.Index(value, "/")
	if strings.HasPrefix(value, "@") && separator >= 0 {
		next := strings.Index(value[separator+1:], "/")
		if next < 0 {
			return "", "", fmt.Errorf("invalid package path")
		}
		separator += next + 1
	}
	if separator < 0 {
		return "", "", fmt.Errorf("invalid package path")
	}
	return value[:separator], value[separator+1:], nil
}

func packageIntegrity(packageFS fs.FS) ([]map[string]string, error) {
	files := []map[string]string{}
	err := fs.WalkDir(packageFS, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(packageFS, path)
		if err != nil {
			return err
		}
		hash := sha256.Sum256(data)
		files = append(files, map[string]string{"path": "/" + path, "integrity": "sha256-" + base64.StdEncoding.EncodeToString(hash[:])})
		return nil
	})
	return files, err
}

// Resolve pins deps to the versions this host serves: a named runtime's own
// versions (dropping packages it does not ship), or, for the stock runtime,
// facet at selected (else deps' facet, else Managed) and its clicky-ui peer.
func (h *Host) Resolve(ctx context.Context, deps map[string]string, selected string) error {
	if runtime := h.Cache.Pinned; runtime != nil {
		for name := range deps {
			if version, ok := runtime.Versions[name]; ok {
				deps[name] = version
			} else {
				delete(deps, name)
			}
		}
		for name := range Managed {
			deps[name] = runtime.Versions[name]
		}
		return nil
	}
	if selected == "" {
		selected = deps["@flanksource/facet"]
	}
	if selected == "" {
		selected = Managed["@flanksource/facet"]
	}
	facet, err := h.Cache.Resolve(ctx, "@flanksource/facet", selected)
	if err != nil {
		return err
	}
	peer := facet.PeerDependencies["@flanksource/clicky-ui"]
	if peer == "" {
		return fmt.Errorf("facet %s has no clicky-ui peer dependency", facet.Version)
	}
	ui, err := h.Cache.Resolve(ctx, "@flanksource/clicky-ui", peer)
	if err != nil {
		return err
	}
	for _, library := range []preview.Manifest{facet, ui} {
		if err := h.checkRuntimeLibrary(ctx, library); err != nil {
			return err
		}
		deps[library.Name] = library.Version
	}
	return nil
}

func (h *Host) checkRuntimeLibrary(ctx context.Context, library preview.Manifest) error {
	root, err := h.Cache.Package(ctx, library.Name, library.Version)
	if err != nil {
		return err
	}
	for _, name := range []string{"importmap.json", "barrels.json"} {
		data, err := os.ReadFile(filepath.Join(root, "dist", "runtime", name))
		if err != nil {
			return fmt.Errorf("%s@%s does not ship runtime %s: %w", library.Name, library.Version, name, err)
		}
		if !json.Valid(data) {
			return fmt.Errorf("%s@%s has invalid runtime %s", library.Name, library.Version, name)
		}
	}
	return nil
}

func respond(w http.ResponseWriter, value any, err error) {
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, os.ErrNotExist) {
			status = http.StatusNotFound
		}
		http.Error(w, err.Error(), status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
