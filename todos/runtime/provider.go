// Package runtime provides the PostgreSQL-only TODO runtime.
//
// The package adapts the native repository to the shared TODO lifecycle
// interface used by CLI, API, and UI callers. It never falls back to filesystem
// providers; configured projects initialize their native workspace on first use.
package runtime

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/githubpush"
	"github.com/flanksource/gavel/todos/labels"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const mutationActor = "gavel"

// Provider adapts one existing native workspace to todos.Provider.
type Provider struct {
	readOnly    bool
	workDir     string
	db          *gorm.DB
	repository  *native.Repository
	captain     *captaindb.DB
	coordinator *native.LaunchCoordinator
	workspace   *native.Workspace
	preparedMu  sync.RWMutex
	prepared    map[uuid.UUID]map[uuid.UUID]struct{}
	// discoverPlanHooks runs Captain's plan.revision hook prompts on every plan
	// save. See planHooks.
	discoverPlanHooks bool
	// sandboxedRuns says the workspace's runs execute in sandboxes. See WorkspaceOptions.
	sandboxedRuns bool
	// ownership drives the heartbeats that prove this process is still running
	// the prompt runs it dispatched. See ownership.go.
	ownership runOwnership
	// labelsCache memoizes one resolver per workspace for the provider's
	// lifetime. See labelResolver — it is what keeps label rendering off the
	// per-row query path.
	labelsMu    sync.RWMutex
	labelsCache map[uuid.UUID]*labels.Resolver
	// phasesCache memoizes one workspace's per-phase run index for the
	// provider's lifetime. See phaseRuns — it is what keeps the four phase
	// columns off the per-row query path.
	phasesMu    sync.RWMutex
	phasesCache map[uuid.UUID]map[uuid.UUID]types.PhaseRuns
	listAliases map[uuid.UUID][]native.Alias
}

var _ todos.Provider = (*Provider)(nil)

// WorkspaceOptions identifies one project from the canonical Gavel project
// catalog. RootPath is required; the first repository is the primary durable
// repository identity.
type WorkspaceOptions struct {
	Name         string
	RootPath     string
	Repositories []string
	// SandboxedRuns says the workspace's runs execute in sandboxes: their plans arrive as
	// content, and nothing they name is read from this host's disk.
	SandboxedRuns bool
}

// Open opens the process-owned PostgreSQL pool and initializes the configured
// project's native workspace when it does not already exist. It acts for the
// local organization.
func Open(ctx context.Context, options WorkspaceOptions) (*Provider, error) {
	return OpenForOrg(ctx, options, tenant.Local())
}

// OpenForOrg is Open for scope's organization: the workspace and every todo the
// provider reads or writes belong to that organization.
func OpenForOrg(ctx context.Context, options WorkspaceOptions, scope tenant.Scope) (*Provider, error) {
	db, err := database.Require(ctx, "native TODO storage")
	if err != nil {
		return nil, err
	}
	provider, err := NewForOrg(ctx, db, options, scope)
	if err != nil {
		return nil, err
	}
	provider.discoverPlanHooks = true
	return provider, nil
}

// OpenGlobal opens the native repository without requiring a caller workspace.
// It is intentionally limited to global-reference resolution; once an issue is
// found its returned TODO carries the owning CWD and callers should open the
// workspace-scoped provider for subsequent list/write operations.
func OpenGlobal(ctx context.Context) (*Provider, error) {
	db, err := database.Require(ctx, "native TODO global reference resolution")
	if err != nil {
		return nil, err
	}
	if err := requireCurrentSchema(ctx, db); err != nil {
		return nil, err
	}
	provider, err := NewGlobal(db)
	if err != nil {
		return nil, err
	}
	provider.discoverPlanHooks = true
	return provider, nil
}

// NewGlobal constructs the workspace-less provider OpenGlobal returns over an
// already migrated GORM pool. It acts for the local organization.
func NewGlobal(db *gorm.DB) (*Provider, error) {
	return newGlobal(db, tenant.LocalOrgID)
}

