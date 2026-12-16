package lifecycle

import (
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/captainconfig"
	todoprompt "github.com/flanksource/gavel/todos/prompt"
	"github.com/flanksource/gavel/todos/types"
	"github.com/flanksource/gavel/verify"
)

// HostKind is the entrypoint a run was started from. It contributes no spec
// layer: every host runs the posture the layers declare, and only the caller's
// own request — CLI flags or the run dialog's spec — may name a different one.
type HostKind string

const (
	// HostCLI runs the prompt exactly as its frontmatter declares. The terminal
	// answers nothing: an approval it raised would block until the timeout.
	HostCLI HostKind = "cli"
	// HostDashboard serves the approval endpoints, so whatever the resolved
	// posture still asks about becomes a question a person can answer.
	HostDashboard HostKind = "dashboard"
)

// DefaultTimeout caps a run's wall-clock duration when neither .gavel.yaml nor
// the request supplies one. It is stamped onto the resolved spec rather than
// applied later, because captain's promptrun refuses a run nobody bounded.
const DefaultTimeout = 30 * time.Minute

// LayerInput is the material one run's spec is folded from. Everything here is
// already loaded and rendered: this type describes the STACK, not how to find
// its pieces, which is what makes the precedence assertable on its own.
type LayerInput struct {
	Saved          *captainconfig.AIDefaults
	RequireModel   bool
	RuntimePresets PresetSelection
	RuntimeProfile ProfileSelection
	// Config is the merged .gavel.yaml: its `ai:` base and the `todos.*` section.
	Config verify.GavelConfig
	// Step names the lifecycle step being run and therefore which project block
	// contributes: `todos.run`, `todos.plan`, `todos.triage` and `todos.verify`
	// for the built-in steps, `todos.steps.<name>` for any other.
	Step string
	// Frontmatter are the .prompt documents contributing to this run, lowest
	// precedence first: the embedded default, then a `file:` override.
	Frontmatter []api.SpecLayer
	// StepSpec is the lifecycle step's own declaration — the setup, workflow and
	// permissions todos.yaml gives the step, templates expanded. It outranks the
	// prompt's frontmatter (the definition decides how a step runs, the prompt
	// only what it says) and yields to the project's `todos.<step>` block.
	StepSpec api.Spec
	// Todos supply the per-todo `llm:` layer. A group run folds each in order, so
	// the last todo naming a model wins — one agent session runs them all.
	Todos []*types.TODO
	// Prior are user-scope layers a continuation inherits from the run it
	// continues: the spec that run was dispatched with, and the runtime it
	// actually resolved. They sit below the request, so continuing a run inherits
	// how it ran without outranking what the caller now asks for.
	Prior []api.SpecLayer
	// Request is what the caller explicitly asked for: parsed CLI flags or the
	// dashboard payload's spec. A knob the caller did not set must arrive zero or
	// it beats the frontmatter it claims to defer to.
	Request api.Spec
}

// Layers returns the ordered spec layers, lowest precedence first:
//
//	.gavel.yaml ai:  <  todos.timeout  <  prompt frontmatter  <  lifecycle step
//	<  .gavel.yaml todos.<step>  <  the todo's llm:  <  a prior run  <  the request
//
// Every layer supplies defaults and only defaults, todos.timeout included: it
// is the deadline nothing above it names, not a cap on the ones that do. A
// posture or budget that must survive the whole stack is not expressible as a
// layer at all — see ApplyClassInvariants, which runs after the fold.
//
// A layer that configures nothing is omitted rather than appended empty, so the
// trace a caller reports names only the sources that actually spoke.
func Layers(in LayerInput) []api.SpecLayer {
	layers := projectLayers(in)
	for _, todo := range in.Todos {
		if layer, ok := todoLayer(todo); ok {
			layers = append(layers, layer)
		}
	}
	for _, prior := range in.Prior {
		if !api.IsEmpty(prior.Spec) {
			layers = append(layers, prior)
		}
	}
	if !api.IsEmpty(in.Request) {
		layers = append(layers, api.RequestSpecLayer("request", in.Request))
	}
	return layers
}

func projectLayers(in LayerInput) []api.SpecLayer {
	layers := []api.SpecLayer{{
		Name:   ".gavel.yaml ai",
		Source: api.SpecLayerSourcePreset,
		Scope:  api.SpecLayerGlobal,
		Spec:   in.Config.AI,
	}}
	if timeout := strings.TrimSpace(in.Config.Todos.Timeout); timeout != "" {
		layers = append(layers, api.SpecLayer{
			Name:   ".gavel.yaml todos.timeout",
			Source: api.SpecLayerSourcePreset,
			Scope:  api.SpecLayerContext,
			Spec:   api.Spec{Budget: api.Budget{Timeout: timeout}},
		})
	}
	for _, layer := range in.Frontmatter {
		layer.Spec = withoutPromptBody(layer.Spec)
		layers = append(layers, layer)
	}
	if !api.IsEmpty(in.StepSpec) {
		layers = append(layers, api.SpecLayer{
			Name:   "lifecycle step " + in.Step,
			Source: api.SpecLayerSourcePrompt,
			Scope:  api.SpecLayerSurface,
			Spec:   withoutPromptBody(in.StepSpec),
		})
	}
	if step := stepSpec(in.Config.Todos, in.Step); !api.IsEmpty(step) {
		layers = append(layers, api.PromptSpecLayer(".gavel.yaml todos."+in.Step, step))
	}
	return layers
}

