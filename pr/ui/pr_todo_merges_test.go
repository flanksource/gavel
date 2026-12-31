package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestMergedPRCompletesTodo(t *testing.T) {
	f := newTodoMergeFixture(t)
	f.testMergeDetection(t)
	f.testTodoCompletion(t)
}

type todoMergeFixture struct {
	db          *gorm.DB
	server      *Server
	repo        *native.Repository
	workspaceID uuid.UUID
	pr          github.PRListItem
	panelMerged atomic.Bool
	lookups     atomic.Int32
	remaining   atomic.Int32 // of 5000 GraphQL points; 0 reports no limit
}

func newTodoMergeFixture(t *testing.T) *todoMergeFixture {
	t.Helper()
	ctx := t.Context()
	db, store, _ := openOrgDB(t)
	s := &Server{githubCache: store, workspaceData: &workspaceData{db: db}, ghOpts: github.Options{Token: "fixture-token"}}
	repo, err := s.todoRepository()
	require.NoError(t, err)
	workspace, err := repo.CreateWorkspace(ctx, native.CreateWorkspaceInput{RootPath: t.TempDir()})
	require.NoError(t, err)
	pr := github.PRListItem{Repo: "Acme/Service", Number: 27, URL: "https://github.com/acme/service/pull/27", State: "MERGED"}
	f := &todoMergeFixture{db: db, server: s, repo: repo, workspaceID: workspace.ID, pr: pr}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if remaining := int(f.remaining.Load()); remaining > 0 {
			w.Header().Set("X-RateLimit-Resource", "graphql")
			w.Header().Set("X-RateLimit-Limit", "5000")
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
			w.Header().Set("X-RateLimit-Used", strconv.Itoa(5000-remaining))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10))
		}
		var body struct{ Query string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		switch {
		case strings.Contains(body.Query, "enablePullRequestAutoMerge"):
			fmt.Fprint(w, `{"data":{"enablePullRequestAutoMerge":{"pullRequest":{"state":"OPEN"}}}}`)
		case strings.Contains(body.Query, "mergePullRequest"):
			fmt.Fprint(w, `{"data":{"mergePullRequest":{"pullRequest":{"number":27,"state":"MERGED"}}}}`)
		case strings.Contains(body.Query, "r0:repository"):
			f.lookups.Add(1)
			fmt.Fprint(w, `{"data":{"r0":{"pullRequest":{"number":27,"state":"MERGED"}}}}`)
		case f.panelMerged.Load():
			fmt.Fprint(w, strings.Replace(linkedPRFixture, `"OPEN"`, `"MERGED"`, 1))
		default:
			fmt.Fprint(w, linkedPRFixture)
		}
	}))
	t.Cleanup(upstream.Close)
	t.Setenv("GITHUB_API_URL", upstream.URL)
	return f
}

func (f *todoMergeFixture) create(t *testing.T) *native.Issue {
	t.Helper()
	issue, err := f.repo.CreateIssue(t.Context(), native.CreateIssueInput{WorkspaceID: f.workspaceID, Title: t.Name(), Status: native.StatusVerified,
		PR: &types.PR{URL: f.pr.URL, Number: f.pr.Number}})
	require.NoError(t, err)
	return issue
}

func (f *todoMergeFixture) check(t *testing.T, issue *native.Issue, status native.IssueStatus, notes ...string) {
	t.Helper()
	stored, err := f.repo.GetIssue(t.Context(), issue.ID)
	require.NoError(t, err)
	require.Equal(t, status, stored.Status)
	events, err := f.repo.ListEvents(t.Context(), issue.ID)
	require.NoError(t, err)
	var bodies []string
	for _, event := range events {
		if event.Kind == "pr_merged" {
			bodies = append(bodies, event.Body)
		}
	}
	require.ElementsMatch(t, notes, bodies)
}

func (f *todoMergeFixture) merge(t *testing.T, auto bool) string {
	t.Helper()
	response := httptest.NewRecorder()
	body := fmt.Sprintf(`{"url":%q,"method":"squash","auto":%t}`, f.pr.URL, auto)
	f.server.handlePRMerge(response, httptest.NewRequest(http.MethodPost, "/api/prs/merge", strings.NewReader(body)))
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	return response.Body.String()
}

