package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/comments/agents"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/agent"
	"github.com/flanksource/gavel/tenant"
	todolifecycle "github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
)

// Only the initiating member may inspect or stop the sandbox. The thread's
// sessionId is display metadata, not proof of ownership.
func (s *Server) commentRunID(ctx context.Context, session uuid.UUID) (uuid.UUID, error) {
	scope := tenant.Current(ctx)
	if !s.hosted || scope.UserID == nil || scope.OrgID != s.orgID() || s.orgDB == nil {
		return uuid.Nil, nil
	}
	var row struct{ ID uuid.UUID }
	err := s.orgDB.WithContext(ctx).Raw(`SELECT run.id FROM captain_prompt_runs run
		LEFT JOIN sandbox_runs job ON job.id = run.id
		WHERE run.origin = 'gavel.comment' AND run.session_id = ?
		AND run.metadata->>'initiator' = ?
		AND COALESCE(run.metadata->>'orgId', job.org_id::text) = ?`, session, scope.UserID.String(), scope.OrgID.String()).Scan(&row).Error
	return row.ID, err
}

func (CommentAccess) CanInspectRun(ctx context.Context, c comments.Comment) (bool, error) {
	s := entityServer(ctx)
	if s == nil || !s.hosted {
		return false, nil
	}
	var content struct {
		Run agents.AgentRun `json:"agentRun"`
	}
	if json.Unmarshal(c.Content, &content) != nil {
		return false, nil
	}
	session, err := uuid.Parse(content.Run.SessionID)
	if err != nil {
		return false, nil
	}
	id, err := s.commentRunID(ctx, session)
	return id != uuid.Nil, err
}

func (s *Server) stopCommentRun(w http.ResponseWriter, r *http.Request) {
	session, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	id, err := s.commentRunID(r.Context(), session)
	if err != nil || id == uuid.Nil {
		writeTodoError(w, http.StatusNotFound, errors.New("no active comment run for this user"))
		return
	}
	if err := s.cancelCommentRun(withEntityServer(r.Context(), s), id); err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) cancelCommentRun(ctx context.Context, id uuid.UUID) error {
	db, err := captaindb.Use(s.orgDB)
	if err != nil {
		return err
	}
	run, err := agent.RequestStop(ctx, db, id)
	if err != nil || run == nil {
		return err
	}
	service, err := OpenComments(ctx)
	if err != nil {
		return err
	}
	comment, _ := run.Metadata["commentId"].(string)
	actor, _ := run.Metadata["agentId"].(string)
	message := "The sandbox run stopped before it finished."
	if run.State == captaindb.PromptRunStateSucceeded {
		message = ""
	}
	return agents.FinishHostedRun(ctx, service, comment, run.SessionID.String(), actor, message)
}

var errHostedConfig = errors.New("the repository's Gavel configuration is invalid")

// hostedConfig is the configuration in workspace's checkout, or sandbox.ErrCheckoutMoved once that is
// at another commit.
func (s *Server) hostedConfig(ctx context.Context, workspace HostedWorkspace) (verify.GavelConfig, error) {
	release, err := s.workspaces.Sources.HoldCheckout(ctx, workspace.Repo, workspace.SHA)
	if err != nil {
		return verify.GavelConfig{}, err
	}
	defer release()
	cfg, err := verify.LoadRepositoryGavelConfig(workspace.Options.RootPath)
	if err != nil {
		return cfg, fmt.Errorf("%w: %w", errHostedConfig, err)
	}
	return cfg, nil
}