// ResolveLayers folds Layers through captain's resolver, which is where the
// precedence and the trace both come from. Gavel keeps no private fold: two
// implementations of "which layer wins" is one more than the number of answers
// that can be right.
//
// Every layer only ever supplies defaults, so the last one naming a field owns
// it. What a step must run under regardless of configuration is not expressed
// here but by ApplyClassInvariants, after the fold.
func ResolveLayers(in LayerInput) (api.ResolvedSpec, error) {
	if err := api.ValidateSpecLayers(projectLayers(in)...); err != nil {
		return api.ResolvedSpec{}, &ConfigurationError{Err: err}
	}
	resolved, err := api.ResolveSpecLayers(api.ResolveSpecOptions{
		Layers: Layers(in), Saved: in.Saved, RequireModel: in.RequireModel,
	})
	return resolved, runtimeConfigurationError(err)
}

// PromptLayers renders the frontmatter of each .prompt document that contributes
// to a run — the embedded default, then a `file:` override — and returns them as
// layers alongside the template source Render should use.
//
// Frontmatter is rendered with the same variables Render uses so a template that
// computes its frontmatter resolves; the todo body is empty here because only
// the spec half is being extracted.
type PromptLayerResult struct {
	Layers         []api.SpecLayer
	Template       string
	Presets        []string
	PresetsSet     bool
	RuntimeProfile string
}

// builtinPromptLayerName names the layer of gavel's own prompt's frontmatter for prompt.
func builtinPromptLayerName(prompt string) string { return "todos-" + prompt + ".prompt" }

// isBuiltinPromptLayer says whether layer is gavel's own prompt's frontmatter.
func isBuiltinPromptLayer(layer api.SpecLayer) bool {
	return layer.Source == api.SpecLayerSourcePrompt && strings.HasPrefix(layer.Name, "todos-") && strings.HasSuffix(layer.Name, ".prompt")
}

func PromptLayers(workDir string, todoList []*types.TODO, definition todoprompt.Definition) (PromptLayerResult, error) {
	data, err := todoprompt.TemplateData(todoList, todoprompt.Options{
		FrontmatterOnly: true,
		WorkDir:         workDir,
		Prompt:          definition.Name,
		RawFixture:      definition.Backlog,
		Mode:            definition.Class,
	})
	if err != nil {
		return PromptLayerResult{}, err
	}
	data["body"] = ""

	var result PromptLayerResult
	if strings.TrimSpace(definition.Builtin) != "" {
		spec, err := verify.RenderPromptSpec(definition.Builtin, data, verify.PromptSpecOptions{Declared: true})
		if err != nil {
			return result, &ConfigurationError{Err: fmt.Errorf("render built-in %s prompt frontmatter: %w", definition.Name, err)}
		}
		result.Layers = append(result.Layers, api.PromptSpecLayer(builtinPromptLayerName(definition.Name), spec.Spec))
		result.Presets = append([]string(nil), spec.Presets...)
		result.PresetsSet = spec.PresetsSet
		result.RuntimeProfile = spec.RuntimeProfile
	}
	template, err := definition.Template(workDir)
	if err != nil {
		return result, &ConfigurationError{Err: err}
	}
	if definition.Override.File != "" {
		spec, err := verify.RenderPromptSpec(template, data, verify.PromptSpecOptions{Declared: true})
		if err != nil {
			return result, &ConfigurationError{Err: fmt.Errorf("render todos.%s file frontmatter: %w", definition.Name, err)}
		}
		result.Layers = append(result.Layers, api.PromptSpecLayer("todos."+definition.Name+" file", spec.Spec))
		if spec.PresetsSet {
			result.Presets = append([]string(nil), spec.Presets...)
			result.PresetsSet = true
		}
		if spec.RuntimeProfile != "" {
			result.RuntimeProfile = spec.RuntimeProfile
		}
	}
	result.Template = template
	return result, nil
}

// ApplyTimeout stamps the run's deadline onto the spec. captain's promptrun has
// no compiled-in ceiling and refuses a run that declares none, so the default
// belongs here, where it is one value the preview and the run both read.
func ApplyTimeout(s *api.Spec) (time.Duration, error) {
	timeout := DefaultTimeout
	if raw := strings.TrimSpace(s.Budget.Timeout); raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil {
			return 0, fmt.Errorf("invalid todos timeout %q: %w", raw, err)
		}
		if parsed <= 0 {
			return 0, fmt.Errorf("todos timeout %q must be greater than zero", raw)
		}
		timeout = parsed
	}
	s.Budget.Timeout = timeout.String()
	return timeout, nil
}