func (f *todoMergeFixture) testMergeDetection(t *testing.T) {
	ctx := t.Context()
	t.Run("merge from the TODO", func(t *testing.T) {
		issue := f.create(t)
		f.merge(t, false)
		f.check(t, issue, native.StatusClosed, "Merged "+f.pr.URL)
	})
	t.Run("auto-merge waits for confirmation even with open-only search", func(t *testing.T) {
		issue := f.create(t)
		f.remaining.Store(500)
		f.merge(t, true)
		f.check(t, issue, native.StatusVerified)
		f.server.detailSyncer = NewDetailSyncer(f.server, nil, f.server.ghOpts)
		before := f.lookups.Load()
		require.NoError(t, f.server.SetResults(nil, false))
		require.Equal(t, before, f.lookups.Load())
		f.check(t, issue, native.StatusVerified)
		// Another account has its own budget.
		f.remaining.Store(5000)
		f.server.ghOpts.Token = "other-fixture-token"
		require.NoError(t, f.server.SetResults(nil, false))
		f.check(t, issue, native.StatusClosed, "Merged "+f.pr.URL)
	})
	t.Run("a direct merge leaves sibling lookups to the poller", func(t *testing.T) {
		issue := f.create(t)
		other := github.PRListItem{Repo: "acme/other", Number: 27, URL: "https://github.com/acme/other/pull/27", State: "CLOSED"}
		_, err := f.repo.LinkIssuePR(ctx, issue.ID, issue.Version, native.PRLinkInput{URL: other.URL, Relation: types.PRRelationImplements, Source: types.PRLinkSourceManual})
		require.NoError(t, err)
		before := f.lookups.Load()
		f.merge(t, false)
		require.Equal(t, before, f.lookups.Load())
		f.check(t, issue, native.StatusVerified, "Merged "+f.pr.URL)
		require.NoError(t, f.server.SetResults(github.PRSearchResults{other}, false))
		f.check(t, issue, native.StatusClosed, "Merged "+f.pr.URL)
	})
	t.Run("GitHub merge detected by summary refresh", func(t *testing.T) {
		issue := f.create(t)
		row := PRRow{PRListItem: f.pr}
		row.State = "OPEN"
		ds := NewDetailSyncer(f.server, nil, f.server.ghOpts)
		activity := &github.PRActivity{PR: &model.PRInfo{Number: f.pr.Number, State: "MERGED"}}
		require.NoError(t, ds.refreshSummary(github.Options{Context: ctx}, &row, nil, activity))
		f.check(t, issue, native.StatusClosed, "Merged "+f.pr.URL)
	})
	for _, final := range []string{"MERGED", "CLOSED"} {
		t.Run("external merge waits for second PR to be "+final, func(t *testing.T) {
			issue := f.create(t)
			other := github.PRListItem{Repo: "acme/other", Number: 27, URL: "https://github.com/acme/other/pull/27", State: "OPEN"}
			_, err := f.repo.LinkIssuePR(ctx, issue.ID, issue.Version, native.PRLinkInput{URL: other.URL, Relation: types.PRRelationImplements, Source: types.PRLinkSourceManual})
			require.NoError(t, err)
			for range 2 {
				require.NoError(t, f.server.SetResults(github.PRSearchResults{f.pr, other}, true))
				f.check(t, issue, native.StatusVerified, "Merged "+f.pr.URL)
			}
			other.State = final
			require.NoError(t, f.server.SetResults(github.PRSearchResults{other}, true))
			notes := []string{"Merged " + f.pr.URL}
			if final == "MERGED" {
				notes = append(notes, "Merged "+other.URL)
			}
			f.check(t, issue, native.StatusClosed, notes...)
		})
	}
	t.Run("the linked panel observes a merge only once even after reopening", func(t *testing.T) {
		issue := f.create(t)
		f.panelMerged.Store(true)
		defer f.panelMerged.Store(false)
		panel := func() {
			response := httptest.NewRecorder()
			f.server.handleLinkedPR(response, httptest.NewRequest(http.MethodGet, "/api/prs/linked?url="+f.pr.URL, nil))
			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		}
		panel()
		f.check(t, issue, native.StatusClosed, "Merged "+f.pr.URL)
		stored, err := f.repo.GetIssue(ctx, issue.ID)
		require.NoError(t, err)
		open := native.StatusOpen
		_, err = f.repo.UpdateIssue(ctx, issue.ID, stored.Version, native.IssuePatch{Status: &open})
		require.NoError(t, err)
		panel()
		require.NoError(t, f.server.SetResults(github.PRSearchResults{f.pr}, false))
		f.check(t, issue, native.StatusOpen, "Merged "+f.pr.URL)
	})
}

