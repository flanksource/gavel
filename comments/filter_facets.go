package comments

import (
	"fmt"
	"slices"
	"strings"
)

// TargetKinds are where a thread lives, as the inbox places it: a file in
// the scope, an image (a file with an image extension, or any region
// selector), or a page.
var TargetKinds = []string{"file", "page", "image"}

// SplitFacet splits a list filter's values into those it includes and those
// it excludes, which carry a "-" prefix.
func SplitFacet(values []string) (include, exclude []string) {
	for _, value := range values {
		if name, excluded := strings.CutPrefix(value, "-"); excluded {
			exclude = append(exclude, name)
		} else {
			include = append(include, value)
		}
	}
	return include, exclude
}

// validateFacets refuses a list filter value that is empty or, for the
// facets with a fixed vocabulary, names nothing a thread can have.
func validateFacets(f Filter) error {
	facets := []struct {
		name    string
		values  []string
		allowed []string
	}{
		{"phase", f.Phase, []string{string(Active), string(AwaitingOutcome), string(Final)}},
		{"status", f.Status, nil},
		{"author", f.Author, nil},
		{"kind", f.Kind, TargetKinds},
	}
	for _, facet := range facets {
		for _, value := range facet.values {
			name := strings.TrimPrefix(value, "-")
			if strings.TrimSpace(name) == "" {
				return fmt.Errorf("%w: %s filter has an empty value in %q", ErrInvalid, facet.name, facet.values)
			}
			if facet.allowed != nil && !slices.Contains(facet.allowed, name) {
				return fmt.Errorf("%w: %s filter value %q is not one of %s", ErrInvalid, facet.name, name, strings.Join(facet.allowed, ", "))
			}
		}
	}
	return nil
}
