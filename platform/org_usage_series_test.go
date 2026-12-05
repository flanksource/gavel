// Tests an organization's usage over a window split into hour or day buckets: where the buckets
// start, each bucket's share of runs and sticky sandboxes that cross its edges, and that the
// buckets add up to the organization's usage in the window, which its budgets count.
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

func utc(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return parsed
}

func TestASeriesIsDrawnInHoursUpToTwoDaysAndInDaysBeyond(t *testing.T) {
	from := utc("2026-12-01T05:00:00Z")
	assert.Equal(t, platform.Hour, platform.SeriesStep(from, from.Add(48*time.Hour)))
	assert.Equal(t, platform.Day, platform.SeriesStep(from, from.Add(49*time.Hour)))
}

func TestSeriesEdgesAreTheWindowsEndsAndEveryWholeHourOrUTCMidnightBetween(t *testing.T) {
	assert.Equal(t, []time.Time{utc("2026-12-01T10:30:00Z"), utc("2026-12-01T11:00:00Z"), utc("2026-12-01T12:00:00Z"), utc("2026-12-01T13:00:00Z"), utc("2026-12-01T13:10:00Z")},
		platform.SeriesEdges(utc("2026-12-01T10:30:00Z"), utc("2026-12-01T13:10:00Z"), platform.Hour))
	assert.Equal(t, []time.Time{utc("2026-12-01T11:00:00Z"), utc("2026-12-01T12:00:00Z")},
		platform.SeriesEdges(utc("2026-12-01T11:00:00Z"), utc("2026-12-01T12:00:00Z"), platform.Hour), "a window on whole hours is one bucket, not two")
	assert.Equal(t, []time.Time{utc("2026-12-01T05:00:00Z"), utc("2026-12-02T00:00:00Z"), utc("2026-12-03T00:00:00Z"), utc("2026-12-03T10:00:00Z")},
		platform.SeriesEdges(utc("2026-12-01T05:00:00Z"), utc("2026-12-03T10:00:00Z"), platform.Day))
	ist := time.FixedZone("IST", 5*3600+1800)
	assert.Equal(t, []time.Time{utc("2026-12-01T20:00:00Z"), utc("2026-12-02T00:00:00Z"), utc("2026-12-02T06:00:00Z")},
		platform.SeriesEdges(utc("2026-12-01T20:00:00Z").In(ist), utc("2026-12-02T06:00:00Z").In(ist), platform.Day), "days end at UTC midnight, as budget windows do")
}

