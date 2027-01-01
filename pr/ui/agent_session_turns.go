package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/comments/agents"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/projects"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/agent"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
)

const (
	// agentSessionOrigin marks the prompt runs of agent sessions.
	agentSessionOrigin = "gavel.agent-session"
	agentSessionStep   = "agent-session"
	agentTurnMaxBytes  = 1 << 20
	agentTurnTimeout   = 45 * time.Minute
)

// agentTurn is the body of a turn request.
type agentTurn struct {
	SessionID  string  `json:"sessionId"`
	Model      string  `json:"model"`
	System     string  `json:"system"`
	Prompt     string  `json:"prompt"`
	MaxCostUSD float64 `json:"maxCostUsd"`
	// MCPToken is the user's token for the app's MCP server. It stays in this process.
	MCPToken string `json:"mcpToken"`
}

// agentUnavailable answers a failure of gavel's own, whose cause only the log tells.
func agentUnavailable(what string, err error) *authFailure {
	logger.Errorf("agent session: %s: %v", what, err)
	return &authFailure{http.StatusServiceUnavailable, "unavailable", "Gavel could not " + what + ". Try again."}
}

func invalidRequest(message string) *authFailure {
	return &authFailure{http.StatusBadRequest, "invalid_request", message}
}

// decodeAgentBody reads one JSON value of at most limit bytes, without fields into lacks.
func decodeAgentBody(w http.ResponseWriter, r *http.Request, limit int64, into any) *authFailure {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(into)
	if err == nil {
		if _, err = decoder.Token(); errors.Is(err, io.EOF) {
			err = nil
		} else if err == nil {
			err = errors.New("the body holds more than one value")
		}
	}
	if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
		return &authFailure{http.StatusRequestEntityTooLarge, "request_too_large", fmt.Sprintf("the body is at most %d KiB", limit>>10)}
	}
	if err != nil {
		return invalidRequest("invalid body: " + err.Error())
	}
	return nil
}

func (t agentTurn) validate() *authFailure {
	switch {
	case strings.TrimSpace(t.Prompt) == "":
		return invalidRequest("prompt is required")
	case strings.ContainsFunc(t.MCPToken, func(r rune) bool { return r <= ' ' || r > '~' }):
		return invalidRequest("mcpToken is not a bearer token")
	case t.MaxCostUSD < 0 || math.IsInf(t.MaxCostUSD, 0) || math.IsNaN(t.MaxCostUSD):
		return invalidRequest("maxCostUsd can't be negative")
	case t.Model != "" && !strings.HasPrefix(t.Model, "claude-"):
		return invalidRequest("model must be a Claude model")
	}
	return nil
}

// agentAccess is the approved link a turn runs on, the page where its user manages it, and whether
// its MCP server may be on this machine.
type agentAccess struct {
	link          agentLink
	page          string
	allowLoopback bool
}

// handleAgentTurn runs one turn as the caller and streams it. Only AgentSessions, which signs the
// app's users in and reads their link, can reach it.
func (s *Server) handleAgentTurn(w http.ResponseWriter, r *http.Request) {
	access, ok := r.Context().Value(agentAccessKey{}).(agentAccess)
	scope := tenant.Current(r.Context())
	if !ok || !access.link.approved() || scope.UserID == nil || *scope.UserID != access.link.UserID || scope.OrgID != *access.link.OrgID ||
		scope.OrgID != s.orgID() || s.workspaces == nil || !s.hasAgentSandbox() {
		writeAuthFailure(w, authFailure{http.StatusNotFound, "not_found", "there is no such agent session route here"})
		return
	}
	turn := agentTurnRun{agentAccess: access, scope: scope}
	failure := decodeAgentBody(w, r, agentTurnMaxBytes, &turn.agentTurn)
	if failure == nil {
		failure = turn.validate()
	}
	if failure == nil {
		turn.credential, failure = turn.mcpCredential(r.Context(), agentLinks{DB: s.orgDB})
	}
	if failure == nil {
		failure = s.serveAgentTurn(w, r, turn)
	}
	if failure != nil {
		writeAuthFailure(w, *failure)
	}
}

// agentTurnRun is a turn on its way to a run.
type agentTurnRun struct {
	agentTurn
	agentAccess
	scope tenant.Scope
	// session is Captain's session the turn resumes; nil starts one.
	session    *uuid.UUID
	tools      *agentTools
	credential agentCredential
}

