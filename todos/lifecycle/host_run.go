package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/captainconfig"
	"github.com/flanksource/captain/pkg/promptcontext"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/runtimeprofiles"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/lifecycle"
	"github.com/flanksource/gavel/todos"
	todoprompt "github.com/flanksource/gavel/todos/prompt"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
)

// RunOptions is what the caller decides about one step run; everything else
// comes from the lifecycle, the project's configuration and the todo.
type RunOptions struct {
	Presets        []string
	PresetsSet     bool
	RuntimeProfile string
	// Exec carries the run's logger, transcript and notification sink. Nil gets
	// a plain context with the standard logger.
	Exec *todos.ExecutorContext
	// Request is the caller's explicit spec — parsed flags or the dashboard
	// payload — folded as the top layer.
	Request api.Spec
	// Prior are the layers a continuation inherits from the run it continues.
	Prior []api.SpecLayer
	// Resume continues the todo's recorded agent session instead of opening one.
	Resume bool
	// Message is the user turn a resumed session continues with — an answer, a
	// reviewer's feedback — sent in place of the rendered prompt the session has
	// already acted on. It requires Resume.
	Message string
	// Concurrent admits the run alongside a live one the caller has confirmed.
	Concurrent bool
	// TakeOver is the todo's active run, which a serve before this one started and detached from,
	// to take over in place.
	TakeOver uuid.UUID
	// ReuseBranch continues on the branch the todo's previous run step left
	// behind instead of a fresh worktree. It applies to a run step only.
	ReuseBranch bool
	// Batch are the refs of every todo in the request this run belongs to, so a
	// triage render can mark the backlog entries whose verdicts are being decided
	// alongside this one. Empty for a single-todo run.
	Batch []string
	// Approvals enables Captain's durable broker, which the dashboard answers.
	Approvals bool
	// OnApproval answers the run's approvals and todo_ask questions in-process —
	// the terminal broker of a run started from a TTY. It excludes Approvals.
	OnApproval api.ApprovalFunc
	// Provider, when set, replaces the one promptrun would build: the seam a test
	// drives a scripted event stream through. promptrun then adds no setup plugin,
	// so the host adds one itself.
	Provider captainai.Provider
}

// StepOutcome is one finished step run: the facts the outcome predicates saw,
// the status they chose, and the execution record the provider persists.
type StepOutcome struct {
	Step lifecycle.Step
	// Status is the status the lifecycle's outcomes chose, or OutcomeKeep.
	Status string
	Result lifecycle.StepResult
	// Execution is the run as the provider records it: the attempt, the
	// transcript, the envelope, and the definition-of-done verdict.
	Execution *todos.ExecutionResult
	// Admission is the durable identity Captain admitted the run under.
	Admission todos.RunPreparationResult
	// Request is the spec the run was dispatched with.
	Request api.Spec
	// Source names who ran a turn gavel did not dispatch — "captain" for a turn
	// resumed from Captain's session page. Empty for gavel's own runs.
	Source string
	// VerifyTarget is the commit a verify step checked; nil for any other step.
	VerifyTarget *types.VerifyTarget
	// StartStatus is the todo's status when the run was dispatched, so an
	// outcome that keeps the status can still record one a tool wrote.
	StartStatus types.Status
}

// preparedStep is a step resolved down to one dispatchable request.
type preparedStep struct {
	runtimePresets *runtimeprofiles.PresetResolution
	runtimeProfile *runtimeprofiles.Resolution
	definition     todoprompt.Definition
	class          types.RunMode
	request        captainai.Request
	timeout        time.Duration
	workDir        string
	template       string
	existingPlan   string
	agent          string
	// tools are the tool sets the step declares.
	tools []string
	// batch are the refs of every todo in the same request, so a triage render can
	// mark which backlog entries are being decided alongside this one.
	batch []string
	// trace is captain's provenance for the spec fold, lowest precedence first.
	trace      []api.SpecLayer
	provenance map[string]api.FieldProvenance
	warnings   []string
	// verifyTarget is the commit a verify step checks; nil for any other step.
	verifyTarget *types.VerifyTarget
	pr           *prExecution
	// contextSources are the prompt.context hook sources Captain applies to the
	// rendered prompt at dispatch; a preview applies the same ones.
	contextSources []promptcontext.Source
}

