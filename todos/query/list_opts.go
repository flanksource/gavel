// Package query owns the TODO list selector used by the Clicky entity's read operations.
package query

import (
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/types"
)

// ListOpts selects TODOs for reading. Clicky binds the `flag:` tags as Cobra
// flags and OpenAPI query parameters for the entity's list operation.
//
// Every facet is include/exclude rather than a single value, because that is
// what the dashboard's filter bar already offers and a selector that cannot say
// "everything except completed" cannot express the default view.
type ListOpts struct {
	// Dir and Project scope the list to one workspace, named by path or by its
	// project's short name. Naming neither lists every registered project;
	// resolving either is the caller's job — the selector does not know about
	// projects.
	Dir     string `flag:"dir" help:"Only this workspace directory; by default every registered project is listed"`
	Project string `flag:"project" help:"Only this registered project, by its short name (a project list id, e.g. clicky-ui); by default every registered project is listed"`

	Status        []string `flag:"status" help:"Only TODOs in these statuses"`
	ExcludeStatus []string `flag:"exclude-status" help:"Skip TODOs in these statuses"`
	Archived      bool     `flag:"archived" help:"Include archived TODOs, which are otherwise left out"`
	Priority      []string `flag:"priority" help:"Only TODOs at these severities" enum:"high,medium,low"`
	Label         []string `flag:"label" help:"Only TODOs carrying all of these labels"`
	ExcludeLabel  []string `flag:"exclude-label" help:"Skip TODOs carrying any of these labels"`

	// Since bounds by last activity, e.g. 24h or 7d. It reads the same field the
	// dashboard's activity range filters on.
	Since string `flag:"since" help:"Only TODOs active within this window (e.g. 24h, 7d)"`

	// Search is a case-insensitive substring match on the title.
	Search string `flag:"search" help:"Match TODO titles containing this text"`

	// A child TODO is listed under its parent rather than beside it, so a list
	// leaves children out unless it searches, names a Parent, or sets Children.
	//
	// Match compares Parent as a full TODO id. A caller taking a short id, alias
	// or title from a user resolves it to that id first, because only a provider
	// can say which TODO a reference names; the entity list does.
	Parent   string `flag:"parent" help:"Only the children of this TODO (ID, alias, or title)"`
	Children bool   `flag:"children" help:"Include child TODOs, which are otherwise listed only under their parent"`

	// Limit and Offset window the matched TODOs. A list spanning every project
	// is otherwise unbounded, and an agent reading it receives every body.
	Limit  int `flag:"limit" help:"Return at most this many TODOs" default:"50"`
	Offset int `flag:"offset" help:"Skip this many matching TODOs"`
}

// Page returns the window of matched TODOs the options select.
func (o ListOpts) Page(matched types.TODOS) (types.TODOS, error) {
	if o.Limit < 1 {
		return nil, fmt.Errorf("limit must be at least 1, got %d", o.Limit)
	}
	if o.Offset < 0 {
		return nil, fmt.Errorf("offset must not be negative, got %d", o.Offset)
	}
	start := min(o.Offset, len(matched))
	end := min(start+o.Limit, len(matched))
	return matched[start:end], nil
}

// Discovery projects the options onto the filter the provider can push down.
// Status, labels and archival are the facets the store understands; severity, recency
// and title matching are applied by Match afterwards. Keeping the projection
// explicit is what stops a caller assuming the returned rows are already fully
// filtered.
func (o ListOpts) Discovery() (todos.DiscoveryFilters, error) {
	filters := todos.DiscoveryFilters{IncludeLabels: trimAll(o.Label), ExcludeArchived: !o.Archived}
	include, err := parseStatuses(o.Status)
	if err != nil {
		return filters, err
	}
	exclude, err := parseStatuses(o.ExcludeStatus)
	if err != nil {
		return filters, err
	}
	filters.IncludeStatuses = include
	filters.ExcludeStatuses = exclude
	return filters, nil
}

