package ui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/clicky/cache/registry"
	"github.com/flanksource/gavel/git/gitstate"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/projects"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/native"
	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

const (
	defaultSessionLimit = 60
	maxSessionLimit     = 200
	// sessionSummaryScan is how many of the most recently active non-subagent
	// session rows are read: Captain and gavel admission rows interleave with
	// the agent sessions, so the scan is wider than the page.
	sessionSummaryScan = 400
	// sessionProjectConcurrency bounds how many projects' todo providers are read at once.
	sessionProjectConcurrency = 4
)

// sessionsResponse is GET /api/v1/sessions. Errors lists the projects whose git
// state or todo links could not be read; their sessions are still listed,
// without the parts that failed.
type sessionsResponse struct {
	Sessions []sessionRow          `json:"sessions"`
	Errors   []sessionProjectError `json:"errors"`
}

type sessionProjectError struct {
	Project string `json:"project"`
	Error   string `json:"error"`
}

// sessionLinkSource is the slice of a native todo provider the Sessions tab
// reads: Captain's sessions and runs, and the todo issues runs are linked to.
type sessionLinkSource interface {
	Captain() *captaindb.DB
	Repository() *native.Repository
	Workspace() *native.Workspace
}

type sessionProjectSources struct {
	project sessionProject
	links   sessionLinkSource
	err     error
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	limit, err := sessionLimit(r.URL.Query().Get("limit"))
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	tracker, ok := s.requestGitTracker(w)
	if !ok {
		return
	}
	project := strings.TrimSpace(r.URL.Query().Get("project"))
	if s.sessionCache != nil && !s.hosted {
		cursor, cursorErr := registry.ChangeCursor(r.Context(), s.sessionChanges)
		if cursorErr != nil {
			respondError(w, http.StatusInternalServerError, cursorErr.Error())
			return
		}
		w.Header().Set(registry.ChangeCursorHeader, cursor)
	}
	response, err := s.loadSessionPage(r.Context(), tracker, project, limit)
	switch {
	case errors.Is(err, errSessionStoreUnavailable):
		respondError(w, http.StatusServiceUnavailable, err.Error())
		return
	case err != nil:
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, response)
}

var errSessionStoreUnavailable = errors.New("captain session store unavailable: no configured project has a native todo provider")

// The feed cursor can change on every heartbeat. Git and workspace data
// stay valid across those updates and have their own invalidation signals.
func (s *Server) sessionSourceKey(ctx context.Context) string {
	var revision uint64
	if s.workspaceData != nil {
		revision = s.workspaceData.generation.Load()
	}
	scope := tenant.FromContext(ctx)
	return fmt.Sprintf("%s:%v:%s:%d", scope.OrgID, scope.UserID, scope.Role, revision)
}

type partialSources struct{ sources []sessionProjectSources }

func (e *partialSources) Error() string { return "some session projects could not be loaded" }

