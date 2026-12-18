// Package changereport is the structured change report behind generated pull
// request descriptions and change logs. Producers (oipa-cli, other repos)
// classify their own changes and fill these types; gavel validates them
// against change-report.schema.json and renders them through clicky, as
// GitHub or Azure DevOps Markdown.
package changereport

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/flanksource/clicky/api"
	"github.com/flanksource/repomap"
	"github.com/flanksource/repomap/changeclass"
)

// Ref is one side of the comparison.
type Ref struct {
	Name string `json:"name,omitempty"`
	SHA  string `json:"sha,omitempty"`
	URL  string `json:"url,omitempty"`
}

// Report is every change between Base and Head, grouped for review.
type Report struct {
	Title string `json:"title,omitempty"`
	Base  Ref    `json:"base"`
	Head  Ref    `json:"head"`
	// Summary is a lead paragraph, written by a person or an AI over this report.
	Summary      string   `json:"summary,omitempty"`
	Groups       []Group  `json:"groups,omitempty"`
	Unclassified []Change `json:"unclassified,omitempty"`
	// Notes are caveats about the report itself, e.g. impact left out because
	// no symbol index was available.
	Notes   []string        `json:"notes,omitempty"`
	Commits []api.CommitRef `json:"commits,omitempty"`
}

// Group is the changes of one category, most severe first.
type Group struct {
	Category changeclass.Category `json:"category" jsonschema:"enum=breaking-api,enum=api-addition,enum=behaviour,enum=data-schema,enum=config,enum=rule-logic,enum=rule-config,enum=refactor-move,enum=rename,enum=cosmetic-format,enum=dependency,enum=tests,enum=docs,enum=ci,enum=generated"`
	Severity repomap.Severity     `json:"severity" jsonschema:"enum=critical,enum=high,enum=medium,enum=low,enum=info"`
	Changes  []Change             `json:"changes"`
}

// Change is one classified change: a symbol, a rule or a file. A Repeat
// stands for the same edit at several sites and is rendered once.
type Change struct {
	ID string `json:"id"`
	// Source is the producer's domain, e.g. "code" or "oipa".
	Source    string               `json:"source"`
	Hierarchy []string             `json:"hierarchy,omitempty"`
	Path      string               `json:"path,omitempty"`
	Symbol    string               `json:"symbol,omitempty"`
	Kind      string               `json:"kind,omitempty"`
	Class     string               `json:"class,omitempty"`
	Status    api.ChangeStatus     `json:"status,omitempty" jsonschema:"enum=added,enum=changed,enum=removed"`
	URL       string               `json:"url,omitempty"`
	Lines     api.DiffStat         `json:"lines,omitzero"`
	Category  changeclass.Category `json:"category,omitempty" jsonschema:"enum=breaking-api,enum=api-addition,enum=behaviour,enum=data-schema,enum=config,enum=rule-logic,enum=rule-config,enum=refactor-move,enum=rename,enum=cosmetic-format,enum=dependency,enum=tests,enum=docs,enum=ci,enum=generated"`
	Severity  repomap.Severity     `json:"severity,omitempty" jsonschema:"enum=critical,enum=high,enum=medium,enum=low,enum=info"`
	// Rule is the ID of the classification rule that chose Category.
	Rule        string                 `json:"rule,omitempty"`
	Tags        []changeclass.Category `json:"tags,omitempty" jsonschema:"enum=breaking-api,enum=api-addition,enum=behaviour,enum=data-schema,enum=config,enum=rule-logic,enum=rule-config,enum=refactor-move,enum=rename,enum=cosmetic-format,enum=dependency,enum=tests,enum=docs,enum=ci,enum=generated"`
	Description string                 `json:"description,omitempty"`
	Fields      []Field                `json:"fields,omitempty"`
	Repeat      *Repeat                `json:"repeat,omitempty"`
	Moves       []Move                 `json:"moves,omitempty"`
	Impact      *Impact                `json:"impact,omitempty"`
	Evidence    []Evidence             `json:"evidence,omitempty"`
	Commits     []string               `json:"commits,omitempty"`
}

