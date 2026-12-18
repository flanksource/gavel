package changereport

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/flanksource/clicky/api"
	"github.com/flanksource/repomap"
	"github.com/flanksource/repomap/changeclass"
)

type categoryView struct {
	Title string
	// Brief categories list one line per change, collapsed.
	Brief bool
}

var categoryViews = map[changeclass.Category]categoryView{
	changeclass.BreakingAPI:    {Title: "Breaking API changes"},
	changeclass.DataSchema:     {Title: "Data and schema"},
	changeclass.RuleLogic:      {Title: "Rule logic"},
	changeclass.Behaviour:      {Title: "Behaviour"},
	changeclass.APIAddition:    {Title: "API additions"},
	changeclass.RuleConfig:     {Title: "Rule configuration"},
	changeclass.Config:         {Title: "Configuration"},
	changeclass.Dependency:     {Title: "Dependencies", Brief: true},
	changeclass.RefactorMove:   {Title: "Moves", Brief: true},
	changeclass.Rename:         {Title: "Renames", Brief: true},
	changeclass.Tests:          {Title: "Tests", Brief: true},
	changeclass.CI:             {Title: "CI", Brief: true},
	changeclass.Docs:           {Title: "Docs", Brief: true},
	changeclass.CosmeticFormat: {Title: "Formatting only", Brief: true},
	changeclass.Generated:      {Title: "Generated", Brief: true},
}

func view(category changeclass.Category) categoryView {
	v, ok := categoryViews[category]
	if !ok {
		panic(fmt.Sprintf("change category %q has no view", category))
	}
	return v
}

func severityTone(severity repomap.Severity) api.Tone {
	switch severity {
	case repomap.Critical:
		return api.ToneDanger
	case repomap.High:
		return api.ToneWarning
	case repomap.Medium:
		return api.ToneInfo
	}
	return api.ToneNeutral
}

// budget bounds how much of each category is rendered: the first Detailed
// changes in full, the next Listed as one line each, and the rest rolled up
// per file, at most Files of them. A brief (low-risk) category is never
// detailed and is bounded by BriefListed and BriefFiles instead, so it
// shrinks first. A negative bound is no bound.
type budget struct{ Detailed, Listed, Files, BriefListed, BriefFiles int }

// prettyBudget is the change log's own size: a reviewer reads the riskiest
// changes, the long tail stays one click away.
var prettyBudget = budget{Detailed: 25, Listed: 200, Files: -1, BriefListed: 200, BriefFiles: -1}

// bodyBudgets are tried in order until the body fits the host's limit: the
// low-risk categories shrink to their counts first, then the rest; the last
// keeps only the per-category counts.
var bodyBudgets = []budget{
	prettyBudget,
	{15, 50, 100, 20, 20},
	{10, 30, 50, 0, 5},
	{8, 20, 30, 0, 0},
	{5, 10, 15, 0, 0},
	{4, 5, 8, 0, 0},
	{3, 3, 5, 0, 0},
	{2, 0, 5, 0, 0},
	{1, 0, 3, 0, 0},
	{0, 3, 0, 0, 0},
	{0, 0, 0, 0, 0},
}

// bodyLimits are the most characters a pull request description holds.
var bodyLimits = map[api.MarkdownPlatform]int{
	api.MarkdownPlatformGitHub:      65536,
	api.MarkdownPlatformAzureDevOps: 4000,
}

// Pretty renders the report as a change log: a summary bar, then one section
// per category, the riskiest changes in full and the low-risk ones collapsed.
func (r Report) Pretty() api.Text {
	if len(r.hierarchySections()) > 0 {
		return r.render(unbounded)
	}
	return r.render(prettyBudget)
}

var unbounded = budget{Detailed: -1, Listed: -1, Files: -1, BriefListed: -1, BriefFiles: -1}