func (s *Server) loadSessionPage(ctx context.Context, tracker *gitstate.Tracker, project string, limit int) (sessionsResponse, error) {
	key := s.sessionSourceKey(ctx)
	load := func(ctx context.Context) ([]sessionProjectSources, error) {
		projects, err := visibleProjects(ctx, s)
		if err != nil {
			return nil, err
		}
		sources := s.loadSessionProjectSources(ctx, tracker, projects)
		if slices.ContainsFunc(sources, func(src sessionProjectSources) bool { return src.err != nil }) {
			return nil, &partialSources{sources}
		}
		return sources, nil
	}
	var sources []sessionProjectSources
	var err error
	if s.sessionCache == nil || s.hosted {
		sources, err = load(ctx)
	} else {
		sources, err = s.sessionSources.Get(ctx, key, load)
	}
	var partial *partialSources
	if errors.As(err, &partial) {
		sources = partial.sources
	} else if err != nil {
		return sessionsResponse{}, err
	}
	captain := sessionCaptain(sources)
	if captain == nil {
		return sessionsResponse{}, errSessionStoreUnavailable
	}
	overviews, err := s.sessionSummaries(ctx, captain)
	if err != nil {
		return sessionsResponse{}, err
	}
	runs, err := s.sessionRuns(ctx, key, overviews, sources, limit)
	if err != nil {
		return sessionsResponse{}, err
	}
	s.mu.RLock()
	prs := append([]github.PRListItem(nil), s.prs...)
	s.mu.RUnlock()

	response := sessionsResponse{Errors: []sessionProjectError{}}
	sessionProjects := make([]sessionProject, len(sources))
	for i, source := range sources {
		sessionProjects[i] = source.project
		if source.err != nil {
			response.Errors = append(response.Errors, sessionProjectError{Project: source.project.Project.Name, Error: source.err.Error()})
		}
	}
	rows := buildSessionRows(overviews, sessionProjects, runs, prs, project, limit)
	subagents, err := s.sessionSubagentCandidates(ctx, captain, rows)
	if err != nil {
		return sessionsResponse{}, err
	}
	response.Sessions = attachSubagentRows(rows, subagents, sessionProjects)
	return response, nil
}

// sessionSubagentCandidates reads every session active since the earliest
// listed session started: a subagent runs inside its parent's lifetime, so
// this window holds every subagent of a listed session.
func (s *Server) sessionSubagentCandidates(ctx context.Context, captain *captaindb.DB, rows []sessionRow) ([]captaindb.SessionListSummary, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	from := rows[0].LastActivityAt
	for _, row := range rows {
		start := row.LastActivityAt
		if row.StartedAt != nil {
			start = *row.StartedAt
		}
		if start.Before(from) {
			from = start
		}
	}
	var candidates []captaindb.SessionListSummary
	filter := captaindb.SessionListFilter{ExcludeInactiveEmpty: true, ActivityFrom: &from, Limit: sessionSummaryScan}
	if s.sessionCache != nil {
		before := s.sessionCache.WindowStart()
		recent, warm, err := s.sessionCache.Rows(ctx, func(row captaindb.SessionCacheRow) bool {
			return row.ParentRelation == captaindb.SessionParentRelationAgent && !row.Activity.Before(from)
		})
		if err != nil {
			return nil, err
		}
		if warm && before.Equal(s.sessionCache.WindowStart()) {
			for _, row := range recent {
				row.ActivityAt = row.Activity
				candidates = append(candidates, row.SessionListSummary)
			}
			if !from.Before(before) {
				return candidates, nil
			}
			filter.ActivityBefore = &before
		}
	}
	for {
		page, err := captain.ListSessionSummaries(ctx, filter)
		if err != nil {
			return nil, fmt.Errorf("subagents of listed sessions: %w", err)
		}
		candidates = append(candidates, page.Rows...)
		if page.NextCursor == "" {
			return candidates, nil
		}
		filter.Cursor = page.NextCursor
	}
}

func sessionLimit(raw string) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return defaultSessionLimit, nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit < 1 || limit > maxSessionLimit {
		return 0, fmt.Errorf("limit %q: expected an integer between 1 and %d", raw, maxSessionLimit)
	}
	return limit, nil
}

// loadSessionProjectSources reads every project's stored git state in one
// batch and each project's native todo provider concurrently. A project's
// failure is recorded on its own entry and never fails the batch.
func (s *Server) loadSessionProjectSources(ctx context.Context, tracker *gitstate.Tracker, projects []projects.Project) []sessionProjectSources {
	dirs := make([]string, len(projects))
	for i, project := range projects {
		dirs[i] = project.ResolvedDir()
	}
	states, gitErrs := tracker.States(ctx, dirs)
	sources := make([]sessionProjectSources, len(projects))
	var group errgroup.Group
	group.SetLimit(sessionProjectConcurrency)
	for i, project := range projects {
		group.Go(func() error {
			source := sessionProjectSources{project: sessionProject{Project: project}}
			var errs []error
			if err := gitErrs[dirs[i]]; err != nil {
				errs = append(errs, fmt.Errorf("git state: %w", err))
			} else {
				state := states[dirs[i]]
				source.project.Git = &state
			}
			if links, err := s.sessionLinksFor(ctx, project.ResolvedDir()); err != nil {
				errs = append(errs, fmt.Errorf("todo links: %w", err))
			} else {
				source.links = links
			}
			source.err = errors.Join(errs...)
			sources[i] = source
			return nil
		})
	}
	_ = group.Wait()
	return sources
}

