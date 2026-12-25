package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/types"
	"github.com/stretchr/testify/require"
)

func TestMergedPRCompletesTodo(t *testing.T) {
	ctx := t.Context()
	db, store, _ := openOrgDB(t)
	s := &Server{githubCache: store, workspaceData: &workspaceData{db: db}, ghOpts: github.Options{Token: "fixture-token"}}
	repo, err := s.todoRepository()
	require.NoError(t, err)
	workspace, err := repo.CreateWorkspace(ctx, native.CreateWorkspaceInput{RootPath: t.TempDir()})
	require.NoError(t, err)
	pr := github.PRListItem{Repo: "Acme/Service", Number: 27, URL: "https://github.com/acme/service/pull/27", State: "MERGED"}
	create := func(t *testing.T) *native.Issue {
		issue, err := repo.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: workspace.ID, Title: t.Name(), Status: native.StatusVerified,
			PR: &types.PR{URL: pr.URL, Number: pr.Number}})
		require.NoError(t, err)
		return issue
	}
	check := func(t *testing.T, issue *native.Issue, status native.IssueStatus, notes ...string) {
		t.Helper()
		stored, err := repo.GetIssue(ctx, issue.ID)
		require.NoError(t, err)
		require.Equal(t, status, stored.Status)
		events, err := repo.ListEvents(ctx, issue.ID)
		require.NoError(t, err)
		var bodies []string
		for _, event := range events {
			if event.Kind == "pr_merged" {
				bodies = append(bodies, event.Body)
			}
		}
		require.ElementsMatch(t, notes, bodies)
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
			fmt.Fprint(w, `{"data":{"r0":{"pullRequest":{"number":27,"state":"MERGED"}}}}`)
		default:
			fmt.Fprint(w, linkedPRFixture)
		}
	}))
	defer upstream.Close()
	t.Setenv("GITHUB_API_URL", upstream.URL)
	merge := func(t *testing.T, auto bool) {
		response := httptest.NewRecorder()
		body := fmt.Sprintf(`{"url":%q,"method":"squash","auto":%t}`, pr.URL, auto)
		s.handlePRMerge(response, httptest.NewRequest(http.MethodPost, "/api/prs/merge", strings.NewReader(body)))
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}
	t.Run("merge from the TODO", func(t *testing.T) {
		issue := create(t)
		merge(t, false)
		check(t, issue, native.StatusClosed, "Merged "+pr.URL)
	})
	t.Run("auto-merge waits for confirmation even with open-only search", func(t *testing.T) {
		issue := create(t)
		merge(t, true)
		check(t, issue, native.StatusVerified)
		require.NoError(t, s.SetResults(nil, false))
		check(t, issue, native.StatusClosed, "Merged "+pr.URL)
	})
	t.Run("GitHub merge detected by summary refresh", func(t *testing.T) {
		issue := create(t)
		row := PRRow{PRListItem: pr}
		row.State = "OPEN"
		ds := NewDetailSyncer(s, nil, s.ghOpts)
		activity := &github.PRActivity{PR: &model.PRInfo{Number: pr.Number, State: "MERGED"}}
		require.NoError(t, ds.refreshSummary(github.Options{Context: ctx}, &row, nil, activity))
		check(t, issue, native.StatusClosed, "Merged "+pr.URL)
	})
	for _, final := range []string{"MERGED", "CLOSED"} {
		t.Run("external merge waits for second PR to be "+final, func(t *testing.T) {
			issue := create(t)
			other := github.PRListItem{Repo: "acme/other", Number: 27, URL: "https://github.com/acme/other/pull/27", State: "OPEN"}
			_, err := repo.LinkIssuePR(ctx, issue.ID, issue.Version, native.PRLinkInput{URL: other.URL, Relation: types.PRRelationRelated, Source: types.PRLinkSourceManual})
			require.NoError(t, err)
			for range 2 {
				require.NoError(t, s.SetResults(github.PRSearchResults{pr, other}, true))
				check(t, issue, native.StatusVerified, "Merged "+pr.URL)
			}
			other.State = final
			require.NoError(t, s.SetResults(github.PRSearchResults{other}, true))
			notes := []string{"Merged " + pr.URL}
			if final == "MERGED" {
				notes = append(notes, "Merged "+other.URL)
			}
			check(t, issue, native.StatusClosed, notes...)
		})
	}
	t.Run("closed without a merge leaves the TODO alone", func(t *testing.T) {
		issue := create(t)
		closed := pr
		closed.State = "CLOSED"
		require.NoError(t, s.SetResults(github.PRSearchResults{closed}, false))
		check(t, issue, native.StatusVerified)
	})
}
