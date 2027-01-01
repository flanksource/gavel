// Package agent executes hosted prompt tasks through Captain's Substrate sandbox.
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/ai/history"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/runtimeprofiles"
	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/commitauthor"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/runclient"
	"github.com/flanksource/gavel/tenant"
	todorun "github.com/flanksource/gavel/todos/run"
	"github.com/google/uuid"
)

// Runner binds tasks to one authenticated scope and repository snapshot.
type Runner struct {
	Dispatcher *sandbox.Dispatcher
	Sources    *sandbox.Sources
	// Backend are the options of the substrate backend runs execute on, as captain's substrate
	// sandbox takes them: how to reach the substrate, the image, its template, egress. Each run
	// adds its own.
	Backend map[string]any
	Scope   tenant.Scope
	Repo    sandbox.Repo
	// SHA is the commit of the repository's default branch the run was resolved from.
	SHA string
	// Transcripts keeps a run's transcript files, returning the models the transcript's calls went to.
	Transcripts func(ctx context.Context, run sandbox.RunRecord, source, name string, data io.Reader) ([]string, error)
	// Seeds are the organization's kept transcripts of an agent session, which a run resuming it
	// starts its environment with.
	Seeds func(org uuid.UUID, sessionID string) ([]promptrun.Transcript, error)
	// RunAPI is serve's run API, which answers what a run's program asks of its PR, as the run.
	RunAPI http.Handler
	// Author is who the run's commits are by, the user who started it; nil makes gavel their
	// author.
	Author *commitauthor.Author
}

// Task defaults to the pinned repository snapshot without a publication target
// or run API access. BundleRef can differ from the recorded head for PR diffs.
type Task struct {
	ID            uuid.UUID
	Input         promptrun.Input
	Spec          sandbox.RunSpec
	BundleRef     string
	RunAPI        bool
	PublishBranch string
	Continue      bool
	// TakeOver takes over the running run ID, which a serve before this one started and detached
	// from, rather than starting one: it is followed where it runs, from its start.
	TakeOver bool
}

func (r *Runner) Execute(ctx context.Context, task Task) (result promptrun.Result, err error) {
	if r.Backend == nil || r.Dispatcher == nil || r.Sources == nil || r.Scope.OrgID == uuid.Nil || r.Repo.Org != r.Scope.OrgID {
		return result, fmt.Errorf("agent task requires a sandbox and repository in the running organization")
	}
	id, in := task.ID, &task.Input
	recorded, err := r.recordTask(ctx, &task)
	if err != nil {
		return result, err
	}
	started := false
	defer func() {
		if task.TakeOver && !started && err != nil {
			err = errors.Join(err, r.Dispatcher.DeleteEnvironments(context.WithoutCancel(ctx), []uuid.UUID{id}))
		}
		recorded.Finish(err)
	}()
	gitDir := in.Repo
	if task.TakeOver || !task.Continue {
		gitDir, err = r.Sources.GitDir(recorded.Context(), r.Repo)
		if err != nil {
			return result, err
		}
	}
	branch, from := recorded.Spec.PublishBranch, recorded.Spec.ContinueFrom
	planning := in.Resolved.Spec.Permissions.Mode == api.PermissionPlan
	in.Repo = gitDir
	if err := r.configureInput(ctx, &task, recorded, branch); err != nil {
		return promptrun.Result{}, err
	}
	sandbox.WatchStart(in, func() {
		recorded.Started()
		r.recordSubstrate(context.WithoutCancel(ctx), in.Record, id)
	})
	// The dispatcher's timeout bounds every run, whatever its step's own budget, so the run ends
	// within its environment's lifetime; the dispatcher stops it sooner once its budgets are used up.
	runCtx, cancel := context.WithTimeout(recorded.Context(), r.Dispatcher.RunTimeout())
	defer cancel()
	started = true
	result, err = promptrun.Run(runCtx, *in)
	r.recordSubstrate(context.WithoutCancel(ctx), in.Record, id)
	if stopped := context.Cause(recorded.Context()); stopped != nil && err != nil {
		return result, fmt.Errorf("agent run %s stopped: %w", id, stopped)
	}
	if err != nil || branch == "" {
		return result, err
	}
	if planning {
		return result, discardRunBranch(ctx, gitDir, branch, &result)
	}
	if worktree := runWorktree(result); worktree != nil && worktree.Branch == branch {
		if err := r.publish(ctx, branch, from, worktree.Head); err != nil {
			return result, fmt.Errorf("agent run %s: %w", id, err)
		}
	}
	return result, nil
}

