// Package form registers the `form` fixture step kind: a JSON-schema form a
// person fills while the run waits — the run's parameters (a fixture's
// `params:` lowers to a form step with id `params`) or an approval gate that
// later steps read through `if:`.
package form

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/flanksource/clicky/prompt"
	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/logger"

	"github.com/flanksource/gavel/fixtures"
)

func init() { fixtures.RegisterKind(formKind{}) }

// AnsweredBySupplied is answeredBy when supplied params satisfied the form.
const AnsweredBySupplied = "supplied"

type formKind struct{}

type config struct {
	Title       string          `json:"title,omitempty"`
	Description string          `json:"description,omitempty"`
	Schema      json.RawMessage `json:"schema"`
	Default     map[string]any  `json:"default,omitempty"`
	Runtime     string          `json:"runtime,omitempty"`
	Page        string          `json:"page,omitempty"`
}

const configSchema = `{
  "type": "object", "additionalProperties": false, "required": ["schema"],
  "properties": {
    "title": {"type": "string", "description": "Form title (templated)."},
    "description": {"type": "string", "description": "Form description (templated)."},
    "schema": {"type": "object", "description": "JSON Schema (type: object) of the answer; format: connection picks a saved connection; like any step config it is templated, and {$cel: <expr>} computes a typed value, e.g. enum: {$cel: \"databases.rows.map(r, r.name)\"} offers an earlier query's rows."},
    "default": {"type": "object", "description": "Prefilled values (templated)."},
    "runtime": {"type": "string", "description": "Page runtime the form renders in: clicky-ui (default), facet, facet@<version> or a runtime folder; gavel fixtures --facet-runtime overrides it. A form with a page or schema x-clicky-extensions always renders in a runtime."},
    "page": {"type": "string", "description": "Custom TSX/MDX page (relative to the fixture file's directory) replacing the schema form; it submits with host.emit(\"submit\", values), still validated against schema. Needs the UI (--ui)."}
  }
}`

func (formKind) Name() string            { return fixtures.FormKind }
func (formKind) Icon() string            { return "form" }
func (formKind) Schema() json.RawMessage { return json.RawMessage(configSchema) }

func (formKind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	start := time.Now()
	cfg, err := fixtures.KindConfig[config](step)
	if err != nil {
		return failed(step, start, err), nil
	}
	// The step's lookup bindings answer only while it asks.
	low := &lowering{ctx: ctx, step: step}
	defer low.release()
	f, err := newForm(step, cfg, low)
	if err != nil {
		return failed(step, start, err), nil
	}
	if f.canResolveParams() {
		return f.outcome(start, prompt.Answer{Values: f.given, At: time.Now(), By: AnsweredBySupplied}), nil
	}
	if step.Opts.Prompter == nil {
		return f.unanswered(failed(step, start, f.noPrompter())), nil
	}
	answer, err := f.ask(ctx)
	if err != nil {
		return f.unanswered(failed(step, start, err)), nil
	}
	return f.outcome(start, answer), nil
}

// Form states a step's form record names.
const (
	FormAnswered   = "answered"
	FormRejected   = "rejected"
	FormSupplied   = "supplied"
	FormUnanswered = "unanswered"
)

// record is the form a step showed and how it was answered, published under
// fixtures.FormMetadataKey for the UI to render read-only with the schema.
func (f *form) record(state string, values map[string]any, answer prompt.Answer) map[string]any {
	record := map[string]any{"title": firstNonEmpty(f.cfg.Title, f.id), "schema": f.schema, "values": values, "state": state}
	if f.cfg.Description != "" {
		record["description"] = f.cfg.Description
	}
	if answer.By != "" {
		record["answeredBy"] = answer.By
	}
	if !answer.At.IsZero() {
		record["answeredAt"] = answer.At.UTC().Format(time.RFC3339)
	}
	return record
}