// errAgentLinkGone is a turn whose link was removed or changed before it started.
var errAgentLinkGone = errors.New("the app's link changed before its turn started")

// recheck reads the turn's link again. A link's turns are stopped once it is gone (see
// agentLinks.stopTurns), which misses one that wasn't admitted yet.
func (t agentTurnRun) recheck(ctx context.Context, links agentLinks) error {
	link, err := links.get(ctx, t.link.UserID, t.link.ClientID)
	if errors.Is(err, errNotLinked) || err == nil && !link.same(t.link) {
		return errAgentLinkGone
	}
	return err
}

// serveAgentTurn admits the turn's run and streams it until it ends. A failure means nothing was
// answered yet and no run was started.
func (s *Server) serveAgentTurn(w http.ResponseWriter, r *http.Request, turn agentTurnRun) *authFailure {
	ctx := r.Context()
	if failure := s.checkAgentTurn(ctx, &turn); failure != nil {
		return failure
	}
	runner, in, failure := s.prepareAgentTurn(ctx, &turn)
	if failure != nil {
		return failure
	}
	stream := &agentStream{w: w, toolName: turn.tools.bareName, failed: make(chan struct{})}
	in.OnEvent = func(_ int, event api.Event) { stream.observe(event) }
	opened, done := make(chan struct{}), make(chan struct{})
	run, err := agent.Start(ctx, s.context(), in, func(runCtx context.Context, input promptrun.Input) (promptrun.Result, error) {
		defer close(done)
		defer turn.tools.Close()
		<-opened
		if err := turn.recheck(runCtx, agentLinks{DB: s.orgDB}); err != nil {
			stream.finish(agentTurnFailure(runCtx, err, false))
			return promptrun.Result{}, err
		}
		var running atomic.Bool
		sandbox.WatchStart(&input, func() {
			running.Store(true)
			stream.progress("The sandbox is ready")
		})
		result, err := runner.Execute(runCtx, agent.Task{ID: input.Record.PromptRunID, Input: input, Spec: sandbox.RunSpec{Step: agentSessionStep, PersonalKey: true}})
		stream.finish(agentTurnFailure(runCtx, err, running.Load()))
		return result, err
	})
	if err != nil {
		turn.tools.Close()
		if errors.Is(err, captaindb.ErrPromptRunConflict) {
			return sessionBusy()
		}
		return agentUnavailable("start the agent", err)
	}
	stream.open()
	close(opened)
	keepAlive := time.NewTicker(agentStreamKeepAlive)
	defer keepAlive.Stop()
	for {
		select {
		case <-done:
			return nil
		case <-keepAlive.C:
			stream.keepAlive()
			continue
		case <-stream.failed:
		case <-ctx.Done():
		}
		// Stop waits until the run's environment is deleted.
		agent.Stop(context.WithoutCancel(ctx), run.ID)
		<-done
		return nil
	}
}

func sessionBusy() *authFailure {
	return &authFailure{http.StatusConflict, "session_busy", "this session's last turn is still running"}
}

// checkAgentTurn checks what the turn runs on that is the caller's own: their model key, and the
// session it resumes.
func (s *Server) checkAgentTurn(ctx context.Context, turn *agentTurnRun) *authFailure {
	key, err := modelkeys.Store{DB: s.orgDB}.PersonalInUse(ctx, *turn.scope.UserID, hostedAgentProvider)
	if err != nil {
		return agentUnavailable("check your model key", err)
	}
	if key == nil {
		return &authFailure{http.StatusConflict, "no_personal_key", "add your own Claude subscription or Anthropic API key to your Gavel profile first"}
	}
	if turn.SessionID == "" {
		return nil
	}
	var found []struct {
		SessionID uuid.UUID
		Busy      bool
	}
	if err := s.orgDB.WithContext(ctx).Raw(`SELECT run.session_id, run.finished_at IS NULL AS busy FROM captain_prompt_runs run
		JOIN captain_sessions session ON session.id = run.session_id
		WHERE run.origin = ? AND session.provider_session_id = ? AND run.metadata->>'initiator' = ? AND run.metadata->>'orgId' = ?
		AND run.metadata->>'clientId' = ? AND run.metadata->>'workspace' = ?
		AND (run.metadata->>'linkApprovedAt')::timestamptz = ? ORDER BY run.queued_at DESC LIMIT 1`,
		agentSessionOrigin, turn.SessionID, turn.scope.UserID.String(), turn.scope.OrgID.String(), turn.link.ClientID, *turn.link.Workspace, turn.link.ApprovedAt).Scan(&found).Error; err != nil {
		return agentUnavailable("find the session", err)
	}
	if len(found) == 0 {
		return &authFailure{http.StatusNotFound, "unknown_session", "you have no such session in this workspace"}
	}
	if found[0].Busy {
		return sessionBusy()
	}
	seeds, err := s.agentRuns.Transcripts.Seeds(turn.scope.OrgID, turn.SessionID)
	if err != nil {
		return agentUnavailable("read the session", err)
	}
	if len(seeds) == 0 {
		return &authFailure{http.StatusConflict, "session_expired", "this session's transcript is no longer kept; start a new one"}
	}
	turn.session = &found[0].SessionID
	return nil
}