// A model choice overrides the repository default but not its budget. A comment can't supply a
// prompt path, setup commands, session, tools or a publication destination.
func (s *Server) prepareCommentRun(ctx context.Context, c comments.Comment, prompt api.Prompt, tools []api.ToolDefinition, model string) (*agent.Runner, promptrun.Input, error) {
	var in promptrun.Input
	scope := tenant.Current(ctx)
	if scope.UserID == nil || scope.OrgID != s.orgID() || c.TenantID != scope.OrgID.String() {
		return nil, in, comments.ErrForbidden
	}
	if model != "" {
		if err := s.checkHostedModel(ctx, model); err != nil {
			return nil, in, fmt.Errorf("%w: %v", comments.ErrInvalid, err)
		}
	}
	p, err := commentProject(ctx, c.Target.ScopeURI)
	if err != nil {
		return nil, in, err
	}
	workspace, err := s.workspaces.Resolve(ctx, scope.OrgID, p.Dir)
	if err != nil {
		return nil, in, errors.New("cannot read the project's default branch")
	}
	runner, err := s.substrateRunner(ctx, workspace)
	if err != nil {
		return nil, in, err
	}
	cfg, err := s.hostedConfig(ctx, workspace)
	if errors.Is(err, sandbox.ErrCheckoutMoved) {
		return nil, in, fmt.Errorf("%w: checkout changed, refresh the preview", comments.ErrConflict)
	}
	if errors.Is(err, errHostedConfig) {
		return nil, in, errors.New("check the repository's Gavel configuration")
	}
	if err != nil {
		return nil, in, err
	}
	runtime := cfg.AI
	key := strings.TrimPrefix(c.Target.URI, c.Target.ScopeURI+"/")
	key = strings.TrimPrefix(key, "files/")
	resolved, err := verify.ResolveCommentAgent([]verify.CommentAgentLayer{{Label: "repository", Agents: cfg.Comments.Agents}}, key)
	if err != nil {
		return nil, in, err
	}
	if rule := resolved.Agent; resolved.Found {
		if rule.Edits == verify.CommentEditsPropose || rule.PromptOrDefault() != verify.DefaultCommentAgentPrompt {
			return nil, in, comments.ErrUnsupported
		}
		if rule.Spec != nil {
			runtime = runtime.Merge(*rule.Spec)
		}
	}
	if model != "" {
		runtime.Model = api.Model{Name: model}
	} else if runtime.Name == "" && runtime.ID == "" {
		runtime.Model = api.Model{Name: "claude"}
	}
	runtime.Mode = api.ModeAgent
	spec := api.Spec{Prompt: prompt, Model: runtime.Model, Budget: runtime.Budget, Permissions: api.Permissions{Access: api.AccessReadOnly}, Sandbox: &api.SandboxRef{Mode: api.SandboxSubstrate}}
	spec.SetCwd("/workspace")
	layers := []api.SpecLayer{api.RequestSpecLayer("hosted comment", spec)}
	if err := todolifecycle.HostedOpenRouter(layers); err != nil {
		return nil, in, err
	}
	in.Resolved, err = api.ResolveSpecLayers(api.ResolveSpecOptions{Layers: layers, RequireModel: true})
	if err != nil {
		return nil, in, err
	}
	in.Timeout = 45 * time.Minute
	in.Config = captainai.Config{Budget: spec.Budget, Tools: tools, SandboxSelection: &api.SandboxConfig{Kind: api.SandboxSubstrate, Name: "gavel-hosted"}}
	if warning := s.lifecycleModel(ctx, &in); warning != "" {
		return nil, in, fmt.Errorf("%w: %s", comments.ErrInvalid, warning)
	}
	db, err := captaindb.Use(s.orgDB)
	if err != nil {
		return nil, in, err
	}
	const origin = "gavel.comment"
	in.Record = &promptrun.Recording{DB: db, Origin: origin, PromptRunID: uuid.New(), SpecProfile: verify.DefaultCommentAgentPrompt,
		Placement: promptrun.Placement{Sessions: []captaindb.CreateSessionInput{{ID: uuid.New(), Source: "gavel", Project: workspace.Repo.Name, Title: "Comment " + c.ID}}},
		Metadata:  map[string]any{"initiator": scope.UserID.String(), "orgId": scope.OrgID.String(), "commentId": c.ID, "headSHA": workspace.SHA}}
	return runner, in, nil
}