// NewGlobalForOrg is NewGlobal for org's todos.
func NewGlobalForOrg(db *gorm.DB, org uuid.UUID) (*Provider, error) {
	return newGlobal(db, org)
}

// newGlobal constructs a workspace-less provider over org's todos.
func newGlobal(db *gorm.DB, org uuid.UUID) (*Provider, error) {
	repository, err := native.NewRepository(db)
	if err != nil {
		return nil, err
	}
	repository = repository.ForOrg(org)
	captain, err := captaindb.Use(db)
	if err != nil {
		return nil, err
	}
	coordinator, err := native.NewLaunchCoordinator(captain, repository)
	if err != nil {
		return nil, err
	}
	return &Provider{
		db: db, repository: repository, captain: captain, coordinator: coordinator,
		prepared: map[uuid.UUID]map[uuid.UUID]struct{}{},
	}, nil
}

// New constructs a workspace provider over a GORM pool the caller owns. It is
// what Open, the portable import/export and tests all construct through.
func New(ctx context.Context, db *gorm.DB, options WorkspaceOptions) (*Provider, error) {
	return NewForOrg(ctx, db, options, tenant.Local())
}

// NewForOrg is New for scope's organization.
func NewForOrg(ctx context.Context, db *gorm.DB, options WorkspaceOptions, scope tenant.Scope) (*Provider, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	options, err := normalizeWorkspaceOptions(options)
	if err != nil {
		return nil, err
	}
	global, err := newGlobal(db, scope.OrgID)
	if err != nil {
		return nil, err
	}
	// Todo commands open the database without migrating it — only `gavel serve`
	// applies migrations — so this is where a binary newer than its database is
	// caught, once and before anything is written, rather than as an obscure
	// failure at whichever read first touches a column that is not there yet.
	// It lives here rather than in Open so a caller holding its own pool cannot
	// construct a provider around it.
	if err := requireCurrentSchema(ctx, db); err != nil {
		return nil, err
	}
	workspace, err := initializeWorkspace(ctx, global.repository, options)
	if err != nil {
		return nil, err
	}
	provider := global.withWorkspace(workspace, options.RootPath)
	provider.sandboxedRuns = options.SandboxedRuns
	return provider, nil
}

// withWorkspace returns a provider scoped to an already resolved workspace,
// sharing p's pool, repository and coordinator. It issues no queries.
func (p *Provider) withWorkspace(workspace *native.Workspace, workDir string) *Provider {
	return &Provider{
		workDir: workDir, db: p.db, repository: p.repository,
		captain: p.captain, coordinator: p.coordinator, workspace: workspace,
		prepared: map[uuid.UUID]map[uuid.UUID]struct{}{}, discoverPlanHooks: p.discoverPlanHooks,
	}
}

func normalizeWorkspaceOptions(options WorkspaceOptions) (WorkspaceOptions, error) {
	options.Name = strings.TrimSpace(options.Name)
	if options.Name == "" {
		return WorkspaceOptions{}, fmt.Errorf("%w: project name is required", native.ErrInvalidInput)
	}
	rootPath := strings.TrimSpace(options.RootPath)
	if rootPath == "" {
		return WorkspaceOptions{}, fmt.Errorf("%w: project %q root path is required", native.ErrInvalidInput, options.Name)
	}
	absolute, err := filepath.Abs(rootPath)
	if err != nil {
		return WorkspaceOptions{}, fmt.Errorf("resolve project %q root path %q: %w", options.Name, rootPath, err)
	}
	options.RootPath = filepath.Clean(absolute)
	repositories := make([]string, 0, len(options.Repositories))
	seen := map[string]bool{}
	for _, repository := range options.Repositories {
		repository = strings.ToLower(strings.Trim(strings.TrimSpace(repository), "/"))
		repository = strings.TrimPrefix(repository, "github.com/")
		if repository == "" {
			continue
		}
		repository = "github.com/" + repository
		if !seen[repository] {
			repositories = append(repositories, repository)
			seen[repository] = true
		}
	}
	options.Repositories = repositories
	return options, nil
}

