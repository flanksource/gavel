package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/run"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
	"github.com/flanksource/gavel/todos/types"
	"github.com/flanksource/gavel/utils"
	"github.com/google/uuid"
)

type todoSource struct {
	Dir string
	// Hosted is the organization's repository the todos live in; nil outside hosted mode.
	Hosted *HostedWorkspace
}

func (s *Server) handleTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		s.handleTodosList(w, r)
	case http.MethodPost:
		s.handleTodoCreate(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleTodoItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		s.handleTodoGet(w, r)
	case http.MethodPatch:
		s.handleTodoPatch(w, r)
	case http.MethodDelete:
		s.handleTodoDelete(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleTodosList(w http.ResponseWriter, r *http.Request) {
	source := todoSourceFromRequest(r)
	if source.Dir == "" && r.URL.Query().Has("exclude") {
		s.handleOrgTodosList(w, r)
		return
	}
	provider, source, err := s.todoReadProviderContext(r.Context(), source)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	filters, err := todoFiltersFromRequest(r)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	items, err := provider.List(r.Context(), filters)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	resp := todoListResponse{
		Dir:    source.Dir,
		Counts: summarizeTodos(items),
		Items:  make([]todoSummary, 0, len(items)),
	}
	stats := s.todoDiffStats(r.Context(), provider, source)
	for _, item := range items {
		sum := summarizeTodo(item, false)
		sum.Diff = diffStatFor(stats, item.ID)
		resp.Items = append(resp.Items, sum)
	}
	json.NewEncoder(w).Encode(resp) //nolint:errcheck
}

func (s *Server) handleTodoGet(w http.ResponseWriter, r *http.Request) {
	ref := strings.TrimSpace(r.URL.Query().Get("ref"))
	if ref == "" {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("ref is required"))
		return
	}
	requestedSource := todoSourceFromRequest(r)
	provider, source, todo, lookupSessionID, err := s.resolveTodoGetReference(r.Context(), requestedSource, ref)
	if err != nil {
		writeTodoError(w, http.StatusNotFound, err)
		return
	}
	// The detail view's step strip and run picker read the lifecycle from here:
	// a todo whose lifecycle cannot be evaluated is a misconfigured workspace,
	// reported rather than rendered without its steps.
	sum, err := todoDetail(r.Context(), provider, source.Dir, todo)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, fmt.Errorf("evaluate lifecycle for %s: %w", ref, err))
		return
	}
	sum.LookupSessionID = lookupSessionID
	sum.Diff = diffStatFor(s.todoDiffStats(r.Context(), provider, source), todo.ID)
	json.NewEncoder(w).Encode(sum) //nolint:errcheck
}

// resolveTodoGetReference extends the ordinary global issue lookup with an
// exact UUID-only session fallback. Issue UUIDs and UUID-shaped aliases remain
// authoritative; only a genuine issue miss is allowed to resolve through
// Captain's prompt-run links. The canonical issue is then re-read through its
// owning workspace provider so all detail fields retain their normal boundary.
func (s *Server) resolveTodoGetReference(
	ctx context.Context,
	requested todoSource,
	ref string,
) (todos.Provider, todoSource, *types.TODO, string, error) {
	provider, source, todo, err := s.resolveTodoReference(ctx, requested, ref)
	if err == nil {
		return provider, source, todo, "", nil
	}
	if strings.TrimSpace(requested.Dir) != "" || !errors.Is(err, native.ErrNotFound) {
		return nil, todoSource{}, nil, "", err
	}
	if _, parseErr := uuid.Parse(strings.TrimSpace(ref)); parseErr != nil {
		return nil, todoSource{}, nil, "", err
	}

	global, globalErr := s.globalTodoProvider(ctx)
	if globalErr != nil {
		return nil, todoSource{}, nil, "", err
	}
	sessions, ok := global.(todos.GlobalSessionReferenceProvider)
	if !ok {
		return nil, todoSource{}, nil, "", err
	}
	sessionTodo, sessionID, sessionErr := sessions.GetGlobalBySession(ctx, ref)
	if sessionErr != nil {
		if errors.Is(sessionErr, native.ErrNotFound) {
			return nil, todoSource{}, nil, "", fmt.Errorf("%w: TODO or session UUID %q", native.ErrNotFound, ref)
		}
		return nil, todoSource{}, nil, "", sessionErr
	}
	ownerDir := strings.TrimSpace(sessionTodo.CWD)
	if ownerDir == "" {
		return nil, todoSource{}, nil, "", fmt.Errorf("resolved session %q has no owning workspace path", ref)
	}
	provider, source, err = s.todoReadProviderContext(ctx, todoSource{Dir: ownerDir})
	if err != nil {
		return nil, todoSource{}, nil, "", err
	}
	todo, err = provider.Get(ctx, sessionTodo.ID)
	if err != nil {
		return nil, todoSource{}, nil, "", err
	}
	return provider, source, todo, sessionID, nil
}