// addStickySpan is a span of one of org's sticky sandboxes at a size, running until ended, or still
// running when nil.
func addStickySpan(t *testing.T, db *gorm.DB, org uuid.UUID, cpuMillicores, memory int64, started time.Time, ended *time.Time) {
	t.Helper()
	sandbox := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sticky_sandboxes (id, org_id, name, environment, status) VALUES (?, ?, ?, ?, 'ready')`,
		sandbox, org, "cache-"+sandbox.String()[:8], "gavel-sandbox-"+sandbox.String()).Error)
	require.NoError(t, db.Exec(`INSERT INTO sticky_sandbox_spans (sandbox_id, org_id, cpu_millicores, memory_bytes, started_at, ended_at)
		VALUES (?, ?, ?, ?, ?, ?)`, sandbox, org, cpuMillicores, memory, started, ended).Error)
}

func TestTheSeriesSplitsUseAtItsBucketsEdgesAndAddsUpToTheWindowsUsage(t *testing.T) {
	db := openDB(t)
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	gib := int64(1 << 30)
	hour := time.Now().UTC().Truncate(time.Hour)
	from := hour.Add(-4*time.Hour + 20*time.Minute)
	lifetime := 6 * time.Hour

	// Half an hour at 1 core and 2 GiB, a quarter of it on each side of an hour's edge.
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", cpuMillicores: n(1000), memory: n(2 * gib), started: at(hour.Add(-2*time.Hour - 15*time.Minute)), finished: at(hour.Add(-time.Hour - 45*time.Minute))})
	// Begun before the window, so only its half hour in it counts.
	addSizedRun(t, db, alpha, sizedRun{status: "failed", cpuMillicores: n(2000), memory: n(4 * gib), started: at(from.Add(-30 * time.Minute)), finished: at(from.Add(30 * time.Minute))})
	// Still running, at half a core.
	addSizedRun(t, db, alpha, sizedRun{status: "running", cpuMillicores: n(500), memory: n(gib), started: at(hour.Add(-10 * time.Minute))})
	addSizedRun(t, db, beta, sizedRun{status: "running", cpuMillicores: n(8000), memory: n(8 * gib), started: at(hour.Add(-time.Hour))})
	// A sticky sandbox running for the last hour and a half, at 2 cores and 8 GiB.
	addStickySpan(t, db, alpha, 2000, 8*gib, hour.Add(-90*time.Minute), nil)

	owned := addSession(t, db, nil, &alpha)
	other := addSession(t, db, nil, &beta)
	addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, output: 20, listCost: 0.5, at: hour.Add(-2*time.Hour + 5*time.Minute)})
	addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 40, listCost: 0.25, at: hour.Add(-2*time.Hour + 50*time.Minute)})
	addCall(t, db, owned, modelCall{model: "gpt-5", provider: "openai", currency: "USD", input: 7, listCost: 1, at: time.Now()})
	addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 1000, listCost: 100, at: from.Add(-time.Minute)})
	addCall(t, db, other, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 2, listCost: 2, at: hour.Add(-time.Hour)})

	store := platform.Store{DB: db, Issuer: issuer}
	to := time.Now()
	series, err := store.OrgUsageSeries(t.Context(), alpha, from, to, lifetime)
	require.NoError(t, err)
	usage, err := store.OrgUsage(t.Context(), alpha, from, lifetime)
	require.NoError(t, err)

	assert.Equal(t, platform.Hour, series.Step)
	require.Len(t, series.Buckets, 5, "from 20 past, four hours to this one, and this one so far")
	starts := make([]time.Time, 0, len(series.Buckets))
	for _, bucket := range series.Buckets {
		starts = append(starts, bucket.Start.UTC())
	}
	assert.Equal(t, []time.Time{from, hour.Add(-3 * time.Hour), hour.Add(-2 * time.Hour), hour.Add(-time.Hour), hour}, starts)

	assert.InDelta(t, 1800*2, series.Buckets[0].CoreSeconds, 1, "the half hour of the run begun before the window")
	assert.InDelta(t, 900*1, series.Buckets[1].CoreSeconds, 1, "the quarter hour before the edge")
	assert.InDelta(t, 900*1+1800*2, series.Buckets[2].CoreSeconds, 1, "the quarter hour after the edge, and the sticky sandbox's first half hour")
	assert.InDelta(t, 1800*2, series.Buckets[2].SandboxCoreSeconds, 1)
	assert.InDelta(t, 900*2+1800*8, series.Buckets[2].GiBSeconds, 1)
	assert.Equal(t, []platform.ModelSpend{{Model: "claude-sonnet", Counted: 160, CostUSD: 0.75}}, series.Buckets[2].Models, "both calls of that hour, by model")
	assert.Equal(t, []platform.ModelSpend{}, series.Buckets[1].Models, "an hour without calls has none, not null")

	var core, gibSeconds, sandboxCore float64
	counted, cost := map[string]int64{}, map[string]float64{}
	for _, bucket := range series.Buckets {
		core += bucket.CoreSeconds
		gibSeconds += bucket.GiBSeconds
		sandboxCore += bucket.SandboxCoreSeconds
		for _, model := range bucket.Models {
			counted[model.Model] += model.Counted
			cost[model.Model] += model.CostUSD
		}
	}
	assert.InDelta(t, usage.Compute.CoreSeconds, core, 2, "the buckets add up to what the budgets count")
	assert.InDelta(t, usage.Compute.GiBSeconds, gibSeconds, 8)
	assert.InDelta(t, usage.Compute.Sandboxes.CoreSeconds, sandboxCore, 2)
	require.Len(t, usage.Models, 2)
	for _, model := range usage.Models {
		assert.Equal(t, model.Counted, counted[model.Model], model.Model)
		assert.InDelta(t, model.CostUSD, cost[model.Model], 1e-9, model.Model)
	}
}

func TestEachBucketHoldsTheMostStorageItsOrganizationHeldInIt(t *testing.T) {
	db := openDB(t)
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	gib := int64(1 << 30)
	peak := func(table string, org uuid.UUID, start time.Time, bytes int64) {
		require.NoError(t, db.Exec(`INSERT INTO `+table+` (org_id, start, max_bytes) VALUES (?, ?, ?)`, org, start, bytes).Error)
	}
	hour := time.Now().UTC().Truncate(time.Hour)
	peak("org_storage_hours", alpha, hour.Add(-2*time.Hour), 3*gib)
	peak("org_storage_hours", alpha, hour, 5*gib)
	peak("org_storage_hours", beta, hour.Add(-time.Hour), 9*gib)
	today := time.Date(hour.Year(), hour.Month(), hour.Day(), 0, 0, 0, 0, time.UTC)
	peak("org_storage_days", alpha, today.AddDate(0, 0, -3), 7*gib)

	store := platform.Store{DB: db, Issuer: issuer}
	hours, err := store.OrgUsageSeries(t.Context(), alpha, hour.Add(-2*time.Hour-30*time.Minute), time.Now(), time.Hour)
	require.NoError(t, err)
	require.Len(t, hours.Buckets, 4)
	var held []*int64
	for _, bucket := range hours.Buckets {
		held = append(held, bucket.StorageBytes)
	}
	assert.Equal(t, []*int64{nil, n(3 * gib), nil, n(5 * gib)}, held, "an hour nothing was measured in holds none, not zero")

	days, err := store.OrgUsageSeries(t.Context(), alpha, today.AddDate(0, 0, -5), time.Now(), time.Hour)
	require.NoError(t, err)
	assert.Equal(t, platform.Day, days.Step)
	require.NotNil(t, days.Buckets[2].StorageBytes)
	assert.Equal(t, 7*gib, *days.Buckets[2].StorageBytes)
}

func TestTheSeriesReadsOnlyTheRunsThatCanReachItsWindow(t *testing.T) {
	db := openDB(t)
	org := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	other := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	// Long histories: 20000 runs each over the last 70 days, of which a day's window reaches a few hundred.
	for _, o := range []uuid.UUID{org, other} {
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, template, cpu_millicores, memory_bytes, created_at, started_at, finished_at)
			SELECT gen_random_uuid(), ?, 'agent', 'succeeded', 'substrate', 'gavel-org-x', 1000, 1073741824,
				now() - i * interval '5 minutes', now() - i * interval '5 minutes', now() - i * interval '5 minutes' + interval '2 minutes'
			FROM generate_series(1, 20000) AS i`, o).Error)
	}
	require.NoError(t, db.Exec(`ANALYZE sandbox_runs`).Error)
	from, to := time.Now().Add(-24*time.Hour), time.Now()
	args := map[string]any{"org": org, "from": from, "edges": platform.EdgesArray(platform.SeriesEdges(from, to, platform.Hour)), "lifetime": 3600.0}
	var plan []string
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return tx.Raw(`EXPLAIN `+platform.OrgSpansSeriesQuery, args).Scan(&plan).Error
	}))
	joined := strings.Join(plan, "\n")
	assert.Contains(t, joined, "sandbox_runs_org_started_idx", "only runs started since the window's start less a run's lifetime can count:\n%s", joined)
}
