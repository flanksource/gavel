package fixtures

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"sync"
)

// StepHook runs around every attempt of the steps a `hooks:` declaration
// selects, whatever their kind.
type StepHook interface {
	// Name is the `kind:` a hook declaration selects.
	Name() string
	// Schema is the JSON schema of the hook's config keys, validated at load.
	Schema() json.RawMessage
	// Before starts one attempt's hook state; an error fails the attempt
	// without running the step.
	Before(ctx context.Context, step *StepContext, config json.RawMessage) (HookRun, error)
}

// HookRun is one attempt's hook state.
type HookRun interface {
	// Env is added to the attempt's child env, over scope and trace env.
	Env() map[string]string
	// After sees the attempt's outcome; it may change outcome.Outputs,
	// outcome.Result.Metadata and export into the scope. Its error fails the
	// step, naming the hook.
	After(ctx context.Context, step *StepContext, outcome *StepOutcome) error
}

// HookSpec is one `hooks:` entry: the envelope keys plus the hook kind's
// config inline beside them.
type HookSpec struct {
	// Name is the merge key; empty means Kind.
	Name string `json:"name,omitempty"`
	// Kind is the registered StepHook; may be omitted when Name matches a
	// hook a lower layer declared.
	Kind string `json:"kind,omitempty"`
	// On selects the steps the hook wraps; nil wraps every step.
	On *HookSelector `json:"on,omitempty"`
	// Enabled false turns an inherited hook off; nil is enabled.
	Enabled *bool `json:"enabled,omitempty"`
	// Config is every non-envelope key, as a JSON object.
	Config json.RawMessage `json:"-"`
}

// HookSelector narrows a hook to steps by kind and id; both empty selects all,
// both set selects steps matching both.
type HookSelector struct {
	Kinds []string `json:"kinds,omitempty"`
	Steps []string `json:"steps,omitempty"`
}

// HookSpecKeys are a hook declaration's envelope keys; the rest is Config.
var HookSpecKeys = []string{"name", "kind", "on", "enabled"}

// Key is the name hooks merge by.
func (h HookSpec) Key() string {
	if h.Name != "" {
		return h.Name
	}
	return h.Kind
}

// IsEnabled reports whether the declaration is switched on.
func (h HookSpec) IsEnabled() bool { return h.Enabled == nil || *h.Enabled }

// Selects reports whether the hook wraps a step of this kind and id.
func (h HookSpec) Selects(kind, id string) bool {
	if h.On == nil {
		return true
	}
	if len(h.On.Kinds) > 0 && !slices.Contains(h.On.Kinds, kind) {
		return false
	}
	if len(h.On.Steps) > 0 && !slices.Contains(h.On.Steps, id) {
		return false
	}
	return true
}

func (h HookSpec) MarshalJSON() ([]byte, error) {
	fields := map[string]any{}
	if len(h.Config) > 0 && !bytes.Equal(bytes.TrimSpace(h.Config), []byte("null")) {
		if err := json.Unmarshal(h.Config, &fields); err != nil {
			return nil, fmt.Errorf("hook %s config: %w", h.Key(), err)
		}
	}
	if h.Name != "" {
		fields["name"] = h.Name
	}
	if h.Kind != "" {
		fields["kind"] = h.Kind
	}
	if h.On != nil {
		fields["on"] = h.On
	}
	if h.Enabled != nil {
		fields["enabled"] = *h.Enabled
	}
	return json.Marshal(fields)
}

func (h *HookSpec) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return fmt.Errorf("hook: want an object: %w", err)
	}
	type envelope HookSpec
	var env envelope
	head := map[string]json.RawMessage{}
	config := map[string]json.RawMessage{}
	for key, value := range fields {
		if slices.Contains(HookSpecKeys, key) {
			head[key] = value
			continue
		}
		config[key] = value
	}
	encoded, err := json.Marshal(head)
	if err != nil {
		return err
	}
	strict := json.NewDecoder(bytes.NewReader(encoded))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&env); err != nil {
		return fmt.Errorf("hook: %w", err)
	}
	*h = HookSpec(env)
	if len(config) > 0 {
		if h.Config, err = json.Marshal(config); err != nil {
			return err
		}
	}
	return nil
}

// HookRegistry maps hook `kind:` names to implementations.
type HookRegistry struct {
	mu    sync.RWMutex
	hooks map[string]StepHook
}

// DefaultHooks is the registry hook declarations resolve through.
var DefaultHooks = &HookRegistry{hooks: map[string]StepHook{}}

// RegisterHook adds a hook kind to DefaultHooks; a duplicate name panics.
func RegisterHook(hook StepHook) {
	DefaultHooks.mu.Lock()
	defer DefaultHooks.mu.Unlock()
	if _, exists := DefaultHooks.hooks[hook.Name()]; exists {
		panic(fmt.Sprintf("fixtures: hook %q registered twice", hook.Name()))
	}
	DefaultHooks.hooks[hook.Name()] = hook
}

// Replace swaps the hook registered under hook.Name() and returns the restore
// function; the seam tests use for fake hooks.
func (r *HookRegistry) Replace(hook StepHook) (restore func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	name := hook.Name()
	previous, existed := r.hooks[name]
	r.hooks[name] = hook
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if existed {
			r.hooks[name] = previous
			return
		}
		delete(r.hooks, name)
	}
}

// Lookup returns the hook registered under name.
func (r *HookRegistry) Lookup(name string) (StepHook, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	hook, ok := r.hooks[name]
	if !ok {
		return nil, fmt.Errorf("unknown hook kind %q (registered: %v); import the package that registers it", name, r.namesLocked())
	}
	return hook, nil
}

// Names lists the registered hook kinds, sorted.
func (r *HookRegistry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.namesLocked()
}

func (r *HookRegistry) namesLocked() []string {
	names := make([]string, 0, len(r.hooks))
	for name := range r.hooks {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
