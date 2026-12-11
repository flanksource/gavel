// Package prompt owns gavel's todo prompts as captain dotprompt templates, and
// the Catalog that resolves a prompt NAME to the template, behaviour class, and
// result envelope it runs with.
//
// Name and class are separate axes. Template selection used to be keyed off
// types.RunMode, which made "which prompt runs" and "how the run behaves" the
// same thing: a third prompt required a fourth behaviour class, and a fourth
// class required widening a database CHECK constraint. A prompt now declares its
// class, so any number of prompts can share one — triage is plan-class, like the
// plan prompt, and neither commits nor verifies.
//
// The lifecycle resolves runtime frontmatter before Render fills the conversation.
// The per-todo sections are assembled in Go and injected as {{{body}}}; the
// prompt's structured-output envelope schema rides on the request as a native
// SchemaJSON field (never in the prompt text) so .gavel.yaml overrides and the
// dashboard's editable prompt cannot break the output contract, and each driver
// delivers it the way its LLM supports.
package prompt

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	captainai "github.com/flanksource/captain/pkg/ai"
	dotprompt "github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/prompts"
	"github.com/flanksource/gavel/prompts/library"
	"github.com/flanksource/gavel/todos/types"
)

//go:embed todos-run.prompt
var runTemplate string

//go:embed todos-plan.prompt
var planTemplate string

//go:embed todos-triage.prompt
var triageTemplate string

//go:embed todos-triage-new.prompt
var triageNewTemplate string

// Options configures Render.
type Options struct {
	WorkDir string
	// FrontmatterOnly avoids reading context templates while resolving runtime declarations.
	FrontmatterOnly bool
	// Prompt names the template to render. Empty means the default run prompt.
	// It is independent of Mode: several prompts share one behaviour class.
	Prompt string
	// Events is the vocabulary of the envelope's event: the lifecycle step's
	// declared events, enumerated in the run's schema.
	Events []string
	// RawFixture renders each verification fixture verbatim, for a prompt that
	// reviews it rather than runs it.
	RawFixture bool
	Mode       types.RunMode // ModeRun or ModePlan
	// Spec is the canonical Captain run configuration. Render consumes
	// Prompt.User as the TODO body override and preserves the resolved runtime.
	Spec api.Spec
	// Template is the resolved .gavel.yaml override source (spec.Resolved.Template);
	// empty renders the embedded default for Mode.
	Template string
	// ExistingPlan is the current content of the todo's recorded plan file (plan
	// mode only); empty means the todo has no prior plan.
	ExistingPlan string
	// Backlog is a compact index of the other open TODOs in the workspace, so a
	// triage run can spot duplicates. Empty omits the section.
	Backlog string
	// Labels is the workspace's label taxonomy, rendered by
	// todos.LabelTaxonomySection. It is the closed vocabulary a triage run may
	// propose from — the same list the write side holds it to. Empty omits the
	// section, which is also what stops an agent proposing labels it would then be
	// rejected for.
	Labels string
	// Inputs are the lifecycle step's declared template variables, evaluated
	// from the todo. They are folded over the built-in variables above, so a
	// step that declares `existingPlan` decides what the template sees.
	Inputs map[string]any
}

// Default returns the embedded .prompt source for a built-in prompt name. It is
// the lowest template layer: todos/headless renders its frontmatter to seed the run
// spec, and Render falls back to it when no .gavel.yaml override supplies a
// template.
//
// It takes a name rather than a mode because several prompts share a mode; the
// mode no longer identifies a template.
func Default(name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		name = DefaultName
	}
	for _, def := range builtins() {
		if def.Name == name {
			return def.Builtin, nil
		}
	}
	return "", fmt.Errorf("prompt %q has no built-in template", name)
}

