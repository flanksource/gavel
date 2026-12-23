package fixtures

import (
	"fmt"
	"maps"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark/ast"
)

// FixtureFenceInfo is the info string of a markdown fence that embeds one
// `kind: Fixture` YAML document: its steps join the enclosing section as if the
// document were a fixture file of its own.
const FixtureFenceInfo = "yaml fixture"

// IsFixtureFence reports whether a fence info string is FixtureFenceInfo.
func IsFixtureFence(info string) bool {
	return strings.Join(strings.Fields(strings.ToLower(info)), " ") == FixtureFenceInfo
}

func (t *markdownFixtureTree) addFixtureDocument(content string, node *ast.FencedCodeBlock) error {
	fenceLine := nodeStartLine(node, t.source) - 1
	label := fmt.Sprintf("%s at line %d", FixtureFenceInfo, fenceLine)
	data := []byte(content)
	docs, err := loadFixtureDocuments(filepath.Join(t.sourceDir, "embedded.fixture.yaml"), data, ParseOptions{})
	if err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	if len(docs) != 1 {
		return fmt.Errorf("%s: holds %d fixture documents, want 1", label, len(docs))
	}
	if docs[0].declared() {
		return fmt.Errorf("%s: id, needs, if, outputs and group schedule the documents of a YAML fixture file, not an embedded one", label)
	}
	spans, err := stepSpans(data)
	if err != nil {
		return fmt.Errorf("%s: locate steps: %w", label, err)
	}
	doc := docs[0]
	before := len(t.section.Children)
	steps, err := lowerDocument(doc, t.section.GetSectionPath(), "", t.sourceDir, t.section, spans[0])
	if err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	for _, child := range t.section.Children[before:] {
		if child.Origin.Line > 0 {
			child.Origin.Line += fenceLine
			child.Origin.EndLine += fenceLine
		}
		if t.frontMatter != nil {
			child.Test.FrontMatter = documentFrontMatter(*t.frontMatter, doc)
		}
	}
	for i := range steps {
		steps[i].label = label + ": " + steps[i].label
		steps[i].source = data
	}
	t.steps = append(t.steps, steps...)
	return nil
}

// documentFrontMatter layers an embedded document's env and traces over the
// markdown front matter its fence sits under.
func documentFrontMatter(front FrontMatter, doc fixtureDocument) FrontMatter {
	if len(doc.Env) > 0 {
		env := maps.Clone(front.Env)
		if env == nil {
			env = map[string]any{}
		}
		maps.Copy(env, doc.Env)
		front.Env = env
	}
	if doc.Traces != nil {
		front.Traces = doc.Traces
	}
	return front
}
