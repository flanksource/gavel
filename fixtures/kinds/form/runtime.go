package form

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/fixtures"
)

// DefaultRuntime is the page runtime a form renders in when it needs one and
// names none: clicky-ui's stock page-runtime.
const DefaultRuntime = "clicky-ui"

// extensionsKeyword is the schema keyword declaring form extension modules.
const extensionsKeyword = "x-clicky-extensions"

// pageRuntime is the runtime frame a form renders in: the runtime selector, its
// custom page and the sources the frame loads, keyed relative to the fixture dir.
type pageRuntime struct {
	Runtime, Page string
	Files         map[string]string
}

// runtimePage resolves the runtime a form renders in. A form with no page, no
// runtime and no schema extensions renders as the plain schema form (zero
// pageRuntime); otherwise the page and every extension ref are read from dir
// and override (--facet-runtime) wins over the step's runtime.
func runtimePage(dir string, cfg config, override string, schema json.RawMessage) (pageRuntime, error) {
	var doc any
	if err := json.Unmarshal(schema, &doc); err != nil {
		return pageRuntime{}, fmt.Errorf("schema: %w", err)
	}
	refs, extended, err := extensionRefs(doc)
	if err != nil {
		return pageRuntime{}, err
	}
	if cfg.Page == "" && cfg.Runtime == "" && !extended {
		return pageRuntime{}, nil
	}
	sources := map[string][]string{}
	if cfg.Page != "" {
		sources["page"] = []string{cfg.Page}
	}
	sources[extensionsKeyword+" ref"] = refs
	files, err := readSources(dir, sources)
	if err != nil {
		return pageRuntime{}, err
	}
	page := pageRuntime{Runtime: firstNonEmpty(override, cfg.Runtime, DefaultRuntime), Files: files}
	if cfg.Page != "" {
		page.Page = filepath.ToSlash(filepath.Clean(cfg.Page))
	}
	return page, nil
}

// readSources reads each labelled path relative to dir, keyed by its cleaned
// relative path.
func readSources(dir string, sources map[string][]string) (map[string]string, error) {
	files := map[string]string{}
	for label, paths := range sources {
		for _, path := range paths {
			key, err := fixtures.FixtureRelPath(label, path)
			if err != nil {
				return nil, err
			}
			if dir == "" {
				return nil, fmt.Errorf("%s %q: the fixture has no source directory to read it from", label, path)
			}
			content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(key)))
			if err != nil {
				return nil, fmt.Errorf("%s %q: %w", label, path, err)
			}
			files[key] = string(content)
		}
	}
	return files, nil
}

// extensionRefs collects the `ref` of every x-clicky-extensions source declared
// at any depth of schema; extended reports whether any extension is declared.
func extensionRefs(node any) (refs []string, extended bool, err error) {
	children := map[string]any{}
	switch value := node.(type) {
	case []any:
		for i, child := range value {
			children[fmt.Sprint(i)] = child
		}
	case map[string]any:
		children = value
	}
	for key, child := range children {
		childRefs, childExtended := []string(nil), false
		if key == extensionsKeyword {
			childRefs, err = declaredRefs(child)
			childExtended = true
		} else {
			childRefs, childExtended, err = extensionRefs(child)
		}
		if err != nil {
			return nil, false, err
		}
		refs, extended = append(refs, childRefs...), extended || childExtended
	}
	return refs, extended, nil
}

func declaredRefs(declared any) ([]string, error) {
	sources, ok := declared.([]any)
	if !ok {
		return nil, fmt.Errorf("schema %s must be an array of {tsx, name?} or {ref} sources, got %T", extensionsKeyword, declared)
	}
	var refs []string
	for i, item := range sources {
		source, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("schema %s[%d] must be an object, got %T", extensionsKeyword, i, item)
		}
		raw, declared := source["ref"]
		if !declared {
			continue
		}
		ref, ok := raw.(string)
		if !ok || ref == "" {
			return nil, fmt.Errorf("schema %s[%d].ref must be a non-empty path", extensionsKeyword, i)
		}
		refs = append(refs, ref)
	}
	return refs, nil
}
