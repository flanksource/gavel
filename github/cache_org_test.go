// Tests that a client reads and writes only its organization's GitHub cache: cached job
// logs, completed runs and cached repository data never reach another organization.
package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	githubcache "github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/pr/model"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openOrgCaches returns the local org's cache and a second org's, over one migrated database.
func openOrgCaches(t *testing.T) (local, other *githubcache.Store) {
	t.Helper()
	dsn := commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_github_org_cache"}).DSN()
	t.Setenv(githubcache.EnvDatabaseDSN, dsn)
	t.Setenv(githubcache.EnvDSN, "")
	t.Setenv(githubcache.EnvDisable, "")
	migrated, err := database.Open(t.Context(), database.WithMigrations())
	require.NoError(t, err)
	otherOrg := uuid.New()
	require.NoError(t, migrated.Gorm().Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Other')`, otherOrg, otherOrg.String()).Error)
	require.NoError(t, migrated.Close())
	local, err = githubcache.Open()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, local.Close()) })
	return local, local.ForOrg(otherOrg)
}

func TestClientUsesOnlyItsOrganizationsCache(t *testing.T) {
	local, other := openOrgCaches(t)
	var requests atomic.Int64
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 && r.URL.Path == "/repos/owner/repo/actions/jobs/4242/logs" {
			fmt.Fprint(w, "private logs")
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(api.Close)
	t.Setenv("GITHUB_API_URL", api.URL)
	const credential = "org-token"
	token := func() (string, error) { return credential, nil }

	t.Run("job logs", func(t *testing.T) {
		options := Options{Context: t.Context(), Repo: "owner/repo", TokenSource: token, Cache: local, ArtifactCacheDir: t.TempDir()}
		job := &model.Job{DatabaseID: 4242, Conclusion: "success"}
		require.NoError(t, FetchJobLogs(options, job, 0))
		otherOptions := options
		otherOptions.Cache = other
		require.Error(t, FetchJobLogs(otherOptions, job, 0))
		assert.Equal(t, int64(2), requests.Load(), "the other org must fetch separately")

		require.NoError(t, FetchJobLogs(options, job, 0))
		assert.Equal(t, int64(2), requests.Load(), "the owning org is served from its cache")
	})

	t.Run("completed runs", func(t *testing.T) {
		requests.Store(0)
		payload, err := json.Marshal(model.WorkflowRun{DatabaseID: 777, Name: "CI", Status: "completed", Conclusion: "success"})
		require.NoError(t, err)
		options := Options{Context: t.Context(), Repo: "owner/repo", TokenSource: token, Cache: local}
		require.NoError(t, local.SaveWorkflowRun(t.Context(), githubcache.WorkflowRunCache{
			ReadScope: options.readScope(credential), Repo: options.Repo, RunID: 777, Status: "completed", Conclusion: "success",
			Payload: payload, FetchedAt: time.Now().UTC(),
		}))

		_, err = FetchRunJobs(Options{Repo: "owner/repo", TokenSource: token, Cache: other}, 777, RunLogOptions{})
		require.Error(t, err)
		assert.Equal(t, int64(1), requests.Load())

		run, err := FetchRunJobs(options, 777, RunLogOptions{})
		require.NoError(t, err)
		assert.Equal(t, "CI", run.Name)
	})

	t.Run("repository metadata", func(t *testing.T) {
		var calls atomic.Int32
		repoAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) > 1 {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			_, _ = w.Write([]byte(`{"default_branch":"private"}`))
		}))
		t.Cleanup(repoAPI.Close)
		t.Setenv("GITHUB_API_URL", repoAPI.URL)
		opts := Options{Repo: "owner/repo", TokenSource: token, Cache: local}
		branch, err := DefaultBranch(opts)
		require.NoError(t, err)
		require.Equal(t, "private", branch)
		opts.Cache = other
		_, err = DefaultBranch(opts)
		require.ErrorContains(t, err, "403")
		opts.Cache = local
		branch, err = DefaultBranch(opts)
		require.NoError(t, err)
		assert.Equal(t, "private", branch)
		assert.Equal(t, int32(2), calls.Load())
	})
}