func (f *todoMergeFixture) testTodoCompletion(t *testing.T) {
	ctx := t.Context()
	t.Run("related PRs neither trigger nor block completion", func(t *testing.T) {
		issue := f.create(t)
		other := github.PRListItem{Repo: "acme/related", Number: 7, URL: "https://github.com/acme/related/pull/7", State: "MERGED"}
		_, err := f.repo.LinkIssuePR(ctx, issue.ID, issue.Version, native.PRLinkInput{URL: other.URL, Relation: types.PRRelationRelated, Source: types.PRLinkSourceTriage})
		require.NoError(t, err)
		require.NoError(t, f.server.SetResults(github.PRSearchResults{other}, true))
		f.check(t, issue, native.StatusVerified)
		other.State = "OPEN"
		require.NoError(t, f.server.SetResults(github.PRSearchResults{f.pr, other}, false))
		f.check(t, issue, native.StatusClosed, "Merged "+f.pr.URL)
	})
	t.Run("pre-upgrade links establish a baseline without backfilling old merges", func(t *testing.T) {
		for _, status := range []native.IssueStatus{native.StatusDraft, native.StatusOpen, native.StatusVerified} {
			issue, err := f.repo.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: f.workspaceID, Title: string(status), Status: status, PR: &types.PR{URL: f.pr.URL, Number: f.pr.Number}})
			require.NoError(t, err)
			require.NoError(t, f.db.Exec(`UPDATE todo_pr_links SET observed_state = NULL WHERE issue_id = ?`, issue.ID).Error)
			for range 2 {
				require.NoError(t, f.server.SetResults(github.PRSearchResults{f.pr}, false))
				f.check(t, issue, status)
			}
		}
	})
	t.Run("an active agent defers completion until idle", func(t *testing.T) {
		issue := f.create(t)
		session, run := uuid.New(), uuid.New()
		require.NoError(t, f.db.Exec(`INSERT INTO captain_sessions (id, source, provider, host_id) VALUES (?, 'gavel', 'todos', 'local')`, session).Error)
		require.NoError(t, f.db.Exec(`INSERT INTO captain_prompt_runs (id, session_id, root_session_id, origin) VALUES (?, ?, ?, 'gavel.todos')`, run, session, session).Error)
		_, err := f.repo.LinkPromptRun(ctx, issue.ID, run, native.StepRun, 0, issue.Version, "test")
		require.NoError(t, err)
		active, err := f.repo.SetActivePromptRun(ctx, issue.ID, &run, issue.Version+1, "test")
		require.NoError(t, err)
		require.Equal(t, native.ExecutionRunning, active.ExecutionState)
		require.NoError(t, f.server.SetResults(github.PRSearchResults{f.pr}, false))
		f.check(t, issue, native.StatusVerified)
		_, err = f.repo.SetActivePromptRun(ctx, issue.ID, nil, active.Version, "test")
		require.NoError(t, err)
		require.NoError(t, f.server.SetResults(github.PRSearchResults{f.pr}, false))
		f.check(t, issue, native.StatusClosed, "Merged "+f.pr.URL)
	})
	t.Run("warns on failed update and retries the whole transaction on refresh", func(t *testing.T) {
		issue := f.create(t)
		require.NoError(t, f.db.Exec(`ALTER TABLE todo_issues ADD CONSTRAINT reject_closure CHECK (status <> 'closed') NOT VALID`).Error)
		body := f.merge(t, false)
		require.NoError(t, f.db.Exec(`ALTER TABLE todo_issues DROP CONSTRAINT reject_closure`).Error)
		require.Contains(t, body, "retry on refresh")
		f.check(t, issue, native.StatusVerified)
		require.NoError(t, f.server.SetResults(nil, false))
		f.check(t, issue, native.StatusClosed, "Merged "+f.pr.URL)
	})
	t.Run("closed without a merge leaves the TODO alone", func(t *testing.T) {
		issue := f.create(t)
		closed := f.pr
		closed.State = "CLOSED"
		require.NoError(t, f.server.SetResults(github.PRSearchResults{closed}, false))
		before := f.lookups.Load()
		require.NoError(t, f.server.SetResults(nil, false))
		require.Equal(t, before, f.lookups.Load())
		f.check(t, issue, native.StatusVerified)
	})
}

type mergeTestProvider struct {
	git.Provider
	state   git.PullRequestState
	onMerge func()
	onRead  func()
}

func (p *mergeTestProvider) MergePullRequest(context.Context, git.RepoURL, int, git.MergePullRequestOptions) error {
	if p.onMerge != nil {
		p.onMerge()
	}
	return nil
}

func (p *mergeTestProvider) GetPullRequest(ctx context.Context, _ git.RepoURL, number int) (git.PullRequest, error) {
	if p.onRead != nil {
		p.onRead()
	}
	return git.PullRequest{Number: number, State: p.state}, ctx.Err()
}

