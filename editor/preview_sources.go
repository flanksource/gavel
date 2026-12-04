package editor

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	rpchttp "github.com/flanksource/clicky/rpc/http"
	"github.com/flanksource/gavel/editor/preview"
	"github.com/flanksource/gavel/pageruntime"
	"github.com/flanksource/gavel/projects"
)

type PreviewContext struct {
	Page          string            `json:"page"`
	Paths         []string          `json:"paths"`
	Dependencies  map[string]string `json:"dependencies"`
	RuntimeOrigin string            `json:"runtimeOrigin"`
	// ConnectionAPIBase is where RuntimeOrigin serves the connections service,
	// empty when the editor has none.
	ConnectionAPIBase string             `json:"connectionApiBase,omitempty"`
	Runtime           string             `json:"runtime,omitempty"`
	RuntimeBuild      *preview.BuildInfo `json:"runtimeBuild,omitempty"`
	// RuntimeLinks are a linked runtime's developer library links, base first.
	RuntimeLinks []preview.RuntimeLink `json:"runtimeLinks,omitempty"`
}

func (s *Store) previewRoot(id string) (string, string, error) {
	s.mu.Lock()
	e, ok := s.files[id]
	s.mu.Unlock()
	if !ok {
		return "", "", os.ErrNotExist
	}
	if s.Access != nil {
		if _, err := s.Access.Authorize(context.Background(), e.root); err != nil {
			return "", "", err
		}
	}
	file := filepath.Join(e.root, e.name)
	root := filepath.Dir(file)
	for dir := root; ; dir = filepath.Dir(dir) {
		_, err := os.Stat(filepath.Join(dir, "package.json"))
		if err == nil {
			root = dir
			break
		}
		if !os.IsNotExist(err) {
			return "", "", err
		}
		_, gitErr := os.Stat(filepath.Join(dir, ".git"))
		if gitErr != nil && !os.IsNotExist(gitErr) {
			return "", "", gitErr
		}
		if gitErr == nil || filepath.Dir(dir) == dir {
			break
		}
	}
	if s.Access != nil {
		if _, err := s.Access.Authorize(context.Background(), root); err != nil {
			return "", "", err
		}
	}
	page, err := filepath.Rel(root, file)
	return root, filepath.ToSlash(page), err
}

func (s *Store) Preview(id string) (PreviewContext, error) {
	root, page, err := s.previewRoot(id)
	if err != nil {
		return PreviewContext{}, err
	}
	result := PreviewContext{Page: page, Dependencies: map[string]string{}}
	if result.Paths, err = pageruntime.SourcePaths(root); err != nil {
		return result, err
	}
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if os.IsNotExist(err) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	var manifest struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return result, fmt.Errorf("preview package.json: %w", err)
	}
	for name, version := range manifest.Dependencies {
		if name == "react" || name == "react-dom" || name == "scheduler" || name == "jotai" || name == "@tanstack/react-query" {
			continue
		}
		result.Dependencies[name] = version
	}
	return result, nil
}

func (s *Server) previewContext(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	stop := rpchttp.Track(ctx, "source-index")
	result, err := s.Store.Preview(r.PathValue("id"))
	stop()
	if err != nil {
		respond(w, nil, err)
		return
	}
	query := r.URL.Query()
	stop = rpchttp.Track(ctx, "runtime")
	host, err := s.selectPreview(ctx, query.Get("runtime"))
	stop()
	if err != nil {
		respond(w, nil, err)
		return
	}
	result.RuntimeOrigin = host.Origin
	if s.Connections != nil {
		result.ConnectionAPIBase = host.Origin + ConnectionAPIPrefix
	}
	if runtime := host.Cache.Pinned; runtime != nil {
		result.Runtime = runtime.Label()
		result.RuntimeBuild = &runtime.Build
		result.RuntimeLinks = runtime.Links
	}
	stop = rpchttp.Track(ctx, "dependencies")
	err = host.Resolve(ctx, result.Dependencies, query.Get("facet"))
	stop()
	respond(w, result, err)
}

func (s *Store) previewSource(w http.ResponseWriter, r *http.Request) {
	root, _, err := s.previewRoot(r.PathValue("id"))
	if err != nil {
		respond(w, nil, err)
		return
	}
	name := r.PathValue("path")
	if !fs.ValidPath(name) || strings.Contains(name, "\\") {
		http.Error(w, "invalid source path", 400)
		return
	}
	context, err := s.Preview(r.PathValue("id"))
	if err != nil {
		respond(w, nil, err)
		return
	}
	allowed := false
	for _, path := range context.Paths {
		if path == name {
			allowed = true
			break
		}
	}
	if !allowed {
		http.Error(w, "source outside approved index", http.StatusForbidden)
		return
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer dir.Close()
	file, err := dir.Open(name)
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		respond(w, nil, err)
		return
	}
	http.ServeContent(w, r, name, info.ModTime(), file)
}

// PreviewExtensionRefs rewrites every absolute file `ref` in a schema's
// x-clicky-extensions (as jsonlint.EditorSchema resolves them) into a path
// inside the document's preview root, the path the runtime's source provider
// serves. A ref outside that root, or to a file the root does not index,
// fails rather than leaving the form without its extension.
func (s *Store) PreviewExtensionRefs(id string, schema any) error {
	var preview *PreviewContext
	var root string
	var walk func(any) error
	walk = func(value any) error {
		switch node := value.(type) {
		case map[string]any:
			for key, child := range node {
				if key != "x-clicky-extensions" {
					if err := walk(child); err != nil {
						return err
					}
					continue
				}
				sources, _ := child.([]any)
				for _, item := range sources {
					source, _ := item.(map[string]any)
					ref, ok := source["ref"].(string)
					if !ok {
						continue
					}
					if preview == nil {
						var err error
						if root, _, err = s.previewRoot(id); err != nil {
							return err
						}
						context, err := s.Preview(id)
						if err != nil {
							return err
						}
						preview = &context
					}
					path, err := previewSourcePath(ref, root, preview.Paths, "form extension")
					if err != nil {
						return err
					}
					source["ref"] = path
				}
			}
		case []any:
			for _, child := range node {
				if err := walk(child); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return walk(schema)
}

// previewSourcePath is the preview-root-relative path of the file URL ref, which
// must name a source the root indexes; label names what ref is in errors.
func previewSourcePath(ref, root string, paths []string, label string) (string, error) {
	parsed, err := url.Parse(ref)
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", label, ref, err)
	}
	if parsed.Scheme != "file" {
		return "", fmt.Errorf("%s %s must be a file in the project", label, ref)
	}
	// The preview root is symlink-resolved; a ref resolved against a file's display path may not be.
	canonical, err := projects.CanonicalPath(filepath.FromSlash(parsed.Path))
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", label, ref, err)
	}
	rel, err := filepath.Rel(root, canonical)
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", label, ref, err)
	}
	rel = filepath.ToSlash(rel)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return "", fmt.Errorf("%s %s is outside the preview root %s", label, ref, root)
	}
	if !slices.Contains(paths, rel) {
		return "", fmt.Errorf("%s %s is not a previewable project source under %s", label, ref, root)
	}
	return rel, nil
}
