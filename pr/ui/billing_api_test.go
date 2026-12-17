// Tests /api/billing: every member of a billed organization sees its plan's compute minutes,
// storage and sticky sandboxes with how much of each it uses.
package ui

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/flanksource/gavel/billing"
	"github.com/flanksource/gavel/budget"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEveryMemberSeesTheOrganizationsPlan(t *testing.T) {
	h := stickyHostedRuns(t, billed)
	start := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	end := start.AddDate(0, 1, 0)
	require.NoError(t, billing.Store{DB: h.db}.Save(t.Context(), h.org, billing.Subscription{Plan: "hobby", Status: "active", PeriodStart: start, PeriodEnd: &end}))
	require.NoError(t, h.db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, started_at, finished_at)
		VALUES (?, ?, 'agent', 'succeeded', 'substrate', now() - interval '10 minutes', now())`, uuid.New(), h.org).Error)

	status, body := hostedGet(t, h.base, "/api/billing", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var got BillingResponse
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	require.Len(t, got.Budgets, 3)
	minutes := got.Budgets[0]
	assert.Equal(t, budget.Minutes, minutes.Resource)
	assert.Equal(t, 200.0, minutes.Amount)
	assert.InDelta(t, 10, minutes.Used, 0.1)
	require.NotNil(t, minutes.Plan)
	assert.Equal(t, "Hobby", minutes.Plan.Name)
	require.NotNil(t, minutes.Plan.Resets)
	assert.True(t, end.Equal(*minutes.Plan.Resets))
	assert.Equal(t, budget.Storage, got.Budgets[1].Resource)
	assert.Equal(t, budget.StickySandboxes, got.Budgets[2].Resource)
	assert.Equal(t, 1.0, got.Budgets[2].Amount)
}

func TestBillingIsNotFoundWithoutIt(t *testing.T) {
	h := stickyHostedRuns(t)

	status, body := hostedGet(t, h.base, "/api/billing", h.grace)
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "gavel serve bills no organization: it runs without --billing")
}
