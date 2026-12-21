package verify

import (
	"fmt"
	"runtime"

	"github.com/flanksource/gavel/slots"
)

func (c GavelConfig) SlotLimits() (slots.Limits, error) {
	global, err := LoadGlobalGavelConfig()
	if err != nil {
		return slots.Limits{}, err
	}
	cores := runtime.NumCPU()
	if global.Slots.Adaptive || global.Slots.Go != nil && global.Slots.Go.Adaptive {
		cores, err = slots.EffectiveCPUs()
		if err != nil {
			return slots.Limits{}, fmt.Errorf("resolve adaptive slot CPU capacity: %w", err)
		}
	}
	return slots.Resolve(global.Slots, c.Slots, cores)
}

func slotsSchema() map[string]any {
	value := func(description string) map[string]any {
		return map[string]any{
			"description": description + " A positive integer or a percentage (1% through 100%) of CPU cores, rounded down with a minimum of 1. Omit to leave this pool unlimited.",
			"oneOf": []any{
				map[string]any{"type": "integer", "minimum": 1},
				map[string]any{"type": "string", "pattern": `^([1-9][0-9]*|([1-9]|[1-9][0-9]|100)%)$`},
			},
		}
	}
	named := func(key string) map[string]any {
		return map[string]any{
			"type": "object", "description": "Independent machine-wide limits by " + key + " in ~/.gavel.yaml. Linter pools take precedence over tools. Unmatched commands use shared slots.",
			"propertyNames":        map[string]any{"pattern": slots.NamePattern},
			"additionalProperties": value("Maximum concurrent invocations."),
		}
	}
	return object("Machine-wide limits for concurrent test, lint and fixture command subprocesses. Worktrees share a project pool identified by their absolute git common directory. Waiting is logged with pool holders and excluded from subprocess timeouts. With no slots configured, no locks are taken.", map[string]any{
		"tools":   named("executable basename"),
		"linters": named("canonical linter name"),
		"global":  value("Maximum across all projects; read only from ~/.gavel.yaml. Project configuration cannot override it."),
		"go": object("Independent machine-wide pools for gavel-go-tool, configured in ~/.gavel.yaml.", map[string]any{
			"compile":  value("Maximum concurrent Go compilers."),
			"link":     value("Maximum concurrent Go linkers."),
			"adaptive": map[string]any{"type": "boolean", "description": "Scale Go tool capacity with host pressure and pause new tools while swapping."},
		}),
		"projectDefault": value("Default maximum per repository; read only from ~/.gavel.yaml."),
		"project":        value("Project's maximum, overriding the home projectDefault; it never bypasses the global pool."),
		"adaptive":       map[string]any{"type": "boolean", "description": "Enable CPU and memory pressure scheduling and terminate supervised tests during sustained swap activity. Read only from ~/.gavel.yaml. When global is omitted, the effective CPU count is the ceiling."},
		"cpuTarget": map[string]any{
			"description": "Busy share of host CPU time adaptive admission steers toward, from 10% to 95%; defaults to 75%. Read only from ~/.gavel.yaml.",
			"oneOf": []any{
				map[string]any{"type": "integer", "minimum": 10, "maximum": 95},
				map[string]any{"type": "string", "pattern": `^([1-8][0-9]|9[0-5])%?$`},
			},
		},
	})
}
