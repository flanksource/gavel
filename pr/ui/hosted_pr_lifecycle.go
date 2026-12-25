package ui

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/ai/prfix"
	commitpkg "github.com/flanksource/gavel/commit"
	"github.com/flanksource/gavel/lifecycle"
	"github.com/flanksource/gavel/modelkeys"
	prlifecycle "github.com/flanksource/gavel/pr/lifecycle"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/tenant"
	todolifecycle "github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/remote"
	"github.com/flanksource/gavel/verify"
	"github.com/flanksource/gavel/workflows"
	"github.com/google/uuid"
)

// Hosted actions use the organization's GitHub access and default branch only.
func (s *Server) handleHostedPRLifecycle(w http.ResponseWriter, r *http.Request) {
	var request prLifecycleRequest
	if r.Method == http.MethodPost {
		if err := decodeRuntimePresetRequest(r, &request); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		switch request.Operation {
		case "preview", "start", "cancel", "approval":
		default:
			respondError(w, http.StatusBadRequest, "Unknown PR lifecycle operation.")
			return
		}
	}
	ctx := r.Context()
	repo := r.URL.Query().Get("repo")
	number, err := strconv.Atoi(r.URL.Query().Get("number"))
	if repo == "" || err != nil || number <= 0 {
		respondError(w, http.StatusBadRequest, "A repository and a positive PR number are required.")
		return
	}
	if s.orgID() == tenant.LocalOrgID || s.workspaces == nil || s.ghOpts.TokenSource == nil {
		respondError(w, http.StatusForbidden, "Choose an organization with GitHub access to preview lifecycle actions.")
		return
	}
	ref, err := s.workspaces.GitHubWorkspace(ctx, s.orgID(), repo)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	if ref == "" {
		respondError(w, http.StatusNotFound, "This organization has no connected GitHub repository with that name.")
		return
	}
	scope := tenant.FromContext(ctx)
	if scope.OrgID != s.orgID() || scope.UserID == nil {
		respondError(w, http.StatusForbidden, "Sign in to this organization to use PR actions.")
		return
	}
	session := uuid.NewSHA1(s.orgID(), []byte(ref+":"+strconv.Itoa(number)))
	var db *captaindb.DB
	var runs []captaindb.PromptRun
	if s.orgDB != nil {
		db, err = captaindb.Use(s.orgDB)
		if err == nil {
			runs, err = db.ListPromptRuns(ctx, captaindb.PromptRunFilter{SessionID: &session})
		}
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err)
			return
		}
	}
	if request.Operation == "cancel" || request.Operation == "approval" {
		controlHostedPRRun(w, r, db, scope, runs, request)
		return
	}
	if r.Method == http.MethodGet && r.URL.Query().Get("history") == "1" {
		writePRRunHistory(w, ctx, db, scope, runs, map[string]any{})
		return
	}
	if request.Operation == "start" {
		if _, err := s.workspaces.GitDir(ctx, s.orgID(), ref); err != nil {
			respondError(w, http.StatusBadGateway, "Cannot refresh the repository before starting. Check the GitHub connection.")
			return
		}
	}
	workspace, err := s.workspaces.Resolve(ctx, s.orgID(), ref)
	if err != nil {
		logger.Warnf("PR lifecycle checkout for %s: %v", repo, err)
		respondError(w, http.StatusBadGateway, "Cannot read the default branch. Check the GitHub connection and repository access.")
		return
	}
	opts := s.ghOpts
	opts.Repo, opts.Context = workspace.Repo.Name, ctx
	detail := s.fetchPRDetailWithOptions(opts, number, prDetailFetch{Revalidate: true})
	if detail.Error != "" {
		respondError(w, http.StatusBadGateway, "Cannot load this pull request. Check that it exists and the GitHub connection can read pull requests.")
		return
	}
	snapshot, err := detail.lifecycleSnapshot()
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, err)
		return
	}
	p := hostedPRAction{number: number, request: request, workspace: workspace, snapshot: snapshot, detail: detail, db: db, runs: runs, session: session, scope: scope}
	s.resolveHostedPRAction(w, r, p)
}

type hostedPRAction struct {
	number    int
	request   prLifecycleRequest
	workspace HostedWorkspace
	snapshot  prlifecycle.Snapshot
	detail    prDetail
	db        *captaindb.DB
	runs      []captaindb.PromptRun
	session   uuid.UUID
	scope     tenant.Scope
}

