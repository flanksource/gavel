// Hosted agents share the organization's sandbox and repository services.
package ui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/commitauthor"
	"github.com/flanksource/gavel/forge"
	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/agent"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/remote"
	"github.com/flanksource/gavel/todos/run"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AgentRuns supplies hosted prompts and sandbox jobs.
type AgentRuns struct {
	Dispatcher *sandbox.Dispatcher
	// Substrate is the substrate backend agent runs execute on through captain's substrate
	// sandbox, as its options spell it; nil refuses agent runs.
	Substrate map[string]any
	// Sources has the repositories' git directories, which a run starts from and its commits
	// come back to.
	Sources *sandbox.Sources
	// Transcripts keeps the transcripts agent runs send.
	Transcripts RunTranscripts
	// RunAPI is serve's run API, which answers what an agent run asks of its PR.
	RunAPI http.Handler
}

// SetAgentRuns configures the organization's sandbox before serving.
func (s *Server) SetAgentRuns(runs AgentRuns) {
	s.agentRuns = &runs
}

// requireTodoChangeable fails with native.ErrForbidden unless the request's user may change todo.
func requireTodoChangeable(ctx context.Context, todo *types.TODO) error {
	id, err := uuid.Parse(todo.ID)
	if err != nil {
		return fmt.Errorf("todo %q has no native ID: %w", todo.ID, err)
	}
	var createdBy *uuid.UUID
	if todo.CreatedBy != "" {
		creator, err := uuid.Parse(todo.CreatedBy)
		if err != nil {
			return fmt.Errorf("todo %s names creator %q, which isn't a user ID: %w", todo.ID, todo.CreatedBy, err)
		}
		createdBy = &creator
	}
	return native.RequireChangeable(ctx, id, createdBy)
}

var errAgentRunsNeedSubstrate = errors.New("agent runs need a substrate sandbox: start gavel serve with --sandbox substrate")

// attachRemote runs req in a sandbox when source is one of a hosted organization's repositories,
// and only for the todo's creator or an org admin. The run acts for the request's user, so its
// tool calls, answered on serve with its approvals, see and change only what that user may. A
// local source's run is left as it is.
func (s *Server) attachRemote(ctx context.Context, source todoSource, req *run.Request) error {
	if source.Hosted == nil {
		return nil
	}
	if err := requireTodoChangeable(ctx, req.Todo); err != nil {
		return err
	}
	if err := s.applyHostedModel(ctx, &req.Options); err != nil {
		return err
	}
	runner, err := s.remoteRunner(ctx, *source.Hosted, req.Todo)
	if err != nil {
		return err
	}
	req.Remote, req.PRs, req.Scope = runner, s.organizationPRs, tenant.FromContext(ctx)
	req.ModelDefault = s.tokenStepModel(req.Scope)
	return nil
}

// A caller can choose a catalog model and organization presets, not a mode or fallback chain.
func (s *Server) applyHostedModel(ctx context.Context, options *run.Options) error {
	model := options.Request.Model
	var chosen string
	switch {
	case model.Name != "" && !strings.HasPrefix(model.Name, "claude-") && !strings.HasPrefix(model.Name, modelkeys.OpenRouterSelector):
		chosen = "model " + model.Name
	case model.ID != "":
		chosen = "model " + model.ID
	case model.Provider != nil:
		chosen = "provider " + model.Provider.Name
	case model.Mode != "":
		chosen = "mode " + string(model.Mode)
	case len(model.Fallbacks) > 0:
		chosen = "fallback models"
	case options.RuntimeProfile != "":
		chosen = "a runtime profile"
	case model.Name != "":
		if err := s.checkHostedModel(ctx, model.Name); err != nil {
			return err
		}
		// Clear inherited model IDs and fallbacks so a pick cannot bill another provider.
		model.Mode = api.ModeAgent
		options.Request.Model = model.WithExplicit("/id", "/fallbacks")
		return nil
	default:
		return nil
	}
	return fmt.Errorf("a hosted run uses the repository's runtime for each step; this one asks for %s", chosen)
}

// organizationPRs is the client the Server's organization's PR at url is read and acted on
// through.
func (s *Server) organizationPRs(ctx context.Context, url string) (provider.Client, int, error) {
	return OrganizationPRs(s.ghOpts.TokenSource, s.cacheStore(), OrgConnections{DB: s.orgDB, Scope: tenant.Scope{OrgID: s.orgID()},
		Options: git.ClientOptions{Defensive: true}})(ctx, url)
}

