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
	"slices"
	"strings"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/promptrun"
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
	model, provider, requested, err := r.stepModel(ctx, run.Input.Resolved.Spec.Model)
	if err != nil {
		return result, err
	}
	spec := sandbox.RunSpec{Kind: "agent", RepoID: r.Repo.ID, Ref: "HEAD", SHA: r.SHA, TodoID: &todo, Models: stepModels(model), Provider: provider, Requested: requested}
	if pr := run.Hooks.PR; pr != nil {
		// A step on a linked PR starts from the PR's head, which the base repository has under
		// the PR's own ref, and serve acts on that PR alone for it.
		spec.Ref, spec.SHA, spec.PR = fmt.Sprintf("refs/pull/%d/head", pr.Number), pr.Target.HeadSHA, pr.URL
	}
	return r.dispatch(ctx, id, spec, run, spec.SHA, model)
}

// stepModel is the model a step's run calls, on the organization's keys as onKey runs it, with its
// provider, whose key the run needs, and what the step asked for when it runs on another.
func (r *SubstrateRunner) stepModel(ctx context.Context, model api.Model) (_ api.Model, provider, requested string, err error) {
	provider = "openrouter"
	if slug, ok := strings.CutPrefix(model.Name, modelkeys.OpenRouterModelPrefix); ok {
		vendor, name, _ := strings.Cut(slug, "/")
		if vendor == "" || name == "" || strings.Contains(name, "/") {
			return model, "", "", fmt.Errorf("expected an OpenRouter model like openrouter/qwen/qwen3-coder, got %q", slug)
		}
		if model.Mode != api.ModeAgent && model.Mode != api.ModeCLI {
			return model, "", "", fmt.Errorf("OpenRouter requires agent or cli mode, got %q", model.Mode)
		}
		if len(model.Fallbacks) > 0 {
			return model, "", "", fmt.Errorf("OpenRouter runs use one endpoint and key: remove the step's fallback models")
		}
	} else if provider, err = todorun.ModelProvider(model); err != nil {
		return model, "", "", fmt.Errorf("the step's model %q is no provider's gavel knows, so it can't tell which model key the run needs: %w", model.Name, err)
	}
	model, requested, err = r.onKey(ctx, provider, model)
	return model, provider, requested, err
}

// RunPR runs a PR lifecycle action, which belongs to no todo, on run.Hooks.PR: its hooks commit,
// push and verify each turn through the run API, as a todo step on a linked PR does. The source
// bundle is cut at base, so a review can compare the PR head against it.
func (r *SubstrateRunner) RunPR(ctx context.Context, run lifecycle.RemoteRun, base string) (promptrun.Result, error) {
	pr := run.Hooks.PR
	model, provider, requested, err := r.stepModel(ctx, run.Input.Resolved.Spec.Model)
	if err != nil {
		return promptrun.Result{}, err
	}
	spec := sandbox.RunSpec{Kind: "agent", RepoID: r.Repo.ID, Ref: fmt.Sprintf("refs/pull/%d/head", pr.Number), SHA: pr.Target.HeadSHA, PR: pr.URL, Step: run.Input.Record.SpecProfile,
		Models: stepModels(model), Provider: provider, Requested: requested}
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
	if spec.TodoID == nil {
		// A PR action's commits reach the PR through its hooks; Captain names the branch they
		// come back on.
		branch = ""
	} else if continued := continuedRunBranch(run.Input.Resolved.Spec, todo); continued != "" {
		if from, err = r.Sources.RunBranchTip(ctx, r.Repo, continued); err != nil {
			return promptrun.Result{}, err
		}
		branch = continued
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
	in.OnTranscript = func(source, name string, data []byte) {
		models, err := r.Transcripts(context.WithoutCancel(ctx), record, source, name, strings.NewReader(string(data)))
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
	// The run's spend stops at what the organization's model cost budgets for its step's model
	// leave, or its step's own ceiling when that is lower.
	if remaining, capped, err := r.Dispatcher.RemainingModelCost(ctx, r.Scope.OrgID, spec.Models); err != nil {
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
	if worktree := runWorktree(result); worktree != nil && worktree.Branch == branch {
		if err := r.publish(ctx, branch, from, worktree.Head); err != nil {
			return result, fmt.Errorf("agent run %s: %w", id, err)
		}
	}
	return result, nil
}

// onKey is model as the key provider's runs use enables it (see sandbox.Dispatcher.ModelKey): on
// the key's default in place of a model or effort it doesn't enable, with requested saying what
// the step asked for then. The user's own key enables every model.
func (r *SubstrateRunner) onKey(ctx context.Context, provider string, model api.Model) (_ api.Model, requested string, err error) {
	key, ok, err := r.Dispatcher.ModelKey(ctx, r.Scope.OrgID, r.Scope.UserID, provider)
	if err != nil {
		return model, "", fmt.Errorf("load the %s key the run uses, which says the models it may call: %w", modelkeys.ProviderLabel(provider), err)
	}
	if !ok {
		return model, "", nil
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
	return model, requested, nil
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

// runWorktree is the worktree a run's commits came back on, when they did.
func runWorktree(result promptrun.Result) *api.WorktreeState {
	if result.Response == nil || result.Response.Workspace == nil {
		return nil
	}
	return result.Response.Workspace.Worktree
}