func (s *Server) resolveHostedPRAction(w http.ResponseWriter, r *http.Request, p hostedPRAction) {
	ctx, workspace, snapshot, detail := r.Context(), p.workspace, p.snapshot, p.detail
	// The configuration, lifecycle and prompt are read from the shared checkout. Hold it at
	// workspace.SHA until the action's spec is resolved, so they all come from that commit.
	release, err := s.workspaces.Sources.HoldCheckout(ctx, workspace.Repo, workspace.SHA)
	if errors.Is(err, sandbox.ErrCheckoutMoved) {
		respondError(w, http.StatusConflict, "The repository's default branch changed. Try again.")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	held := true
	defer func() {
		if held {
			release()
		}
	}()
	dir := workspace.Options.RootPath
	cfg, err := verify.LoadRepositoryGavelConfig(dir)
	if err != nil {
		respondError(w, http.StatusBadRequest, strings.ReplaceAll(err.Error(), dir, "."))
		return
	}
	definition, err := workflows.Resolve("pr", cfg.PR.Lifecycle, dir)
	if err != nil {
		respondError(w, http.StatusBadRequest, strings.ReplaceAll(err.Error(), dir, "."))
		return
	}
	engine, err := lifecycle.New(definition)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err)
		return
	}
	steps := prlifecycle.StepRuns(p.runs)
	actions, err := prlifecycle.Actions(engine, snapshot, steps)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err)
		return
	}
	// Hosted fixes can only fast-forward the PR. Exclude rebases from both
	// the list and the selection used for preview and start.
	actions = slices.DeleteFunc(actions, func(a prlifecycle.Action) bool { return a.Event.Type == "git.conflict" })
	// Bind the selection to both branches, the PR text and the configuration
	// commit, even for events whose own identity doesn't include a revision.
	identity, err := json.Marshal([]any{workspace.Repo.ID, workspace.SHA, definition, snapshot.Subject(), detail.PR.HeadRepositoryURL})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	revision := fmt.Sprintf("%x", sha256.Sum256(identity))
	if r.Method == http.MethodGet {
		for i := range actions {
			actions[i].Step.Spec = nil
		}
		writePRRunHistory(w, ctx, p.db, p.scope, p.runs, map[string]any{
			"headSha": snapshot.PR.HeadSHA, "definition": revision, "actions": actions,
			"ciIncomplete":       detail.problem() != "" || detail.artifactsIncomplete,
			"sandboxUnavailable": !s.hasAgentSandbox(),
		})
		return
	}
	action, err := prlifecycle.SelectAction(snapshot, actions, revision, p.request.Selection)
	if err != nil {
		respondError(w, http.StatusConflict, "The PR or repository settings changed. Choose an action again.")
		return
	}
	resolved, err := hostedActionSpec(dir, cfg, engine, snapshot, action, steps)
	release()
	held = false
	if err != nil {
		respondError(w, http.StatusBadRequest, "Check the repository's prompt and model settings: "+strings.ReplaceAll(err.Error(), dir, "."))
		return
	}
	s.runHostedPRAction(w, r, resolvedPRAction{
		hostedPRAction: p, host: prlifecycle.Host{DB: p.db, Definition: definition},
		action: action, resolved: resolved, revision: revision,
	})
}

type resolvedPRAction struct {
	hostedPRAction
	host     prlifecycle.Host
	action   prlifecycle.Action
	resolved api.ResolvedSpec
	revision string
}

