package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/flanksource/commons-db/dbtest"
	githubcache "github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/pr/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFetchRunJobsTailsCachedRawLogs(t *testing.T) {
	t.Setenv(githubcache.EnvDatabaseDSN, dbtest.ForT(t, dbtest.Options{Name: "gavel_log_cache"}).DSN())
	t.Setenv(githubcache.EnvDSN, "")
	t.Setenv(githubcache.EnvDisable, "")
	t.Setenv(githubcache.EnvDatabaseDisable, "")
	migrated, err := database.Open(t.Context(), database.WithMigrations())
	require.NoError(t, err)
	require.NoError(t, migrated.Close())

	store, err := githubcache.Open()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	require.False(t, store.Disabled())

	const runID = int64(987654322)
	const jobID = int64(55555)
	const repo = "owner/repo"

	legacy := &model.WorkflowRun{
		DatabaseID: runID,
		Name:       "CI",
		Status:     "completed",
		Conclusion: "failure",
		Jobs: []model.Job{{
			DatabaseID: jobID,
			Name:       "build",
			Status:     "completed",
			Conclusion: "failure",
			Logs:       "old tail",
			Steps:      []model.Step{{Name: "Run tests", Status: "completed", Conclusion: "failure", Logs: "old excerpt"}},
		}},
	}
	payload, err := json.Marshal(legacy)
	require.NoError(t, err)

	const rawLog = "##[group]Run tests\n##[endgroup]\n##[group]Diagnostics\nstarting tests\nFAIL\n##[endgroup]"
	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != fmt.Sprintf("/repos/%s/actions/jobs/%d/logs", repo, jobID) {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, rawLog)
	}))
	t.Cleanup(server.Close)
	t.Setenv("GITHUB_API_URL", server.URL)
	options := Options{Context: t.Context(), Repo: repo, Cache: store, Token: "test-token", ArtifactCacheDir: t.TempDir()}
	require.NoError(t, store.SaveWorkflowRun(t.Context(), githubcache.WorkflowRunCache{
		ReadScope: options.readScope(options.Token), Repo: repo, RunID: runID, Status: legacy.Status, Conclusion: legacy.Conclusion,
		Payload: payload, FetchedAt: time.Now().UTC(),
	}))
	for _, request := range []struct {
		options RunLogOptions
		want    string
	}{
		{RunLogOptions{FetchLogs: true, TailLines: 1}, "FAIL"},
		{RunLogOptions{FetchLogs: true}, "starting tests\nFAIL"},
		{RunLogOptions{}, ""},
	} {
		got, err := FetchRunJobs(options, runID, request.options)
		require.NoError(t, err)
		assert.Equal(t, request.want, got.Jobs[0].Logs)
		assert.Equal(t, request.want, got.Jobs[0].Steps[0].Logs)
		if request.options.FetchLogs {
			assert.Contains(t, got.Pretty().String(), "Diagnostics")
		}
	}
	assert.Equal(t, int64(1), requests.Load(), "only the first log read reaches GitHub")
}