func (r *Runner) recordTask(ctx context.Context, task *Task) (*sandbox.RecordedRun, error) {
	if task.TakeOver {
		run, err := r.Dispatcher.ResumeRun(ctx, task.ID, r.Scope)
		if err != nil {
			return nil, err
		}
		task.Spec = run.Spec
		return run, nil
	}
	spec, in := &task.Spec, &task.Input
	spec.Kind, spec.RepoID = "agent", r.Repo.ID
	model, err := r.stepModel(ctx, *in, spec)
	if err != nil {
		return nil, err
	}
	in.Resolved.Spec.Model = model
	if spec.Ref == "" {
		spec.Ref, spec.SHA = "HEAD", r.SHA
	}
	spec.PublishBranch = task.PublishBranch
	if task.Continue {
		in.Repo, err = r.Sources.GitDir(ctx, r.Repo)
		if err != nil {
			return nil, err
		}
		tip, err := r.Sources.RunBranchTip(ctx, r.Repo, task.PublishBranch)
		if err != nil {
			return nil, err
		}
		if in.Resolved.Spec.Permissions.Mode == api.PermissionPlan {
			// Planning commits go to a disposable branch even when continuing a todo.
			spec.PublishBranch = sandbox.RunBranch(*spec.TodoID, task.ID)
		} else {
			spec.ContinueFrom = tip
		}
	}
	return r.Dispatcher.RecordRun(ctx, task.ID, r.Scope, *spec)
}

func (r *Runner) configureInput(ctx context.Context, task *Task, recorded *sandbox.RecordedRun, branch string) error {
	id, in, spec := task.ID, &task.Input, task.Spec
	model := in.Resolved.Spec.Model
	ref := task.BundleRef
	if ref == "" {
		ref = spec.SHA
	}
	// A fresh environment holds no earlier session: one the run resumes starts from the
	// transcripts its earlier runs uploaded. A run taken over runs with what it started with.
	in.TakeOver, in.Seen = recorded.Attachment, recorded.Relayed
	if session := in.Resolved.Spec.SessionID; session != "" && !task.TakeOver {
		seeds, err := r.Seeds(r.Scope.OrgID, session)
		if err != nil {
			return fmt.Errorf("agent run %s can't resume session %s: %w", id, session, err)
		}
		in.SeedTranscripts = seeds
		if len(seeds) == 0 {
			return fmt.Errorf("agent run %s can't resume session %s: none of its transcripts are kept any more; start a fresh run", id, session)
		}
	}
	in.Config.SandboxSelection = &api.SandboxConfig{Kind: api.SandboxSubstrate, Name: "gavel-hosted", Options: r.RunOptions(recorded, ref, branch)}
	in.Resolved.Spec.Sandbox = &api.SandboxRef{Mode: api.SandboxSubstrate}
	in.EnvironmentOutput = recorded.Log
	in.OnEnvironmentEvent = recorded.EnvironmentEvent
	in.OnRelaying = recorded.Relaying
	in.BeforeEnvironment = recorded.BeforeEnvironment
	record := sandbox.RunRecord{ID: id, Org: r.Scope.OrgID, User: r.Scope.UserID, Spec: spec}
	in.HostCalls = nil
	if task.RunAPI {
		in.HostCalls = recorded.HostCallsAnsweredOnce(map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
			runclient.HostCallName: runclient.AnswerHostCall(r.RunAPI, id.String(), recorded.Token, runclient.PRReach),
		})
	}
	in.Config.Tools = recorded.ToolsAnsweredOnce(in.Config.Tools)
	keep := func(source, name string, data io.Reader) {
		models, err := r.Transcripts(context.WithoutCancel(ctx), record, source, name, data)
		if err != nil {
			logger.Warnf("keep transcript %s of agent run %s: %v", name, id, err)
		}
		// The transcript's model calls count towards the organization's budgets at once, and a
		// budget for one of the models it called stops the run.
		r.Dispatcher.Called(id, models)
		if err := r.Dispatcher.Enforce(context.WithoutCancel(ctx), r.Scope.OrgID); err != nil {
			logger.Warnf("agent run %s: %v", id, err)
		}
	}
	in.OnTranscript = func(source, name string, data []byte) { keep(source, name, strings.NewReader(string(data))) }
	if model.Mode == api.ModeAPI && in.Record != nil {
		// An API-mode run's environment relays its turns, which captain writes on this host as the
		// run's transcript before the run's own events hear of them; each turn keeps it again.
		events := in.OnEvent
		in.OnEvent = func(iteration int, event captainai.Event) {
			if events != nil {
				events(iteration, event)
			}
			if event.Kind != captainai.EventTurn {
				return
			}
			name, transcript, err := apiTranscript(context.WithoutCancel(ctx), in.Record)
			if err != nil {
				logger.Warnf("keep the API transcript of agent run %s: %v", id, err)
				return
			}
			defer transcript.Close() //nolint:errcheck
			keep(api.TranscriptSourceAPI, name, transcript)
		}
	}
	// Each key the run started with holds it to its session limits, the step's own lower caps
	// staying.
	for _, key := range recorded.Keys {
		in.Resolved.Spec.Budget = key.SessionLimits.Lower(in.Resolved.Spec.Budget)
	}
	// The run's spend stops at what the organization's model cost budgets for its step's model
	// leave, or its step's own ceiling when that is lower.
	if remaining, capped, err := r.Dispatcher.RemainingModelCost(ctx, r.Scope.OrgID, chainModels(model)); err != nil {
		return err
	} else if capped && (in.Resolved.Spec.Budget.Cost == 0 || remaining < in.Resolved.Spec.Budget.Cost) {
		in.Resolved.Spec.Budget.Cost = remaining
	}
	return nil
}

