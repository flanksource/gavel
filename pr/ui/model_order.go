// Orders model menus: captain's catalog by provider, then model name, then version, newest first,
// so each model's versions sit together rather than interleaved by release date.
package ui

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api/registry"
)

// versionNumber is a version's leading number, such as 4.5 in Gemini's 4.5-flash or DeepSeek's v4.
var versionNumber = regexp.MustCompile(`^v?(\d+(?:\.\d+)*)(?:-|$)`)

// modelVersion is what orders a model among its name's others.
type modelVersion struct {
	// name is its family and whatever of its version isn't the number, such as "gemini flash".
	name string
	// moving marks an alias such as gemini-flash-latest, which runs the name's newest version.
	moving bool
	number []int
	// snapshot is the date of a dated snapshot, such as 20251101; empty for the alias it pins.
	snapshot string
}

func versionOf(m registry.KnownModel) modelVersion {
	v := modelVersion{}
	rest := m.Version
	if match := versionNumber.FindStringSubmatch(rest); match != nil {
		for part := range strings.SplitSeq(match[1], ".") {
			n, _ := strconv.Atoi(part)
			v.number = append(v.number, n)
		}
		rest = strings.TrimPrefix(rest[len(match[0]):], "-")
	}
	if _, err := strconv.Atoi(rest); err == nil && rest != "" {
		v.snapshot, rest = rest, ""
	}
	if trimmed, ok := strings.CutSuffix(rest, "latest"); ok {
		v.moving, rest = true, strings.TrimSuffix(trimmed, "-")
	}
	v.name = strings.TrimSpace(m.Family + " " + rest)
	return v
}

// compareModels orders a by provider, then name, then version, newest first: a moving alias before
// every numbered version, and a version's alias before its dated snapshots.
func compareModels(a, b registry.KnownModel) int {
	va, vb := versionOf(a), versionOf(b)
	if c := cmp.Or(cmp.Compare(a.Provider, b.Provider), cmp.Compare(va.name, vb.name)); c != 0 {
		return c
	}
	if va.moving != vb.moving {
		if va.moving {
			return -1
		}
		return 1
	}
	if c := slices.Compare(vb.number, va.number); c != 0 {
		return c
	}
	return cmp.Or(cmp.Compare(va.snapshot, vb.snapshot), cmp.Compare(a.ID, b.ID))
}

// sortModelInfos orders models as compareModels does those captain's catalog knows, by the model
// each runs; ones it doesn't know keep their order, after those it does.
func sortModelInfos(models []ai.ModelInfo) {
	known := map[string]registry.KnownModel{}
	for _, m := range registry.KnownModels() {
		known[m.ID] = m
	}
	slices.SortStableFunc(models, func(a, b ai.ModelInfo) int {
		ka, okA := known[a.Runtime.Name]
		kb, okB := known[b.Runtime.Name]
		switch {
		case okA && okB:
			return compareModels(ka, kb)
		case okA:
			return -1
		case okB:
			return 1
		}
		return 0
	})
}