// RunStep runs one step of the lifecycle for a todo: the prompt rendered, the
// spec layers folded, the run admitted, dispatched through captain's promptrun,
// and its result classified by the step's outcomes. It writes no status — that
// is OnOutcome's — so a caller can decide what to persist when the run itself
// could not be classified.
func (h *Host) RunStep(ctx context.Context, todo *types.TODO, step lifecycle.Step, opts RunOptions) (*StepOutcome, error) {
	resolution, err := h.Resolve(ctx, todo, step, opts)
	if err != nil {
		return nil, err
	}
	return h.Dispatch(ctx, todo, resolution, opts)
}

// Dispatch runs an already-resolved step: the run admitted under its durable
// identity, dispatched through captain's promptrun, and its result classified by
// the step's outcomes. It writes no status — that is OnOutcome's — so a caller
// can decide what to persist when the run itself could not be classified.
//
// It takes a Resolution rather than a Step so a caller that showed the user a
// preview dispatches that exact request, not a second fold of it.
func (h *Host) Dispatch(ctx context.Context, todo *types.TODO, resolution *Resolution, opts RunOptions) (*StepOutcome, error) {
	if resolution == nil || resolution.prepared == nil {
		return nil, fmt.Errorf("lifecycle dispatch: step was not resolved")
	}
	start := time.Now()
	exec := opts.Exec
	if exec == nil {
		exec = todos.NewExecutorContext(ctx, logger.StandardLogger(), nil)
	}
	step, prepared := resolution.Step, resolution.prepared
	input, err := h.runInput(exec, todo, prepared, opts)
	if err != nil {
		return nil, fmt.Errorf("step %s: %w", step.Name, err)
	}
	warnings, err := promptrun.Preflight(input.input)
	if err != nil {
		return nil, fmt.Errorf("step %s preflight: %w", step.Name, err)
	}
	resolution.Warnings = mergeRuntimeWarnings(prepared.warnings, warnings)
	admission, err := h.admit(exec, todo, step, prepared, input, opts)
	if err != nil {
		return nil, err
	}
	startStatus := todo.Status
	d := h.dispatch(exec, todo, step, prepared, input, start)
	if input.input.Record != nil && d.out.PromptRunID == uuid.Nil {
		// Captain names every run it admitted on the result. A recorded run
		// without one was never admitted: nothing ran, and there is no attempt
		// to record — the refusal is the dispatch's error, as a refused
		// preparation is.
		return nil, fmt.Errorf("step %s: run %s was not admitted: %w", step.Name, admission.PromptRunID, d.err)
	}
	if errors.Is(d.err, promptrun.ErrDetached) {
		// The run runs on where it executes; the serve that takes it over collects its outcome.
		return nil, fmt.Errorf("step %s: %w", step.Name, d.err)
	}
	outcome := h.collect(step, prepared, d, start)
	outcome.StartStatus = startStatus
	outcome.Admission = admission
	outcome.Request = prepared.request
	outcome.VerifyTarget = prepared.verifyTarget
	status, err := h.Def.Outcome(step, resolution.lc, outcome.Result)
	if err != nil {
		return outcome, err
	}
	outcome.Status = status
	return outcome, nil
}

// resolveStep is the shared front half of a run: the todo projected onto the
// lifecycle's variables, and the step prepared into a dispatchable request.
// RunStep dispatches what it returns; Resolve reports it.
func (h *Host) resolveStep(ctx context.Context, todo *types.TODO, step lifecycle.Step, opts RunOptions) (lifecycle.Context, *preparedStep, error) {
	if h.Def == nil {
		return lifecycle.Context{}, nil, fmt.Errorf("lifecycle host: no lifecycle loaded")
	}
	if _, ok := h.Def.Definition().Step(step.Name); !ok {
		return lifecycle.Context{}, nil, fmt.Errorf("step %q is not part of lifecycle %s", step.Name, h.Def.Definition().Name)
	}
	lc, err := h.Context(ctx, todo)
	if err != nil {
		return lifecycle.Context{}, nil, err
	}
	prepared, err := h.prepare(ctx, todo, step, lc, opts)
	if err != nil {
		return lifecycle.Context{}, nil, err
	}
	return lc, prepared, nil
}