// unanswered stamps a failed step with its form and the values it was prefilled with.
func (f *form) unanswered(outcome fixtures.StepOutcome) fixtures.StepOutcome {
	outcome.Result.Metadata = map[string]any{fixtures.FormMetadataKey: f.record(FormUnanswered, f.values, prompt.Answer{})}
	return outcome
}

// form is one step's resolved form: its rendered config, normalised schema,
// the values given up front (`default:` and supplied params) and the values it
// asks prefilled with, which add a previous run's answers.
type form struct {
	step   *fixtures.StepContext
	cfg    config
	id     string
	schema json.RawMessage
	shape  formSchema
	given  map[string]any
	values map[string]any
	low    *lowering
}

func newForm(step *fixtures.StepContext, cfg config, low *lowering) (*form, error) {
	id := firstNonEmpty(step.Spec.ID, step.Test.Name)
	schema, err := normaliseSchema(cfg.Schema, low)
	if err != nil {
		return nil, fmt.Errorf("form %q: %w", id, err)
	}
	shape, err := parseFormSchema(schema)
	if err != nil {
		return nil, fmt.Errorf("form %q: %w", id, err)
	}
	var supplied map[string]any
	if id == fixtures.ParamsStepID {
		supplied = step.Opts.Params
	}
	given, err := shape.prefill(cfg.Default, supplied)
	if err != nil {
		return nil, fmt.Errorf("form %q: %w", id, err)
	}
	values, err := shape.prefill(cfg.Default, shape.current(step.Opts.Prefill[id]), supplied)
	if err != nil {
		return nil, fmt.Errorf("form %q: %w", id, err)
	}
	if err := low.expandNames(shape, given); err != nil {
		return nil, fmt.Errorf("form %q: %w", id, err)
	}
	// What an earlier run answered may be gone: the form then asks again.
	if err := low.expandNames(shape, values); err != nil {
		logger.Debugf("form %q: %v", id, err)
	}
	f := &form{step: step, cfg: cfg, id: id, schema: schema, shape: shape, given: given, values: values, low: low}
	f.redactPasswords(given)
	f.redactPasswords(values)
	return f, nil
}

// redactPasswords keeps the answers to password questions out of the run's
// results, the form's own record included.
func (f *form) redactPasswords(values map[string]any) {
	for name, property := range f.shape.declared() {
		if text, ok := values[name].(string); ok && (property["format"] == "password" || property["writeOnly"] == true) {
			f.step.Scope.AddSecrets(text)
		}
	}
}

func (f *form) canResolveParams() bool {
	if f.step.Spec.ID != fixtures.ParamsStepID || len(f.shape.missing(f.given)) > 0 || prompt.Validate(f.schema, f.given) != nil {
		return false
	}
	if f.step.Opts.Prompter == nil {
		return true
	}
	supplied := f.step.Opts.Params
	if len(supplied) == 0 {
		return false
	}
	for _, key := range f.shape.shown(f.given).Required {
		if _, ok := supplied[key]; !ok {
			return false
		}
	}
	return true
}

func (f *form) noPrompter() error {
	err := fmt.Errorf("form %q needs an interactive prompter (--ui or a TTY)", f.id)
	if missing := f.shape.missing(f.values); len(missing) > 0 {
		return fmt.Errorf("%w; missing required: %s", err, strings.Join(missing, ", "))
	}
	if invalid := prompt.Validate(f.schema, f.values); invalid != nil {
		return fmt.Errorf("%w; %v", err, invalid)
	}
	return err
}