// OrgConnections reaches an organization's pull requests that its git connections bring: those of
// the repositories of Scope's in DB, through clients options configures.
type OrgConnections struct {
	DB      *gorm.DB
	Scope   tenant.Scope
	Options git.ClientOptions
}

// OrganizationPRs reads an organization's PRs: a GitHub one with token, its GitHub App
// installation's token source, never the host's credentials, keeping GitHub's responses in
// responses, its own cache; an Azure DevOps or GitLab one through the git connection of the
// organization's repository that holds it.
func OrganizationPRs(token func() (string, error), responses *cache.Store, connections OrgConnections) func(ctx context.Context, url string) (provider.Client, int, error) {
	return func(ctx context.Context, url string) (provider.Client, int, error) {
		pr, err := forge.ParsePullRequestURL(url)
		if err != nil && !errors.Is(err, forge.ErrNotConnectionPullRequest) {
			return nil, 0, err
		}
		if err == nil {
			if connections.DB == nil {
				return nil, 0, fmt.Errorf("this organization has no git connections to read %s through", url)
			}
			held, err := forge.PullRequestRepo(ctx, connections.DB, connections.Scope, url, connections.Options)
			if err != nil {
				return nil, 0, err
			}
			return provider.NewConnectionClient(held.Remote, held.DefaultBranch), pr.Number, nil
		}
		if token == nil {
			return nil, 0, fmt.Errorf("this organization has no GitHub App installation to read %s with", url)
		}
		return provider.ResolveURL(provider.Options{Context: ctx, TokenSource: token, Cache: responses}, url)
	}
}

// remoteRunner runs todo's steps on substrate, from workspace's repository, as the request's user.
func (s *Server) remoteRunner(ctx context.Context, workspace HostedWorkspace, todo *types.TODO) (lifecycle.RemoteRunner, error) {
	id, err := uuid.Parse(todo.ID)
	if err != nil {
		return nil, fmt.Errorf("todo %q has no native ID to run under: %w", todo.ID, err)
	}
	runner, err := s.substrateRunner(ctx, workspace)
	if err != nil {
		return nil, err
	}
	return &remote.SubstrateRunner{TodoID: id, Runner: *runner}, nil
}

func (s *Server) hasAgentSandbox() bool {
	return s.agentRuns != nil && s.agentRuns.Substrate != nil && s.agentRuns.Dispatcher != nil && s.agentRuns.Sources != nil
}

func (s *Server) substrateRunner(ctx context.Context, workspace HostedWorkspace) (*agent.Runner, error) {
	if !s.hasAgentSandbox() {
		return nil, errAgentRunsNeedSubstrate
	}
	scope := tenant.FromContext(ctx)
	if scope.IsLocal() || scope.OrgID != s.orgID() || scope.OrgID != workspace.Repo.Org {
		return nil, native.ErrForbidden
	}
	author, err := s.runAuthor(ctx, scope)
	if err != nil {
		return nil, err
	}
	return &agent.Runner{
		Dispatcher: s.agentRuns.Dispatcher, Sources: s.agentRuns.Sources, Backend: s.agentRuns.Substrate,
		Scope: scope, Repo: workspace.Repo, SHA: workspace.SHA,
		Transcripts: s.agentRuns.Transcripts.Keep, Seeds: s.agentRuns.Transcripts.Seeds, RunAPI: s.agentRuns.RunAPI, Author: author,
	}, nil
}

// runAuthor is who the commits of a run scope's user starts are by, as their commit identity
// says; nil, making gavel the author, when the run has no user or no email of theirs is known.
func (s *Server) runAuthor(ctx context.Context, scope tenant.Scope) (*commitauthor.Author, error) {
	if scope.UserID == nil || s.orgDB == nil {
		return nil, nil
	}
	identity, err := commitauthor.Store{DB: s.orgDB}.Get(ctx, *scope.UserID)
	if err != nil {
		return nil, fmt.Errorf("find who the run's commits are by: %w", err)
	}
	if author, ok := identity.Author(); ok {
		return &author, nil
	}
	return nil, nil
}
