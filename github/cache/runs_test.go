package cache

import (
	"context"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/require"
)

var _ = Describe("disabled durable GitHub caching", func() {
	It("returns a miss after writes to the disabled store", func(ctx SpecContext) {
		const scope, repo, id, sha = "credential-scope", "owner/repo", 123, "abc"
		store := &Store{disabled: true}
		Expect(store.SaveWorkflowRun(ctx, WorkflowRunCache{
			ReadScope: scope, Repo: repo, RunID: id, Status: "completed", Conclusion: "success", Payload: []byte("{}"), FetchedAt: time.Now(),
		})).To(Succeed())
		Expect(store.GetCompletedRunPayload(ctx, scope, repo, id)).To(BeNil())
		Expect(store.PutWorkflowDef(ctx, scope, repo, id, sha, "ci.yml", "name: ci")).To(Succeed())
		yaml, path, ok, err := store.GetWorkflowDef(ctx, scope, repo, id, sha)
		Expect(err).NotTo(HaveOccurred())
		Expect(WorkflowDefCache{YAML: yaml, Path: path}).To(Equal(WorkflowDefCache{}))
		Expect(ok).To(BeFalse())
	})
})

func TestCompletedRunRoundtripIntegration(t *testing.T) {
	store, _ := openTenancyStores(t)
	ctx := t.Context()
	const scope, repo, runID = "credential-scope", "owner/repo", 42
	first, second := []byte(`{"name":"first"}`), []byte(`{"name":"second"}`)
	start := time.Now()
	require.NoError(t, store.gorm().Exec(`INSERT INTO workflow_run_caches (repo, run_id, status, payload) VALUES (?, ?, 'completed', ?)`, repo, runID, []byte(`{"name":"legacy"}`)).Error)
	for _, candidate := range []string{"", scope} {
		payload, err := store.GetCompletedRunPayload(ctx, candidate, repo, runID)
		require.Nil(t, payload, "legacy rows have no credential scope")
		if candidate == "" {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
		}
	}
	row := WorkflowRunCache{ReadScope: scope, Repo: repo, RunID: runID, Status: "in_progress", Payload: first, FetchedAt: start}
	require.Error(t, store.SaveWorkflowRun(ctx, row))
	row.Status, row.Conclusion = "completed", "success"
	require.NoError(t, store.SaveWorkflowRun(ctx, row))
	row.ReadScope, row.Payload = "other-scope", second
	require.NoError(t, store.SaveWorkflowRun(ctx, row))
	row.ReadScope, row.Repo, row.Conclusion = scope, "owner/another", "failure"
	require.NoError(t, store.SaveWorkflowRun(ctx, row))
	payload, err := store.GetCompletedRunPayload(ctx, scope, "Owner/Repo", runID)
	require.NoError(t, err)
	require.Equal(t, first, payload)

	require.NoError(t, store.SaveWorkflowRun(ctx, WorkflowRunCache{ReadScope: scope, Repo: repo, RunID: runID, FetchedAt: start.Add(time.Second)}))
	for _, candidate := range []struct {
		scope, repo string
		payload     []byte
	}{
		{scope: scope, repo: repo},
		{scope: "other-scope", repo: repo, payload: second},
		{scope: scope, repo: "owner/another", payload: second},
	} {
		payload, err := store.GetCompletedRunPayload(ctx, candidate.scope, candidate.repo, runID)
		require.NoError(t, err)
		require.Equal(t, candidate.payload, payload)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = store.GetCompletedRunPayload(canceled, scope, repo, runID)
	require.ErrorIs(t, err, context.Canceled)
}

func TestWorkflowDefinitionRoundtripIntegration(t *testing.T) {
	store, _ := openTenancyStores(t)
	ctx := t.Context()
	const scope, repo, workflowID, sha, path = "credential-scope", "owner/repo", 3, "sha1", ".github/workflows/ci.yml"
	require.NoError(t, store.gorm().Exec(`INSERT INTO workflow_def_caches (repo, workflow_id, sha, path, yaml) VALUES (?, ?, ?, ?, 'legacy: true')`, repo, workflowID, sha, path).Error)
	_, _, ok, err := store.GetWorkflowDef(ctx, scope, repo, workflowID, sha)
	require.NoError(t, err)
	require.False(t, ok, "legacy rows have no credential scope")
	require.Error(t, store.PutWorkflowDef(ctx, scope, repo, workflowID, "", path, "name: ci"))
	require.NoError(t, store.PutWorkflowDef(ctx, scope, repo, workflowID, sha, path, "name: ci"))
	require.NoError(t, store.PutWorkflowDef(ctx, "other-scope", repo, workflowID, sha, path, "name: deploy"))
	yaml, gotPath, ok, err := store.GetWorkflowDef(ctx, scope, "Owner/Repo", workflowID, sha)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, path, gotPath)
	require.Equal(t, "name: ci", yaml)
	_, _, ok, err = store.GetWorkflowDef(ctx, scope, repo, workflowID, "sha2")
	require.NoError(t, err)
	require.False(t, ok)
}

func TestWorkflowRunObservationOrdering(t *testing.T) {
	store, _ := openTenancyStores(t)
	other, err := Open()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, other.Close()) })
	ctx := t.Context()
	start := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)
	completed := WorkflowRunCache{
		ReadScope: "credential-scope", Repo: "owner/repo", RunID: 42,
		Status: "completed", Conclusion: "success", Payload: []byte(`{"name":"original"}`), FetchedAt: start,
	}
	inactive := WorkflowRunCache{ReadScope: completed.ReadScope, Repo: completed.Repo, RunID: completed.RunID, FetchedAt: start.Add(time.Second)}
	require.NoError(t, other.SaveWorkflowRun(ctx, inactive))
	require.NoError(t, store.SaveWorkflowRun(ctx, completed))
	payload, err := store.GetCompletedRunPayload(ctx, completed.ReadScope, completed.Repo, completed.RunID)
	require.NoError(t, err)
	require.Nil(t, payload, "an older completed response cannot populate a cold cache after a newer invalidation")
	var persisted WorkflowRunCache
	require.NoError(t, other.gorm().Take(&persisted, "org_id = ? AND read_scope = ? AND repo = ? AND run_id = ?", store.OrgID(), completed.ReadScope, completed.Repo, completed.RunID).Error)
	require.Nil(t, persisted.Payload)
	require.True(t, inactive.FetchedAt.Equal(persisted.FetchedAt))

	completed.FetchedAt = start.Add(2 * time.Second)
	completed.Payload = []byte(`{"name":"new attempt"}`)
	require.NoError(t, store.SaveWorkflowRun(ctx, completed))
	require.NoError(t, other.SaveWorkflowRun(ctx, inactive))
	payload, err = store.GetCompletedRunPayload(ctx, completed.ReadScope, completed.Repo, completed.RunID)
	require.NoError(t, err)
	require.Equal(t, completed.Payload, payload, "an older invalidation cannot replace a newer completed response")

	inactive.FetchedAt = completed.FetchedAt
	require.NoError(t, other.SaveWorkflowRun(ctx, inactive))
	require.NoError(t, store.SaveWorkflowRun(ctx, completed))
	payload, err = store.GetCompletedRunPayload(ctx, completed.ReadScope, completed.Repo, completed.RunID)
	require.NoError(t, err)
	require.Nil(t, payload, "an invalidation wins when PostgreSQL timestamps tie")
}