// Comment renders all review entries independently of PR description limits.
func (r Report) Comment(platform api.MarkdownPlatform) string {
	return api.RenderMarkdown(r.render(unbounded), api.MarkdownOptions{Platform: platform, NoColor: true})
}

// Body is the report as a pull request description for platform: the
// largest rendering that fits the host's description limit.
func (r Report) Body(platform api.MarkdownPlatform) (string, error) {
	limit, ok := bodyLimits[platform]
	if !ok {
		return "", fmt.Errorf("no pull request description limit for Markdown platform %q", platform)
	}
	var body string
	if sections := r.hierarchySections(); len(sections) > 0 {
		full := r.Comment(platform)
		if utf8.RuneCountInString(full) <= limit {
			return full, nil
		}
		return r.hierarchyDescription(sections, platform, limit)
	}
	for _, b := range bodyBudgets {
		if body = api.RenderMarkdown(r.render(b), api.MarkdownOptions{Platform: platform}); utf8.RuneCountInString(body) <= limit {
			return body, nil
		}
	}
	return "", fmt.Errorf("the change report needs %d characters even as category counts, over the %d a %s description holds", utf8.RuneCountInString(body), limit, platform)
}

func (r Report) render(b budget) api.Text {
	text := api.Text{}
	if r.Title != "" {
		text = text.Add(api.Heading{Level: 2, Content: api.Text{Content: r.Title}}).NewLine().NewLine()
	}
	if r.Summary != "" {
		text = text.Append(r.Summary).NewLine().NewLine()
	}
	if line := r.comparison(); line.String() != "" {
		text = text.Add(line).NewLine().NewLine()
	}
	sections := r.hierarchySections()
	if bar := r.bar(); len(sections) == 0 && bar.String() != "" {
		text = text.Add(bar).NewLine().NewLine()
	}
	for _, note := range r.Notes {
		text = text.Add(api.Admonition{Severity: api.SeverityNote, Body: api.Text{Content: note}}).NewLine().NewLine()
	}
	if len(sections) > 0 {
		for _, section := range sections {
			heading := fmt.Sprintf("%s (%d)", section.title, section.count)
			text = text.Add(api.Heading{Level: section.level, Content: api.Text{Content: heading}}).NewLine().NewLine()
			for _, change := range section.changes {
				entry := r.entry(change, false)
				entry.Level = section.level + 1
				text = text.Add(entry).NewLine().NewLine()
			}
		}
		return text
	}
	for _, group := range r.Groups {
		text = text.Add(r.section(view(group.Category), group.Changes, b)).NewLine().NewLine()
	}
	if len(r.Unclassified) > 0 {
		text = text.Add(r.section(categoryView{Title: "Unclassified", Brief: true}, r.Unclassified, b))
	}
	return text
}

func (r Report) comparison() api.Text {
	ref := func(ref Ref) api.Textable {
		name := ref.Name
		if name == "" && ref.SHA != "" {
			name = ref.SHA[:min(len(ref.SHA), 7)]
		}
		return api.Link{Href: ref.URL, Content: api.Text{}.Add(api.InlineCode(name))}
	}
	if r.Base.Name == "" && r.Base.SHA == "" {
		return api.Text{}
	}
	return api.Text{}.Add(ref(r.Base)).Append(" → ", "text-muted").Add(ref(r.Head))
}

func (r Report) bar() api.StatusBar {
	bar := api.StatusBar{}
	for _, group := range r.Groups {
		bar.Segments = append(bar.Segments, api.StatusSegment{Label: view(group.Category).Title, Count: len(group.Changes), Tone: severityTone(group.Severity)})
	}
	return bar
}

