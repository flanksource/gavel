package ui

import (
	"context"
	"errors"
	"net/http"
	"time"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/sandbox/agent"
	"github.com/flanksource/gavel/tenant"
	todolifecycle "github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
)

// Only the initiating member may inspect or stop the sandbox. The thread's
// sessionId is display metadata, not proof of ownership.
func (s *Server) commentRunID(ctx context.Context, session uuid.UUID) (uuid.UUID, error) {
	scope := tenant.FromContext(ctx)
	if !s.hosted || scope.UserID == nil || scope.OrgID != s.orgID() || s.orgDB == nil {
		return uuid.Nil, nil
	}
	var row struct{ ID uuid.UUID }
	err := s.orgDB.WithContext(ctx).Raw(`SELECT run.id FROM captain_prompt_runs run
		JOIN sandbox_runs job ON job.id = run.id
		WHERE run.origin = 'gavel.comment' AND run.session_id = ?
		AND job.org_id = ? AND job.user_id = ?`, session, scope.OrgID, *scope.UserID).Scan(&row).Error
	return row.ID, err
}

func (s *Server) stopCommentRun(w http.ResponseWriter, r *http.Request) {
	session, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	id, err := s.commentRunID(r.Context(), session)
	if err != nil || id == uuid.Nil || !agent.Stop(r.Context(), id) {
		writeTodoError(w, http.StatusNotFound, errors.New("No active comment run for this user."))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Resolve only the repository's model and budget. A comment can't supply a
// prompt path, setup commands, session, tools or a publication destination.
func (s *Server) prepareCommentRun(ctx context.Context, c comments.Comment, prompt api.Prompt, tools []api.ToolDefinition) (*agent.Runner, promptrun.Input, error) {
	var in promptrun.Input
	scope := tenant.FromContext(ctx)
	if scope.UserID == nil || scope.OrgID != s.orgID() || c.TenantID != scope.OrgID.String() {
		return nil, in, comments.ErrForbidden
	}
	p, err := commentProject(ctx, c.Target.ScopeURI)
	if err != nil {
		return nil, in, err
	}
	workspace, err := s.workspaces.Resolve(ctx, scope.OrgID, p.Dir)
	if err != nil {
		return nil, in, errors.New("Cannot read the project's default branch.")
	}
	runner, err := s.substrateRunner(ctx, workspace)
	if err != nil {
		return nil, in, err
	}
	release, err := s.workspaces.Sources.HoldCheckout(ctx, workspace.Repo, workspace.SHA)
	if err != nil {
		return nil, in, err
	}
	cfg, err := verify.LoadRepositoryGavelConfig(workspace.Options.RootPath)
	release()
	if err != nil {
		return nil, in, errors.New("Check the repository's Gavel configuration.")
	}
	runtime := cfg.AI
	if rule := cfg.Comments.Agents.Default; rule != nil {
		if rule.Edits == verify.CommentEditsPropose || rule.PromptOrDefault() != verify.DefaultCommentAgentPrompt {
			return nil, in, comments.ErrUnsupported
		}
		if rule.Spec != nil {
			runtime = runtime.Merge(*rule.Spec)
		}
	}
	if runtime.Name == "" && runtime.ID == "" {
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
		return nil, in, errors.New(warning)
	}
	db, err := captaindb.Use(s.orgDB)
	if err != nil {
		return nil, in, err
	}
	const origin = "gavel.comment"
	in.Record = &promptrun.Recording{DB: db, Origin: origin, PromptRunID: uuid.New(), SpecProfile: verify.DefaultCommentAgentPrompt,
		Placement: promptrun.Placement{Sessions: []captaindb.CreateSessionInput{{ID: uuid.New(), Source: "gavel", Project: workspace.Repo.Name, Title: "Comment " + c.ID}}},
		Metadata:  map[string]any{"initiator": scope.UserID.String(), "commentId": c.ID, "headSHA": workspace.SHA}}
	return runner, in, nil
}