func (s *Server) sessionLinksFor(ctx context.Context, dir string) (sessionLinkSource, error) {
	if s.workspaceData != nil {
		return s.workspaceReadProvider(ctx, dir)
	}
	provider, err := openTodoProvider(ctx, dir)
	if err != nil {
		return nil, err
	}
	links, ok := provider.(sessionLinkSource)
	if !ok || links.Captain() == nil || links.Repository() == nil || links.Workspace() == nil {
		return nil, fmt.Errorf("todo provider for %s is not backed by native storage", dir)
	}
	return links, nil
}

// sessionCaptain is the Captain store every native provider shares (they all
// read through the one process pool), taken from the first that has one.
func sessionCaptain(sources []sessionProjectSources) *captaindb.DB {
	for _, source := range sources {
		if source.links != nil {
			return source.links.Captain()
		}
	}
	return nil
}

// sessionRuns resolves the gavel run each transcript session executed: the
// run whose execution session it is, the todo the run is linked to, and the
// worktree it recorded. Only transcript children of a run can have one, so
// sessions a person drives directly cost no lookup; and only those that can
// reach the page — live or waiting on input, or among the `limit` most recent
// top-level sessions — are looked up at all.
func (s *Server) sessionRuns(ctx context.Context, key string, overviews []captaindb.SessionListSummary, sources []sessionProjectSources, limit int) (map[uuid.UUID]sessionRun, error) {
	var selection native.SessionRunSelection
	recent := 0
	for _, overview := range overviews {
		if !isTopLevelAgentSession(overview) {
			continue
		}
		recent++
		urgent := overview.ProcessActive || overview.ActivityState == string(captaindb.SessionActivityAsk) || overview.ActivityState == string(captaindb.SessionActivityApproval)
		if overview.ParentRelation != captaindb.SessionParentRelationTranscript || (recent > limit && !urgent) {
			continue
		}
		selection.SessionIDs = append(selection.SessionIDs, overview.ID)
	}
	if len(selection.SessionIDs) == 0 {
		return nil, nil
	}
	projects := map[uuid.UUID]string{}
	var repository *native.Repository
	for _, source := range sources {
		if source.links != nil {
			repository = source.links.Repository()
			id := source.links.Workspace().ID
			selection.WorkspaceIDs = append(selection.WorkspaceIDs, id)
			projects[id] = source.project.Project.Name
		}
	}
	load := func(ctx context.Context) (map[uuid.UUID]sessionRun, error) {
		records, err := repository.ListSessionRuns(ctx, selection)
		if err != nil {
			return nil, err
		}
		runs := map[uuid.UUID]sessionRun{}
		for _, row := range records {
			entry := sessionRun{Worktree: row.Worktree}
			if row.IssueID != uuid.Nil {
				entry.Project = projects[row.WorkspaceID]
				entry.Todo = &sessionTodo{ID: row.IssueID.String(), Title: row.Title, Status: row.Status}
			}
			runs[row.SessionID] = entry
		}
		return runs, nil
	}
	if s.sessionCache == nil || s.hosted {
		return load(ctx)
	}
	slices.SortFunc(selection.SessionIDs, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	return s.sessionRunLinks.Get(ctx, fmt.Sprintf("%s:%v:%v", key, selection.WorkspaceIDs, selection.SessionIDs), load)
}