// prepare resolves the step to the request captain will run: the prompt
// reference, the step's spec with its placeholders expanded, every spec layer
// folded, and the template rendered with the step's inputs.
func (h *Host) prepare(ctx context.Context, todo *types.TODO, step lifecycle.Step, lc lifecycle.Context, opts RunOptions) (*preparedStep, error) {
	if err := validateRequestEffort(opts.Request.Model); err != nil {
		return nil, err
	}
	workDir := h.stepWorkDir(todo)
	definition, err := h.promptFor(step)
	if err != nil {
		return nil, &ConfigurationError{Err: err}
	}
	class := definition.Class
	stepSpec, err := expandSpec(step.Spec, map[string]any{lifecycle.VarSubject: lc.Subject})
	if err != nil {
		return nil, &ConfigurationError{Err: fmt.Errorf("step %s: %w", step.Name, err)}
	}
	var prompt PromptLayerResult
	if class != types.ModeVerify {
		if prompt, err = PromptLayers(workDir, []*types.TODO{todo}, definition); err != nil {
			return nil, err
		}
	}
	resolved, err := h.resolveProfileLayers(ctx, LayerInput{
		RequireModel:   class != types.ModeVerify || len(todo.AcceptanceCriteria) > 0,
		RuntimePresets: h.presetSelection(step.Name, opts.Presets, opts.PresetsSet, prompt.Presets, prompt.PresetsSet),
		RuntimeProfile: h.profileSelection(step.Name, opts.RuntimeProfile, prompt.RuntimeProfile),
		Config:         h.Config, Step: step.Name, Frontmatter: prompt.Layers, StepSpec: stepSpec,
		Todos: []*types.TODO{todo}, Prior: opts.Prior, Request: opts.Request,
	})
	if err != nil {
		return nil, err
	}
	timeout, err := prepareRuntimeSpec(&resolved.Resolved, class)
	if err != nil {
		return nil, err
	}
	h.remoteSandbox(&resolved.Resolved)
	spec := resolved.Resolved.Spec
	if err := ValidateSpec(spec, class); err != nil {
		return nil, fmt.Errorf("step %s: %w", step.Name, err)
	}
	if err := h.remoteRuntime(step, spec); err != nil {
		return nil, err
	}
	fixture := ""
	if spec.Workflow != nil && spec.Workflow.Verify != nil {
		fixture = spec.Workflow.Verify.Fixture
	}
	if err := h.finalizeVerification(ctx, todo, lc, class, &spec); err != nil {
		return nil, fmt.Errorf("step %s: %w", step.Name, err)
	}
	if class != types.ModePlan {
		if err := requirePRFixture(todo, &spec); err != nil {
			return nil, err
		}
	}
	if spec.Workflow != nil && spec.Workflow.Verify != nil && spec.Workflow.Verify.Fixture != fixture {
		resolved.Resolved.Provenance = recordRuntimeFields(resolved.Resolved.Provenance, runtimeFields{
			Name: "lifecycle verification", Paths: []string{"/workflow/verify/fixture"},
		})
	}
	// A verify step IS its verifiers: it runs no agent turn, so a workflow that
	// declares none has nothing to judge with. Refuse before anything is
	// dispatched — a run admitted here would write an attempt and a status for a
	// verdict it could never reach, which is how a todo with no definition of
	// done came to read as checked.
	if class == types.ModeVerify && !declaresVerify(spec.Workflow) {
		return nil, fmt.Errorf(
			"step %s: todo %s has no definition of done (no verification fixture, acceptance criteria, or configured checks)",
			step.Name, todoName(todo))
	}
	prepared := &preparedStep{
		definition: definition, class: class, request: spec, timeout: timeout,
		workDir: workDir, template: prompt.Template, trace: resolved.Resolved.Trace,
		runtimePresets: resolved.Presets,
		runtimeProfile: resolved.Profile,
		provenance:     resolved.Resolved.Provenance, warnings: resolved.Resolved.Warnings,
		batch: opts.Batch, tools: step.Tools,
	}
	return h.configureStep(ctx, prepared, stepConfiguration{todo: todo, step: step, lc: lc, opts: opts})
}

type stepConfiguration struct {
	todo *types.TODO
	step lifecycle.Step
	lc   lifecycle.Context
	opts RunOptions
}