// resolveTodoReference loads one issue and returns a provider scoped to its
// owning workspace. With an explicit dir the lookup is workspace-local. With
// no dir it first resolves a UUID/short UUID/imported alias globally, then
// reopens the provider for the authoritative CWD so later mutations and run
// lifecycle writes cannot accidentally target the server's default workspace.
func (s *Server) resolveTodoReference(ctx context.Context, requested todoSource, ref string) (todos.Provider, todoSource, *types.TODO, error) {
	return s.resolveTodoReferenceWith(ctx, s.todoReadProviderContext, requested, ref)
}

// resolveTodoReferenceWith is resolveTodoReference opening the owning workspace
// with open: a write passes todoProviderContext, which in hosted mode returns the
// organization's repository its runs execute in.
func (s *Server) resolveTodoReferenceWith(
	ctx context.Context,
	open func(context.Context, todoSource) (todos.Provider, todoSource, error),
	requested todoSource,
	ref string,
) (todos.Provider, todoSource, *types.TODO, error) {
	globalLookup := strings.TrimSpace(requested.Dir) == ""
	if !globalLookup {
		provider, source, err := open(ctx, requested)
		if err != nil {
			return nil, todoSource{}, nil, err
		}
		todo, err := provider.Get(ctx, ref)
		if err != nil {
			return nil, todoSource{}, nil, err
		}
		return provider, source, todo, nil
	}

	global, err := s.globalTodoProvider(ctx)
	if err != nil {
		return nil, todoSource{}, nil, err
	}
	todo, err := global.GetGlobal(ctx, ref)
	if err != nil {
		return nil, todoSource{}, nil, err
	}
	ownerDir := strings.TrimSpace(todo.CWD)
	if ownerDir == "" {
		return nil, todoSource{}, nil, fmt.Errorf("resolved TODO %q has no owning workspace path", ref)
	}
	provider, source, err := open(ctx, todoSource{Dir: ownerDir})
	if err != nil {
		return nil, todoSource{}, nil, err
	}
	// Re-read through the owning repository so the returned object and provider
	// share the same optimistic-version and workspace boundary.
	todo, err = provider.Get(ctx, todo.ID)
	if err != nil {
		return nil, todoSource{}, nil, err
	}
	return provider, source, todo, nil
}

// resolveTodoDir turns a request's dir param into an absolute workspace path,
// defaulting to the server's work dir when it is empty.
//
// The value arrives from a query parameter and every todo handler feeds it to
// something that reads the filesystem under it — .gavel.yaml, lifecycle
// overrides, prompt templates, run snapshots, `git show` — so it is not taken
// on trust. The dir has to resolve inside the server's work dir or inside a
// configured project root, which is exactly the set the dashboard can name;
// ResolveWithin re-expresses it relative to that root and rejects anything that
// escapes. A dir outside both is refused here rather than reaching the disk.
func (s *Server) resolveTodoDir(dir string) (string, error) {
	workDir := s.todoWorkDir()
	if dir = strings.TrimSpace(dir); dir == "" {
		return workDir, nil
	}
	resolved, workDirErr := utils.ResolveWithin(workDir, dir)
	if workDirErr == nil {
		return resolved, nil
	}
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("todo dir %q: %w", dir, workDirErr)
	}
	resolved, err := authorizeTodoDir(dir)
	if err != nil {
		return "", fmt.Errorf("todo dir %q is not inside %s or a configured project: %w", dir, workDir, err)
	}
	return resolved, nil
}

