// Serve's side of a hosted step on substrate: SubstrateRunner runs the step's whole prompt run in
// a substrate environment through captain's substrate sandbox, as an agent run of serve's own.
package remote

import (
	"context"
	"encoding/json"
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
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/commitauthor"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/runclient"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/lifecycle"
	todorun "github.com/flanksource/gavel/todos/run"
	"github.com/google/uuid"
)

// SubstrateRunner runs one todo's steps on substrate. It is a lifecycle.RemoteRunner.
type SubstrateRunner struct {
	Dispatcher *sandbox.Dispatcher
	Sources    *sandbox.Sources
	// Backend are the options of the substrate backend runs execute on, as captain's substrate
	// sandbox takes them: how to reach the substrate, the image, its template, egress. Each run
	// adds its own.
	Backend map[string]any
	Scope   tenant.Scope
	Repo    sandbox.Repo
	// SHA is the commit of the repository's default branch the run was resolved from.
	SHA    string
	TodoID uuid.UUID
	// Transcripts keeps a run's transcript files, returning the models the transcript's calls went to.
	Transcripts func(ctx context.Context, run sandbox.RunRecord, source, name string, data io.Reader) ([]string, error)
	// RunAPI is serve's run API, which answers what a run's program asks of its PR, as the run.
	RunAPI http.Handler
	// Author is who the run's commits are by, the user who started it; nil makes gavel their
	// author.
	Author *commitauthor.Author
}

// Run records run as an agent run of the dispatcher and runs it through captain's substrate
// sandbox: in environment JobName(run), from the todo's commit in serve's git directory of the
// repository, with gavel's program rebuilding its hooks there and reaching the step's PR through
// serve's run API over the run's channel. The run's output is its log, its transcripts are kept, and its commits come back
// on its own branch, which becomes the repository's, or, for a step that continues on one of the
// todo's run branches, on that branch, which moves forward.
func (r *SubstrateRunner) Run(ctx context.Context, run lifecycle.RemoteRun) (result promptrun.Result, err error) {
	id := uuid.New()
	todo := r.TodoID
	spec := sandbox.RunSpec{Kind: "agent", RepoID: r.Repo.ID, Ref: "HEAD", SHA: r.SHA, TodoID: &todo}
	model, err := r.stepModel(ctx, run.Input, &spec)
	if err != nil {
		return result, err
	}
	if pr := run.Hooks.PR; pr != nil {
		// A step on a linked PR starts from the PR's head, which the base repository has under
		// the PR's own ref, and serve acts on that PR alone for it.
		spec.Ref, spec.SHA, spec.PR = fmt.Sprintf("refs/pull/%d/head", pr.Number), pr.Target.HeadSHA, pr.URL
	}
	return r.dispatch(ctx, id, spec, run, spec.SHA, model)
}