// Match applies the facets the store cannot. `now` is passed rather than read so
// a caller filtering a page of rows gets one consistent clock for all of them.
func (o ListOpts) Match(todo *types.TODO, now time.Time) (bool, error) {
	if todo == nil {
		return false, nil
	}
	if priorities := trimAll(o.Priority); len(priorities) > 0 {
		if !containsFold(priorities, string(todo.Priority)) {
			return false, nil
		}
	}
	for _, label := range trimAll(o.ExcludeLabel) {
		if containsFold(todo.Labels, label) {
			return false, nil
		}
	}
	search := strings.TrimSpace(o.Search)
	if search != "" && !strings.Contains(strings.ToLower(todo.Title), strings.ToLower(search)) {
		return false, nil
	}
	if parent := strings.TrimSpace(o.Parent); parent != "" {
		if !strings.EqualFold(todo.ParentID, parent) {
			return false, nil
		}
	} else if todo.ParentID != "" && search == "" && !o.Children {
		return false, nil
	}
	if window := strings.TrimSpace(o.Since); window != "" {
		cutoff, err := ParseWindow(window, now)
		if err != nil {
			return false, err
		}
		last := lastActivity(todo)
		// A TODO that has never run has no activity to be recent, so a recency
		// filter excludes it rather than silently keeping it.
		if last.IsZero() || last.Before(cutoff) {
			return false, nil
		}
	}
	return true, nil
}

// Select lists the workspace's TODOs and returns the ones these options match.
func (o ListOpts) Select(ctx contextLister, now time.Time) (types.TODOS, error) {
	filters, err := o.Discovery()
	if err != nil {
		return nil, err
	}
	listed, err := ctx.List(filters)
	if err != nil {
		return nil, err
	}
	matched := make(types.TODOS, 0, len(listed))
	for _, todo := range listed {
		ok, err := o.Match(todo, now)
		if err != nil {
			return nil, err
		}
		if ok {
			matched = append(matched, todo)
		}
	}
	return matched, nil
}

// contextLister is the sliver of a provider Select needs, so the selector can be
// unit-tested without a database and without importing a provider construction
// seam.
type contextLister interface {
	List(filters todos.DiscoveryFilters) (types.TODOS, error)
}

// ParseWindow turns a relative window ("24h", "7d", "2w") into the cutoff before
// which a TODO is considered stale. Days and weeks are spelled out because
// time.ParseDuration stops at hours and a backlog is reasoned about in days.
func ParseWindow(window string, now time.Time) (time.Time, error) {
	raw := strings.ToLower(strings.TrimSpace(window))
	if raw == "" {
		return time.Time{}, fmt.Errorf("window is required")
	}
	multiplier := time.Duration(0)
	switch {
	case strings.HasSuffix(raw, "d"):
		multiplier = 24 * time.Hour
		raw = strings.TrimSuffix(raw, "d")
	case strings.HasSuffix(raw, "w"):
		multiplier = 7 * 24 * time.Hour
		raw = strings.TrimSuffix(raw, "w")
	}
	if multiplier > 0 {
		var count float64
		if _, err := fmt.Sscanf(raw, "%g", &count); err != nil || count <= 0 {
			return time.Time{}, fmt.Errorf("invalid window %q", window)
		}
		return now.Add(-time.Duration(count * float64(multiplier))), nil
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed <= 0 {
		return time.Time{}, fmt.Errorf("invalid window %q", window)
	}
	return now.Add(-parsed), nil
}

// TitleMatches returns the listed TODOs whose title is exactly title, ignoring
// case and surrounding space. A title is the last thing a reference is tried
// as, after the ids and aliases a provider resolves itself, and it is the
// caller's to decide what more than one match means.
func TitleMatches(listed types.TODOS, title string) types.TODOS {
	title = strings.TrimSpace(title)
	var matches types.TODOS
	for _, candidate := range listed {
		if candidate != nil && strings.EqualFold(strings.TrimSpace(candidate.Title), title) {
			matches = append(matches, candidate)
		}
	}
	return matches
}

func lastActivity(todo *types.TODO) time.Time {
	if todo.LastRun != nil {
		return *todo.LastRun
	}
	return time.Time{}
}

// parseStatuses accepts any *known* status, not just the assignable ones. A
// selector says which TODOs you mean, and "show me everything in progress" is a
// reasonable thing to mean even though `in progress` is projected from the last
// run and cannot be written.
func parseStatuses(values []string) ([]types.Status, error) {
	trimmed := trimAll(values)
	if len(trimmed) == 0 {
		return nil, nil
	}
	statuses := make([]types.Status, 0, len(trimmed))
	for _, value := range trimmed {
		status := types.Status(strings.ToLower(value))
		if !types.IsKnownStatus(status) {
			return nil, fmt.Errorf("unknown status %q", value)
		}
		statuses = append(statuses, status)
	}
	return statuses, nil
}

func trimAll(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func containsFold(haystack []string, needle string) bool {
	for _, value := range haystack {
		if strings.EqualFold(strings.TrimSpace(value), strings.TrimSpace(needle)) {
			return true
		}
	}
	return false
}