func (r Report) section(v categoryView, changes []Change, b budget) api.Text {
	text := api.Text{}.Add(api.Heading{Level: 3, Content: api.Text{Content: fmt.Sprintf("%s (%d)", v.Title, len(changes))}})
	detailed, listBound, fileBound := 0, b.BriefListed, b.BriefFiles
	if !v.Brief {
		detailed, listBound, fileBound = take(b.Detailed, len(changes)), b.Listed, b.Files
	}
	for _, change := range changes[:detailed] {
		text = text.NewLine().NewLine().Add(r.entry(change, false))
	}
	rest := changes[detailed:]
	listed := take(listBound, len(rest))
	list := api.List{}
	for _, change := range rest[:listed] {
		list.Items = append(list.Items, r.entry(change, true))
	}
	if fileBound != 0 {
		list.Items = append(list.Items, fileRollup(rest[listed:], fileBound)...)
	}
	if len(list.Items) > 0 {
		label := "Show " + plural(len(rest), "change")
		if detailed > 0 {
			label = "Show " + plural(len(rest), "more change")
		}
		text = text.NewLine().NewLine().Add(api.Collapsed{Label: label, Content: list})
	}
	return text
}

// take is how many of n items a bound allows.
func take(bound, n int) int {
	if bound < 0 {
		return n
	}
	return min(bound, n)
}

// fileRollup lists changes by file, most changes first: "path — 12 changes:
// a, b, c …", at most files lines, then how many files were left out.
func fileRollup(changes []Change, files int) []api.Textable {
	if len(changes) == 0 {
		return nil
	}
	byPath := map[string][]string{}
	var order []string
	for _, change := range changes {
		if byPath[change.Path] == nil {
			order = append(order, change.Path)
		}
		byPath[change.Path] = append(byPath[change.Path], change.Symbol)
	}
	slices.SortStableFunc(order, func(a, b string) int { return len(byPath[b]) - len(byPath[a]) })
	shown := take(files, len(order))
	var lines []api.Textable
	for _, path := range order[:shown] {
		symbols := slices.DeleteFunc(slices.Clone(byPath[path]), func(s string) bool { return s == "" })
		line := api.Text{}.Add(api.InlineCode(path)).Append(" — " + plural(len(byPath[path]), "change"))
		if len(symbols) > 0 {
			named := symbols[:min(3, len(symbols))]
			line = line.Append(": "+strings.Join(named, ", "), "text-muted")
			if len(symbols) > len(named) {
				line = line.Append(fmt.Sprintf(" +%d", len(symbols)-len(named)), "text-muted")
			}
		}
		lines = append(lines, line)
	}
	if left := len(order) - shown; left > 0 {
		lines = append(lines, api.Text{Content: fmt.Sprintf("… and %s", plural(left, "more file")), Style: "text-muted"})
	}
	return lines
}

func plural(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}

func (r Report) entry(change Change, brief bool) api.ChangeEntry {
	name := change.Symbol
	var title api.Textable
	if name == "" {
		name = change.Path
	} else if len(change.Hierarchy) > 0 {
		title = change.badges()
	} else if change.Path != "" {
		title = api.Text{Content: change.Path, Style: "text-muted"}
	}
	entry := api.ChangeEntry{
		Name: name, URL: change.URL, Title: title, Status: change.Status, Lines: change.Lines,
		Description: change.description(brief), Effects: change.effects(),
		Brief: brief, Level: 4,
	}
	for _, field := range change.Fields {
		entry.Fields.Rows = append(entry.Fields.Rows, api.FieldChange{Label: field.Label, Before: optionalCode(field.Before), After: optionalCode(field.After)})
	}
	if change.Impact != nil {
		for _, point := range change.Impact.EntryPoints {
			entry.Affects = append(entry.Affects, api.InlineCode(point.Name))
		}
	}
	for _, sha := range change.Commits {
		entry.Commits = append(entry.Commits, r.commit(sha))
	}
	return entry
}

func optionalCode(value string) api.Textable {
	if value == "" {
		return nil
	}
	return api.InlineCode(value)
}

func (r Report) commit(sha string) api.CommitRef {
	for _, commit := range r.Commits {
		if commit.SHA == sha {
			return commit
		}
	}
	return api.CommitRef{SHA: sha}
}