func (h *Host) configureStep(ctx context.Context, prepared *preparedStep, config stepConfiguration) (*preparedStep, error) {
	todo, step, opts := config.todo, config.step, config.opts
	class, spec, workDir := prepared.class, prepared.request, prepared.workDir
	if class != types.ModeVerify && (spec.Provider == nil || spec.Provider.AgentName == "") {
		return nil, fmt.Errorf("step %s has no resolved Captain provider identity", step.Name)
	}
	if spec.Provider != nil {
		prepared.agent = spec.Provider.AgentName
	}
	pr, err := h.resolvePR(ctx, todo, class, workDir)
	if err != nil {
		return nil, err
	}
	prepared.pr = pr
	if prepared.pr != nil {
		prepared.pr.events = step.Events
	}
	if opts.ReuseBranch {
		if prepared.pr != nil {
			return nil, fmt.Errorf("linked PR runs start from the current source head; --reuse-branch is not supported")
		}
		if err := h.applyReusedBranch(ctx, todo, step, prepared); err != nil {
			return nil, err
		}
	}
	if class != types.ModeVerify {
		if err := h.render(ctx, todo, step, config.lc, prepared); err != nil {
			return nil, err
		}
		cfg, _, err := captainconfig.Load()
		if err != nil {
			return nil, fmt.Errorf("load Captain configuration for prompt context hooks: %w", err)
		}
		if prepared.contextSources, err = todoprompt.ContextSources(cfg, workDir); err != nil {
			return nil, fmt.Errorf("step %s: %w", step.Name, err)
		}
	}
	if message := strings.TrimSpace(opts.Message); message != "" {
		if !opts.Resume {
			return nil, fmt.Errorf("step %s: a message continues a resumed session; this run resumes nothing", step.Name)
		}
		prepared.request.Prompt.User = message
		prepared.provenance = recordRuntimeFields(prepared.provenance, runtimeFields{
			Name: "lifecycle continuation", Paths: []string{"/prompt/user"}, Replace: true,
		})
	}
	if prepared.request.Setup == nil {
		prepared.request.Setup = &shell.Setup{}
	}
	if prepared.request.Setup.Cwd == "" {
		setup := *prepared.request.Setup
		prepared.request.Setup = &setup
		prepared.request.Setup.Cwd = workDir
		prepared.provenance = recordRuntimeFields(prepared.provenance, runtimeFields{
			Name: "lifecycle runtime", Paths: []string{"/setup/cwd"},
		})
	}
	if class == types.ModeVerify && prepared.pr == nil {
		if err := h.applyVerifyTarget(ctx, todo, prepared); err != nil {
			return nil, fmt.Errorf("step %s: %w", step.Name, err)
		}
	}
	if prepared.pr != nil {
		if err := prepared.pr.configure(prepared); err != nil {
			return nil, err
		}
		prepared.provenance = recordRuntimeFields(prepared.provenance, runtimeFields{Name: "linked PR execution", Paths: []string{"/setup", "/workflow", "/prompt/user"}, Replace: true})
	}
	return prepared, nil
}

// render fills the prompt template with the todo and the step's declared
// inputs. A verify-only step renders nothing: it runs the definition of done.
func (h *Host) render(ctx context.Context, todo *types.TODO, step lifecycle.Step, lc lifecycle.Context, prepared *preparedStep) error {
	inputs, err := h.Def.Inputs(step, lc)
	if err != nil {
		return err
	}
	if existing, ok := inputs["existingPlan"].(string); ok {
		prepared.existingPlan = existing
	}
	backlog, labelTaxonomy := "", ""
	if prepared.definition.Backlog {
		if backlog, err = h.backlog(ctx, todo, prepared.batch); err != nil {
			return fmt.Errorf("step %s: %w", step.Name, err)
		}
		labelTaxonomy = todos.LabelTaxonomySection(ctx, h.Provider)
	}
	req, _, err := todoprompt.Render([]*types.TODO{todo}, todoprompt.Options{
		WorkDir:      prepared.workDir,
		Prompt:       prepared.definition.Name,
		Events:       step.Events,
		RawFixture:   prepared.definition.Backlog,
		Mode:         prepared.class,
		Spec:         prepared.request,
		Template:     prepared.template,
		ExistingPlan: prepared.existingPlan,
		Backlog:      backlog,
		Labels:       labelTaxonomy,
		Inputs:       inputs,
	})
	if err != nil {
		return fmt.Errorf("step %s: render prompt %s: %w", step.Name, prepared.definition.Name, err)
	}
	if req.Prompt.User != prepared.request.Prompt.User {
		prepared.provenance = recordRuntimeFields(prepared.provenance, runtimeFields{
			Name: "lifecycle prompt " + prepared.definition.Name, Paths: []string{"/prompt/user"},
		})
	}
	prepared.provenance = recordRuntimeFields(prepared.provenance, runtimeFields{
		Name: "lifecycle prompt " + prepared.definition.Name, Paths: []string{"/prompt/source", "/prompt/schemaJSON"}, Replace: true,
	})
	prepared.request = req
	return nil
}