func initializeWorkspace(ctx context.Context, repository *native.Repository, options WorkspaceOptions) (*native.Workspace, error) {
	workspace, registeredPath, err := resolveWorkspace(ctx, repository, options)
	if err == nil {
		return reconcileWorkspace(ctx, repository, workspace, options, registeredPath)
	}
	if !errors.Is(err, native.ErrNotFound) {
		return nil, err
	}

	input := native.CreateWorkspaceInput{RootPath: options.RootPath, DisplayName: options.Name}
	if len(options.Repositories) > 0 {
		input.RepoKey = options.Repositories[0]
	}
	workspace, err = repository.CreateWorkspace(ctx, input)
	if err == nil {
		return workspace, nil
	}
	if !errors.Is(err, native.ErrWorkspaceConflict) {
		return nil, fmt.Errorf("initialize native TODO workspace for project %q: %w", options.Name, err)
	}
	workspace, registeredPath, resolveErr := resolveWorkspace(ctx, repository, options)
	if resolveErr != nil {
		return nil, fmt.Errorf("resolve concurrently initialized native TODO workspace for project %q after %v: %w", options.Name, err, resolveErr)
	}
	return reconcileWorkspace(ctx, repository, workspace, options, registeredPath)
}

// resolveWorkspace finds the workspace a project's options name, and reports
// whether options.RootPath is already one of that workspace's registered paths.
//
// The second answer is what keeps a move distinguishable from a revisit.
// GetWorkspaceByPath matches retained locations too, so opening a provider at a
// path the workspace has merely kept looks, to a caller comparing RootPath,
// exactly like opening one at a place the workspace has moved to.
//
// It resolves through a workspaceFinder so the same rules serve one project
// against the repository and many projects against a native.WorkspaceLookup
// snapshot.
func resolveWorkspace(ctx context.Context, finder workspaceFinder, options WorkspaceOptions) (*native.Workspace, bool, error) {
	var matched *native.Workspace
	registeredPath := false
	byPath, err := finder.GetWorkspaceByPath(ctx, options.RootPath)
	switch {
	case err == nil:
		matched = byPath
		registeredPath = true
	case !errors.Is(err, native.ErrNotFound):
		return nil, false, fmt.Errorf("resolve native TODO workspace by project %q path %q: %w", options.Name, options.RootPath, err)
	}
	for _, repoKey := range options.Repositories {
		byRepo, err := finder.GetWorkspaceByRepoKey(ctx, repoKey)
		switch {
		case err == nil:
			if matched != nil && matched.ID != byRepo.ID {
				return nil, false, fmt.Errorf(
					"%w: project %q path %q resolves to workspace %s while repository %q resolves to workspace %s",
					native.ErrWorkspaceConflict, options.Name, options.RootPath, matched.ID, repoKey, byRepo.ID,
				)
			}
			matched = byRepo
		case !errors.Is(err, native.ErrNotFound):
			return nil, false, fmt.Errorf("resolve native TODO workspace by project %q repository %q: %w", options.Name, repoKey, err)
		}
	}
	if matched == nil {
		return nil, false, fmt.Errorf("%w: native TODO workspace for configured project %q", native.ErrNotFound, options.Name)
	}
	return matched, registeredPath, nil
}

// reconcileWorkspace brings a resolved workspace in line with the project
// options, and repoints its primary root only when registeredPath is false —
// that is, only when the caller is somewhere the workspace does not already
// know about, which is what a move looks like.
//
// Opening a provider at a retained path must not repoint anything: the
// workspace has not moved, the caller is simply at an older location it still
// answers to. Promoting it there would make a deep link that has no workspace
// of its own — GlobalGet, which reports the owning primary CWD — start naming
// the stale checkout, and every later open at the retained path would keep it
// there.
func reconcileWorkspace(ctx context.Context, repository *native.Repository, workspace *native.Workspace, options WorkspaceOptions, registeredPath bool) (*native.Workspace, error) {
	update := native.UpdateWorkspaceInput{}
	if !registeredPath && workspace.RootPath != options.RootPath {
		update.RootPath = &options.RootPath
	}
	if workspace.DisplayName != options.Name {
		update.DisplayName = &options.Name
	}
	if len(options.Repositories) > 0 && workspace.RepoKey != options.Repositories[0] {
		update.RepoKey = &options.Repositories[0]
	}
	if update.RootPath == nil && update.DisplayName == nil && update.RepoKey == nil {
		return workspace, nil
	}
	updated, err := repository.UpdateWorkspace(ctx, workspace.ID, update)
	if err != nil {
		return nil, fmt.Errorf("reconcile native TODO workspace for project %q: %w", options.Name, err)
	}
	return updated, nil
}

