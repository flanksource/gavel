package todos

import (
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/flanksource/gavel/todos/types"
	"github.com/flanksource/gavel/utils"
)

// DiscoveryFilters specifies criteria for filtering TODOs during discovery.
// Filters can include or exclude specific statuses to narrow down the set of TODOs to process.
type DiscoveryFilters struct {
	IncludeStatuses []types.Status
	ExcludeStatuses []types.Status
	IncludeLabels   []string
	// ParentID keeps only the children of the TODO with this ID.
	ParentID string
	// TopLevelOnly drops every TODO that has a parent.
	TopLevelOnly bool
	// ExcludeArchived drops archived TODOs. It is opt-in because resolving a
	// reference, unarchiving, or deduplicating synced TODOs must still find
	// them; the lists people read set it unless asked for archived TODOs.
	ExcludeArchived bool
	// UpdatedSince, when set, keeps only TODOs last updated at or after it.
	UpdatedSince time.Time
	Visibility   string
	CreatedBy    string
}

// IsEmpty returns true if no filters are configured.
func (filter DiscoveryFilters) IsEmpty() bool {
	return len(filter.IncludeStatuses) == 0 && len(filter.ExcludeStatuses) == 0 && len(filter.IncludeLabels) == 0 &&
		filter.ParentID == "" && !filter.TopLevelOnly && !filter.ExcludeArchived && filter.UpdatedSince.IsZero() && filter.Visibility == "" && filter.CreatedBy == ""
}

// Matches returns true if the given TODO matches the filter criteria.
// A TODO is excluded if its status matches any ExcludeStatuses.
// If IncludeStatuses is non-empty, the TODO must match at least one status to be included.
func (filters DiscoveryFilters) Matches(todo *types.TODO) bool {
	if (filters.Visibility != "" && filters.Visibility != todo.Visibility) || (filters.CreatedBy != "" && filters.CreatedBy != todo.CreatedBy) {
		return false
	}
	status := todo.Status

	// Check exclude filters
	for _, excludeStatus := range filters.ExcludeStatuses {
		if status == excludeStatus {
			return false
		}
	}

	// If include filters specified, check them
	if len(filters.IncludeStatuses) > 0 {
		included := false
		for _, includeStatus := range filters.IncludeStatuses {
			if status == includeStatus {
				included = true
				break
			}
		}
		if !included {
			return false
		}
	}

	if filters.TopLevelOnly && todo.ParentID != "" {
		return false
	}
	if filters.ExcludeArchived && todo.ArchivedAt != nil {
		return false
	}
	if filters.ParentID != "" && todo.ParentID != filters.ParentID {
		return false
	}
	// LastRun is the TODO's last update.
	if !filters.UpdatedSince.IsZero() && (todo.LastRun == nil || todo.LastRun.Before(filters.UpdatedSince)) {
		return false
	}

	if len(filters.IncludeLabels) > 0 {
		labels := todoLabels(todo)
		for _, want := range filters.IncludeLabels {
			if !stringInSlice(labels, want) {
				return false
			}
		}
	}

	return true
}

func todoLabels(todo *types.TODO) []string {
	if todo == nil {
		return nil
	}
	labels := append([]string(nil), todo.Labels...)
	if todo.Metadata == nil {
		return labels
	}
	switch value := todo.Metadata["labels"].(type) {
	case string:
		labels = append(labels, value)
	case []string:
		labels = append(labels, value...)
	case []any:
		for _, item := range value {
			if label, ok := item.(string); ok {
				labels = append(labels, label)
			}
		}
	}
	return labels
}

func stringInSlice(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

// DiscoverTODOs recursively discovers all TODO markdown files in the specified directory,
// parses them, applies filters, and returns a sorted list of matching TODOs.
// TODOs are sorted by priority (high to low) using the TODOS.Sort() method.
// Files that fail to parse are silently skipped.
func DiscoverTODOs(dir string, filters DiscoveryFilters) (types.TODOS, error) {
	var todos types.TODOS

	// Bounded: a nested checkout would surface a duplicate of every TODO.
	err := utils.WalkGitIgnoredBounded(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		todo, err := ParseTODO(path)
		if err != nil {
			return nil
		}
		if filters.Matches(todo) {
			todos = append(todos, todo)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	todos.Sort()
	return todos, nil
}
