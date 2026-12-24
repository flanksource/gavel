// Package badges says what a test or lint result comes to in one short badge,
// drawn by clicky as text, HTML, Markdown or an SVG image.
package badges

import (
	"fmt"
	"strings"

	"github.com/flanksource/clicky/api"

	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/testrunner/parsers"
)

// Tests is the badge of a test run, finished or not.
func Tests(s parsers.TestSummary) api.LabelBadge {
	var parts []string
	started := s.Running > 0 || (s.Pending > 0 && s.Pending < s.Total)
	switch {
	case started:
		parts = append(parts, "running")
	case s.Pending > 0:
		parts = append(parts, "pending")
	}
	parts = append(parts, counts(count{s.Failed, "failed"}, count{s.Aborted, "aborted"}, count{s.Warned, "warned"},
		count{s.Passed, "passed"}, count{s.Skipped, "skipped"})...)
	if len(parts) == 0 {
		parts = []string{"none"}
	}
	tone := api.ToneNeutral
	switch {
	case s.Failed+s.Aborted > 0:
		tone = api.ToneDanger
	case started:
		tone = api.ToneInfo
	case s.Pending > 0:
	case s.Warned > 0:
		tone = api.ToneWarning
	case s.Passed > 0:
		tone = api.ToneSuccess
	}
	return badge("tests", parts, tone)
}

// LintSummary is what the linters of a run come to.
type LintSummary struct {
	Errors   int
	Warnings int
	// Running is set while a linter is still in flight.
	Running bool
	// Failed is set when a linter could not run, so its counts are incomplete.
	Failed bool
}

// SummarizeLint counts results as gavel's test view does: a violation without
// a severity is an error, and an info violation is not a finding.
func SummarizeLint(results []*linters.LinterResult) LintSummary {
	var summary LintSummary
	for _, result := range results {
		if result == nil || result.Skipped {
			continue
		}
		summary.Running = summary.Running || result.Status != ""
		summary.Failed = summary.Failed || result.Error != "" || result.TimedOut
		for _, violation := range result.Violations {
			switch violation.Severity {
			case models.SeverityInfo:
			case models.SeverityWarning:
				summary.Warnings++
			default:
				summary.Errors++
			}
		}
	}
	return summary
}

// Lint is the badge of a lint run, finished or not.
func Lint(s LintSummary) api.LabelBadge {
	var parts []string
	if s.Running {
		parts = append(parts, "running")
	}
	if s.Failed {
		parts = append(parts, "could not run")
	}
	parts = append(parts, counts(count{s.Errors, plural(s.Errors, "error")}, count{s.Warnings, plural(s.Warnings, "warning")})...)
	if len(parts) == 0 {
		parts = []string{"clean"}
	}
	tone := api.ToneSuccess
	switch {
	case s.Failed || s.Errors > 0:
		tone = api.ToneDanger
	case s.Running:
		tone = api.ToneInfo
	case s.Warnings > 0:
		tone = api.ToneWarning
	}
	return badge("lint", parts, tone)
}

type count struct {
	n    int
	noun string
}

func counts(all ...count) []string {
	var parts []string
	for _, c := range all {
		if c.n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", c.n, c.noun))
		}
	}
	return parts
}

func plural(n int, noun string) string {
	if n == 1 {
		return noun
	}
	return noun + "s"
}

func badge(label string, parts []string, tone api.Tone) api.LabelBadge {
	return api.Status{Label: strings.Join(parts, ", "), Tone: tone}.LabelBadge(label)
}