// Repository returns the native Gavel repository used by this provider.
func (p *Provider) Repository() *native.Repository { return p.repository }

// Captain returns the Captain database handle sharing the provider's pool.
func (p *Provider) Captain() *captaindb.DB { return p.captain }

// Coordinator returns the cross-owner launch/plan coordinator. Lifecycle
// orchestration is intentionally implemented by the caller-facing cutover.
func (p *Provider) Coordinator() *native.LaunchCoordinator { return p.coordinator }

// Workspace returns a copy of the provider's resolved native workspace.
func (p *Provider) Workspace() *native.Workspace {
	if p == nil || p.workspace == nil {
		return nil
	}
	workspace := *p.workspace
	return &workspace
}

func (p *Provider) List(ctx context.Context, filters todos.DiscoveryFilters) (types.TODOS, error) {
	if !p.readOnly {
		if err := reconcileWorkspaceAnswers(ctx, map[uuid.UUID]*Provider{p.workspace.ID: p}); err != nil {
			return nil, err
		}
	}
	issues, err := p.repository.ListIssues(ctx, p.workspace.ID)
	if err != nil {
		return nil, err
	}
	listed, err := p.listIssues(ctx, filters, issues)
	if err != nil {
		return nil, err
	}
	return listed, p.addRunTotals(ctx, listed...)
}

func (p *Provider) listIssues(ctx context.Context, filters todos.DiscoveryFilters, issues []native.Issue) (types.TODOS, error) {
	// One query for the whole workspace's GitHub links, not one per issue.
	links := p.listAliases
	if links == nil {
		var err error
		links, err = p.repository.ListAliasesByKind(ctx, []uuid.UUID{p.workspace.ID}, githubpush.AliasKind)
		if err != nil {
			return nil, err
		}
	}
	result := make(types.TODOS, 0, len(issues))
	for index := range issues {
		todo, err := p.todoFromIssue(ctx, &issues[index], p.workDir, false)
		if err != nil {
			return nil, fmt.Errorf("decode native TODO %s: %w", issues[index].ID, err)
		}
		todo.ExternalIssue = externalIssueFrom(links[issues[index].ID])
		if filters.Matches(todo) {
			result = append(result, todo)
		}
	}
	result.Sort()
	return result, nil
}

// addRunTotals sets what the runs of each of the items came to, in one query. An
// item that never ran keeps none.
func (p *Provider) addRunTotals(ctx context.Context, items ...*types.TODO) error {
	ids := make([]uuid.UUID, len(items))
	for index, todo := range items {
		id, err := uuid.Parse(todo.ID)
		if err != nil {
			return fmt.Errorf("native TODO has invalid ID %q: %w", todo.ID, err)
		}
		ids[index] = id
	}
	totals, err := p.repository.ListRunTotals(ctx, ids)
	if err != nil {
		return err
	}
	for index, todo := range items {
		if total, ok := totals[ids[index]]; ok {
			todo.RunTotals = &total
		}
	}
	return nil
}

func (p *Provider) Get(ctx context.Context, ref string) (*types.TODO, error) {
	issue, err := p.repository.GetIssueByRef(ctx, p.workspace.ID, ref)
	if err != nil {
		return nil, err
	}
	if !p.readOnly {
		if issue, err = p.reconcileIssue(ctx, issue, p.workDir); err != nil {
			return nil, err
		}
	}
	todo, err := p.todoFromIssue(ctx, issue, p.workDir, true)
	if err != nil {
		return nil, err
	}
	aliases, err := p.repository.ListAliases(ctx, issue.ID)
	if err != nil {
		return nil, err
	}
	todo.ExternalIssue = externalIssueFrom(aliases)
	return todo, nil
}