func TestHostedConnectionTodoMerges(t *testing.T) {
	db, store, org := openOrgDB(t)
	s := &Server{hosted: true, githubCache: store, workspaceData: &workspaceData{db: db}}
	s.SetOrg(org, db)
	owner := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'owner')`, owner).Error)
	ctx := tenant.WithScope(t.Context(), tenant.Scope{OrgID: org, UserID: &owner})
	repo, err := s.todoRepository()
	require.NoError(t, err)
	workspace, err := repo.CreateWorkspace(ctx, native.CreateWorkspaceInput{RootPath: t.TempDir()})
	require.NoError(t, err)
	create := func(t *testing.T, pr github.PRListItem) *native.Issue {
		issue, err := repo.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: workspace.ID, Title: t.Name(), Status: native.StatusVerified,
			PR: &types.PR{URL: pr.URL, Number: pr.Number}})
		require.NoError(t, err)
		require.Equal(t, native.VisibilityPrivate, issue.Visibility)
		return issue
	}
	check := func(t *testing.T, issue *native.Issue, status native.IssueStatus) {
		t.Helper()
		stored, err := repo.GetIssue(ctx, issue.ID)
		require.NoError(t, err)
		require.Equal(t, status, stored.Status)
		events, err := repo.ListEvents(ctx, issue.ID)
		require.NoError(t, err)
		var merges []string
		for _, event := range events {
			if event.Kind == "pr_merged" {
				merges = append(merges, event.Body)
			}
		}
		if status == native.StatusClosed {
			require.Equal(t, []string{"Merged " + issue.PR.URL}, merges)
		} else {
			require.Empty(t, merges)
		}
	}
	merge := func(t *testing.T, requestCtx context.Context, pr github.PRListItem) {
		s.publishResults(github.PRSearchResults{pr})
		response := httptest.NewRecorder()
		body := fmt.Sprintf(`{"url":%q,"method":"squash","headSha":%q}`, pr.URL, azureHead)
		s.handlePRMerge(response, httptest.NewRequestWithContext(requestCtx, http.MethodPost, "/api/prs/merge", strings.NewReader(body)))
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		require.NotContains(t, response.Body.String(), "warning")
	}
	gitlab := github.PRListItem{Provider: types.PRProviderGitLab, Repo: "acme/service", Number: 9, URL: "https://gitlab.com/acme/service/-/merge_requests/9", State: "OPEN"}
	p := &mergeTestProvider{state: git.PullRequestMerged}
	s.SetPRRemote(func(context.Context, github.PRListItem) (*git.Repository, error) {
		return &git.Repository{Provider: p}, nil
	})
	t.Run("closing the tab after GitLab accepts the merge does not cancel the update", func(t *testing.T) {
		issue := create(t, gitlab)
		requestCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		p.onMerge = cancel
		merge(t, requestCtx, gitlab)
		check(t, issue, native.StatusClosed)
	})
	t.Run("polling retries a version conflict and updates both private TODOs", func(t *testing.T) {
		first, second := create(t, gitlab), create(t, gitlab)
		p.onRead = func() {
			p.onRead = nil
			title := "Edited during refresh"
			_, err := repo.UpdateIssue(ctx, first.ID, first.Version, native.IssuePatch{Title: &title})
			require.NoError(t, err)
		}
		require.NoError(t, s.SetResults(nil, false))
		check(t, first, native.StatusVerified)
		check(t, second, native.StatusClosed)
		require.NoError(t, s.SetResults(nil, false))
		check(t, first, native.StatusClosed)
		check(t, second, native.StatusClosed)
	})
	t.Run("queued Azure completion waits for the provider", func(t *testing.T) {
		routes := azurePRRoutes()
		path := "/acme/Platform/_apis/git/repositories/rules/pullrequests/9"
		routes["PATCH "+path] = `{"pullRequestId":9,"status":"active","completionQueueTime":"2026-12-24T00:00:00Z"}`
		remote := azureRemote(t, fakeAzure(t, routes))
		s.SetPRRemote(func(context.Context, github.PRListItem) (*git.Repository, error) { return remote, nil })
		pr := github.PRListItem{Provider: types.PRProviderAzure, Repo: "acme/Platform/rules", Number: 9, URL: "https://dev.azure.com/acme/Platform/_git/rules/pullrequest/9", State: "OPEN"}
		issue := create(t, pr)
		merge(t, ctx, pr)
		check(t, issue, native.StatusVerified)
		completed := azurePRRoutes()
		completed["GET "+path] = strings.Replace(completed["GET "+path], `"active"`, `"completed"`, 1)
		remote = azureRemote(t, fakeAzure(t, completed))
		require.NoError(t, s.SetResults(nil, false))
		check(t, issue, native.StatusClosed)
	})
}