// Field is one named value before and after, e.g. a rule field or a
// signature.
type Field struct {
	Label  string `json:"label"`
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
}

// Site is one place a change happened.
type Site struct {
	Path   string `json:"path"`
	Symbol string `json:"symbol,omitempty"`
	Line   int    `json:"line,omitempty"`
	URL    string `json:"url,omitempty"`
}

// Repeat is the same edit applied at Count sites. Tier "exact" matches the
// edit with local identifiers abstracted; "loose" abstracts every identifier.
type Repeat struct {
	Fingerprint string `json:"fingerprint"`
	Tier        string `json:"tier" jsonschema:"enum=exact,enum=loose"`
	Count       int    `json:"count"`
	Sites       []Site `json:"sites"`
	// Sample is the edit, as a unified diff of one site.
	Sample string `json:"sample,omitempty"`
}

// Move is code that left From and arrived at To unchanged. Extract and
// duplicate have one From and several To; merge has several From and one To.
type Move struct {
	Kind       string `json:"kind" jsonschema:"enum=move,enum=extract,enum=duplicate,enum=merge,enum=rename"`
	From       []Site `json:"from"`
	To         []Site `json:"to"`
	Statements int    `json:"statements,omitempty"`
}

// EntryPoint is something a user reaches the change through.
type EntryPoint struct {
	Kind string `json:"kind" jsonschema:"enum=exported-api,enum=cobra-command,enum=http-route,enum=test,enum=main,enum=rule"`
	Name string `json:"name"`
	Path string `json:"path,omitempty"`
}

// Impact is what reaches the change. Truncated and Unresolved say where the
// walk stopped or could not follow, so a short list is never read as "safe".
type Impact struct {
	Callers        int          `json:"callers"`
	EntryPoints    []EntryPoint `json:"entryPoints,omitempty"`
	EffectsAdded   []string     `json:"effectsAdded,omitempty"`
	EffectsRemoved []string     `json:"effectsRemoved,omitempty"`
	Truncated      bool         `json:"truncated,omitempty"`
	Unresolved     []string     `json:"unresolved,omitempty"`
}

// Evidence backs a classification, e.g. the shape diff of a signature.
type Evidence struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
	Ref  string `json:"ref,omitempty"`
}

// size is how much a change weighs at equal severity: its changed lines,
// and every site of a repeated edit.
func (c Change) size() int {
	size := c.Lines.Added + c.Lines.Removed
	if c.Repeat != nil {
		size += 10 * c.Repeat.Count
	}
	return size
}

// Group sorts classified changes into groups in changeclass.Categories
// order, most severe change first, then the largest; changes without a category go to
// Unclassified. It replaces any groups already on the report.
func (r *Report) Group(changes []Change) error {
	r.Groups, r.Unclassified = nil, nil
	byCategory := map[changeclass.Category][]Change{}
	for _, change := range changes {
		if change.Category == "" {
			r.Unclassified = append(r.Unclassified, change)
			continue
		}
		if !change.Category.Valid() {
			return fmt.Errorf("change %s: unknown category %q", change.ID, change.Category)
		}
		byCategory[change.Category] = append(byCategory[change.Category], change)
	}
	for _, category := range changeclass.Categories {
		group := byCategory[category]
		if len(group) == 0 {
			continue
		}
		slices.SortStableFunc(group, func(a, b Change) int {
			return cmp.Or(b.Severity.Value()-a.Severity.Value(), b.size()-a.size(), cmp.Compare(a.Path, b.Path), cmp.Compare(a.Symbol, b.Symbol))
		})
		severities := make([]repomap.Severity, len(group))
		for i, change := range group {
			severities[i] = change.Severity
		}
		r.Groups = append(r.Groups, Group{Category: category, Severity: repomap.MaxSeverities(severities), Changes: group})
	}
	return nil
}
