package fixtures

import (
	"encoding/json"
	"fmt"

	"github.com/goccy/go-yaml"
)

// UnmarshalYAML reads a front-matter `hooks:` entry through HookSpec's JSON
// form, so a markdown file and a YAML document accept the same declaration.
func (h *HookSpec) UnmarshalYAML(data []byte) error {
	encoded, err := yaml.YAMLToJSON(data)
	if err != nil {
		return fmt.Errorf("hook: %w", err)
	}
	return h.UnmarshalJSON(encoded)
}

// MarshalYAML writes the hook through its JSON form, keeping the inline config
// that `json:"-"` hides from a YAML encoder.
func (h HookSpec) MarshalYAML() (any, error) {
	encoded, err := h.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return nil, fmt.Errorf("hook %s: %w", h.Key(), err)
	}
	return fields, nil
}

// resolveMarkdownIncludes merges ParseOptions.Includes, the front matter's
// include: and the front matter itself, lowest first, into a copy of the front
// matter (env, runsOn, traces, connections, hooks). `defaults:` has no markdown
// equivalent, so a partial that sets it is refused. A nil front matter with no
// caller includes stays nil.
func resolveMarkdownIncludes(name, sourceDir string, frontMatter *FrontMatter, opts ParseOptions) (*FrontMatter, error) {
	if frontMatter == nil && len(opts.Includes) == 0 {
		return nil, nil
	}
	merged := FrontMatter{}
	if frontMatter != nil {
		merged = *frontMatter
	}
	top := layer{
		layerSettings: layerSettings{Env: merged.Env, RunsOn: merged.RunsOn, Traces: merged.Traces},
		Connections:   merged.Connections,
		Hooks:         merged.Hooks,
	}
	resolved, err := mergeIncludes(includeSource{label: name, dir: sourceDir}, merged.Include, top, opts)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if resolved.Defaults != nil {
		return nil, fmt.Errorf("%s: an included partial sets defaults:, which markdown fixtures do not support", name)
	}
	merged.Env, merged.RunsOn, merged.Traces = resolved.Env, resolved.RunsOn, resolved.Traces
	merged.Connections, merged.Hooks, merged.Include = resolved.Connections, resolved.Hooks, nil
	return &merged, nil
}

// lowerMarkdownHooks gives every row of a markdown tree its own selected hooks
// (FixtureTest.Hooks, read by StepSpec): the front matter's hooks filtered by
// each row's kind. Every row runs through runStep, so every row is wrapped,
// except the `params:` form step, as in a YAML document. Rows carry no step id,
// so a hook selecting `on.steps` is a load error.
func lowerMarkdownHooks(file *FixtureNode, document []HookSpec) error {
	if len(document) == 0 {
		return nil
	}
	var tests []*FixtureTest
	var steps []parsedStep
	file.Walk(func(node *FixtureNode) {
		if node.Test.Step != nil && node.Test.Step.ID == ParamsStepID {
			return
		}
		spec := node.Test.StepSpec()
		spec.Hooks = nil
		tests = append(tests, node.Test)
		steps = append(steps, parsedStep{label: fmt.Sprintf("%q", node.Name), spec: &spec})
	})
	if err := resolveStepHooks(document, steps); err != nil {
		return err
	}
	for i, test := range tests {
		test.Hooks = steps[i].spec.Hooks
		if test.Step != nil {
			test.Step.Hooks = test.Hooks
		}
	}
	return nil
}
