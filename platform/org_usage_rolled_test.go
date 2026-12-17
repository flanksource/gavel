// Tests reading an organization's usage in a window from the rollups: equal to OrgUsage, which reads
// the raw tables, apart from model calls in the window's first hour, which count whole.
package platform_test

import (
	"strings"
	"testing"
	"time"

	"github.com/flanksource/gavel/platform"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// assertSameUsage asserts got is want, give or take the moments between their reads of running
// runs and sticky sandboxes.
func assertSameUsage(t *testing.T, want, got platform.OrgUsage) {
	t.Helper()
	assert.InDelta(t, want.Compute.CoreSeconds, got.Compute.CoreSeconds, 1, "core-seconds")
	assert.InDelta(t, want.Compute.GiBSeconds, got.Compute.GiBSeconds, 1, "GiB-seconds")
	assert.InDelta(t, want.Compute.Sandboxes.CoreSeconds, got.Compute.Sandboxes.CoreSeconds, 1, "sticky sandboxes' core-seconds")
	assert.InDelta(t, want.Compute.Sandboxes.GiBSeconds, got.Compute.Sandboxes.GiBSeconds, 1, "sticky sandboxes' GiB-seconds")
	assert.InDelta(t, want.Compute.RunSeconds, got.Compute.RunSeconds, 1, "run seconds")
	assert.Equal(t, want.Compute.Runs, got.Compute.Runs, "runs")
	assert.Equal(t, want.Compute.Running, got.Compute.Running)
	assert.Equal(t, want.Compute.Sandboxes.Running, got.Compute.Sandboxes.Running)
	assert.Equal(t, want.Tokens, got.Tokens)
	assert.InDelta(t, want.CostUSD, got.CostUSD, 1e-9)
	assert.Equal(t, want.Calls, got.Calls)
	assert.Equal(t, want.OtherCurrencyCalls, got.OtherCurrencyCalls)
	assert.Equal(t, want.StorageBytes, got.StorageBytes)
	require.Len(t, got.Models, len(want.Models))
	for i := range want.Models {
		assert.Equal(t, want.Models[i].Model, got.Models[i].Model)
		assert.Equal(t, want.Models[i].Counted, got.Models[i].Counted, want.Models[i].Model)
		assert.InDelta(t, want.Models[i].CostUSD, got.Models[i].CostUSD, 1e-9, want.Models[i].Model)
	}
}

func TestRolledUpOrgUsageIsOrgUsage(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	gib := int64(1 << 30)
	now := time.Now().UTC()
	lifetime := 6 * time.Hour
	// Mid-hour, a little over two days back, so the window takes in whole days, whole hours and
	// parts of hours at both ends.
	since := now.Add(-50 * time.Hour).Truncate(time.Hour).Add(20 * time.Minute)
	midnight := now.Truncate(24 * time.Hour)

	addSizedRun(t, db, alpha, sizedRun{status: "failed", cpuMillicores: n(2000), memory: n(4 * gib), started: at(since.Add(-30 * time.Minute)), finished: at(since.Add(30 * time.Minute))})
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", cpuMillicores: n(1000), memory: n(2 * gib), started: at(midnight.Add(-30 * time.Minute)), finished: at(midnight.Add(30 * time.Minute))})
	addSizedRun(t, db, alpha, sizedRun{status: "failed", cpuMillicores: n(1000), memory: n(gib), started: at(since.Add(3 * time.Hour)), finished: at(since.Add(3 * time.Hour))})
	addSizedRun(t, db, alpha, sizedRun{status: "running", cpuMillicores: n(500), memory: n(gib), started: at(now.Add(-3 * time.Hour))})
	// Runs with no size of their own, as in a sticky sandbox: across the window's start, across
	// midnight, and still running.
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", started: at(since.Add(-10 * time.Minute)), finished: at(since.Add(40 * time.Minute))})
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", started: at(midnight.Add(-15 * time.Minute)), finished: at(midnight.Add(25 * time.Minute))})
	addSizedRun(t, db, alpha, sizedRun{status: "running", started: at(now.Add(-70 * time.Minute))})
	addSizedRun(t, db, beta, sizedRun{status: "succeeded", cpuMillicores: n(8000), memory: n(8 * gib), started: at(since.Add(time.Hour)), finished: at(since.Add(2 * time.Hour))})
	addStickySpan(t, db, alpha, 2000, 8*gib, since.Add(-time.Hour), at(now.Add(-20*time.Hour)))
	addStickySpan(t, db, alpha, 1000, 2*gib, now.Add(-5*time.Hour), nil)

	owned := addSession(t, db, nil, &alpha)
	other := addSession(t, db, nil, &beta)
	firstWhole := since.Truncate(time.Hour).Add(time.Hour)
	addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, output: 20, cacheW: 300, listCost: 0.5, at: firstWhole.Add(5 * time.Minute)})
	addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 10, listCost: 9, providerCostUSD: 0.25, at: midnight.Add(-time.Minute)})
	addCall(t, db, owned, modelCall{model: "gpt-5", provider: "openai", currency: "EUR", input: 7, reasoning: 3, listCost: 4, at: now})
	addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 1000, listCost: 100, at: since.Add(-2 * time.Hour)})
	addCall(t, db, other, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 2, listCost: 2, at: firstWhole})

	_, err := store.RollClosedHours(t.Context(), lifetime)
	require.NoError(t, err)
	_, err = store.RecountChangedCalls(t.Context())
	require.NoError(t, err)

	want, err := store.OrgUsage(t.Context(), alpha, since, lifetime)
	require.NoError(t, err)
	got, err := store.RolledUpOrgUsage(t.Context(), alpha, since, lifetime)
	require.NoError(t, err)
	assertSameUsage(t, want, got)
	assert.Equal(t, since, got.Since)

	// A window within the hours not rolled up yet reads the raw tables alone.
	recent := now.Add(-2 * time.Minute)
	want, err = store.OrgUsage(t.Context(), alpha, recent, lifetime)
	require.NoError(t, err)
	got, err = store.RolledUpOrgUsage(t.Context(), alpha, recent, lifetime)
	require.NoError(t, err)
	assertSameUsage(t, want, got)
}

