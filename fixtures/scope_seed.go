package fixtures

import (
	"fmt"
	"maps"
	"slices"
)

// ScopeSeed is what of a fixture scope a step run in another worker reads:
// the earlier steps' outputs (`steps.<id>`, the step-id roots) and the
// variables the scope holds over the host's process environment, with the
// step that exported each.
type ScopeSeed struct {
	Outputs map[string]map[string]any `json:"outputs,omitempty"`
	Env     map[string]string         `json:"env,omitempty"`
	// Origins are the steps that exported Env's variables, by name; a
	// variable without one was seeded (front matter, setup).
	Origins map[string]string `json:"origins,omitempty"`
	// Events are what started the run (the `events` and `batch` roots).
	Events *EventBatch `json:"events,omitempty"`
}

// captureScopeSeed is scope as a seed: every step's outputs, and every
// variable that is not base's (the host's process environment) unchanged.
func captureScopeSeed(scope *StepScope, base []string) ScopeSeed {
	process := NewEnv(base).Map()
	seed := ScopeSeed{Outputs: map[string]map[string]any{}, Env: map[string]string{}, Origins: map[string]string{}}
	exported := scope.Env.Exported()
	for name, value := range scope.Env.Map() {
		inherited, ok := process[name]
		if origin := exported[name]; origin != "" {
			seed.Env[name], seed.Origins[name] = value, origin
		} else if !ok || inherited != value {
			seed.Env[name] = value
		}
	}
	scope.mu.Lock()
	defer scope.mu.Unlock()
	for id, outputs := range scope.outputs {
		seed.Outputs[id] = outputs
	}
	seed.Events = scope.batch
	return seed
}

// seededScope is a scope over base (the worker's process environment) holding
// seed: its variables, its exports under their steps, and its outputs.
func seededScope(seed ScopeSeed, base []string) (*StepScope, error) {
	pairs := slices.Clone(base)
	for _, name := range slices.Sorted(maps.Keys(seed.Env)) {
		if seed.Origins[name] == "" {
			pairs = append(pairs, name+"="+seed.Env[name])
		}
	}
	scope := NewStepScope(pairs)
	if seed.Events != nil {
		roots, err := seed.Events.roots()
		if err != nil {
			return nil, fmt.Errorf("scope seed: %w", err)
		}
		scope.batch, scope.events = seed.Events, roots
	}
	for _, name := range slices.Sorted(maps.Keys(seed.Origins)) {
		value, ok := seed.Env[name]
		if !ok {
			return nil, fmt.Errorf("scope seed: %s is exported by step %q but has no value", name, seed.Origins[name])
		}
		if err := scope.Env.Export(seed.Origins[name], name, value, true); err != nil {
			return nil, fmt.Errorf("scope seed: %w", err)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(seed.Outputs)) {
		if err := scope.SetOutputs(id, seed.Outputs[id], nil); err != nil {
			return nil, fmt.Errorf("scope seed: %w", err)
		}
	}
	return scope, nil
}

// scopeChanges is what scope gained over the seed it started from: the
// outputs of the steps the seed did not hold, and every variable exported
// since, with its step.
func scopeChanges(scope *StepScope, seed ScopeSeed) (map[string]map[string]any, map[string]ExportRecord) {
	outputs := map[string]map[string]any{}
	scope.mu.Lock()
	for id, out := range scope.outputs {
		if _, seeded := seed.Outputs[id]; !seeded {
			outputs[id] = out
		}
	}
	scope.mu.Unlock()
	exports := map[string]ExportRecord{}
	env := scope.Env.Map()
	for name, origin := range scope.Env.Exported() {
		if seed.Origins[name] != origin || seed.Env[name] != env[name] {
			exports[name] = ExportRecord{Value: env[name], Step: origin}
		}
	}
	return outputs, exports
}