// stepModel is the model a step's run, in, calls: its resolved model on the keys the run uses, as
// onKey and fallbacksOnKeys run it, with the keys its presets name. It sets spec's PresetKeys,
// Models, Provider, Requested, FallbackProviders and DroppedFallbacks to match.
func (r *SubstrateRunner) stepModel(ctx context.Context, in promptrun.Input, spec *sandbox.RunSpec) (_ api.Model, err error) {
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

// RunPR runs a PR lifecycle action, which belongs to no todo, on run.Hooks.PR: its hooks commit,
// push and verify each turn through the run API, as a todo step on a linked PR does. The source
// bundle is cut at base, so a review can compare the PR head against it.
func (r *SubstrateRunner) RunPR(ctx context.Context, run lifecycle.RemoteRun, base string) (promptrun.Result, error) {
	pr := run.Hooks.PR
	spec := sandbox.RunSpec{Kind: "agent", RepoID: r.Repo.ID, Ref: fmt.Sprintf("refs/pull/%d/head", pr.Number), SHA: pr.Target.HeadSHA, PR: pr.URL, Step: run.Input.Record.SpecProfile}
	model, err := r.stepModel(ctx, run.Input, &spec)
	if err != nil {
		return promptrun.Result{}, err
	}
	return r.dispatch(ctx, run.Input.Record.PromptRunID, spec, run, base, model)
}

// dispatch records spec as run id of the dispatcher and runs run's step on model, from ref.
func (r *SubstrateRunner) dispatch(ctx context.Context, id uuid.UUID, spec sandbox.RunSpec, run lifecycle.RemoteRun, ref string, model api.Model) (result promptrun.Result, err error) {
	recorded, err := r.Dispatcher.RecordRun(ctx, id, r.Scope, spec)
	if err != nil {
		return promptrun.Result{}, err
	}
	defer func() { recorded.Finish(err) }()
	gitDir, err := r.Sources.GitDir(recorded.Context(), r.Repo)
	if err != nil {
		return promptrun.Result{}, err
	}
	todo := r.TodoID
	branch, from := sandbox.RunBranch(todo, id), ""
	// A plan-mode step proposes rather than edits, but its run edits unenforced where its agent
	// has no read-only sandbox in the environment (Codex), so what it commits comes back on a
	// branch of its own, which is discarded.
	planning := run.Input.Resolved.Spec.Permissions.Mode == api.PermissionPlan
	if spec.TodoID == nil {
		// A PR action's commits reach the PR through its hooks; Captain names the branch they
		// come back on.
		branch = ""
	} else if continued := continuedRunBranch(run.Input.Resolved.Spec, todo); continued != "" {
		tip, err := r.Sources.RunBranchTip(ctx, r.Repo, continued)
		if err != nil {
			return promptrun.Result{}, err
		}
		if !planning {
			branch, from = continued, tip
		}
	}

	in := run.Input
	in.Resolved.Spec.Model = model
	if r.Author != nil || spec.TodoID == nil {
		hooks := run.Hooks
		hooks.Author = r.Author
		if in.HostData, err = json.Marshal(hooks); err != nil {
			return promptrun.Result{}, fmt.Errorf("encode the step's hooks with its author: %w", err)
		}
	}
	in.Config.SandboxSelection = &api.SandboxConfig{Kind: api.SandboxSubstrate, Name: "gavel-hosted", Options: r.runOptions(recorded, ref, branch)}
	in.Resolved.Spec.Sandbox = &api.SandboxRef{Mode: api.SandboxSubstrate}
	in.Repo = gitDir
	in.EnvironmentOutput = recorded.Log
	in.OnEnvironmentEvent = recorded.EnvironmentEvent
	record := sandbox.RunRecord{ID: id, Org: r.Scope.OrgID, User: r.Scope.UserID, Spec: spec}
	in.HostCalls = map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		runclient.HostCallName: runclient.AnswerHostCall(r.RunAPI, id.String(), recorded.Token, runclient.PRReach),
	}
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
		return promptrun.Result{}, err
	} else if capped && (in.Resolved.Spec.Budget.Cost == 0 || remaining < in.Resolved.Spec.Budget.Cost) {
		in.Resolved.Spec.Budget.Cost = remaining
	}
	sandbox.WatchStart(&in, func() {
		recorded.Started()
		r.recordSubstrate(context.WithoutCancel(ctx), in.Record, id)
	})
	// The dispatcher's timeout bounds every run, whatever its step's own budget, so the run ends
	// within its environment's lifetime; the dispatcher stops it sooner once its budgets are used up.
	runCtx, cancel := context.WithTimeout(recorded.Context(), r.Dispatcher.RunTimeout())
	defer cancel()
	result, err = promptrun.Run(runCtx, in)
	r.recordSubstrate(context.WithoutCancel(ctx), in.Record, id)
	if stopped := context.Cause(recorded.Context()); stopped != nil && err != nil {
		return result, fmt.Errorf("agent run %s stopped: %w", id, stopped)
	}
	if err != nil || spec.TodoID == nil {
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
func (r *SubstrateRunner) presetKeys(ctx context.Context, presets *runtimeprofiles.PresetResolution) (map[string]uuid.UUID, error) {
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

// onKey is model as the key provider's runs use enables it (see sandbox.Dispatcher.ModelKey, which
// presetKeys go to): on the key's default in place of a model or effort it doesn't enable, with
// requested saying what the step asked for then. The user's own key enables every model. keyed
// says there is that key.
func (r *SubstrateRunner) onKey(ctx context.Context, provider string, model api.Model, presetKeys map[string]uuid.UUID) (_ api.Model, requested string, keyed bool, err error) {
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
func (r *SubstrateRunner) fallbacksOnKeys(ctx context.Context, provider string, model api.Model, presetKeys map[string]uuid.UUID) (_ api.Model, providers, dropped []string, err error) {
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
func (r *SubstrateRunner) recordSubstrate(ctx context.Context, record *promptrun.Recording, id uuid.UUID) {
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
func (r *SubstrateRunner) publish(ctx context.Context, branch, from, head string) error {
	if from == "" {
		return r.Sources.PublishRunBranch(ctx, r.Repo, branch, head)
	}
	return r.Sources.ContinueRunBranch(ctx, r.Repo, branch, from, head)
}

// continuedRunBranch is the run branch of todo the step's setup checks out to continue on, or ""
// when the step starts a branch of its own.
func continuedRunBranch(spec api.Spec, todo uuid.UUID) string {
	if spec.Setup == nil || spec.Setup.Checkout == nil || spec.Setup.Checkout.Worktree == nil {
		return ""
	}
	worktree := spec.Setup.Checkout.Worktree
	if worktree.Mode != shell.WorktreeBranch || !sandbox.RunBranchOf(todo, worktree.Branch) {
		return ""
	}
	return worktree.Branch
}

// runOptions are the substrate backend's options with the run's own: its environment, the commit
// it starts from and the branch its commits come back on, gavel's program, the organization's
// model keys, the repository's GitHub token and the variables they're read with, its template,
// and the run's lifetime.
func (r *SubstrateRunner) runOptions(recorded *sandbox.RecordedRun, sha, branch string) map[string]any {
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

// runWorktree is the worktree a run's commits came back on, when they did.
func runWorktree(result promptrun.Result) *api.WorktreeState {
	if result.Response == nil || result.Response.Workspace == nil {
		return nil
	}
	return result.Response.Workspace.Worktree
}