func TestRolledUpOrgUsageCountsTheWindowsFirstHoursCallsWhole(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	since := time.Now().UTC().Add(-3 * time.Hour).Truncate(time.Hour).Add(30 * time.Minute)
	owned := addSession(t, db, nil, &alpha)
	addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, listCost: 1, at: since.Add(-10 * time.Minute)})
	_, err := store.RecountChangedCalls(t.Context())
	require.NoError(t, err)
	_, err = store.RollClosedHours(t.Context(), time.Hour)
	require.NoError(t, err)

	got, err := store.RolledUpOrgUsage(t.Context(), alpha, since, time.Hour)
	require.NoError(t, err)
	assert.Equal(t, int64(100), got.Tokens.Input, "the rollups keep calls by the hour, so a window starting mid-hour counts that hour's calls")
}

func TestRolledUpOrgUsageReadsTheRawTablesUntilBothRollupsHaveRun(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	since := time.Now().UTC().Add(-3 * time.Hour).Truncate(time.Hour).Add(30 * time.Minute)
	owned := addSession(t, db, nil, &alpha)
	addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, listCost: 1, at: since.Add(-10 * time.Minute)})
	addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 7, listCost: 1, at: since.Add(time.Hour)})
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", cpuMillicores: n(1000), memory: n(1 << 30), started: at(since), finished: at(since.Add(time.Hour))})
	_, err := store.RecountChangedCalls(t.Context())
	require.NoError(t, err)

	want, err := store.OrgUsage(t.Context(), alpha, since, time.Hour)
	require.NoError(t, err)
	got, err := store.RolledUpOrgUsage(t.Context(), alpha, since, time.Hour)
	require.NoError(t, err)
	assertSameUsage(t, want, got)
}

// A sticky span can run for any length of time, so the window's partial first hour reads the
// organization's spans that started before it, as OrgUsage reads them all; spans are few, ending only
// when an environment is deleted, replaced, found gone or crashes. The rest read only what can reach
// the hours they count.
func TestRolledUpOrgUsageReadsOnlyTheRawRowsThatCanReachTheHoursNotRolledUp(t *testing.T) {
	db := openDB(t)
	// A long history for the organization read and a busier one beside it: runs and sticky sandbox
	// spans every five minutes for 70 days, of which an hour's tail reaches a handful.
	var org uuid.UUID
	for _, slug := range []string{"alpha", "busy"} {
		org = addOrg(t, db, issuer, "org_"+slug, slug, slug)
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, template, cpu_millicores, memory_bytes, created_at, started_at, finished_at)
			SELECT gen_random_uuid(), ?, 'agent', 'succeeded', 'substrate', 'gavel-org-x', 1000, 1073741824,
				now() - i * interval '5 minutes', now() - i * interval '5 minutes', now() - i * interval '5 minutes' + interval '2 minutes'
			FROM generate_series(1, 20000) AS i`, org).Error)
		sandbox := uuid.New()
		require.NoError(t, db.Exec(`INSERT INTO sticky_sandboxes (id, org_id, name, environment, status) VALUES (?, ?, 'cache', ?, 'ready')`,
			sandbox, org, "gavel-sandbox-"+sandbox.String()).Error)
		require.NoError(t, db.Exec(`INSERT INTO sticky_sandbox_spans (sandbox_id, org_id, cpu_millicores, memory_bytes, started_at, ended_at)
			SELECT ?, ?, 1000, 1073741824, now() - i * interval '5 minutes', now() - i * interval '5 minutes' + interval '2 minutes'
			FROM generate_series(1, 20000) AS i`, sandbox, org).Error)
	}
	require.NoError(t, db.Exec(`ANALYZE sandbox_runs`).Error)
	require.NoError(t, db.Exec(`ANALYZE sticky_sandbox_spans`).Error)
	rolled := time.Now().UTC().Truncate(time.Hour)
	since := rolled.Add(-30*24*time.Hour + 20*time.Minute)
	for name, read := range map[string]struct {
		query string
		args  map[string]any
		// bounded is whether every row it reads can reach its hours.
		bounded bool
	}{
		"the CPU and memory of the hours not rolled up": {platform.OrgRangeQuery, map[string]any{"org": org, "from": rolled, "to": time.Now(), "lifetime": 3600.0}, true},
		"the CPU and memory of the window's first hour": {platform.OrgRangeQuery, map[string]any{"org": org, "from": since, "to": since.Truncate(time.Hour).Add(time.Hour), "lifetime": 3600.0}, false},
		"the runs the rollups don't count":              {platform.UnrolledRunsQuery, map[string]any{"org": org, "since": since, "first": since.Truncate(time.Hour).Add(time.Hour), "rolled": rolled, "lifetime": 3600.0}, true},
	} {
		var plan []string
		require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
			return tx.Raw(`EXPLAIN ANALYZE `+read.query, read.args).Scan(&plan).Error
		}))
		joined := strings.Join(plan, "\n")
		for _, line := range plan {
			if read.bounded && strings.Contains(line, "Rows Removed by Filter") {
				removed := strings.TrimSpace(line[strings.LastIndex(line, ":")+1:])
				assert.Less(t, len(removed), 4, "%s reads rows it throws away:\n%s", name, joined)
			}
		}
		assert.NotContains(t, joined, "Seq Scan", "%s:\n%s", name, joined)
	}
}