// prepareAgentTurn resolves the turn's workspace and model, connects its tools and returns its run.
// The tools stay open only when it succeeds.
func (s *Server) prepareAgentTurn(ctx context.Context, turn *agentTurnRun) (*agent.Runner, promptrun.Input, *authFailure) {
	var in promptrun.Input
	workspace, err := s.workspaces.Resolve(ctx, turn.scope.OrgID, *turn.link.Workspace)
	if errors.Is(err, projects.ErrNotFound) || errors.Is(err, errHostedWorkspace) {
		return nil, in, &authFailure{http.StatusNotFound, "unknown_workspace", "the repository linked to this app is no longer in the organization; pick another in Gavel"}
	}
	if err != nil {
		return nil, in, agentUnavailable("read the workspace's default branch", err)
	}
	runner, err := s.substrateRunner(ctx, workspace)
	if err != nil {
		return nil, in, agentUnavailable("prepare a sandbox", err)
	}
	spec, failure := s.agentTurnSpec(ctx, *turn, workspace)
	if failure != nil {
		return nil, in, failure
	}
	if turn.tools, err = connectAgentTools(ctx, turn.link.MCPURL, turn.credential, turn.allowLoopback); err != nil {
		logger.Warnf("agent session: connect to the MCP server of client %q: %v", turn.link.ClientID, err)
		if turn.credential.signInNeeded() {
			return nil, in, turn.signInRequired()
		}
		message := "the app's tool server could not be reached or refused the token"
		if errors.Is(err, errAgentTools) {
			message = err.Error()
		}
		return nil, in, &authFailure{http.StatusBadGateway, "mcp_unavailable", message}
	}
	if in, failure = s.agentTurnInput(ctx, *turn, workspace, spec); failure != nil {
		turn.tools.Close()
		return nil, in, failure
	}
	return runner, in, nil
}

// agentTurnSpec is what the turn runs: read-only, on the model it asks for or the repository's
// default when that is Claude's, within the lower of its own and the repository's cost.
func (s *Server) agentTurnSpec(ctx context.Context, turn agentTurnRun, workspace HostedWorkspace) (api.Spec, *authFailure) {
	if turn.Model != "" {
		if err := s.checkHostedModel(ctx, turn.Model); err != nil {
			return api.Spec{}, &authFailure{http.StatusBadRequest, "model_unavailable", "that model is unavailable; choose another"}
		}
	}
	cfg, err := s.hostedConfig(ctx, workspace)
	if errors.Is(err, sandbox.ErrCheckoutMoved) {
		return api.Spec{}, &authFailure{http.StatusConflict, "workspace_changed", "the workspace changed just now; try again"}
	}
	var model api.Model
	if err == nil {
		model, err = agentTurnModel(turn.Model, cfg.AI.Model)
	}
	if errors.Is(err, errHostedConfig) {
		return api.Spec{}, &authFailure{http.StatusConflict, "invalid_configuration", "the workspace's .gavel.yaml is invalid"}
	}
	if err != nil {
		return api.Spec{}, agentUnavailable("read the workspace", err)
	}
	budget := cfg.AI.Budget
	if turn.MaxCostUSD > 0 && (budget.Cost == 0 || turn.MaxCostUSD < budget.Cost) {
		budget.Cost = turn.MaxCostUSD
	}
	spec := api.Spec{Prompt: api.Prompt{User: turn.Prompt, System: turn.System}, Model: model, Budget: budget,
		Permissions: api.Permissions{Access: api.AccessReadOnly}, Sandbox: &api.SandboxRef{Mode: api.SandboxSubstrate}}
	spec.SetCwd("/workspace")
	return spec, nil
}

