package fixtures

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// includeSource is where an include reference was written: the label errors
// name it by, the directory its relative paths resolve against, and whether it
// is a code-registered partial (which has no directory).
type includeSource struct {
	label      string
	dir        string
	registered bool
}

// includeTarget is a resolved include: its identity (absolute path or
// gavel:<name>), the name a cycle chain shows, its YAML and its own source.
type includeTarget struct {
	id, display string
	data        []byte
	source      includeSource
}

// includeWalk collects the partials one document includes, lowest layer
// first: depth-first, each partial once at its first position.
type includeWalk struct {
	seen   map[string]bool
	stack  []includeTarget
	layers []layer
}

func (w *includeWalk) add(ref string, from includeSource) error {
	if err := w.visit(ref, from); err != nil {
		return fmt.Errorf("include %s (from %s): %w", ref, from.label, err)
	}
	return nil
}

func (w *includeWalk) visit(ref string, from includeSource) error {
	target, err := resolveInclude(ref, from)
	if err != nil {
		return err
	}
	if at := slices.IndexFunc(w.stack, func(t includeTarget) bool { return t.id == target.id }); at >= 0 {
		return fmt.Errorf("include cycle %s", chainOf(w.stack[at:], target))
	}
	if w.seen[target.id] {
		return nil
	}
	w.seen[target.id] = true
	partial, err := decodePartial(target.data)
	if err != nil {
		return fmt.Errorf("%s: %w", target.source.label, err)
	}
	w.stack = append(w.stack, target)
	for _, nested := range partial.Include {
		if err := w.add(nested, target.source); err != nil {
			return err
		}
	}
	w.stack = w.stack[:len(w.stack)-1]
	w.layers = append(w.layers, partial.layer)
	return nil
}

func chainOf(stack []includeTarget, closing includeTarget) string {
	names := make([]string, 0, len(stack)+1)
	for _, target := range stack {
		names = append(names, target.display)
	}
	return strings.Join(append(names, closing.display), " → ")
}

func resolveInclude(ref string, from includeSource) (includeTarget, error) {
	switch {
	case ref == "":
		return includeTarget{}, fmt.Errorf("empty include")
	case strings.HasPrefix(ref, PartialRefPrefix):
		data, err := registeredPartial(ref)
		if err != nil {
			return includeTarget{}, err
		}
		return includeTarget{id: ref, display: ref, data: data, source: includeSource{label: ref, registered: true}}, nil
	case from.registered && !filepath.IsAbs(ref):
		return includeTarget{}, fmt.Errorf("a registered partial cannot include the relative path %q; include another with %s<name>", ref, PartialRefPrefix)
	}
	path := ref
	if !filepath.IsAbs(path) {
		path = filepath.Join(from.dir, ref)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return includeTarget{}, err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return includeTarget{}, fmt.Errorf("read partial: %w", err)
	}
	return includeTarget{id: abs, display: filepath.Base(abs), data: data, source: includeSource{label: abs, dir: filepath.Dir(abs)}}, nil
}

// resolveDocumentIncludes merges, lowest first, the caller's ParseOptions.Includes,
// the document's own include: and the document, so a file narrows or deletes
// what its caller supplied.
func resolveDocumentIncludes(path string, doc fixtureDocument, opts ParseOptions) (fixtureDocument, error) {
	merged, err := mergeIncludes(includeSource{label: path, dir: filepath.Dir(path)}, doc.Include, doc.layer(), opts)
	if err != nil {
		return doc, err
	}
	doc.setLayer(merged)
	return doc, nil
}

// mergeIncludes folds, lowest first, opts.Includes, the includes named by a
// document at own, and the document's own layer. With no includes only the
// document's hooks are normalized.
func mergeIncludes(own includeSource, include []string, top layer, opts ParseOptions) (layer, error) {
	walk := &includeWalk{seen: map[string]bool{}}
	caller := includeSource{label: opts.origin(), dir: opts.BaseDir}
	for _, ref := range opts.Includes {
		if err := walk.add(ref, caller); err != nil {
			return top, err
		}
	}
	for _, ref := range include {
		if err := walk.add(ref, own); err != nil {
			return top, err
		}
	}
	if len(walk.layers) == 0 {
		hooks, err := mergeHooks(nil, top.Hooks)
		top.Hooks = hooks
		return top, err
	}
	return foldLayers(append(walk.layers, top))
}

func resolveIncludes(path string, docs []fixtureDocument, opts ParseOptions) error {
	for i := range docs {
		resolved, err := resolveDocumentIncludes(path, docs[i], opts)
		if err != nil {
			return fmt.Errorf("document %d: %w", i+1, err)
		}
		docs[i] = resolved
	}
	return nil
}
