package todos

import (
	"fmt"
	"slices"
	"strings"

	"github.com/flanksource/gavel/fixtures"
	"github.com/goccy/go-yaml"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// VerificationFormat is how a todo's verification fixture is authored: a
// `kind: Fixture` YAML document, stored in the body as a lone `yaml fixture`
// fence, or fixture markdown.
type VerificationFormat string

const (
	VerificationFormatYAML     VerificationFormat = "yaml"
	VerificationFormatMarkdown VerificationFormat = "markdown"
)

// WrapVerificationYAML stores a YAML fixture document as the verification
// section's markdown: a lone `yaml fixture` fence, longer than any backtick run
// inside the document.
func WrapVerificationYAML(document string) string {
	document = strings.TrimSpace(document)
	if document == "" {
		return ""
	}
	fence := strings.Repeat("`", max(3, longestBacktickRun(document)+1))
	return fence + fixtures.FixtureFenceInfo + "\n" + document + "\n" + fence
}

// UnwrapVerificationYAML returns the YAML document of verification markdown
// that is exactly one `yaml fixture` fence; any other markdown is not YAML.
func UnwrapVerificationYAML(markdown string) (string, bool) {
	source := []byte(strings.TrimSpace(markdown))
	document := goldmark.New().Parser().Parse(text.NewReader(source))
	block, ok := document.FirstChild().(*ast.FencedCodeBlock)
	if !ok || document.ChildCount() != 1 || block.Info == nil || !fixtures.IsFixtureFence(string(block.Info.Segment.Value(source))) {
		return "", false
	}
	var body strings.Builder
	for i := range block.Lines().Len() {
		segment := block.Lines().At(i)
		body.Write(segment.Value(source))
	}
	return body.String(), true
}

// UpsertVerificationYAMLStep returns the YAML fixture document with step in
// place of the step that shares its id, or appended when none does.
func UpsertVerificationYAMLStep(document string, step yaml.MapSlice) (string, error) {
	id := step.ToMap()["id"]
	if id == nil || id == "" {
		return "", fmt.Errorf("verification YAML step %v has no id", step)
	}
	var doc yaml.MapSlice
	if err := yaml.UnmarshalWithOptions([]byte(document), &doc, yaml.UseOrderedMap()); err != nil {
		return "", fmt.Errorf("parse verification YAML: %w", err)
	}
	at := slices.IndexFunc(doc, func(item yaml.MapItem) bool { return item.Key == "steps" })
	if at < 0 {
		doc, at = append(doc, yaml.MapItem{Key: "steps"}), len(doc)
	}
	steps, ok := doc[at].Value.([]any)
	if !ok && doc[at].Value != nil {
		return "", fmt.Errorf("verification YAML steps is %T, want a list", doc[at].Value)
	}
	own := slices.IndexFunc(steps, func(s any) bool {
		m, isMap := s.(yaml.MapSlice)
		return isMap && m.ToMap()["id"] == id
	})
	if own >= 0 {
		steps[own] = step
	} else {
		steps = append(steps, step)
	}
	doc[at].Value = steps
	out, err := yaml.MarshalWithOptions(doc, yaml.IndentSequence(true), yaml.UseLiteralStyleIfMultiline(true))
	if err != nil {
		return "", fmt.Errorf("encode verification YAML: %w", err)
	}
	return string(out), nil
}

// VerificationYAMLHasStep reports whether the YAML fixture document declares a
// step with id.
func VerificationYAMLHasStep(document, id string) (bool, error) {
	type stepID struct {
		ID string `yaml:"id"`
	}
	var doc struct {
		Steps []stepID `yaml:"steps"`
	}
	if err := yaml.Unmarshal([]byte(document), &doc); err != nil {
		return false, fmt.Errorf("parse verification YAML: %w", err)
	}
	return slices.ContainsFunc(doc.Steps, func(s stepID) bool { return s.ID == id }), nil
}

func longestBacktickRun(s string) int {
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}
