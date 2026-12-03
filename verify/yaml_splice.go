package verify

import (
	"bytes"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// yamlDoc is a YAML file as its lines plus its node tree. Edits locate an
// entry through the tree and then replace only that entry's lines, so every
// other byte — comments, blank lines, quoting, indentation — is kept.
type yamlDoc struct {
	lines []string
	root  *yaml.Node
}

// yamlEntry is one key of a block mapping and its value.
type yamlEntry struct {
	key, value *yaml.Node
}

func (e yamlEntry) indent() int { return e.key.Column - 1 }

func parseYAMLDoc(data []byte) (yamlDoc, error) {
	document, err := decodeYAMLDocument(data)
	if err != nil {
		return yamlDoc{}, err
	}
	doc := yamlDoc{lines: strings.SplitAfter(string(data), "\n")}
	if n := len(doc.lines); doc.lines[n-1] == "" {
		doc.lines = doc.lines[:n-1]
	}
	if len(document.Content) == 0 {
		return doc, nil
	}
	root := document.Content[0]
	if root.Kind != yaml.MappingNode || root.Style&yaml.FlowStyle != 0 {
		return yamlDoc{}, fmt.Errorf("the top level is not a block mapping")
	}
	doc.root = root
	return doc, nil
}

// walk returns the entries along path that exist, outermost first.
func (d yamlDoc) walk(path []string) ([]yamlEntry, error) {
	var chain []yamlEntry
	mapping := d.root
	for i, key := range path {
		entry, ok := findYAMLEntry(mapping, key)
		if !ok {
			return chain, nil
		}
		chain = append(chain, entry)
		if i == len(path)-1 {
			break
		}
		next, err := blockMapping(entry, strings.Join(path[:i+1], "."))
		if err != nil {
			return nil, err
		}
		mapping = next
	}
	return chain, nil
}

func findYAMLEntry(mapping *yaml.Node, key string) (yamlEntry, bool) {
	if mapping == nil {
		return yamlEntry{}, false
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return yamlEntry{key: mapping.Content[i], value: mapping.Content[i+1]}, true
		}
	}
	return yamlEntry{}, false
}

// blockMapping is entry's value as a block mapping, or nil for an empty value
// (`key:` with nothing after it), which children can be added beneath.
func blockMapping(entry yamlEntry, name string) (*yaml.Node, error) {
	value := entry.value
	switch {
	case value.Kind == yaml.MappingNode && value.Style&yaml.FlowStyle != 0:
		return nil, fmt.Errorf("%s is written in flow style ({...}); rewrite it as a block mapping to edit it", name)
	case value.Kind == yaml.MappingNode:
		return value, nil
	case value.Kind == yaml.ScalarNode && value.Tag == "!!null" && value.Value == "":
		return nil, nil
	}
	return nil, fmt.Errorf("%s is not a mapping (line %d)", name, value.Line)
}

// lastLine is the 0-based index of the last line holding entry's content:
// the key line plus every following line indented deeper than the key.
// Trailing comments and blank lines are left to whatever follows.
func (d yamlDoc) lastLine(entry yamlEntry) int {
	indent := entry.indent()
	sameIndentItems := entry.value.Kind == yaml.SequenceNode
	last := entry.key.Line - 1
	for i := last + 1; i < len(d.lines); i++ {
		trimmed := strings.TrimSpace(d.lines[i])
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		lead := len(d.lines[i]) - len(strings.TrimLeft(d.lines[i], " "))
		sequenceItem := sameIndentItems && strings.HasPrefix(trimmed, "-")
		if lead < indent || (lead == indent && !sequenceItem) {
			break
		}
		last = i
	}
	return last
}

func (d yamlDoc) splice(from, to int, block []string) []byte {
	out := append([]string{}, d.lines[:from]...)
	if from > 0 && !strings.HasSuffix(out[from-1], "\n") {
		out[from-1] += "\n"
	}
	out = append(append(out, block...), d.lines[to:]...)
	return []byte(strings.Join(out, ""))
}

// renderYAMLBlock renders value nested under the keys of path, the outermost
// key at indent spaces, as whole lines.
func renderYAMLBlock(path []string, value any, indent int) ([]string, error) {
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	var lines []string
	for _, key := range path {
		encodedKey, err := yaml.Marshal(key)
		if err != nil {
			return nil, err
		}
		lines = append(lines, strings.Repeat(" ", indent)+strings.TrimSuffix(string(encodedKey), "\n")+":\n")
		indent += 2
	}
	for _, line := range strings.SplitAfter(buf.String(), "\n") {
		if line != "" {
			lines = append(lines, strings.Repeat(" ", indent)+line)
		}
	}
	return lines, nil
}

// upsertYAMLEntry sets path to value: it replaces the lines of an existing
// entry, or inserts the missing keys after the deepest existing parent.
func upsertYAMLEntry(data []byte, path []string, value any) ([]byte, error) {
	doc, err := parseYAMLDoc(data)
	if err != nil {
		return nil, err
	}
	chain, err := doc.walk(path)
	if err != nil {
		return nil, err
	}
	if len(chain) == len(path) {
		entry := chain[len(chain)-1]
		block, err := renderYAMLBlock(path[len(path)-1:], value, entry.indent())
		if err != nil {
			return nil, err
		}
		return doc.splice(entry.key.Line-1, doc.lastLine(entry)+1, block), nil
	}
	at, indent := doc.insertionPoint(chain)
	block, err := renderYAMLBlock(path[len(chain):], value, indent)
	if err != nil {
		return nil, err
	}
	return doc.splice(at, at, block), nil
}

// insertionPoint is where a new child of the last entry of chain (or of the
// root when chain is empty) goes, and its indent.
func (d yamlDoc) insertionPoint(chain []yamlEntry) (int, int) {
	if len(chain) == 0 {
		if d.root != nil && len(d.root.Content) > 0 {
			return len(d.lines), d.root.Content[0].Column - 1
		}
		return len(d.lines), 0
	}
	parent := chain[len(chain)-1]
	indent := parent.indent() + 2
	if parent.value.Kind == yaml.MappingNode && len(parent.value.Content) > 0 {
		indent = parent.value.Content[0].Column - 1
	}
	return d.lastLine(parent) + 1, indent
}

// removeYAMLEntry deletes path's lines, together with each parent the removal
// would leave empty.
func removeYAMLEntry(data []byte, path []string) ([]byte, error) {
	doc, err := parseYAMLDoc(data)
	if err != nil {
		return nil, err
	}
	chain, err := doc.walk(path)
	if err != nil {
		return nil, err
	}
	if len(chain) != len(path) {
		return nil, fmt.Errorf("%s is not set", strings.Join(path, "."))
	}
	target := len(chain) - 1
	for target > 0 && len(chain[target-1].value.Content) == 2 {
		target--
	}
	entry := chain[target]
	return doc.splice(entry.key.Line-1, doc.lastLine(entry)+1, nil), nil
}
