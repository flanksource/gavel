// Tests rolling closed UTC hours of every organization's runs and sticky sandboxes into the compute
// rollups: each hour's share matching the usage series, days summing their hours, and a re-roll
// replacing rather than adding.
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

// computeHour is one row of org_usage_hours or _days.
type computeHour struct {
	Start                                                          time.Time
	CoreSeconds, GiBSeconds, SandboxCoreSeconds, SandboxGiBSeconds float64
	RunSeconds                                                     float64
	RunsStarted                                                    int
}

// computeRollup is org's rows of table, the hours or the days, by start.
func computeRollup(t *testing.T, db *gorm.DB, table string, org uuid.UUID) map[time.Time]computeHour {
	t.Helper()
	var rows []computeHour
	require.NoError(t, db.Raw(`SELECT start, core_seconds, gib_seconds AS gi_b_seconds, sandbox_core_seconds,
		sandbox_gib_seconds AS sandbox_gi_b_seconds, run_seconds, runs_started FROM `+table+` WHERE org_id = ?`, org).Scan(&rows).Error)
	byStart := map[time.Time]computeHour{}
	for _, row := range rows {
		row.Start = row.Start.UTC()
		byStart[row.Start] = row
	}
	return byStart
}

func TestRollClosedHoursRollsEveryOrganizationsClosedHoursAsTheSeriesCountsThem(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	gib := int64(1 << 30)
	now := time.Now().UTC()
	current := now.Add(-platform.ComputeSettle).Truncate(time.Hour)
	first := current.Add(-3 * time.Hour)
	lifetime := 6 * time.Hour

	// Across an hour's edge; still running since two hours ago; and beta's in the first hour.
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", cpuMillicores: n(2000), memory: n(2 * gib), started: at(first.Add(30 * time.Minute)), finished: at(first.Add(90 * time.Minute))})
	addSizedRun(t, db, alpha, sizedRun{status: "running", cpuMillicores: n(500), memory: n(gib), started: at(current.Add(-110 * time.Minute))})
	addSizedRun(t, db, beta, sizedRun{status: "succeeded", cpuMillicores: n(1000), memory: n(gib), started: at(first.Add(10 * time.Minute)), finished: at(first.Add(20 * time.Minute))})
	// A sticky sandbox running for the last hour and a half.
	addStickySpan(t, db, alpha, 2000, 8*gib, current.Add(-90*time.Minute), nil)

	require.NoError(t, db.Exec(`INSERT INTO usage_rollup_progress (name, at) VALUES ('compute_hours', ?)`, first).Error)
	hours, err := store.RollClosedHours(t.Context(), lifetime)
	require.NoError(t, err)
	assert.Equal(t, 3, hours)

	series, err := store.OrgUsageSeries(t.Context(), alpha, first, current, lifetime)
	require.NoError(t, err)
	rolled := computeRollup(t, db, "org_usage_hours", alpha)
	runsStarted := map[time.Time]int{first: 1, current.Add(-2 * time.Hour): 1}
	for _, bucket := range series.Buckets {
		start := bucket.Start.UTC()
		assert.InDelta(t, bucket.CoreSeconds, rolled[start].CoreSeconds, 1e-6, start)
		assert.InDelta(t, bucket.GiBSeconds, rolled[start].GiBSeconds, 1e-6, start)
		assert.InDelta(t, bucket.SandboxCoreSeconds, rolled[start].SandboxCoreSeconds, 1e-6, start)
		assert.InDelta(t, bucket.SandboxGiBSeconds, rolled[start].SandboxGiBSeconds, 1e-6, start)
		assert.Equal(t, runsStarted[start], rolled[start].RunsStarted, start)
	}
	assert.NotContains(t, rolled, current, "the hour still open is left for a later pass")
	assert.InDelta(t, 600.0, computeRollup(t, db, "org_usage_hours", beta)[first].CoreSeconds, 1e-6)

	var total float64
	for _, hour := range rolled {
		total += hour.CoreSeconds
	}
	var days float64
	for _, day := range computeRollup(t, db, "org_usage_days", alpha) {
		days += day.CoreSeconds
	}
	assert.InDelta(t, total, days, 1e-6, "the days sum their hours")

	// A pass with nothing newly closed rolls nothing; rolling the same hours again replaces them.
	hours, err = store.RollClosedHours(t.Context(), lifetime)
	require.NoError(t, err)
	assert.Zero(t, hours)
	require.NoError(t, db.Exec(`UPDATE usage_rollup_progress SET at = ? WHERE name = 'compute_hours'`, first).Error)
	_, err = store.RollClosedHours(t.Context(), lifetime)
	require.NoError(t, err)
	assert.Equal(t, rolled, computeRollup(t, db, "org_usage_hours", alpha))
}

