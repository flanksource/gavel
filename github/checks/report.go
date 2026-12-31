package checks

import (
	"cmp"
	"fmt"
	"html"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

type Config = verify.GitHubChecks
type Output struct {
	Title, Summary string
	Failed         bool
	Annotations    []git.CheckAnnotation
}

func clip(s string, n int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return string(r)
}
func md(s string) string {
	return strings.NewReplacer("|", "&#124;", "[", "&#91;", "]", "&#93;", "@", "&#64;", "`", "&#96;").Replace(html.EscapeString(s))
}
func location(root, dir, file string) string {
	if file == "" {
		return ""
	}
	if !filepath.IsAbs(file) {
		file = filepath.Join(dir, file)
	}
	if filepath.IsAbs(file) {
		if root == "" {
			return ""
		}
		rel, err := filepath.Rel(root, file)
		if err != nil {
			return ""
		}
		file = rel
	}
	if !filepath.IsLocal(file) || file == "." {
		return ""
	}
	return filepath.ToSlash(filepath.Clean(file))
}

func findings(s *testui.Snapshot) []git.CheckAnnotation {
	root := ""
	if s.Git != nil {
		root = s.Git.Root
	}
	var items []git.CheckAnnotation
	seen := map[git.CheckAnnotation]bool{}
	add := func(a git.CheckAnnotation) {
		if !seen[a] {
			seen[a] = true
			items = append(items, a)
		}
	}
	var walk func([]parsers.Test, string, string)
	walk = func(tests []parsers.Test, cell, dir string) {
		for _, t := range tests {
			c, d := cmp.Or(t.Cell, cell), cmp.Or(t.WorkDir, dir)
			if len(t.Children) > 0 {
				walk(t.Children, c, d)
				continue
			}
			if !t.Failed {
				continue
			}
			title := t.FullName()
			if c != "" {
				title = c + " / " + title
			}
			add(git.CheckAnnotation{Title: title, Path: location(root, d, t.File), StartLine: t.Line, EndLine: t.Line, Level: "failure", Message: cmp.Or(t.Message, "Test failed")})
		}
	}
	walk(s.Tests, "", "")
	for _, l := range s.Lint {
		if l == nil {
			continue
		}
		if l.Error != "" {
			add(git.CheckAnnotation{Title: l.Linter, Message: l.Error, Level: "failure"})
		}
		for _, v := range l.Violations {
			level := "failure"
			switch v.Severity {
			case models.SeverityWarning:
				level = "warning"
			case models.SeverityInfo:
				level = "notice"
			}
			message := l.Linter
			if v.Message != nil && *v.Message != "" {
				message = *v.Message
			}
			add(git.CheckAnnotation{Path: location(root, l.WorkDir, v.File), StartLine: v.Line, EndLine: max(v.Line, v.EndLine), Title: l.Linter, Message: message, Level: level})
		}
	}
	changed := map[string]bool{}
	if s.Metadata != nil {
		for _, set := range s.Metadata.Changes {
			if set != nil {
				for _, file := range set.Changes {
					changed[location(root, set.Root, file.Path)] = true
				}
			}
		}
	}
	rank := func(a git.CheckAnnotation) int {
		n := map[string]int{"failure": 0, "warning": 2, "notice": 4}[a.Level]
		if !changed[a.Path] {
			n++
		}
		return n
	}
	slices.SortStableFunc(items, func(a, b git.CheckAnnotation) int { return rank(a) - rank(b) })
	return items
}

func Render(s *testui.Snapshot, c Config, details string) Output {
	sum := parsers.Tests(s.Tests).Sum()
	items := findings(s)
	out := Output{Failed: sum.Failed > 0 || linters.HasFailures(s.Lint) || s.Error != ""}
	out.Title = fmt.Sprintf("%d passed · %d failed · %d skipped", sum.Passed, sum.Failed, sum.Skipped)
	if len(s.Lint) > 0 {
		total := 0
		for _, l := range s.Lint {
			if l != nil {
				total += len(l.Violations)
			}
		}
		lint := fmt.Sprintf("%d lint findings", total)
		if len(s.Tests) == 0 {
			out.Title = lint
		} else {
			out.Title += " · " + lint
		}
	}
	if s.Metadata != nil && !s.Metadata.Started.IsZero() && s.Metadata.Ended.After(s.Metadata.Started) {
		out.Title += " · " + s.Metadata.Ended.Sub(s.Metadata.Started).Round(time.Millisecond).String()
	}
	if s.Error != "" && len(items) == 0 {
		out.Title = "Execution failed"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "**%s**\n\n", out.Title)
	if s.Error != "" {
		fmt.Fprintln(&b, md(clip(s.Error, 500)))
	}
	if len(items) > 0 {
		b.WriteString("| Finding | Location | Message |\n|---|---|---|\n")
	}
	shown := 0
	perFile := map[string]int{}
	for _, a := range items {
		a.Title = clip(a.Title, 140)
		a.Message = clip(cmp.Or(strings.TrimSpace(a.Message), a.Title, "Finding"), min(cmp.Or(c.MaxMessageLength, 500), 8000))
		if (c.Annotations == nil || *c.Annotations) && a.Path != "" && a.StartLine > 0 && len(out.Annotations) < cmp.Or(c.MaxAnnotations, 10) && perFile[a.Path] < cmp.Or(c.MaxPerFile, 3) {
			out.Annotations = append(out.Annotations, a)
			perFile[a.Path]++
		}
		if shown >= cmp.Or(c.MaxFindings, 10) {
			continue
		}
		loc := a.Path
		if loc != "" && a.StartLine > 0 {
			loc += fmt.Sprintf(":%d", a.StartLine)
		}
		row := fmt.Sprintf("| %s | %s | %s |\n", md(a.Title), md(loc), md(a.Message))
		if b.Len()+len(row) > 59000 {
			continue
		}
		b.WriteString(row)
		shown++
	}
	link := "View full results"
	if left := len(items) - shown; left > 0 {
		link = fmt.Sprintf("Show %d more findings", left)
		if left == 1 {
			link = "Show 1 more finding"
		}
	}
	if u, err := url.Parse(details); err == nil && u.Host != "" && (u.Scheme == "https" || u.Scheme == "http") && len(details) < 3000 {
		fmt.Fprintf(&b, "\n[%s](%s)", link, strings.ReplaceAll(u.String(), ")", "%29"))
	} else if len(items) > shown {
		fmt.Fprintf(&b, "\n%d more findings in the full report.", len(items)-shown)
	}
	out.Summary = b.String()
	return out
}
