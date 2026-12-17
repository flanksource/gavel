package proxygrant

import (
	"slices"
	"strings"
)

type Publication struct {
	Ref                 string
	Shared, Interactive bool
}

// cacheStores are the stores of a cache volume gavel-proxy can publish back.
var cacheStores = []string{"go-mod", "go-build", "pnpm", "golangci-lint"}

// PublishStores is what a cache volume of spec may publish back into its organization's shared
// caches: every store when spec is of its repository's default branch, which only reviewed code
// reaches, and none for another ref, a run of no ref, or a sandbox runs of any ref share.
func PublishStores(spec Publication, defaultBranch string) []string {
	if spec.Interactive || spec.Shared || defaultBranch == "" || strings.TrimPrefix(spec.Ref, "refs/heads/") != defaultBranch {
		return nil
	}
	return slices.Clone(cacheStores)
}