// ask blocks on the run's prompter with the fixture node marked waiting.
func (f *form) ask(ctx context.Context) (prompt.Answer, error) {
	page, err := runtimePage(f.step.Test.SourceDir, f.cfg, f.step.Opts.FacetRuntime, f.schema)
	if err != nil {
		return prompt.Answer{}, fmt.Errorf("form %q: %w", f.id, err)
	}
	p := prompt.Prompt{
		Runtime: page.Runtime, Page: page.Page, Files: page.Files,
		Kind: fixtures.FormKind, Title: firstNonEmpty(f.cfg.Title, f.id), Description: f.cfg.Description,
		Schema: f.schema, Default: f.low.withPrefill(f.values), Owner: f.step.Opts.RunID, CreatedAt: time.Now(),
		// node is the step's name in the run's progress tree, so the run view can
		// show the pending form inline on that step.
		Labels: map[string]string{"fixture": f.step.Test.SourceDir, "step": f.id, "node": f.step.Test.Name},
	}
	// file finds what earlier runs answered this form with.
	if file := f.step.Opts.FixtureFile; file != "" {
		p.Labels["file"] = file
	}
	if key := fixtures.ExecutionNodeKey(ctx); key != "" {
		p.Labels["task_id"] = key
	}
	if err := fixtures.ReportWaiting(ctx, true); err != nil {
		return prompt.Answer{}, fmt.Errorf("form %q: report waiting: %w", f.id, err)
	}
	answer, err := f.step.Opts.Prompter.Ask(ctx, p)
	err = errors.Join(err, context.Cause(ctx))
	if resumeErr := fixtures.ReportWaiting(ctx, false); resumeErr != nil {
		err = errors.Join(err, fmt.Errorf("report running: %w", resumeErr))
	}
	if err != nil {
		return prompt.Answer{}, fmt.Errorf("form %q: %w", f.id, err)
	}
	if answer.Cancelled {
		return answer, nil
	}
	f.redactPasswords(answer.Values)
	if err := prompt.Validate(f.schema, answer.Values); err != nil {
		return prompt.Answer{}, fmt.Errorf("form %q: answer does not match its schema: %w", f.id, err)
	}
	if missing := f.shape.missing(answer.Values); len(missing) > 0 {
		return prompt.Answer{}, fmt.Errorf("form %q: answer does not match its schema: missing required %s", f.id, strings.Join(missing, ", "))
	}
	answer.Values = f.shape.prune(f.shape.integers(maps.Clone(answer.Values)))
	if err := f.low.expandNames(f.shape, answer.Values); err != nil {
		return prompt.Answer{}, fmt.Errorf("form %q: %w", f.id, err)
	}
	return answer, nil
}

// outcome maps an answer onto the step's outputs: a cancelled form is
// approved=false and passes; `if:` on a later step decides what that means.
func (f *form) outcome(start time.Time, answer prompt.Answer) fixtures.StepOutcome {
	values := answer.Values
	if answer.Cancelled || values == nil {
		values = map[string]any{}
	}
	at := answer.At
	if at.IsZero() {
		at = time.Now()
	}
	outputs := maps.Clone(values)
	if f.id == fixtures.ParamsStepID && !answer.Cancelled {
		f.connectionParams(outputs)
	}
	outputs["approved"] = !answer.Cancelled
	outputs["values"] = values
	outputs["answeredBy"] = answer.By
	outputs["answeredAt"] = at.UTC().Format(time.RFC3339)
	state := FormAnswered
	switch {
	case answer.Cancelled:
		state = FormRejected
	case answer.By == AnsweredBySupplied:
		state = FormSupplied
	}
	answer.At = at
	res := result(f.step, start, task.StatusPASS, "")
	res.Metadata = map[string]any{fixtures.FormMetadataKey: f.record(state, values, answer)}
	return fixtures.StepOutcome{Result: res, Outputs: outputs}
}

func failed(step *fixtures.StepContext, start time.Time, err error) fixtures.StepOutcome {
	return fixtures.StepOutcome{Result: result(step, start, task.StatusFAIL, err.Error())}
}

func result(step *fixtures.StepContext, start time.Time, status task.Status, message string) fixtures.FixtureResult {
	return fixtures.FixtureResult{Name: firstNonEmpty(step.Spec.Name, step.Spec.ID, step.Test.Name), Type: step.Spec.Kind,
		Start: &start, Duration: time.Since(start), Status: status, Error: message}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
