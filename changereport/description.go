package changereport

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/flanksource/clicky/api"
)

// Allocate the description globally so many product headings cannot crowd out every change.
func (r Report) hierarchyDescription(sections []hierarchySection, platform api.MarkdownPlatform, limit int) (string, error) {
	var changes []Change
	for _, section := range sections {
		changes = append(changes, section.changes...)
	}
	slices.SortStableFunc(changes, func(a, b Change) int { return b.Severity.Value() - a.Severity.Value() })
	r.Groups = nil
	var best string
	// An oversized rule must not exclude every smaller change after it.
	r.Unclassified = nil
	for _, change := range changes {
		// Shared definitions may live outside the selected product subtree.
		count := 0
		for _, e := range change.Evidence {
			if e.Kind == "statement" && e.Text != "" {
				if count == 0 {
					change.Description = e.Text
				}
				count++
			}
		}
		if count > 1 {
			change.Description += fmt.Sprintf("\n  // 1 of %d statements shown", count)
		}
		if utf8.RuneCountInString(change.Description) > limit {
			continue
		}
		r.Unclassified = append(r.Unclassified, change)
		n := len(r.Unclassified)
		body := r.Comment(platform) + fmt.Sprintf("\n\n%d of %d changes shown.", n, len(changes))
		if utf8.RuneCountInString(body) <= limit {
			best = body
		} else {
			r.Unclassified = r.Unclassified[:n-1]
		}
	}
	if best != "" {
		return best, nil
	}
	// Even one rule can exceed the budget. Keep its identity and badges.
	c := changes[0]
	r.Unclassified = []Change{{Symbol: c.Symbol, Path: c.Path, Hierarchy: c.Hierarchy, URL: c.URL, Category: c.Category, Severity: c.Severity, Status: c.Status}}
	body := r.Comment(platform) + fmt.Sprintf("\n\n1 of %d changes shown. Details omitted.", len(changes))
	if utf8.RuneCountInString(body) > limit {
		return "", fmt.Errorf("no product change fits the %d character %s description", limit, platform)
	}
	return body, nil
}
