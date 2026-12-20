package fixtures

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/goccy/go-yaml"
)

// rawDocument is one YAML document as ordered JSON, before its `kind:` picks
// the decoder.
type rawDocument struct {
	index   int
	kind    string
	encoded []byte
}

func decodeRawDocuments(data []byte) ([]rawDocument, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data), yaml.UseOrderedMap())
	var docs []rawDocument
	for i := 1; ; i++ {
		var raw any
		if err := decoder.Decode(&raw); err != nil {
			if errors.Is(err, io.EOF) {
				return docs, nil
			}
			return nil, fmt.Errorf("document %d: %w", i, err)
		}
		if raw == nil {
			continue
		}
		encoded, err := encodeOrderedJSON(raw)
		if err != nil {
			return nil, fmt.Errorf("document %d: %w", i, err)
		}
		var head struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(encoded, &head); err != nil {
			return nil, fmt.Errorf("document %d: %w", i, err)
		}
		docs = append(docs, rawDocument{index: i, kind: head.Kind, encoded: encoded})
	}
}

// refusePartialFile fails a file that is, or contains, a FixturePartial: a
// partial is only ever included, and a runnable file is not also one.
func refusePartialFile(path string, raws []rawDocument) error {
	var partials []int
	for _, raw := range raws {
		if raw.kind == FixturePartialKind {
			partials = append(partials, raw.index)
		}
	}
	switch {
	case len(partials) == 0:
		return nil
	case len(partials) == len(raws):
		return fmt.Errorf("%s is a partial; include it from a fixture", path)
	default:
		return fmt.Errorf("%s mixes %s documents %v with %s documents; a file is one or the other", path, FixturePartialKind, partials, FixtureDocumentKind)
	}
}

// partialKeys are the only keys a FixturePartial may hold.
var partialKeys = []string{"kind", "name", "include", "env", "defaults", "hooks", "runsOn", "traces", "connections"}

// partialDocument is one `kind: FixturePartial` document.
type partialDocument struct {
	Kind    string   `json:"kind"`
	Name    string   `json:"name,omitempty"`
	Include []string `json:"include,omitempty"`
	layer
}

// decodePartial reads the single FixturePartial document in data, refusing any
// key that belongs to one runnable document.
func decodePartial(data []byte) (partialDocument, error) {
	raws, err := decodeRawDocuments(data)
	if err != nil {
		return partialDocument{}, err
	}
	if len(raws) != 1 {
		return partialDocument{}, fmt.Errorf("a partial is one document, got %d", len(raws))
	}
	if raws[0].kind != FixturePartialKind {
		return partialDocument{}, fmt.Errorf("want kind: %s, got %q", FixturePartialKind, raws[0].kind)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raws[0].encoded, &keys); err != nil {
		return partialDocument{}, err
	}
	names := make([]string, 0, len(keys))
	for key := range keys {
		names = append(names, key)
	}
	sort.Strings(names)
	for _, key := range names {
		if !slices.Contains(partialKeys, key) {
			return partialDocument{}, fmt.Errorf("key %q is not allowed in a %s (allowed: %s)", key, FixturePartialKind, strings.Join(partialKeys, ", "))
		}
	}
	var partial partialDocument
	strict := json.NewDecoder(bytes.NewReader(raws[0].encoded))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&partial); err != nil {
		return partialDocument{}, err
	}
	return partial, nil
}