func (c Change) description(brief bool) api.Textable {
	text := api.Text{Content: c.Description}
	if c.Description != "" && slices.ContainsFunc(c.Evidence, func(e Evidence) bool {
		return e.Kind == "statement" || e.Kind == "edit" && (strings.HasPrefix(c.Description, "+") || strings.HasPrefix(c.Description, "-"))
	}) {
		text = api.Text{}.Add(api.Code{Language: "diff", Content: c.Description})
	}
	if c.Repeat != nil {
		text = joinSentence(text, fmt.Sprintf("Same edit at %d sites.", c.Repeat.Count))
		if !brief {
			sites := api.List{}
			for _, site := range c.Repeat.Sites {
				sites.Items = append(sites.Items, siteText(site))
			}
			text = text.NewLine().NewLine().Add(api.Collapsed{Label: "Show " + plural(len(c.Repeat.Sites), "site"), Content: api.Text{}.Add(sites).NewLine().NewLine().Add(api.Code{Content: c.Repeat.Sample, Language: "diff"})})
		}
	}
	for _, move := range c.Moves {
		text = joinSentence(text, moveSentence(move))
	}
	if brief && len(c.Tags) > 0 {
		tags := make([]string, len(c.Tags))
		for i, tag := range c.Tags {
			tags[i] = string(tag)
		}
		text = text.Append(" ("+strings.Join(tags, ", ")+")", "text-muted")
	}
	if text.String() == "" {
		return nil
	}
	return text
}

func joinSentence(text api.Text, sentence string) api.Text {
	if text.String() != "" {
		return text.Append(" " + sentence)
	}
	return text.Append(sentence)
}

func moveSentence(move Move) string {
	places := func(sites []Site) string {
		names := make([]string, len(sites))
		for i, site := range sites {
			names[i] = siteText(site).String()
		}
		return strings.Join(names, ", ")
	}
	statements := ""
	if move.Statements > 0 {
		statements = fmt.Sprintf(" (%d statements)", move.Statements)
	}
	switch move.Kind {
	case "extract":
		return fmt.Sprintf("Extracted from %s into %s%s.", places(move.From), places(move.To), statements)
	case "duplicate":
		return fmt.Sprintf("Duplicated from %s into %s%s.", places(move.From), places(move.To), statements)
	case "merge":
		return fmt.Sprintf("Merged %s into %s%s.", places(move.From), places(move.To), statements)
	case "rename":
		return fmt.Sprintf("Renamed from %s.", places(move.From))
	case "move":
		return fmt.Sprintf("Moved from %s to %s%s.", places(move.From), places(move.To), statements)
	}
	panic(fmt.Sprintf("unknown move kind %q", move.Kind))
}

func siteText(site Site) api.Text {
	label := site.Path
	if site.Symbol != "" {
		label = site.Symbol + " (" + site.Path + ")"
	}
	if site.Line > 0 && site.Symbol == "" {
		label = fmt.Sprintf("%s:%d", site.Path, site.Line)
	}
	return api.Text{}.Add(api.Link{Href: site.URL, Content: api.Text{Content: label}})
}

func (c Change) effects() api.Textable {
	if c.Impact == nil {
		return nil
	}
	impact := c.Impact
	var parts []string
	if impact.Callers > 0 {
		parts = append(parts, "Reached by "+plural(impact.Callers, "caller"))
	}
	for _, effect := range impact.EffectsAdded {
		parts = append(parts, "+"+effect)
	}
	for _, effect := range impact.EffectsRemoved {
		parts = append(parts, "−"+effect)
	}
	if impact.Truncated {
		parts = append(parts, "caller walk truncated")
	}
	if len(impact.Unresolved) > 0 {
		parts = append(parts, "unresolved: "+strings.Join(impact.Unresolved, ", "))
	}
	if len(parts) == 0 {
		return nil
	}
	return api.Text{Content: strings.Join(parts, " · "), Style: "text-muted"}
}