// ApplyClassInvariants enforces what a behaviour class means regardless of
// configuration, and it is the LAST thing applied to a resolved spec. Layers
// only ever default, so this — not a ceiling hung off some earlier layer — is
// where a non-negotiable posture belongs: whatever the stack, the host or the
// caller asked for, a step that is read-only by class runs read-only.
//
// The two invariants are the same statement about the same classes. Only
// run-class steps produce work to commit: a plan or triage envelope investigates
// and proposes, and a verify run grades what already exists, so neither may edit
// the tree and a `commits:` block inherited from the ai: base or todos config
// must not turn either into a committing run.
func ApplyClassInvariants(s *api.Spec, class types.RunMode) {
	if class == types.ModeRun {
		return
	}
	s.Permissions.Mode = api.PermissionPlan
	if s.Workflow == nil {
		return
	}
	s.Workflow.Commits = nil
	s.Explicit = s.Explicit.Clone()
	for path := range s.Explicit {
		if path == "/workflow/commits" || strings.HasPrefix(path, "/workflow/commits/") {
			delete(s.Explicit, path)
		}
	}
}

// ValidateSpec checks every section the resolved spec owns EXCEPT the model.
// Spec.Validate is not used because it requires a prompt body, which
// todos/prompt.Render supplies after this point — it validates the complete
// request there.
//
// The resolver checks the model separately, because whether a run needs one is a
// property of the step rather than of the spec: a verify step runs the
// definition of done, and a fixture-only definition of done never calls a model.
//
// A verify-class spec may not declare setup.checkout: which commit a verify step
// checks — the run's worktree head, a PR's topic head, or the main checkout — is
// the lifecycle's decision, and a declared checkout would silently verify
// something else.
func ValidateSpec(s api.Spec, class types.RunMode) error {
	if class == types.ModeVerify && s.Setup != nil && s.Setup.Checkout != nil {
		return fmt.Errorf("setup.checkout: a verify step checks the todo's run commit and may not declare its own checkout")
	}
	if err := s.Budget.Validate(); err != nil {
		return fmt.Errorf("budget: %w", err)
	}
	if err := s.Permissions.Validate(); err != nil {
		return fmt.Errorf("permissions: %w", err)
	}
	if err := s.Workflow.Validate(); err != nil {
		return fmt.Errorf("workflow: %w", err)
	}
	return nil
}

// stepSpec is the project block's run configuration for one step: the typed
// `todos.<step>` block for a built-in step, `todos.steps.<name>` for any other.
// Verification has no prompt template — its checklist comes from the todo's
// acceptance criteria — but which model grades a definition of done is a
// configuration decision like any other, so it contributes a spec too; a prompt
// body written there is stripped like every other layer's.
func stepSpec(cfg verify.TodosConfig, step string) api.Spec {
	return withoutPromptBody(stepPromptSpec(cfg, step).Spec)
}

// todoLayer projects a todo's `llm:` frontmatter onto a layer. Zero values
// contribute nothing, so a todo naming only a model keeps the config's budget.
func todoLayer(todo *types.TODO) (api.SpecLayer, bool) {
	if todo == nil || todo.LLM == nil {
		return api.SpecLayer{}, false
	}
	var spec api.Spec
	spec.Name = todo.LLM.Model
	if todo.LLM.MaxCost > 0 {
		spec.Budget.Cost = todo.LLM.MaxCost
	}
	if todo.LLM.MaxTurns > 0 {
		spec.Budget.MaxTurns = todo.LLM.MaxTurns
	}
	if api.IsEmpty(spec) {
		return api.SpecLayer{}, false
	}
	return api.SpecLayer{
		Name:   "todo " + todoName(todo),
		Source: api.SpecLayerSourcePrompt,
		Scope:  api.SpecLayerUser,
		Spec:   spec,
	}, true
}

func todoName(todo *types.TODO) string {
	if title := strings.TrimSpace(todo.Title); title != "" {
		return title
	}
	return todo.ID
}

// withoutPromptBody strips the parts of a layer that describe the prompt TEXT
// rather than the run. The body reaches the agent as a rendered template, so
// carrying it here too would inject the raw unrendered source — `{{{body}}}`
// and all — as a body override.
//
// Prompt.System is kept: it is run configuration, not the templated body.
func withoutPromptBody(spec api.Spec) api.Spec {
	spec.Prompt.User = ""
	spec.Prompt.Source = ""
	spec.Prompt.Schema = nil
	spec.Prompt.SchemaJSON = nil
	spec.Explicit = spec.Explicit.Clone()
	for path := range spec.Explicit {
		for _, field := range []string{"/prompt/user", "/prompt/source", "/prompt/schema", "/prompt/schemaJSON"} {
			if path == field || strings.HasPrefix(path, field+"/") {
				delete(spec.Explicit, path)
			}
		}
	}
	return spec
}