// TemplateData is the variable set every todo prompt template renders against.
// It is exported because todos/headless renders the same templates' frontmatter with
// the same variables, and a template that computes its frontmatter would resolve
// differently against a divergent set.
func TemplateData(todoList []*types.TODO, opts Options) (map[string]any, error) {
	var body string
	if !opts.FrontmatterOnly && len(todoList) > 0 {
		var err error
		body, err = Sections(todoList, opts.WorkDir, opts.RawFixture)
		if err != nil {
			return nil, err
		}
	}
	data := map[string]any{
		"multiple":     len(todoList) > 1,
		"count":        len(todoList),
		"body":         body,
		"existingPlan": opts.ExistingPlan,
		"backlog":      opts.Backlog,
		"labels":       opts.Labels,
	}
	for name, value := range opts.Inputs {
		data[name] = value
	}
	return data, nil
}

// promptName is the name Render reports in errors and stamps on the request.
//
// An unnamed prompt falls back to the one matching the behaviour class, not to
// the default: before prompts had names the mode WAS the selector, so a caller
// that supplies only Mode must keep getting the template it always got. Falling
// back to DefaultName instead would silently hand a plan-mode run the run prompt.
func (o Options) promptName() string {
	if name := strings.TrimSpace(o.Prompt); name != "" {
		return name
	}
	if o.Mode != "" {
		return string(o.Mode)
	}
	return DefaultName
}

// Render renders the named prompt for a group of todos and returns the full
// captain request: the resolved runtime, the effort directive leading the body,
// and the prompt's envelope schema as a native field. A single todo keeps plain framing; several
// are numbered so the agent can address each in turn.
func Render(todoList []*types.TODO, opts Options) (captainai.Request, captainai.Config, error) {
	if len(todoList) == 0 {
		return captainai.Request{}, captainai.Config{}, fmt.Errorf("no todos supplied")
	}
	if err := validateReviewComments(todoList); err != nil {
		return captainai.Request{}, captainai.Config{}, err
	}
	template, err := templateSource(opts)
	if err != nil {
		return captainai.Request{}, captainai.Config{}, err
	}

	data, err := TemplateData(todoList, opts)
	if err != nil {
		return captainai.Request{}, captainai.Config{}, err
	}
	rendered, _, err := dotprompt.Load(template).Render(dotprompt.RenderOptions{Data: data, Declared: true})
	if err != nil {
		return captainai.Request{}, captainai.Config{}, fmt.Errorf("render todos %s prompt: %w", opts.promptName(), err)
	}

	user := rendered.Prompt.User
	if opts.Spec.Fields().Has("/prompt") || opts.Spec.Fields().Has("/prompt/user") {
		user = opts.Spec.Prompt.User
	}
	if strings.TrimSpace(user) == "" {
		return captainai.Request{}, captainai.Config{}, fmt.Errorf("todos %s generation requires a prompt body", opts.promptName())
	}
	req := opts.Spec

	schema, err := EnvelopeSchemaJSON(opts.Events)
	if err != nil {
		return captainai.Request{}, captainai.Config{}, err
	}
	// The envelope schema rides as a native field, never appended to the prompt
	// text: the driver delivers it the way its LLM supports, and a hostile
	// template/body override cannot touch a separate field. It is set identically
	// on every turn of the run session (see the executor), which is what the
	// claude-agent per-turn byte-equality guard requires.
	prURL, err := linkedPRURL(todoList)
	if err != nil {
		return captainai.Request{}, captainai.Config{}, err
	}
	req.Prompt.User = user
	req.Prompt.SchemaJSON = schema
	req.Prompt.Source = "todos." + opts.promptName()
	if prURL != "" {
		req.Prompt.Metadata = maps.Clone(req.Prompt.Metadata)
		if req.Prompt.Metadata == nil {
			req.Prompt.Metadata = map[string]string{}
		}
		req.Prompt.Metadata[PRURLMetadataKey] = prURL
	}
	if err := req.Validate(); err != nil {
		return captainai.Request{}, captainai.Config{}, fmt.Errorf("validate todos %s spec: %w", opts.promptName(), err)
	}
	tier := string(req.Effort)
	if tier == "" {
		tier = "medium"
	}
	if slices.Contains(effortDirectiveTiers, tier) {
		dir := opts.WorkDir
		if dir == "" {
			dir = "."
		}
		directive, err := library.Render(context.Background(), library.RenderOptions{Directory: dir, Name: "todos-effort", Data: map[string]any{tier: true}})
		if err != nil {
			return captainai.Request{}, captainai.Config{}, err
		}
		req.Prompt.User = effortBlocks.Wrap("effort", directive.User) + "\n\n" + withoutEffortDirectives(user)
	}
	return req, captainai.Config{Model: req.Model, Budget: req.Budget}, nil
}