// agentTurnModel is asked, else configured when it is Claude's, else Claude's default. Its fallbacks
// could call another provider, whose key the user hasn't given for this.
func agentTurnModel(asked string, configured api.Model) (api.Model, error) {
	if asked != "" {
		return api.Model{Name: asked, Mode: api.ModeAgent}, nil
	}
	claude := api.Model{Name: "claude", Mode: api.ModeAgent}
	if configured.Name == "" && configured.ID == "" {
		return claude, nil
	}
	model, err := configured.Expand()
	if err != nil {
		return model, fmt.Errorf("%w: %w", errHostedConfig, err)
	}
	model.Fallbacks, model.Mode = nil, api.ModeAgent
	resolved, err := api.ResolveModel(model)
	if err != nil || resolved.Provider == nil || resolved.Provider.Name != hostedAgentProvider || strings.Contains(model.Name, modelkeys.OpenRouterSelector) {
		return claude, nil
	}
	return model, nil
}

func (s *Server) agentTurnInput(ctx context.Context, turn agentTurnRun, workspace HostedWorkspace, spec api.Spec) (promptrun.Input, *authFailure) {
	var in promptrun.Input
	var err error
	in.Resolved, err = api.ResolveSpecLayers(api.ResolveSpecOptions{Layers: []api.SpecLayer{api.RequestSpecLayer("agent session", spec)}, RequireModel: true})
	if err != nil {
		return in, agentUnavailable("resolve the agent's settings", err)
	}
	in.Resolved.Spec.SessionID = turn.SessionID
	in.Timeout = agentTurnTimeout
	in.Config = captainai.Config{Budget: spec.Budget, Tools: turn.tools.definitions, SandboxSelection: &api.SandboxConfig{Kind: api.SandboxSubstrate, Name: "gavel-hosted"}}
	if warning := s.lifecycleModel(ctx, &in); warning != "" {
		return in, &authFailure{http.StatusConflict, "run_refused", warning}
	}
	db, err := captaindb.Use(s.orgDB)
	if err != nil {
		return in, agentUnavailable("record the agent's run", err)
	}
	placement := promptrun.Placement{Sessions: []captaindb.CreateSessionInput{{ID: uuid.New(), Source: "gavel", Project: workspace.Repo.Name, Title: "Agent session"}}}
	if turn.session != nil {
		placement = promptrun.Placement{SessionID: *turn.session}
	}
	in.Record = &promptrun.Recording{DB: db, Origin: agentSessionOrigin, PromptRunID: uuid.New(), SpecProfile: agentSessionStep, Placement: placement, Outcome: agentTurnOutcome,
		Metadata: map[string]any{"initiator": turn.scope.UserID.String(), "orgId": turn.scope.OrgID.String(), "clientId": turn.link.ClientID,
			"linkApprovedAt": turn.link.ApprovedAt.UTC().Format(time.RFC3339Nano), "workspace": *turn.link.Workspace, "headSHA": workspace.SHA}}
	return in, nil
}

// agentTurnOutcome ends a turn whose agent asked something: the user answers in the next turn, which
// a run left waiting would keep off the session.
func agentTurnOutcome(result promptrun.Result, runErr error, stopped bool) (promptrun.Outcome, error) {
	out, err := promptrun.DefaultOutcome(result, runErr, stopped)
	if out.State == captaindb.PromptRunStateWaiting {
		out.State, out.Phase = captaindb.PromptRunStateSucceeded, captaindb.PromptRunPhaseFinished
	}
	return out, err
}

// agentTurnFailure says why a run failed, for the user; the log has the rest.
func agentTurnFailure(ctx context.Context, err error, started bool) string {
	if errors.Is(err, sandbox.ErrNoPersonalKey) || errors.Is(err, sandbox.ErrNoModelKey) {
		return "The agent could not start: you no longer have a model key of your own in your Gavel profile."
	}
	if errors.Is(err, errAgentLinkGone) {
		return "The app is no longer linked to this workspace."
	}
	return agents.HostedFailure(ctx, err, "", started)
}