func (s *Server) runHostedPRAction(w http.ResponseWriter, r *http.Request, p resolvedPRAction) {
	ctx, workspace, snapshot := r.Context(), p.workspace, p.snapshot
	action, resolved := p.action, p.resolved
	var err error
	input := promptrun.Input{
		Resolved: resolved,
		Config: captainai.Config{Budget: resolved.Spec.Budget,
			SandboxSelection: &api.SandboxConfig{Kind: api.SandboxSubstrate, Name: "gavel-hosted"}},
		Timeout: 45 * time.Minute,
	}
	var warning string
	spec := &input.Resolved.Spec
	readOnly := action.Step.Prompt == "pr.review" || spec.Permissions.EffectiveAccess().ReadOnly()
	if readOnly && spec.Workflow != nil {
		// A read-only action commits nothing, so it pushes nothing.
		workflow := *spec.Workflow
		workflow.Commits = nil
		spec.Workflow = &workflow
	}
	defaultBranch := workspace.Repo.DefaultBranch
	if !readOnly && defaultBranch == "" {
		mirror := git.Bare{Dir: s.workspaces.Sources.LocalGitDir(workspace.Repo)}
		defaultBranch, err = mirror.DefaultBranch(ctx)
		if err != nil {
			warning = "Cannot verify the repository's default branch."
		}
	}
	target, err := provider.TargetOf(p.detail.PR)
	switch {
	case p.db == nil:
		warning = "The run database is unavailable."
	case err != nil || len(snapshot.Metadata.BaseSHA) != 40:
		warning = "GitHub did not return both commits for this pull request."
	case !strings.EqualFold(target.RepositoryURL, "https://github.com/"+workspace.Repo.Name):
		warning = "Hosted actions are unavailable for pull requests from forks."
	case !readOnly && (target.Branch == snapshot.PR.Base || target.Branch == defaultBranch):
		warning = "Cannot push an automated fix to the base or default branch."
	default:
		if spec.Setup == nil {
			spec.Setup = &shell.Setup{}
		}
		spec.Setup.Cwd, spec.Setup.Checkout = "/workspace", target.Checkout()
		spec.Setup.Checkout.Worktree.Keep = true
	}
	if warning == "" {
		warning = s.lifecycleModel(ctx, &input)
	}
	encoded, err := json.Marshal([]any{p.revision, action.Step.Name, action.Event, spec})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	fingerprint := fmt.Sprintf("%x", sha256.Sum256(encoded))
	if p.request.Operation == "preview" {
		respondJSON(w, http.StatusOK, map[string]any{
			"model": spec.Name, "mode": spec.Mode, "branch": snapshot.PR.Head, "base": snapshot.PR.Base,
			"readOnly": readOnly, "specHash": fingerprint,
			"warning": warning, "blocked": warning != "",
			"spec": api.Prompt{User: spec.Prompt.User, System: spec.Prompt.System, AppendSystem: spec.Prompt.AppendSystem},
		})
		return
	}
	if warning != "" {
		respondError(w, http.StatusConflict, warning)
		return
	}
	if p.request.SpecHash != fingerprint {
		respondError(w, http.StatusConflict, "The action changed. Preview it again before starting.")
		return
	}
	runner, err := s.substrateRunner(ctx, workspace)
	if err != nil {
		writeJSONError(w, http.StatusConflict, err)
		return
	}
	input.Record = p.host.HostedRecord(snapshot, action, p.runs, p.session, *p.scope.UserID, workspace.Repo.Name)
	// The dispatcher installs the event stream used by the approval broker.
	input.Approvals = &promptrun.ApprovalOptions{RequestedBy: p.scope.UserID.String()}
	// The sandbox rebuilds the PR hooks a todo step on a linked PR runs: they check the PR head
	// before the run, and a fix's turns are committed, pushed through the run API and verified.
	hooks := todolifecycle.RunHooks{PR: &todolifecycle.PRHooks{
		URL: snapshot.PR.URL, Number: p.number, Target: *target, Write: !readOnly, WorkDir: spec.Setup.Cwd, Events: action.Step.Events,
	}}
	if spec.Workflow != nil {
		hooks.Commits = spec.Workflow.Commits
	}
	// The sandbox commits with the hooks it rebuilds from hooks; Captain still requires the run
	// it dispatches to carry gavel's commit hooks, as a hosted todo step's does.
	input.Hooks = commitpkg.AgentHooks(commitpkg.AgentHooksOptions{Commits: hooks.Commits})
	input.CallerOwnsCommits = len(input.Hooks) > 0
	s.startPRLifecycle(w, r, input, func(ctx context.Context, in promptrun.Input) (promptrun.Result, error) {
		return remote.RunPR(ctx, runner, todolifecycle.RemoteRun{Input: in, Hooks: hooks}, snapshot.Metadata.BaseSHA)
	})
}

func hostedActionSpec(dir string, cfg verify.GavelConfig, engine *lifecycle.Engine, snapshot prlifecycle.Snapshot, action prlifecycle.Action, runs []lifecycle.StepRun) (api.ResolvedSpec, error) {
	options, err := snapshot.PromptOptions(engine, cfg, action, runs)
	if err != nil {
		return api.ResolvedSpec{}, err
	}
	options.Dir, options.RepositoryRoot = "/workspace", dir
	layers, err := prfix.Layers(options)
	if err != nil {
		return api.ResolvedSpec{}, err
	}
	if err := todolifecycle.HostedOpenRouter(layers); err != nil {
		return api.ResolvedSpec{}, err
	}
	if action.Step.Prompt == "pr.review" {
		layers = append(layers, api.RequestSpecLayer("hosted PR review", api.Spec{Permissions: api.Permissions{Access: api.AccessReadOnly}}))
	}
	resolved, err := api.ResolveSpecLayers(api.ResolveSpecOptions{Layers: layers, RequireModel: true})
	if err != nil {
		return resolved, err
	}
	resolved.Spec.Sandbox = &api.SandboxRef{Mode: api.SandboxSubstrate}
	return resolved, action.SetOutputSchema(&resolved.Spec)
}

