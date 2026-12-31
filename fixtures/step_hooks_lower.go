package fixtures

import (
	"fmt"
	"slices"
)

// resolveStepHooks lowers a document's `hooks:` onto its steps: a step's
// hooks are the document's merged by Key with the step's own, kept when
// enabled and selecting the step, in the document's order with step-only
// hooks after (StepSpec.Hooks). Errors name the hook, and the step for a
// step's own layer.
func resolveStepHooks(document []HookSpec, steps []parsedStep) error {
	ids := map[string]bool{}
	for _, step := range steps {
		if step.spec.ID != "" {
			ids[step.spec.ID] = true
		}
	}
	if err := checkHookLayer(document, ids); err != nil {
		return err
	}
	for _, hook := range document {
		if hook.Kind == "" {
			return fmt.Errorf("hook %q names no kind", hook.Key())
		}
		if err := validateHookSpec(hook); err != nil {
			return err
		}
	}
	for _, step := range steps {
		if err := resolveHooksOf(document, step, ids); err != nil {
			return fmt.Errorf("%s: %w", step.label, err)
		}
	}
	return nil
}

func resolveHooksOf(document []HookSpec, step parsedStep, ids map[string]bool) error {
	if err := checkHookLayer(step.spec.Hooks, ids); err != nil {
		return err
	}
	merged, err := mergeStepHooks(document, step.spec.Hooks)
	if err != nil {
		return err
	}
	var resolved []HookSpec
	for _, hook := range merged {
		if !hook.IsEnabled() || !hook.Selects(step.spec.Kind, step.spec.ID) {
			continue
		}
		if step.spec.Background {
			if namesBackgroundStep(hook, step.spec) {
				return fmt.Errorf("hook %q selects a background step; hooks cannot wrap a background step", hook.Key())
			}
			continue
		}
		resolved = append(resolved, hook)
	}
	step.spec.Hooks = resolved
	return nil
}

// namesBackgroundStep reports whether a hook asks for the background step
// itself — by id in on.steps, or declared on the step — rather than selecting
// every step, which leaves background steps out.
func namesBackgroundStep(hook HookSpec, spec *StepSpec) bool {
	if hook.On != nil && slices.Contains(hook.On.Steps, spec.ID) {
		return true
	}
	return slices.ContainsFunc(spec.Hooks, func(own HookSpec) bool { return own.Key() == hook.Key() })
}

// mergeStepHooks merges a step's own hooks over the document's as one more
// layer (mergeHooks): an entry naming a document hook merges into it or drops
// it with `$patch: delete`; any other entry is a hook of this step alone and
// needs a kind.
func mergeStepHooks(document, own []HookSpec) ([]HookSpec, error) {
	for _, entry := range own {
		declared := slices.ContainsFunc(document, func(hook HookSpec) bool { return hook.Key() == entry.Key() })
		if !declared && entry.Kind == "" {
			return nil, fmt.Errorf("hook %q names no kind and the document declares no hook %q", entry.Key(), entry.Key())
		}
	}
	merged, err := mergeHooks(document, own)
	if err != nil {
		return nil, err
	}
	for _, hook := range merged {
		if err := validateHookSpec(hook); err != nil {
			return nil, err
		}
	}
	return merged, nil
}

// checkHookLayer refuses what one layer of declarations cannot mean: an
// entry with no key, two entries with one key, a selector naming a step the
// document does not have.
func checkHookLayer(layer []HookSpec, ids map[string]bool) error {
	seen := map[string]bool{}
	for i, hook := range layer {
		key := hook.Key()
		if key == "" {
			return fmt.Errorf("hook #%d declares neither name nor kind", i+1)
		}
		if seen[key] {
			return fmt.Errorf("hook %q is declared twice", key)
		}
		seen[key] = true
		if hook.On == nil {
			continue
		}
		for _, id := range hook.On.Steps {
			if !ids[id] {
				return fmt.Errorf("hook %q selects step %q, which the document does not have", key, id)
			}
		}
	}
	return nil
}

// validateHookSpec checks a declaration's kind is registered and its config
// matches that kind's schema.
func validateHookSpec(hook HookSpec) error {
	impl, err := DefaultHooks.Lookup(hook.Kind)
	if err != nil {
		return fmt.Errorf("hook %q: %w", hook.Key(), err)
	}
	if err := validateConfigSchema("hook", impl.Name(), impl.Schema(), hook.Config); err != nil {
		return fmt.Errorf("hook %q: %w", hook.Key(), err)
	}
	return nil
}