func TestRollClosedHoursCountsHowLongEveryRunRanInEachHour(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	gib := int64(1 << 30)
	now := time.Now().UTC()
	current := now.Add(-platform.ComputeSettle).Truncate(time.Hour)
	first := current.Add(-3 * time.Hour)
	lifetime := 6 * time.Hour

	// Across an hour's edge at a size; ten minutes with no size of its own, as in a sticky sandbox;
	// and running since 110 minutes before the hour still open.
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", cpuMillicores: n(2000), memory: n(2 * gib), started: at(first.Add(30 * time.Minute)), finished: at(first.Add(90 * time.Minute))})
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", started: at(first.Add(5 * time.Minute)), finished: at(first.Add(15 * time.Minute))})
	addSizedRun(t, db, alpha, sizedRun{status: "running", started: at(current.Add(-110 * time.Minute))})
	// An hour with only a run of no size still gets its row.
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", started: at(first.Add(-time.Hour)), finished: at(first.Add(-50 * time.Minute))})

	require.NoError(t, db.Exec(`INSERT INTO usage_rollup_progress (name, at) VALUES ('compute_hours', ?)`, first.Add(-time.Hour)).Error)
	_, err := store.RollClosedHours(t.Context(), lifetime)
	require.NoError(t, err)

	hours := computeRollup(t, db, "org_usage_hours", alpha)
	// The running run started 70 minutes into the first hour.
	want := map[time.Time]float64{first.Add(-time.Hour): 600, first: 1800 + 600, first.Add(time.Hour): 1800 + 3000, first.Add(2 * time.Hour): 3600}
	for start, seconds := range want {
		assert.InDelta(t, seconds, hours[start].RunSeconds, 1e-6, start)
	}
	assert.Len(t, hours, len(want))
	assert.Equal(t, 1, hours[first].RunsStarted, "runs started still counts the sized runs")
	var days float64
	for _, day := range computeRollup(t, db, "org_usage_days", alpha) {
		days += day.RunSeconds
	}
	assert.InDelta(t, 600+2400+4800+3600, days, 1e-6, "the days sum their hours")
}

func TestRollClosedHoursStartsAsFarBackAsBudgetsReach(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	hours, err := store.RollClosedHours(t.Context(), time.Hour)
	require.NoError(t, err)
	assert.InDelta(t, platform.UsageHoursWindow.Hours(), float64(hours), 2, "a first pass rolls every hour the rollups keep")
}

func TestRollingAnHourReadsOnlyTheRunsThatCanReachIt(t *testing.T) {
	db := openDB(t)
	// Long histories: 20000 runs and 20000 sticky sandbox spans each over the last 70 days for two
	// organizations, of which an hour's roll reaches a handful.
	for _, slug := range []string{"alpha", "beta"} {
		org := addOrg(t, db, issuer, "org_"+slug, slug, slug)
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
	hour := time.Now().UTC().Truncate(time.Hour).Add(-2 * time.Hour)
	args := map[string]any{"from": hour, "to": hour.Add(time.Hour), "lifetime": 3600.0}
	var plan []string
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return tx.Raw(`EXPLAIN `+platform.RollHoursQuery, args).Scan(&plan).Error
	}))
	joined := strings.Join(plan, "\n")
	assert.NotContains(t, joined, "Seq Scan on sandbox_runs", "only runs started since the hour less a run's lifetime can reach it:\n%s", joined)
	assert.NotContains(t, joined, "Seq Scan on sticky_sandbox_spans", "only spans running or ended since the hour can reach it:\n%s", joined)
}

func TestRollClosedHoursCountsOnlyRunsThatRanAsOrgUsageDoes(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	hour := time.Now().UTC().Add(-platform.ComputeSettle).Truncate(time.Hour).Add(-time.Hour)
	// Refused or failed as it started: it held nothing, so OrgUsage doesn't count it as a run.
	addSizedRun(t, db, alpha, sizedRun{status: "failed", cpuMillicores: n(1000), memory: n(1 << 30), started: at(hour.Add(time.Minute)), finished: at(hour.Add(time.Minute))})
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", cpuMillicores: n(1000), memory: n(1 << 30), started: at(hour.Add(2 * time.Minute)), finished: at(hour.Add(3 * time.Minute))})
	require.NoError(t, db.Exec(`INSERT INTO usage_rollup_progress (name, at) VALUES ('compute_hours', ?)`, hour).Error)

	_, err := store.RollClosedHours(t.Context(), time.Hour)
	require.NoError(t, err)
	usage, err := store.OrgUsage(t.Context(), alpha, hour, time.Hour)
	require.NoError(t, err)
	assert.Equal(t, usage.Compute.Runs, computeRollup(t, db, "org_usage_hours", alpha)[hour].RunsStarted)
}