// authorizeTodoDir resolves an absolute workspace dir against the configured
// project catalog — the workspaces the dashboard is able to name — and returns
// it re-expressed under that project's root. It is a package-level seam for the
// same reason openTodoProvider is: package tests drive the handlers against
// temp workspaces that no projects.json knows about.
var authorizeTodoDir = func(dir string) (string, error) {
	// resolveTodoDir serves the host's own workspaces: the local organization's catalog.
	project, err := projectForDir(context.Background(), dir)
	if err != nil {
		return "", err
	}
	return utils.ResolveWithin(project.ResolvedDir(), dir)
}

func (s *Server) todoProviderContext(ctx context.Context, source todoSource) (todos.Provider, todoSource, error) {
	if s.workspaceData != nil && !s.hosted {
		return s.todoReadProviderContext(ctx, source)
	}
	if s.workspaces != nil {
		scope, err := tenant.FromContext(ctx)
		if err != nil {
			return nil, todoSource{}, err
		}
		workspace, err := s.workspaces.Resolve(ctx, s.orgID(), source.Dir)
		if err != nil {
			return nil, todoSource{}, err
		}
		provider, err := todoruntime.NewForOrg(ctx, s.orgDB, workspace.Options, scope)
		if err != nil {
			return nil, todoSource{}, err
		}
		return provider, todoSource{Dir: workspace.Options.RootPath, Hosted: &workspace}, nil
	}
	if s.hosted {
		return nil, todoSource{}, errNoHostedWorkspaces
	}
	// The resolved directory replaces the requested one outright: only a
	// directory resolveTodoDir confined is ever opened.
	resolved, err := s.resolveTodoDir(source.Dir)
	if err != nil {
		return nil, todoSource{}, err
	}
	provider, err := openTodoProvider(ctx, resolved)
	if err != nil {
		return nil, todoSource{}, err
	}
	return provider, todoSource{Dir: resolved}, nil
}

// todoRuns is the in-flight run registry the dashboard starts and stops runs
// through. It is the process-wide one rather than Server state because the CLI
// and the todos entity start runs through the same registry, and a run the
// dashboard cannot see is a run it cannot stop.
func todoRuns() *run.Registry { return run.Shared() }

// openTodoProvider is the single API/UI native runtime seam. It is a variable so
// package tests can inject an in-memory implementation without opening PostgreSQL.
var openTodoProvider = func(ctx context.Context, dir string) (todos.Provider, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	project, err := projectForDir(ctx, dir)
	if err != nil {
		return nil, err
	}
	return todoruntime.Open(ctx, project.WorkspaceOptions())
}

func (s *Server) todoReadProviderContext(ctx context.Context, source todoSource) (todos.Provider, todoSource, error) {
	if s.workspaceData != nil {
		if source.Dir == "" && !s.hosted {
			source.Dir = s.todoWorkDir()
		}
		provider, err := s.workspaceReadProvider(ctx, source.Dir)
		if err != nil {
			return nil, todoSource{}, err
		}
		return provider, todoSource{Dir: provider.Workspace().RootPath, Hosted: source.Hosted}, nil
	}
	return s.todoProviderContext(ctx, source)
}

var openGlobalTodoProvider = func(ctx context.Context) (todos.GlobalReferenceProvider, error) {
	return todoruntime.OpenGlobal(ctx)
}

// globalTodoProvider resolves todo references across the Server's workspaces: the
// organization's repositories in hosted mode, the host's projects otherwise.
func (s *Server) globalTodoProvider(ctx context.Context) (todos.GlobalReferenceProvider, error) {
	if s.workspaceData != nil {
		return todoruntime.NewGlobalForOrg(s.workspaceData.db, s.orgID())
	}
	if s.workspaces != nil {
		return todoruntime.NewGlobalForOrg(s.orgDB, s.orgID())
	}
	if s.hosted {
		return nil, errNoHostedWorkspaces
	}
	return openGlobalTodoProvider(ctx)
}

func (s *Server) todoWorkDir() string {
	if s != nil && s.ghOpts.WorkDir != "" {
		return s.ghOpts.WorkDir
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return "."
}

func todoSourceFromRequest(r *http.Request) todoSource {
	return todoSource{
		Dir: strings.TrimSpace(r.URL.Query().Get("dir")),
	}
}
