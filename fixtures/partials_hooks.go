package fixtures

import (
	"encoding/json"
	"fmt"
	"slices"
)

// patchDirectiveKey is the strategic-merge directive a hook entry may carry:
// `$patch: delete` drops the inherited hook of that name, `$patch: replace`
// discards its inherited fields instead of merging into them.
const patchDirectiveKey = "$patch"

// mergeHooks layers top's hooks over base's by key (name, defaulting to kind).
// Hooks only top names are added, hooks only base names are kept, and a hook
// both name merges field by field, its inline config key-wise and recursively.
func mergeHooks(base, top []HookSpec) ([]HookSpec, error) {
	out, err := normalizeHooks(base)
	if err != nil {
		return nil, err
	}
	top, err = normalizeHooks(top)
	if err != nil {
		return nil, err
	}
	for _, hook := range top {
		directive, hook, err := takePatchDirective(hook)
		if err != nil {
			return nil, err
		}
		at := slices.IndexFunc(out, func(h HookSpec) bool { return h.Name == hook.Name })
		switch {
		case directive == "delete":
			if at >= 0 {
				out = slices.Delete(out, at, at+1)
			}
		case at < 0 || directive == "replace":
			out = replaceOrAppendHook(out, at, hook)
		default:
			if out[at], err = mergeHookSpec(out[at], hook); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func replaceOrAppendHook(hooks []HookSpec, at int, hook HookSpec) []HookSpec {
	if at < 0 {
		return append(hooks, hook)
	}
	hooks[at] = hook
	return hooks
}

func normalizeHooks(hooks []HookSpec) ([]HookSpec, error) {
	out := slices.Clone(hooks)
	seen := map[string]bool{}
	for i := range out {
		key := out[i].Key()
		if key == "" {
			return nil, fmt.Errorf("hook #%d declares neither name nor kind", i+1)
		}
		if seen[key] {
			return nil, fmt.Errorf("hook %q is declared twice", key)
		}
		seen[key] = true
		out[i].Name = key
	}
	return out, nil
}

// takePatchDirective removes `$patch` from a hook's config and returns it.
func takePatchDirective(hook HookSpec) (string, HookSpec, error) {
	config, err := hookConfig(hook)
	if err != nil {
		return "", hook, err
	}
	raw, ok := config[patchDirectiveKey]
	if !ok {
		return "", hook, nil
	}
	directive, ok := raw.(string)
	if !ok || (directive != "delete" && directive != "replace") {
		return "", hook, fmt.Errorf("hook %s: %s must be delete or replace, got %v", hook.Key(), patchDirectiveKey, raw)
	}
	delete(config, patchDirectiveKey)
	if hook.Config, err = encodeHookConfig(config); err != nil {
		return "", hook, err
	}
	return directive, hook, nil
}

func mergeHookSpec(base, top HookSpec) (HookSpec, error) {
	out := base
	if top.Kind != "" {
		out.Kind = top.Kind
	}
	if top.On != nil {
		out.On = top.On
	}
	if top.Enabled != nil {
		out.Enabled = top.Enabled
	}
	baseConfig, err := hookConfig(base)
	if err != nil {
		return HookSpec{}, err
	}
	topConfig, err := hookConfig(top)
	if err != nil {
		return HookSpec{}, err
	}
	out.Config, err = encodeHookConfig(mergeObjects(baseConfig, topConfig))
	return out, err
}

func hookConfig(hook HookSpec) (map[string]any, error) {
	config := map[string]any{}
	if len(hook.Config) == 0 {
		return config, nil
	}
	if err := json.Unmarshal(hook.Config, &config); err != nil {
		return nil, fmt.Errorf("hook %s config: %w", hook.Key(), err)
	}
	return config, nil
}

func encodeHookConfig(config map[string]any) (json.RawMessage, error) {
	if len(config) == 0 {
		return nil, nil
	}
	return json.Marshal(config)
}

// mergeObjects layers top over base: objects merge key-wise, null in top
// deletes the key, anything else (scalars, lists) in top replaces base's.
func mergeObjects(base, top map[string]any) map[string]any {
	out := make(map[string]any, len(base)+len(top))
	for key, value := range base {
		out[key] = value
	}
	for key, value := range top {
		if value == nil {
			delete(out, key)
			continue
		}
		if topObject, ok := value.(map[string]any); ok {
			baseObject, _ := out[key].(map[string]any)
			value = mergeObjects(baseObject, topObject)
		}
		out[key] = value
	}
	return out
}
