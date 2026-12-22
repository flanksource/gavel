package proxygrant

import (
	"slices"
	"strings"
)

// Publication is the consumer of a cache volume. Kind is the kind of its sandbox run, empty when it
// belongs to no run.
type Publication struct {
	Kind, Ref           string
	Shared, Interactive bool
}

// cacheStores are the stores of a cache volume gavel-proxy can publish back.
var cacheStores = []string{"go-mod", "go-build", "pnpm", "golangci-lint"}

// publishingKinds are the kinds of run that may publish: those that only run the commit's own code.
var publishingKinds = []string{"test", "lint", "push-check"}

// PublishStores is what a cache volume of spec may publish back into its organization's shared
// caches: every store when spec is a test, lint or push-check run of its repository's default
// branch, and none for another kind of run, such as an agent's, for another ref, a run of no ref,
// or a sandbox runs of any ref share.
func PublishStores(spec Publication, defaultBranch string) []string {
	if !slices.Contains(publishingKinds, spec.Kind) || spec.Interactive || spec.Shared ||
		defaultBranch == "" || strings.TrimPrefix(spec.Ref, "refs/heads/") != defaultBranch {
		return nil
	}
	return slices.Clone(cacheStores)
}
