package verify

import (
	"slices"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/commons/merge"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/runconfig"
)

// Merge layers one .gavel.yaml config value over another: the override's set
// fields win, its unset fields leave the base intact, and nested structures merge
// field by field so naming one setting never erases its siblings.
//
// It is structural — derived from the struct definitions rather than restated per
// type — so adding a field to any config type needs no merge code, and cannot be
// silently forgotten by a merge function that was not updated. configPolicy names
// the handful of rules structure cannot express.
func Merge[T any](base, override T) T {
	return merge.Apply(base, override, configPolicy())
}

// MergeGavelConfig layers override onto base. Config resolution calls it once per
// .gavel.yaml found, lowest precedence first: built-in defaults, the user's home
// config, the git root's, then the target directory's.
func MergeGavelConfig(base, override GavelConfig) GavelConfig {
	out := Merge(base, override)
	out.RuntimeLayers = slices.Clone(base.RuntimeLayers)
	if len(out.RuntimeLayers) == 0 {
		out.RuntimeLayers = append(out.RuntimeLayers, base.runtimeLayer())
	}
	if len(override.RuntimeLayers) > 0 {
		out.RuntimeLayers = append(out.RuntimeLayers, override.RuntimeLayers...)
	} else {
		out.RuntimeLayers = append(out.RuntimeLayers, override.runtimeLayer())
	}
	return out
}

// configPolicy is the merge policy for every .gavel.yaml type. It is the spec
// policy — pointers to scalars mean "explicitly set", so `enabled: false` in a
// repo config turns something off — plus PromptSpec, the one config type whose
// layering is a domain rule the structure cannot express.
//
// The lists that accumulate across layers instead of being replaced say so on the
// field, with a `merge:"append"` tag.
//
// A RemoteRunner is indivisible: its identity and known hosts belong to its url,
// so a later layer naming a runner replaces it rather than mixing credentials.
// A RemoteTarget is too: mixing a docker image from one layer with a
// kubernetes runtime from another would make a target no layer described.
func configPolicy() merge.Policy {
	return api.MergePolicy().With(merge.Policy{
		Merger:  []any{PromptSpec{}, processruntime.Options{}, runconfig.Test{}, runconfig.Lint{}, LintLinterConfig{}},
		Replace: []any{RemoteRunner{}, RemoteTarget{}},
	})
}

func (c LintLinterConfig) Merge(override LintLinterConfig) LintLinterConfig {
	type structural LintLinterConfig
	out := LintLinterConfig(merge.Apply(structural(c), structural(override), configPolicy()))
	out.Config = merge.Apply(c.Config, override.Config, merge.Policy{})
	return out
}