// backlog is the duplicate-detection index a backlog-reviewing prompt compares
// against.
func (h *Host) backlog(ctx context.Context, todo *types.TODO, batch []string) (string, error) {
	candidates, err := h.Provider.List(ctx, todos.DiscoveryFilters{
		ExcludeStatuses: []types.Status{types.StatusCompleted},
		ExcludeArchived: true,
	})
	if err != nil {
		return "", fmt.Errorf("list the backlog: %w", err)
	}
	return todos.BuildBacklogIndex(candidates, []*types.TODO{todo}, batch), nil
}

func (h *Host) executorName(prepared *preparedStep) string {
	return string(prepared.request.Mode) + "-" + prepared.agent
}

// runStartCommenter comments the resolved runtime on the todo once the run's
// session is known. Captain records the run's start itself.
func (h *Host) runStartCommenter(exec *todos.ExecutorContext, todo *types.TODO, class types.RunMode) func(todos.RunStartMetadata) {
	commented := false
	return func(meta todos.RunStartMetadata) {
		if meta.Mode == "" {
			meta.Mode = string(class)
		}
		if commented || meta.SessionID == "" || h.Provider == nil {
			return
		}
		persistCtx, cancel := todos.PersistenceContext(exec)
		defer cancel()
		if err := h.Provider.Comment(persistCtx, todo, todos.CommentRequest{Body: todos.RenderRunStartComment(meta)}); err != nil {
			exec.Logger.Errorf("failed to comment TODO run metadata: %v", err)
		}
		commented = true
	}
}

// updateState persists a mid-run state change. A failure is logged on the
// run's own logger rather than failing the run: the session id or runtime it
// carries is bookkeeping the outcome does not depend on.
func (h *Host) updateState(exec *todos.ExecutorContext, todo *types.TODO, update todos.StateUpdate) {
	if h.Provider == nil {
		return
	}
	persistCtx, cancel := todos.PersistenceContext(exec)
	defer cancel()
	if err := h.Provider.UpdateState(persistCtx, todo, update); err != nil {
		exec.Logger.Errorf("failed to update TODO state: %v", err)
	}
}

// dispatch drives the request through captain's promptrun seam — admission and
// recording, provider construction, tool-policy enforcement, the workflow's
// checks, the setup plugin and the generate→verify loop. What stays here is
// what is gavel's: the todo's identity on the run, the commit pipeline, the
// transcript, and the classification of its envelope.
func (h *Host) dispatch(exec *todos.ExecutorContext, todo *types.TODO, step lifecycle.Step, prepared *preparedStep, input *stepInput, start time.Time) dispatched {
	input.start(exec, todo, prepared)
	runCtx, cancel := context.WithTimeout(exec, prepared.timeout)
	defer cancel()
	if input.input.Record != nil {
		input.input.Record.Outcome = h.recordedOutcome(runCtx, step, prepared, input, start)
	}
	var out promptrun.Result
	var err error
	if h.Remote != nil {
		out, err = h.Remote.Run(runCtx, RemoteRun{Input: input.input, Hooks: input.runHooks})
	} else {
		out, err = promptrun.Run(runCtx, input.input)
	}
	return input.dispatched(runCtx, out, err)
}

func (h *Host) runMetadata(req captainai.Request, providerSessionID string, todo *types.TODO, prepared *preparedStep) todos.RunStartMetadata {
	runtime := api.RuntimeOf(req.Provider, req.Mode)
	return todos.RunStartMetadata{
		SessionID:     firstNonEmpty(firstNonEmpty(req.SessionID, providerSessionID), priorSessionID(todo)),
		Mode:          string(prepared.class),
		Driver:        string(req.Mode),
		Agent:         prepared.agent,
		Provider:      runtime.Provider,
		RuntimeMode:   string(runtime.Mode),
		ResolvedModel: req.Name,
		Effort:        string(req.Effort),
	}
}
