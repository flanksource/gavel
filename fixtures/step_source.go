package fixtures

import (
	"context"
	"strings"

	"github.com/flanksource/gavel/testrunner/parsers"
)

// ResolvedSource is a step's source lines with their `{{…}}` templates
// rendered, or why they could not be.
type ResolvedSource struct {
	Text  string
	Error string
}

// resolveSource renders the typed step's source lines over the variables its
// config renders against, so a viewer can show the step as it actually ran.
// Nil for a markdown node, a step with no readable source, or source without
// a template.
func (s *StepContext) resolveSource(ctx context.Context) *ResolvedSource {
	tracked := fixtureExecution(ctx)
	if s.Test.Step == nil || tracked == nil || tracked.node.Origin == nil {
		return nil
	}
	origin := tracked.node.Origin
	span := parsers.SourceRange{File: origin.File, Line: origin.Line, EndLine: origin.EndLine}
	if !span.Valid() {
		return nil
	}
	snippet := span.Read()
	if snippet.Error != "" {
		return nil
	}
	// gomplate trims what it renders: keep the first line's indent and the
	// trailing whitespace so the lines still line up with the source.
	body := strings.TrimSpace(snippet.Text)
	start := strings.Index(snippet.Text, body)
	rendered, err := renderGoTemplate(body, s.vars())
	if err != nil {
		return &ResolvedSource{Error: err.Error()}
	}
	if rendered == body {
		return nil
	}
	return &ResolvedSource{Text: snippet.Text[:start] + rendered + snippet.Text[start+len(body):]}
}