// stepModel is the model a step's run, in, calls: its resolved model on the keys the run uses, as
// onKey and fallbacksOnKeys run it, with the keys its presets name. It sets spec's PresetKeys,
// Models, Provider, Requested, FallbackProviders and DroppedFallbacks to match.
func (r *Runner) stepModel(ctx context.Context, in promptrun.Input, spec *sandbox.RunSpec) (_ api.Model, err error) {
	model := in.Resolved.Spec.Model
	if spec.PresetKeys, err = r.presetKeys(ctx, in.RuntimePresets); err != nil {
		return model, err
	}
	asked := model.Name
	if model, err = model.Expand(); err != nil {
		return model, fmt.Errorf("read the step's model %q: %w", asked, err)
	}
	provider := "openrouter"
	if slug, ok := strings.CutPrefix(model.Name, modelkeys.OpenRouterModelPrefix); ok {
		vendor, name, _ := strings.Cut(slug, "/")
		if vendor == "" || name == "" || strings.Contains(name, "/") {
			return model, fmt.Errorf("expected an OpenRouter model like openrouter/qwen/qwen3-coder, got %q", slug)
		}
		if model.Mode != api.ModeAgent && model.Mode != api.ModeCLI {
			return model, fmt.Errorf("OpenRouter requires agent or cli mode, got %q", model.Mode)
		}
		if len(model.Fallbacks) > 0 {
			return model, fmt.Errorf("OpenRouter runs use one endpoint and key: remove the step's fallback models")
		}
	} else if provider, err = todorun.ModelProvider(model); err != nil {
		return model, fmt.Errorf("the step's model %q is no provider's gavel knows, so it can't tell which model key the run needs: %w", model.Name, err)
	}
	model, requested, _, err := r.onKey(ctx, provider, model, spec.PresetKeys)
	if err != nil {
		return model, err
	}
	model, fallbackProviders, dropped, err := r.fallbacksOnKeys(ctx, provider, model, spec.PresetKeys)
	if err != nil {
		return model, err
	}
	spec.Models, spec.Provider, spec.Requested = stepModels(model), provider, requested
	spec.FallbackProviders, spec.DroppedFallbacks = fallbackProviders, dropped
	return model, nil
}

// onKey is model as the key provider's runs use enables it (see sandbox.Dispatcher.ModelKey, which
// presetKeys go to): on the key's default in place of a model or effort it doesn't enable, with
// requested saying what the step asked for then. The user's own key enables every model. keyed
// says there is that key.
func (r *Runner) onKey(ctx context.Context, provider string, model api.Model, presetKeys map[string]uuid.UUID) (_ api.Model, requested string, keyed bool, err error) {
	key, ok, err := r.Dispatcher.ModelKey(ctx, r.Scope.OrgID, r.Scope.UserID, provider, presetKeys)
	if err != nil {
		return model, "", false, fmt.Errorf("load the %s key the run uses, which says the models it may call: %w", modelkeys.ProviderLabel(provider), err)
	}
	if !ok {
		return model, "", false, nil
	}
	asked, effort := model.Name, string(model.Effort)
	if slug, ok := strings.CutPrefix(asked, modelkeys.OpenRouterModelPrefix); ok {
		asked = slug
	} else if resolved, err := api.ResolveModel(model); err == nil {
		asked = resolved.Name
	}
	name, runEffort := key.RunsOn(asked, effort)
	if name != asked {
		requested = asked
		model.Name, model.ID = name, ""
		if provider == "openrouter" {
			model.Name = modelkeys.OpenRouterModelPrefix + name
		}
	}
	if runEffort != effort && effort != "" {
		requested = asked
	}
	if requested != "" && effort != "" {
		requested += " at " + effort + " effort"
	}
	model.Effort = api.Effort(runEffort)
	return model, requested, true, nil
}

