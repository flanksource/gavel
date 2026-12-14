// Tests that every cache table is isolated per organization: a write in one org is invisible
// to another, the same key coexists across orgs, and upserts never reassign owner columns.
package cache

import (
	"context"
	"testing"
	"time"

	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openTenancyStores returns stores for the local org and a second org over one migrated database.
func openTenancyStores(t *testing.T) (local, other *Store) {
	t.Helper()
	dsn := commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_cache_tenancy"}).DSN()
	resetSharedStore(t)
	t.Setenv(EnvDatabaseDSN, dsn)
	t.Setenv(EnvDSN, "")
	t.Setenv(EnvDisable, "")
	migrated, err := database.Open(t.Context(), database.WithMigrations())
	require.NoError(t, err)
	require.NoError(t, migrated.Close())

	local, err = Open()
	require.NoError(t, err)
	require.False(t, local.Disabled())
	t.Cleanup(func() { require.NoError(t, local.Close()) })
	otherOrg := uuid.New()
	require.NoError(t, local.gorm().Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Other')`, otherOrg, otherOrg.String()).Error)
	return local, local.ForOrg(otherOrg)
}

func TestCacheIsolatesOrganizations(t *testing.T) {
	local, other := openTenancyStores(t)
	ctx := context.Background()
	require.Equal(t, tenant.LocalOrgID, local.org)

	assert.Equal(t, tenant.LocalOrgID, local.OrgID())
	assert.NotEqual(t, local.OrgID(), other.OrgID())

	t.Run("workflow runs", func(t *testing.T) {
		const scope, repo, runID = "credential-scope", "a/b", 7
		localPayload, otherPayload := []byte(`{"org":"local"}`), []byte(`{"org":"other"}`)
		row := WorkflowRunCache{ReadScope: scope, Repo: repo, RunID: runID, Status: "completed", Conclusion: "success", Payload: localPayload, FetchedAt: time.Now()}
		require.NoError(t, local.SaveWorkflowRun(ctx, row))
		payload, err := other.GetCompletedRunPayload(ctx, scope, repo, runID)
		require.NoError(t, err)
		assert.Nil(t, payload)
		row.Conclusion, row.Payload = "failure", otherPayload
		require.NoError(t, other.SaveWorkflowRun(ctx, row))
		payload, err = other.GetCompletedRunPayload(ctx, scope, repo, runID)
		require.NoError(t, err)
		assert.Equal(t, otherPayload, payload)
		payload, err = local.GetCompletedRunPayload(ctx, scope, repo, runID)
		require.NoError(t, err)
		assert.Equal(t, localPayload, payload)
	})

	t.Run("workflow definitions", func(t *testing.T) {
		const scope, repo, workflowID, sha, path = "credential-scope", "a/b", 3, "sha1", ".github/workflows/ci.yml"
		require.NoError(t, local.PutWorkflowDef(ctx, scope, repo, workflowID, sha, path, "local: true"))
		_, _, ok, err := other.GetWorkflowDef(ctx, scope, repo, workflowID, sha)
		require.NoError(t, err)
		assert.False(t, ok)
		require.NoError(t, other.PutWorkflowDef(ctx, scope, repo, workflowID, sha, path, "other: true"))
		yaml, gotPath, ok, err := other.GetWorkflowDef(ctx, scope, repo, workflowID, sha)
		require.NoError(t, err)
		require.True(t, ok)
		assert.Equal(t, "other: true", yaml)
		assert.Equal(t, path, gotPath)
		yaml, _, ok, err = local.GetWorkflowDef(ctx, scope, repo, workflowID, sha)
		require.NoError(t, err)
		require.True(t, ok)
		assert.Equal(t, "local: true", yaml)
	})

	t.Run("seen pull requests", func(t *testing.T) {
		keys := []SeenKey{{Repo: "a/b", Number: 1}, {Repo: "a/b", Number: 2}}
		require.NoError(t, local.MarkSeen("a/b", 1))
		seen, err := other.LoadSeenMap(keys)
		require.NoError(t, err)
		assert.Empty(t, seen)
		require.NoError(t, other.MarkManySeen(keys))
		require.NoError(t, other.MarkSeen("a/b", 1))
		seen, err = other.LoadSeenMap(keys)
		require.NoError(t, err)
		assert.Len(t, seen, 2)
		seen, err = local.LoadSeenMap(keys)
		require.NoError(t, err)
		assert.Len(t, seen, 1)
	})

	t.Run("pull request index", func(t *testing.T) {
		key := PRKey{Provider: "github", Repo: "a/b", Number: 3}
		row := func(title string) PullRequest {
			return PullRequest{Provider: "github", Repo: "a/b", Number: 3, URL: "https://github.com/a/b/pull/3", Title: title}
		}
		require.NoError(t, local.UpsertPRs([]PullRequest{row("local title")}))
		found, err := other.GetPRs([]PRKey{key})
		require.NoError(t, err)
		assert.Empty(t, found)
		searched, err := other.SearchPRs(PRQuery{Limit: 10})
		require.NoError(t, err)
		assert.Empty(t, searched)

		require.NoError(t, other.UpsertPRs([]PullRequest{row("other title")}))
		found, err = other.GetPRs([]PRKey{key})
		require.NoError(t, err)
		assert.Equal(t, "other title", found[key].Title)
		searched, err = local.SearchPRs(PRQuery{Text: "title", Limit: 10})
		require.NoError(t, err)
		require.Len(t, searched, 1)
		assert.Equal(t, "local title", searched[0].Title)
	})

	t.Run("test runs", func(t *testing.T) {
		require.NoError(t, local.UpsertTestRuns(ctx, "/ws", []TestRunCache{{RunID: "run-1", Kind: "test", StartedTS: 100, Passed: 1}}, 100))
		cursor, _, err := other.LoadTestRunCursor(ctx, "/ws")
		require.NoError(t, err)
		assert.Zero(t, cursor)
		runs, err := other.ListTestRuns(ctx)
		require.NoError(t, err)
		assert.Empty(t, runs)
		runs, err = other.ListTestRunsForDir(ctx, "/ws")
		require.NoError(t, err)
		assert.Empty(t, runs)
		run, err := other.GetTestRun(ctx, "/ws", "run-1")
		require.NoError(t, err)
		assert.Nil(t, run)

		require.NoError(t, other.UpsertTestRuns(ctx, "/ws", []TestRunCache{{RunID: "run-1", Kind: "lint", StartedTS: 200, Passed: 9}}, 200))
		run, err = other.GetTestRun(ctx, "/ws", "run-1")
		require.NoError(t, err)
		assert.Equal(t, 9, run.Passed)
		run, err = local.GetTestRun(ctx, "/ws", "run-1")
		require.NoError(t, err)
		assert.Equal(t, 1, run.Passed)
		cursor, _, err = local.LoadTestRunCursor(ctx, "/ws")
		require.NoError(t, err)
		assert.EqualValues(t, 100, cursor)
		runs, err = local.ListTestRuns(ctx)
		require.NoError(t, err)
		assert.Len(t, runs, 1)
	})
}

func TestStatusShowsHostDetailsOnlyToTheLocalOrg(t *testing.T) {
	local, other := openTenancyStores(t)

	hostView := local.Status()
	assert.True(t, hostView.Enabled)
	assert.NotEmpty(t, hostView.DSNSource)
	assert.NotEmpty(t, hostView.Counts)
	count := hostView.Counts["pull_requests"]
	hostView.Counts["pull_requests"]++
	assert.Equal(t, count, local.Status().Counts["pull_requests"])
	assert.Equal(t, count, local.ForOrg(tenant.LocalOrgID).Status().Counts["pull_requests"])

	orgView := other.Status()
	assert.True(t, orgView.Enabled)
	assert.Empty(t, orgView.Error)
	assert.Empty(t, orgView.DSNSource, "an organization never sees how the host's database is configured")
	assert.Empty(t, orgView.DSNMasked)
	assert.Empty(t, orgView.Counts, "table counts span every organization")
}
