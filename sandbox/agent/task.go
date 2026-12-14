// Package agent executes hosted prompt tasks through Captain's Substrate sandbox.
package agent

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
}

func (r *Runner) Execute(ctx context.Context, task Task) (result promptrun.Result, err error) {
	if r.Backend == nil || r.Dispatcher == nil || r.Sources == nil || r.Scope.OrgID == uuid.Nil || r.Repo.Org != r.Scope.OrgID {
		return result, fmt.Errorf("agent task requires a sandbox and repository in the running organization")
	}
	id, in, spec := task.ID, task.Input, task.Spec
	model := in.Resolved.Spec.Model
	provider := "openrouter"
	if slug, ok := strings.CutPrefix(model.Name, modelkeys.OpenRouterModelPrefix); ok {
		vendor, name, _ := strings.Cut(slug, "/")
		if vendor == "" || name == "" || strings.Contains(name, "/") {
			return result, fmt.Errorf("expected an OpenRouter model like openrouter/qwen/qwen3-coder, got %q", slug)
		}
		if model.Mode != api.ModeAgent && model.Mode != api.ModeCLI {
			return result, fmt.Errorf("OpenRouter requires agent or cli mode, got %q", model.Mode)
		}
		if len(model.Fallbacks) > 0 {
			return result, fmt.Errorf("OpenRouter runs use one endpoint and key: remove the step's fallback models")
		}
	} else if provider, err = todorun.ModelProvider(model); err != nil {
		return result, fmt.Errorf("the step's model %q is no provider's gavel knows, so it can't tell which model key the run needs: %w", model.Name, err)
	}
	spec.Kind, spec.RepoID, spec.Models, spec.Provider = "agent", r.Repo.ID, stepModels(model), provider
	if spec.Ref == "" {
		spec.Ref, spec.SHA = "HEAD", r.SHA
	}
	ref := task.BundleRef
	if ref == "" {
		ref = spec.SHA
	}
	recorded, err := r.Dispatcher.RecordRun(ctx, id, r.Scope, spec)
	if err != nil {
		return promptrun.Result{}, err
	}
	defer func() { recorded.Finish(err) }()
	gitDir, err := r.Sources.GitDir(recorded.Context(), r.Repo)
	if err != nil {
		return promptrun.Result{}, err
	}
	branch, from := task.PublishBranch, ""
	if task.Continue {
		if from, err = r.Sources.RunBranchTip(recorded.Context(), r.Repo, branch); err != nil {
			return promptrun.Result{}, err
		}
	}

	// A fresh environment holds no earlier session: one the run resumes starts from the
	// transcripts its earlier runs uploaded.
	if session := in.Resolved.Spec.SessionID; session != "" {
		if in.SeedTranscripts, err = r.Seeds(r.Scope.OrgID, session); err != nil {
			return promptrun.Result{}, fmt.Errorf("agent run %s can't resume session %s: %w", id, session, err)
		}
		if len(in.SeedTranscripts) == 0 {
			return promptrun.Result{}, fmt.Errorf("agent run %s can't resume session %s: none of its transcripts are kept any more; start a fresh run", id, session)
		}
	}
	in.Config.SandboxSelection = &api.SandboxConfig{Kind: api.SandboxSubstrate, Name: "gavel-hosted", Options: r.RunOptions(recorded, ref, branch)}
	in.Resolved.Spec.Sandbox = &api.SandboxRef{Mode: api.SandboxSubstrate}
	in.Repo = gitDir
	in.EnvironmentOutput = recorded.Log
	in.OnEnvironmentEvent = recorded.EnvironmentEvent
	record := sandbox.RunRecord{ID: id, Org: r.Scope.OrgID, User: r.Scope.UserID, Spec: spec}
	in.HostCalls = nil
	if task.RunAPI {
		in.HostCalls = map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
			runclient.HostCallName: runclient.AnswerHostCall(r.RunAPI, id.String(), recorded.Token, runclient.PRReach),
		}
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
	if err != nil || branch == "" {
		return result, err
	}
	if worktree := runWorktree(result); worktree != nil && worktree.Branch == branch {
		if err := r.publish(ctx, branch, from, worktree.Head); err != nil {
			return result, fmt.Errorf("agent run %s: %w", id, err)
		}
	}
	return result, nil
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