// GlobalGet resolves a UUID, short UUID, or legacy alias without a caller
// workspace and returns both the issue and its owning workspace CWD. It is used
// for compatibility deep links before a workspace-specific provider exists.
//
// It never reconciles answers given outside gavel: a global provider has no
// workspace to settle a run in, and every caller re-reads the issue through its
// owning workspace's Get, which does.
func (p *Provider) GlobalGet(ctx context.Context, ref string) (*types.TODO, string, error) {
	issue, err := p.repository.GetIssueByGlobalRef(ctx, ref)
	if err != nil {
		return nil, "", err
	}
	workspace, err := p.repository.GetWorkspace(ctx, issue.WorkspaceID)
	if err != nil {
		return nil, "", err
	}
	cwd := workspace.RootPath
	todo, err := p.todoFromIssue(ctx, issue, cwd, true)
	if err != nil {
		return nil, "", err
	}
	return todo, cwd, nil
}

// GetGlobal implements todos.GlobalReferenceProvider. The returned TODO carries
// its owning workspace CWD, so callers can immediately adopt the canonical
// workspace without a list/sync fan-out.
func (p *Provider) GetGlobal(ctx context.Context, ref string) (*types.TODO, error) {
	todo, _, err := p.GlobalGet(ctx, ref)
	return todo, err
}

// GetGlobalBySession implements todos.GlobalSessionReferenceProvider. Session
// ownership is resolved through Gavel's durable prompt-run links, then decoded
// through the owning workspace exactly like an ordinary global issue lookup.
func (p *Provider) GetGlobalBySession(ctx context.Context, ref string) (*types.TODO, string, error) {
	issue, sessionID, err := p.repository.GetIssueBySessionRef(ctx, ref)
	if err != nil {
		return nil, "", err
	}
	workspace, err := p.repository.GetWorkspace(ctx, issue.WorkspaceID)
	if err != nil {
		return nil, "", err
	}
	todo, err := p.todoFromIssue(ctx, issue, workspace.RootPath, true)
	if err != nil {
		return nil, "", err
	}
	return todo, sessionID, nil
}

func (p *Provider) Create(ctx context.Context, request todos.CreateRequest) (*types.TODO, error) {
	title := strings.TrimSpace(request.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	priority, err := toNativePriority(request.Priority)
	if err != nil {
		return nil, err
	}
	status, err := durableStatusForCreate(request.Status)
	if err != nil {
		return nil, err
	}
	body := strings.TrimSpace(request.Body)
	body, bodyVerification, _ := todos.SplitVerificationFixture(body)
	verification := todos.CombineVerificationFixtures(request.Verification, bodyVerification)
	if _, err := parseIssueContent(title, body, verification, p.workDir, types.TODOFrontmatter{}); err != nil {
		return nil, fmt.Errorf("%w: %w", native.ErrInvalidInput, err)
	}
	issueInput := native.CreateIssueInput{
		CreationKey:  request.CreationKey,
		CreationHash: request.CreationHash,
		ID:           uuid.New(),
		WorkspaceID:  p.workspace.ID,
		Title:        title,
		Body:         body,
		Verification: verification,
		PR:           request.PR,
		Labels:       request.Labels,
		Priority:     priority,
		Status:       status,
		Actor:        mutationActor,
		Visibility:   native.Visibility(request.Visibility),
	}
	if err := p.applyLineage(ctx, request, &issueInput); err != nil {
		return nil, err
	}
	var issue *native.Issue
	if request.Plan == nil {
		created, createErr := p.coordinator.CreateIssueWithSession(ctx, native.CreateIssueSessionInput{
			Issue: issueInput, RootSession: p.todoRootSessionInput(issueInput),
		})
		if createErr != nil {
			err = createErr
		} else {
			issue = created.Issue
		}
	} else {
		issue, err = p.createIssueWithPlan(ctx, issueInput, *request.Plan)
	}
	if err != nil {
		return nil, err
	}
	return p.todoFromIssue(ctx, issue, p.workDir, true)
}