// PRURLMetadataKey is the prompt metadata key carrying the URL of the PR the
// rendered todos are linked to. Prompt-context hooks match on it rather than on
// the rendered prose, which a template override is free to reword.
const PRURLMetadataKey = "gavel.pr.url"

// PRWriteMetadataKey is set to "true" on a run that commits and pushes each
// completed turn to its linked PR, so the PR context hook can tell the agent how
// its work is published and which threads it may report addressed.
const PRWriteMetadataKey = "gavel.pr.write"

// linkedPRURL is the one PR the todos are linked to, or "" when none is. Todos
// linked to different PRs cannot share a run: it works on one source branch.
func linkedPRURL(todoList []*types.TODO) (string, error) {
	url := ""
	for _, todo := range todoList {
		if todo.PR == nil || todo.PR.URL == "" {
			continue
		}
		if url != "" && url != todo.PR.URL {
			return "", fmt.Errorf("todos are linked to different PRs: %s and %s", url, todo.PR.URL)
		}
		url = todo.PR.URL
	}
	return url, nil
}

func templateSource(opts Options) (string, error) {
	if strings.TrimSpace(opts.Template) != "" {
		return opts.Template, nil
	}
	return Default(opts.promptName())
}

// EnvelopeSchemaJSON is the JSON schema of a step's structured final result,
// types.Envelope with `event` enumerating the step's events. It is flat — no
// $ref, which some backends refuse to emit — and closed, so a field the
// envelope does not carry is rejected rather than silently dropped.
//
// The executor computes it once per run session and threads the same bytes to
// every turn (initial, retry, and feedback) so the claude-agent provider's
// per-turn byte-equality guard holds by identity.
func EnvelopeSchemaJSON(events []string) (json.RawMessage, error) {
	if len(events) == 0 {
		return nil, fmt.Errorf("envelope schema: the step declares no events")
	}
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"success": map[string]any{"type": "boolean", "description": "Whether the work this step asked for was done"},
			"event":   map[string]any{"type": "string", "enum": events, "description": "What happened, from the step's events"},
			"comment": map[string]any{"type": "string", "minLength": 1, "description": "Markdown account of the run, recorded as its history entry"},
		},
		"required":             []string{"success", "event", "comment"},
		"additionalProperties": false,
	}
	raw, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("build envelope schema: %w", err)
	}
	return raw, nil
}

var effortDirectiveTiers = []string{"low", "medium", "high", "xhigh"}
var effortBlocks = dotprompt.NewHookBlocks("gavel:effort")

// withoutEffortDirectives removes the directive lines leading a prompt so Render
// can lead it with exactly one. An override edited from a preview already starts
// with the directive the preview rendered, possibly for a different effort.
func withoutEffortDirectives(user string) string {
	return strings.TrimLeft(effortBlocks.Strip(user), "\r\n")
}

// Prompts returns the overridable todo prompt descriptors for the settings
// registry. It is derived from the built-in catalog rather than restated, so a
// new built-in prompt appears in the settings UI without a second edit.
// builtinUsedBy names the commands that run each built-in todo prompt.
var builtinUsedBy = map[string][]string{
	"run":        {"gavel todo run --follow"},
	"plan":       {"gavel todo run --follow --mode plan", "gavel todo plan"},
	"triage":     {"gavel todo run --follow --prompt triage"},
	"triage.new": {"gavel todo run --follow --step triage.new", "/api/todos/new"},
}

func Prompts() []prompts.Prompt {
	defs := builtins()
	registry := make([]prompts.Prompt, 0, len(defs))
	for _, def := range defs {
		configPath := "todos." + def.ConfigKey
		registry = append(registry, prompts.Prompt{
			ID:          configPath,
			Title:       def.Title,
			Description: def.Description,
			ConfigPath:  configPath,
			Default:     def.Builtin,
			UsedBy:      builtinUsedBy[def.Name],
		})
	}
	return registry
}