// Pin the first repository-declared candidate the caller has a key for. A run must not
// silently fall back to another model after the user has confirmed its preview.
func (s *Server) lifecycleModel(ctx context.Context, input *promptrun.Input) string {
	if !s.hasAgentSandbox() {
		return "No sandbox is configured for hosted actions."
	}
	d := s.agentRuns.Dispatcher
	keys := map[string]*modelkeys.Summary{}
	warning := "No active key for the configured models. Add a personal key in your profile or ask an admin to configure an organization key."
	var incompatible error
	for _, candidate := range input.Resolved.Spec.Candidates() {
		model, err := api.ResolveModel(candidate)
		if err != nil {
			continue
		}
		if d.CredentialURI != nil {
			provider := model.Provider.Name
			// OpenRouter uses Captain's Claude transport but its own credential.
			if strings.HasPrefix(candidate.Name, modelkeys.OpenRouterModelPrefix) {
				provider = "openrouter"
			}
			key, checked := keys[provider]
			if !checked {
				key, err = d.Keys.RunKey(ctx, s.orgID(), tenant.FromContext(ctx).UserID, provider)
				if err != nil {
					return "Could not check model keys. Try again."
				}
				keys[provider] = key
			}
			if key == nil {
				continue
			}
			if _, ok := modelkeys.KindOf(*key); !ok {
				if key.Personal {
					return "Your personal model key type is no longer supported. Replace it in your profile."
				}
				warning = "The organization's model key type is no longer supported. Add a personal key in your profile or ask an admin to replace the organization key."
				continue
			}
		}
		// Some agents require a native sandbox to enforce read-only review.
		// Don't offer them on Substrate or relax the review's permissions.
		trial := *input
		trial.Resolved.Spec.Model = model
		trial.Config.Model, trial.Config.NoCache = model, model.NoCache
		if _, err := promptrun.Preflight(trial); err != nil {
			incompatible = err
			continue
		}
		*input = trial
		return s.lifecycleRunWarning(ctx, input.Resolved.Spec.Model)
	}
	if incompatible != nil {
		return "No compatible hosted model for this action. " + incompatible.Error()
	}
	return warning
}

func (s *Server) lifecycleRunWarning(ctx context.Context, model api.Model) string {
	d := s.agentRuns.Dispatcher
	if d.Templates != nil && d.Admission != nil {
		template, _, err := d.Templates.Current(ctx, s.orgID())
		if err != nil {
			return "Could not check the organization's sandbox size."
		}
		demand := sandbox.Demand{Size: template.Size, ModelCalls: true, Models: []string{model.Name, model.ID}}
		if err := d.Admission.Check(ctx, s.orgID(), demand); err != nil {
			if errors.Is(err, sandbox.ErrBudgetUsedUp) {
				return err.Error()
			}
			return "Could not check the organization's run budgets."
		}
	}
	return ""
}

// Use the same GitHub response for the PR, comments, head checks and deduplicated
// uploads. A failed or stale run lookup must not offer a fix for a different head.
func (d prDetail) lifecycleSnapshot() (prlifecycle.Snapshot, error) {
	pr := d.PR
	snapshot := prlifecycle.Snapshot{
		PR: git.PullRequest{Number: pr.Number, URL: pr.URL, State: git.PullRequestState(strings.ToLower(pr.State)),
			Head: pr.HeadRefName, Base: pr.BaseRefName, HeadSHA: pr.HeadRefOID, Title: pr.Title, Body: pr.Body, Author: pr.Author.Login},
		Metadata: git.PullRequestMetadata{BaseSHA: pr.BaseRefOID, Draft: pr.IsDraft, Mergeability: strings.ToLower(pr.Mergeable)},
	}
	if pr.IsConflicting() {
		snapshot.Metadata.Mergeability = "conflicts"
	}
	for _, comment := range pr.Comments {
		snapshot.Activity = append(snapshot.Activity, git.PullRequestActivity{
			Kind: git.PullRequestComment, ID: fmt.Sprintf("%s:%x", comment.URL, sha256.Sum256([]byte(comment.Body))),
			URL: comment.URL, CreatedAt: comment.CreatedAt, Author: comment.Author, Body: comment.Body, Mentions: git.ActivityMentions(comment.Body),
		})
	}
	seen := map[int64]bool{}
	for _, summary := range d.GavelResults {
		run := d.Runs[summary.RunID]
		// A run whose current attempt passed has no failures left, whatever an earlier
		// attempt's artifact says.
		if summary.Outdated || summary.Error != "" || seen[summary.ArtifactID] || run == nil || run.Stale != "" || run.HeadSHA != pr.HeadRefOID || strings.EqualFold(run.Conclusion, "success") {
			continue
		}
		seen[summary.ArtifactID] = true
		var at time.Time
		if summary.FinishedAt != nil {
			at = *summary.FinishedAt
		}
		failures, err := lifecycleFailures(summary, run.HeadSHA, at)
		if err != nil {
			return snapshot, err
		}
		snapshot.Failures = append(snapshot.Failures, failures...)
	}
	return snapshot, nil
}
