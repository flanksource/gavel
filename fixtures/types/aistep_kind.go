package types

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/ai"
	"github.com/flanksource/gavel/fixtures"
)

const aiKindName = "ai"

// AIStepFunc grades an acceptance-criteria checklist step.
type AIStepFunc func(fixtures.FixtureTest, fixtures.RunOptions) fixtures.FixtureResult

// AIKind is the `ai` kind. A checklist step (markdown `ai:` front matter, or a
// YAML step with criteria) is graded by its AIStepFunc; a YAML step with only a
// prompt is a plain prompt round-trip whose reply is the CEL root `output`.
// Either way the lazy runtime is resolved first, only when there is work to do.
type AIKind struct {
	grade AIStepFunc
}

// NewAIKind builds the ai kind around grade. The registered kind grades with
// RunAIStep; a test that must not reach a provider registers one around a fake
// with fixtures.DefaultKinds.Replace, keeping the runtime resolution real.
func NewAIKind(grade AIStepFunc) AIKind { return AIKind{grade: grade} }

func (AIKind) Name() string { return aiKindName }

func (AIKind) Icon() string { return "robot-ai" }

func (AIKind) Schema() json.RawMessage { return aiSchema }

func (k AIKind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	test := step.Test
	var prompt api.Prompt
	if test.Step != nil {
		var err error
		if test, prompt, err = applyAIConfig(ctx, step); err != nil {
			return fixtures.StepOutcome{}, err
		}
	}
	opts := step.Opts
	opts.Context = ctx
	plain := test.Step != nil && len(checklistItems(test)) == 0
	if (plain || len(checklistItems(test)) > 0) && opts.ResolveSpec != nil && opts.Spec == nil && (test.AI == nil || test.AI.Spec == nil) {
		runtime, err := opts.ResolveSpec(ctx)
		if err != nil {
			return fixtures.StepOutcome{}, fmt.Errorf("resolve AI fixture runtime: %w", err)
		}
		opts.Runtime = &runtime
	}
	if plain {
		return runAIPrompt(ctx, step, test, opts, prompt)
	}
	result := k.grade(test, opts)
	outputs := map[string]any{"passed": result.Status == task.StatusPASS}
	if checklist, ok := result.Metadata["checklist"]; ok {
		plain, err := fixtures.PlainValue(checklist)
		if err != nil {
			return fixtures.StepOutcome{Result: result}, err
		}
		outputs["checklist"] = plain
	}
	return fixtures.StepOutcome{Result: result, Outputs: outputs}, nil
}

// aiStepConfig is a YAML/JSON ai step: a model or full runtime spec, and a
// prompt, a criteria checklist, or both (the prompt then instructs the grader).
type aiStepConfig struct {
	Model       string    `json:"model,omitempty"`
	Spec        *api.Spec `json:"spec,omitempty"`
	Prompt      aiPrompt  `json:"prompt,omitzero"`
	Description string    `json:"description,omitempty"`
	Criteria    []string  `json:"criteria,omitempty"`
	Checklist   []string  `json:"checklist,omitempty"`
}

// applyAIConfig is the step's test with its config applied, and its prompt as
// it is sent when there is no checklist to grade.
func applyAIConfig(ctx context.Context, step *fixtures.StepContext) (fixtures.FixtureTest, api.Prompt, error) {
	cfg, err := fixtures.KindConfig[aiStepConfig](step)
	if err != nil {
		return step.Test, api.Prompt{}, err
	}
	var items []fixtures.ChecklistItem
	for _, text := range slices.Concat(cfg.Criteria, cfg.Checklist) {
		items = append(items, fixtures.ChecklistItem{Text: text})
	}
	if len(items) == 0 && cfg.Prompt.empty() {
		return step.Test, api.Prompt{}, fmt.Errorf("ai step %q declares neither a prompt nor criteria", step.Spec.ID)
	}
	prompt, err := cfg.Prompt.resolve(ctx, fixtureRepoPath(step.Test, step.Opts))
	if err != nil {
		return step.Test, api.Prompt{}, fmt.Errorf("ai step %q: %w", step.Spec.ID, err)
	}
	test := step.Test
	test.AI = &fixtures.FixtureAIConfig{Model: cfg.Model, Spec: cfg.Spec}
	test.AIStep = &fixtures.AIStepSpec{Prompt: prompt.User, Description: cfg.Description, Criteria: items}
	return test, prompt, nil
}

// runAIPrompt sends a plain prompt and exposes the reply as `output.text`
// (and `output.data` for structured output). Its verdict is the step's `cel:`.
// The prompt is recorded on the step before it is sent and the reply as its
// stdout, so a reply the step then fails on is still shown.
func runAIPrompt(ctx context.Context, step *fixtures.StepContext, test fixtures.FixtureTest, opts fixtures.RunOptions, prompt api.Prompt) (fixtures.StepOutcome, error) {
	now := time.Now()
	if err := step.SetDetail("prompt", map[string]any{"prompt": test.AIStep.Prompt}); err != nil {
		return fixtures.StepOutcome{}, err
	}
	runtime, config, err := resolveAISpec(test, opts, "fixture.prompt", prompt)
	if err != nil {
		return fixtures.StepOutcome{}, fmt.Errorf("resolve AI fixture runtime: %w", err)
	}
	provider, err := ai.NewProvider(config)
	if err != nil {
		return fixtures.StepOutcome{}, fmt.Errorf("build ai provider: %w", err)
	}
	defer ai.CloseProvider(provider) //nolint:errcheck
	resp, err := provider.Execute(ctx, runtime.Spec)
	if err != nil {
		return fixtures.StepOutcome{}, fmt.Errorf("ai prompt: %w", err)
	}
	if resp == nil {
		return fixtures.StepOutcome{}, fmt.Errorf("ai prompt returned no response")
	}
	fmt.Fprint(step.Stdout(), resp.Text)
	output := map[string]any{"text": resp.Text}
	if resp.StructuredData != nil {
		if output["data"], err = fixtures.PlainValue(resp.StructuredData); err != nil {
			return fixtures.StepOutcome{}, err
		}
	}
	result := fixtures.FixtureResult{Name: test.Name, Type: aiKindName, Status: task.StatusPASS, Start: &now,
		Duration: time.Since(now), Stdout: resp.Text, Test: test}
	return fixtures.StepOutcome{Result: result, Outputs: map[string]any{"output": output}}, nil
}

var aiSchema = json.RawMessage(`{
  "type": "object",
  "description": "Send a prompt to an AI agent (its reply is the CEL root output.text), or grade a criteria checklist.",
  "additionalProperties": false,
  "anyOf": [{"required": ["prompt"]}, {"required": ["criteria"]}, {"required": ["checklist"]}],
  "properties": {
    "model": {"type": "string", "description": "Model, e.g. cli:sonnet or api:gpt-5."},
    "spec": {"type": "object", "description": "Complete Captain runtime spec; replaces runner defaults."},
    "prompt": {"description": "What to ask, or a library prompt by name with the args its schema takes. A library prompt gives its instructions and output schema; its other settings do not apply.", "oneOf": [
      {"type": "string"},
      {"type": "object", "additionalProperties": false, "required": ["name"], "properties": {
        "name": {"type": "string", "minLength": 1, "description": "A prompt of the repository's .captain/prompts, your own captain prompts, or gavel's library."},
        "args": {"type": "object", "description": "The prompt's inputs, as its input schema declares them."}
      }}
    ]},
    "description": {"type": "string"},
    "criteria": {"type": "array", "items": {"type": "string"}},
    "checklist": {"type": "array", "items": {"type": "string"}}
  }
}`)