// fallbacksOnKeys is model with the fallbacks that a key of the organization enables, each at an
// effort its key enables, as onKey runs a model; providers are the providers of their keys other
// than provider, and dropped are the fallbacks no key enables, which the run goes without. A
// fallback naming no effort takes model's when it is of provider, as captain runs it.
func (r *Runner) fallbacksOnKeys(ctx context.Context, provider string, model api.Model, presetKeys map[string]uuid.UUID) (_ api.Model, providers, dropped []string, err error) {
	kept := make(api.ModelList, 0, len(model.Fallbacks))
	for _, fallback := range model.Fallbacks {
		if fallback, err = fallback.Expand(); err != nil {
			return model, nil, nil, fmt.Errorf("read the step's fallback model: %w", err)
		}
		fallbackProvider, err := todorun.ModelProvider(fallback)
		if err != nil {
			return model, nil, nil, fmt.Errorf("the step's fallback model %q is no provider's gavel knows, so it can't tell which model key the run needs: %w", fallback.Name, err)
		}
		asked := fallback.Name
		if resolved, err := api.ResolveModel(fallback); err == nil {
			asked = resolved.Name
		}
		if fallback.Effort == "" && fallbackProvider == provider {
			fallback.Effort = model.Effort
		}
		ran, _, keyed, err := r.onKey(ctx, fallbackProvider, fallback, presetKeys)
		if err != nil {
			return model, nil, nil, err
		}
		// Without credential URIs the dispatcher gives runs no organization keys, so none are checked.
		if !keyed && r.Dispatcher.CredentialURI != nil || ran.Name != fallback.Name {
			dropped = append(dropped, asked)
			continue
		}
		if keyed && fallbackProvider != provider && !slices.Contains(providers, fallbackProvider) {
			providers = append(providers, fallbackProvider)
		}
		kept = append(kept, ran)
	}
	model.Fallbacks = kept
	return model, providers, dropped, nil
}

// chainModels are the models a step's run may call: its model and each of its fallbacks, as
// stepModels names them.
func chainModels(model api.Model) []string {
	models := stepModels(model)
	for _, fallback := range model.Fallbacks {
		models = append(models, stepModels(fallback)...)
	}
	return models
}

// apiTranscript opens the transcript captain writes on this host of record's API-mode run, under
// the name of its session.
func apiTranscript(ctx context.Context, record *promptrun.Recording) (string, *os.File, error) {
	run, err := record.DB.GetPromptRun(ctx, record.PromptRunID)
	if err != nil {
		return "", nil, fmt.Errorf("read prompt run %s: %w", record.PromptRunID, err)
	}
	if run.ExecutionSessionID == nil {
		return "", nil, fmt.Errorf("prompt run %s has bound no transcript session", run.ID)
	}
	session, err := record.DB.GetSession(ctx, *run.ExecutionSessionID)
	if err != nil {
		return "", nil, fmt.Errorf("read the transcript session of prompt run %s: %w", run.ID, err)
	}
	path, err := history.APITranscriptPath(session.ProviderSessionID)
	if err != nil {
		return "", nil, err
	}
	transcript, err := os.Open(path)
	if err != nil {
		return "", nil, fmt.Errorf("open the API transcript of prompt run %s: %w", run.ID, err)
	}
	return filepath.Base(path), transcript, nil
}

// presetKeys are the organization's keys, by provider, that the run's presets name: a later
// preset's key of a provider takes the place of an earlier one's. None without presets, or when the
// dispatcher gives runs no keys.
func (r *Runner) presetKeys(ctx context.Context, presets *runtimeprofiles.PresetResolution) (map[string]uuid.UUID, error) {
	if presets == nil || len(presets.Presets) == 0 || r.Dispatcher.CredentialURI == nil {
		return nil, nil
	}
	named, err := r.Dispatcher.Keys.AllPresetKeys(ctx, r.Scope.OrgID)
	if err != nil {
		return nil, err
	}
	keys := map[string]uuid.UUID{}
	for _, preset := range presets.Presets {
		maps.Copy(keys, named[preset.ID])
	}
	return keys, nil
}

