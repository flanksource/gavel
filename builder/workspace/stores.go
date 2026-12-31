package workspace

import (
	"fmt"
	"slices"
)

// CacheStores are an organization's shared cache stores, by the subdirectory
// each takes in a cache volume and a store generation: the Go module cache
// (GOMODCACHE), the Go build and test cache (GOCACHE), the pnpm store and the
// golangci-lint cache (GOLANGCI_LINT_CACHE).
var CacheStores = []string{"go-mod", "go-build", "pnpm", "golangci-lint"}

// CheckStores requires each name to be a distinct cache store.
func CheckStores(names []string) error {
	for i, name := range names {
		if !slices.Contains(CacheStores, name) {
			return fmt.Errorf("unknown cache store %q, want one of %v", name, CacheStores)
		}
		if slices.Contains(names[:i], name) {
			return fmt.Errorf("cache store %q listed twice", name)
		}
	}
	return nil
}
