// Tests the platform's per-organization usage and budgets: what an organization used in a window and
// its budgets with how much of each is used, as its members see them, which platform admins only read.
package ui

import (
	"net/http"
	"testing"
	"time"

	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/platform"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlatformAdminsSeeAnOrganizationsUsageAndBudgets(t *testing.T) {
	db, _, org := openOrgDB(t)
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, template, cpu_millicores, memory_bytes, started_at, finished_at)
		VALUES (?, ?, 'agent', 'succeeded', 'substrate', 'gavel-org-x', 2000, ?, now() - interval '20 minutes', now() - interval '10 minutes')`, uuid.New(), org, int64(1<<30)).Error)
	_, err := budget.Store{DB: db}.Set(t.Context(), org, nil, budget.Budget{Resource: budget.CPU, Kind: budget.Cumulative, Amount: 40, Window: "now/M"})
	require.NoError(t, err)
	p := &PlatformAPI{Store: platform.Store{DB: db, Issuer: "https://clerk.example"}, RunLifetime: time.Hour}
	base := servePlatform(t, p, uuid.New(), true) + "/api/platform/orgs/" + org.String()

	var usage UsageResponse
	require.Equal(t, http.StatusOK, platformGet(t, base+"/usage?window=now-1d", &usage))
	assert.Equal(t, "now-1d", usage.Window)
	assert.InDelta(t, 2*600, usage.Usage.Compute.CoreSeconds, 5, "another organization's usage, ten minutes at 2 cores")

	var budgets BudgetsResponse
	require.Equal(t, http.StatusOK, platformGet(t, base+"/budgets", &budgets))
	require.Len(t, budgets.Budgets, 1)
	assert.Equal(t, 40.0, budgets.Budgets[0].Amount)
	assert.InDelta(t, 2*600/3600.0, budgets.Budgets[0].Used, 0.01, "core-hours used this month")
	assert.False(t, budgets.CanEdit, "platform admins read an organization's budgets; its admins set them")
}

func TestPlatformOrganizationUsageNeedsASandbox(t *testing.T) {
	db, _, org := openOrgDB(t)
	p := &PlatformAPI{Store: platform.Store{DB: db, Issuer: "https://clerk.example"}}
	base := servePlatform(t, p, uuid.New(), true) + "/api/platform/orgs/" + org.String()
	for _, path := range []string{"/usage", "/budgets"} {
		var failure map[string]string
		assert.Equal(t, http.StatusNotFound, platformGet(t, base+path, &failure), path)
		assert.Contains(t, failure["error"], "serve runs without a sandbox", path)
	}
}