// discardRunBranch deletes branch, which a plan-mode run's commits came back on, from gitDir, and
// takes it out of result, so no later run continues on what the run edited.
func discardRunBranch(ctx context.Context, gitDir, branch string, result *promptrun.Result) error {
	worktree := runWorktree(*result)
	if worktree == nil || worktree.Branch != branch {
		return nil
	}
	if err := (&commonsgit.Bare{Dir: gitDir}).DeleteRef(ctx, "refs/heads/"+branch); err != nil {
		return fmt.Errorf("discard the commits of the plan-mode run on %s: %w", branch, err)
	}
	result.Response.Workspace.Worktree = nil
	return nil
}

// stepModels are the models a step asks for: its model as its spec names it, an alias such as
// opus included, and as captain resolves it; none when it names none.
func stepModels(model api.Model) []string {
	if slug, ok := strings.CutPrefix(model.Name, modelkeys.OpenRouterModelPrefix); ok {
		return []string{modelkeys.OpenRouterSelector + slug, slug}
	}
	var models []string
	add := func(name string) {
		if name = strings.TrimSpace(name); name != "" && !slices.Contains(models, name) {
			models = append(models, name)
		}
	}
	add(model.Name)
	if resolved, err := api.ResolveModel(model); err == nil {
		add(resolved.Name)
		add(resolved.ID)
	}
	return models
}

// recordSubstrate writes where and how sandbox run id's environment ran, from its events, into the
// metadata of the prompt run record files, as substrate: the Raw JSON of a hosted step's run. It
// is written once the run starts and again once it ends. A failure is logged: it never fails the
// run. A run filed under no chosen prompt run ID is left alone.
func (r *Runner) recordSubstrate(ctx context.Context, record *promptrun.Recording, id uuid.UUID) {
	if record == nil || record.DB == nil || record.PromptRunID == uuid.Nil {
		return
	}
	events, err := r.Dispatcher.RunEvents(ctx, id)
	if err != nil {
		logger.Warnf("agent run %s: %v", id, err)
		return
	}
	metadata := map[string]any{"substrate": sandbox.SubstrateSummary(id, events)}
	if err := promptrun.RecordHostMetadata(ctx, record.DB, record.PromptRunID, metadata); err != nil {
		logger.Warnf("agent run %s: record its environment on prompt run %s: %v", id, record.PromptRunID, err)
	}
}

// publish makes branch, at head, the repository's: a branch of the run's own is created, and a
// branch the run continued on from from moves forward.
func (r *Runner) publish(ctx context.Context, branch, from, head string) error {
	if from == "" {
		return r.Sources.PublishRunBranch(ctx, r.Repo, branch, head)
	}
	return r.Sources.ContinueRunBranch(ctx, r.Repo, branch, from, head)
}

// RunOptions are the substrate backend's options with the run's own: its environment, the commit
// it starts from and the branch its commits come back on, gavel's program, the organization's
// model keys, the repository's GitHub token and the variables they're read with, its template,
// and the run's lifetime.
func (r *Runner) RunOptions(recorded *sandbox.RecordedRun, sha, branch string) map[string]any {
	options := maps.Clone(r.Backend)
	options["environment"] = sandbox.JobName(recorded.ID)
	options["ref"] = sha
	options["branch"] = branch
	options["command"] = []string{"gavel", "runner", "run-task"}
	// The environment holds no run token: the run's program asks serve, its caller, for what it
	// can't do itself over the run's own channel.
	env := map[string]string{"GAVEL_DB": "off", "CI": "1"}
	maps.Copy(env, recorded.Env)
	options["env"] = env
	options["credentials"] = sandbox.SubstrateCredentialOptions(recorded.Credentials)
	options["maxLifetime"] = r.Dispatcher.RunLifetime().String()
	if recorded.Template != "" {
		options["template"] = recorded.Template
	}
	return options
}

// runWorktree is the worktree a run's commits came back on, when they did.
func runWorktree(result promptrun.Result) *api.WorktreeState {
	if result.Response == nil || result.Response.Workspace == nil {
		return nil
	}
	return result.Response.Workspace.Worktree
}
