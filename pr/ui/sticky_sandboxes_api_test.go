// Tests the sticky sandbox routes: every member sees how much each ran and was used over the last
// day, week and month, and a used-up storage budget refuses a new one.
package ui

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/captain/pkg/substrate/substratetest"
	"github.com/flanksource/gavel/billing"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// stickyHostedRuns is a hosted dashboard whose organizations keep sticky sandboxes, held to their
// budgets, on an in-process Substrate.
func stickyHostedRuns(t *testing.T, configure ...func(*sandbox.Dispatcher)) hostedRuns {
	t.Helper()
	server := substratetest.Start(t)
	server.AddTemplate("ate-env", "gavel-runner", substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30})
	client, err := substrate.Dial(server.Options())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	return serveHostedRuns(t, nil, func(d *sandbox.Dispatcher) {
		d.Templates = &sandbox.OrgTemplates{DB: d.DB, Client: client, Atespace: "ate-env", Base: "gavel-runner"}
		d.Admission = &sandbox.Admission{Budgets: budget.Store{DB: d.DB}, RunLifetime: d.RunLifetime(), Wait: time.Minute, Recheck: time.Minute}
		d.Sticky = &sandbox.StickySandboxes{DB: d.DB, Client: client, Templates: d.Templates, Admission: d.Admission, Egress: []string{"proxy.example.com"}}
		for _, change := range configure {
			change(d)
		}
	})
}

// billed holds d's organizations to the Free and Hobby plans.
func billed(d *sandbox.Dispatcher) {
	catalog := billing.Catalog{Default: "free", Plans: []billing.Plan{
		{Slug: "free", Name: "Free", Minutes: 15, Once: true, Storage: "20Gi", StorageBytes: 20 << 30},
		{Slug: "hobby", Name: "Hobby", Minutes: 200, Storage: "20Gi", StorageBytes: 20 << 30, StickySandboxes: 1},
	}}
	d.Plans, d.Admission.Budgets.Plans = &catalog, billing.Plans{Catalog: catalog, DB: d.DB}
}

// pastDue puts org on the Hobby plan with its payment past due.
func pastDue(t *testing.T, db *gorm.DB, org uuid.UUID) {
	t.Helper()
	end := time.Now().AddDate(0, 1, 0)
	require.NoError(t, billing.Store{DB: db}.Save(t.Context(), org, billing.Subscription{Plan: "hobby", Status: "past_due", PeriodStart: time.Now().Add(-time.Hour), PeriodEnd: &end}))
}

func TestAPastDuePaymentRefusesANewStickySandbox(t *testing.T) {
	h := stickyHostedRuns(t, billed)
	pastDue(t, h.db, h.org)

	status, refused := hostedCall(t, h.base, http.MethodPost, "/api/sticky-sandboxes", h.ada, "org:admin", map[string]any{"name": "cache"})
	assert.Equal(t, http.StatusPaymentRequired, status, refused)
	assert.Contains(t, refused["error"], "the payment for this organization's Hobby plan is past due")
}

func TestMembersSeeHowMuchEachStickySandboxRanAndWasUsed(t *testing.T) {
	h := stickyHostedRuns(t)
	status, created := hostedCall(t, h.base, http.MethodPost, "/api/sticky-sandboxes", h.ada, "org:admin", map[string]any{"name": "cache"})
	require.Equal(t, http.StatusCreated, status, created)

	status, body := hostedGet(t, h.base, "/api/sticky-sandboxes/utilization", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var got struct {
		Sandboxes []sandbox.StickyUtilization `json:"sandboxes"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	require.Len(t, got.Sandboxes, 1)
	assert.Equal(t, "cache", got.Sandboxes[0].Name)
	assert.Equal(t, created["id"], got.Sandboxes[0].Sandbox.String())
	windows := []string{}
	for _, window := range got.Sandboxes[0].Windows {
		windows = append(windows, window.Window)
		assert.Greater(t, window.UpSeconds, 0.0, "%s: the sandbox has run since it was created", window.Window)
		assert.Zero(t, window.Runs, "%s: no run has used it", window.Window)
	}
	assert.Equal(t, []string{"1d", "7d", "30d"}, windows)
}

func TestStickySandboxUtilizationWithoutSubstrate(t *testing.T) {
	h := newHostedRuns(t, nil)

	status, body := hostedGet(t, h.base, "/api/sticky-sandboxes/utilization", h.grace)
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "sticky sandboxes need gavel serve with --sandbox substrate")
}

func TestAUsedUpStorageBudgetRefusesANewStickySandbox(t *testing.T) {
	h := stickyHostedRuns(t)
	status, created := hostedCall(t, h.base, http.MethodPost, "/api/sticky-sandboxes", h.ada, "org:admin", map[string]any{"name": "cache"})
	require.Equal(t, http.StatusCreated, status, created)
	require.NoError(t, h.db.Exec(`UPDATE sticky_sandboxes SET storage_bytes = ?, storage_measured_at = now() WHERE id = ?`, 3<<30, created["id"]).Error)
	status, set := hostedCall(t, h.base, http.MethodPut, "/api/budgets/storage/concurrent", h.ada, "org:admin", map[string]any{"amount": 2})
	require.Equal(t, http.StatusOK, status, set)

	status, refused := hostedCall(t, h.base, http.MethodPost, "/api/sticky-sandboxes", h.ada, "org:admin", map[string]any{"name": "builds"})
	assert.Equal(t, http.StatusTooManyRequests, status)
	assert.Contains(t, refused["error"], "this organization's sticky sandboxes hold 3 GiB of its 2 GiB storage budget, so it can't have another")

	status, body := hostedGet(t, h.base, "/api/sticky-sandboxes", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	assert.Contains(t, body, `"name":"cache"`, "the sandbox it has goes on")
	assert.Contains(t, body, `"storageBytes":3221225472`)
	assert.NotContains(t, body, `"name":"builds"`)
}
