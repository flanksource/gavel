// Tests retention.Run against a migrated database and local blob stores: across two
// organizations, exactly the rows and blobs older than their window are deleted.
package retention

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/commons-db/blob"
	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func openRetentionDB(t *testing.T) *gorm.DB {
	t.Helper()
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, databasetest.Migrated("gavel_retention")).DSN())
	t.Setenv(database.EnvDisable, "")
	opened, err := database.Open(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	return opened.Gorm()
}

func putBlob(t *testing.T, store blob.Store, key string) {
	t.Helper()
	require.NoError(t, store.Write(context.Background(), key, strings.NewReader(key)))
}

func hasBlob(t *testing.T, store blob.Store, key string) bool {
	t.Helper()
	exists, err := store.Exists(context.Background(), key)
	require.NoError(t, err)
	return exists
}

func countRows(t *testing.T, db *gorm.DB, query string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, db.Raw(query, args...).Scan(&n).Error)
	return n
}

func TestRunDeletesWhatOutlivedItsWindow(t *testing.T) {
	db := openRetentionDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	old, fresh := now.Add(-90*24*time.Hour), now.Add(-24*time.Hour)
	local, other := tenant.LocalOrgID, uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Other')`, other, other.String()).Error)

	logs := blob.Local(t.TempDir())
	orgStore := func(org uuid.UUID) blob.Store { return blob.WithPrefix(logs, "orgs/"+org.String()+"/") }
	workDir, otherWorkDir := t.TempDir(), t.TempDir()
	workspace := func(_ uuid.UUID, dir string) (blob.Store, error) {
		return blob.Local(filepath.Join(dir, ".gavel")), nil
	}
	tracesRoot := t.TempDir()
	traceArchive := blob.Local(tracesRoot)

	// Job logs: two old ones in different orgs, a fresh one, and an old legacy row with no blob.
	for _, row := range []struct {
		org     uuid.UUID
		job     int64
		fetched time.Time
		key     string
	}{{local, 1, old, "joblogs/1.log.gz"}, {other, 1, old, "joblogs/1.log.gz"}, {local, 2, fresh, "joblogs/2.log.gz"}, {local, 3, old, ""}} {
		require.NoError(t, db.Exec(`INSERT INTO job_log_caches (org_id, job_id, repo, log_key, fetched_at) VALUES (?, ?, 'a/b', ?, ?)`, row.org, row.job, row.key, row.fetched).Error)
		if row.key != "" {
			putBlob(t, orgStore(row.org), row.key)
		}
	}

	// Test and lint runs. A sha-* row names the snapshot last.json points at, so only its row goes.
	localRuns, _ := workspace(local, workDir)
	otherRuns, _ := workspace(other, otherWorkDir)
	for _, row := range []struct {
		org     uuid.UUID
		dir     string
		store   blob.Store
		runID   string
		kind    string
		started time.Time
	}{
		{local, workDir, localRuns, "run-old", "test", old},
		{local, workDir, localRuns, "run-fresh", "test", fresh},
		{local, workDir, localRuns, "run-mixed-old", "test+lint", old},
		{local, workDir, localRuns, "sha-abc", "test", old},
		{other, otherWorkDir, otherRuns, "run-lint-old", "lint", old},
		{other, otherWorkDir, otherRuns, "run-lint-fresh", "lint", fresh},
	} {
		require.NoError(t, db.Exec(`INSERT INTO test_run_caches (org_id, workspace_dir, run_id, path, kind, started_ts, synced_at) VALUES (?, ?, ?, ?, ?, ?, now())`,
			row.org, row.dir, row.runID, filepath.Join(row.dir, ".gavel", row.runID+".json"), row.kind, row.started.UnixNano()).Error)
		putBlob(t, row.store, row.runID+".json")
	}
	putBlob(t, localRuns, "run-old.json.zst")
	putBlob(t, otherRuns, "run-lint-old.json.gz")

	// Linter executions.
	for _, executed := range []time.Time{old, fresh} {
		require.NoError(t, db.Exec(`INSERT INTO linter_executions (linter_name, work_dir, executed_at, duration_ms, violation_count, success) VALUES ('golangci-lint', '/w', ?, 1, 0, true)`, executed).Error)
	}

	// Sandbox runs: an old finished one with a log, a fresh one, and an unfinished old one, each
	// with an uploaded transcript.
	transcripts := t.TempDir()
	oldRun, freshRun, unfinished := uuid.New(), uuid.New(), uuid.New()
	for _, row := range []struct {
		id       uuid.UUID
		finished *time.Time
		key      string
	}{{oldRun, &old, "sandbox/" + oldRun.String() + ".log"}, {freshRun, &fresh, "sandbox/" + freshRun.String() + ".log"}, {unfinished, nil, ""}} {
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, log_key, created_at, finished_at) VALUES (?, ?, 'test', 'succeeded', 'container', ?, ?, ?)`,
			row.id, other, row.key, old, row.finished).Error)
		if row.key != "" {
			putBlob(t, orgStore(other), row.key)
		}
		transcript := filepath.Join(transcripts, other.String(), row.id.String(), "claude", "session.jsonl")
		require.NoError(t, os.MkdirAll(filepath.Dir(transcript), 0o755))
		require.NoError(t, os.WriteFile(transcript, []byte("{}\n"), 0o644))
	}

	// Archived trace stores, aged by run: an old one, a fresh one, and one whose files span the
	// cutoff, which stays whole. Other keys are not traces.
	traceFiles := map[string]time.Time{
		"workspaces/abc/traces/run-old/records.sqlite":      old,
		"workspaces/abc/traces/run-old/locks/probe.lock":    old,
		"workspaces/abc/traces/run-fresh/records.sqlite":    fresh,
		"workspaces/abc/traces/run-spanning/records.sqlite": old,
		"workspaces/abc/traces/run-spanning/index.sqlite":   fresh,
		"workspaces/abc/run-old.json":                       old,
	}
	for key, modified := range traceFiles {
		putBlob(t, traceArchive, key)
		require.NoError(t, os.Chtimes(filepath.Join(tracesRoot, filepath.FromSlash(key)), modified, modified))
	}

	// An old finished run of an org with no transcripts at all: neither its directory nor its
	// org's exists.
	untranscribed := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, log_key, created_at, finished_at) VALUES (?, ?, 'test', 'succeeded', 'container', '', ?, ?)`,
		untranscribed, local, old, old).Error)

	report, err := Run(ctx, db, Stores{Org: orgStore, Workspace: workspace, Traces: traceArchive, Transcripts: transcripts}, now)
	require.NoError(t, err)

	assert.Equal(t, Report{JobLogs: 3, TestRuns: 3, LintRuns: 1, Traces: 1, LinterExecutions: 1, SandboxRuns: 2}, report)

	assert.Equal(t, 1, countRows(t, db, `SELECT count(*) FROM job_log_caches`))
	assert.False(t, hasBlob(t, orgStore(local), "joblogs/1.log.gz"))
	assert.False(t, hasBlob(t, orgStore(other), "joblogs/1.log.gz"))
	assert.True(t, hasBlob(t, orgStore(local), "joblogs/2.log.gz"))

	var runs []string
	require.NoError(t, db.Raw(`SELECT run_id FROM test_run_caches ORDER BY run_id`).Scan(&runs).Error)
	assert.Equal(t, []string{"run-fresh", "run-lint-fresh"}, runs)
	assert.False(t, hasBlob(t, localRuns, "run-old.json"))
	assert.False(t, hasBlob(t, localRuns, "run-old.json.zst"))
	assert.False(t, hasBlob(t, localRuns, "run-mixed-old.json"))
	assert.True(t, hasBlob(t, localRuns, "sha-abc.json"), "the snapshot last.json may name stays")
	assert.True(t, hasBlob(t, localRuns, "run-fresh.json"))
	assert.False(t, hasBlob(t, otherRuns, "run-lint-old.json"))
	assert.False(t, hasBlob(t, otherRuns, "run-lint-old.json.gz"))
	assert.True(t, hasBlob(t, otherRuns, "run-lint-fresh.json"))

	assert.Equal(t, 1, countRows(t, db, `SELECT count(*) FROM linter_executions`))

	var sandbox []uuid.UUID
	require.NoError(t, db.Raw(`SELECT id FROM sandbox_runs ORDER BY created_at, id`).Scan(&sandbox).Error)
	assert.ElementsMatch(t, []uuid.UUID{freshRun, unfinished}, sandbox, "an unfinished run stays")
	assert.False(t, hasBlob(t, orgStore(other), "sandbox/"+oldRun.String()+".log"))
	assert.True(t, hasBlob(t, orgStore(other), "sandbox/"+freshRun.String()+".log"))
	assert.NoDirExists(t, filepath.Join(transcripts, other.String(), oldRun.String()), "a deleted run's transcripts go with it")
	assert.DirExists(t, filepath.Join(transcripts, other.String(), freshRun.String()))

	assert.False(t, hasBlob(t, traceArchive, "workspaces/abc/traces/run-old/records.sqlite"))
	assert.False(t, hasBlob(t, traceArchive, "workspaces/abc/traces/run-old/locks/probe.lock"), "an old run's store goes whole")
	assert.True(t, hasBlob(t, traceArchive, "workspaces/abc/traces/run-fresh/records.sqlite"))
	assert.True(t, hasBlob(t, traceArchive, "workspaces/abc/traces/run-spanning/records.sqlite"), "a run newer than the cutoff anywhere stays whole")
	assert.True(t, hasBlob(t, traceArchive, "workspaces/abc/traces/run-spanning/index.sqlite"))
	assert.True(t, hasBlob(t, traceArchive, "workspaces/abc/run-old.json"), "only trace stores are aged here")
}

func TestRunKeepsHowLongTheSandboxRunsItDeletesRan(t *testing.T) {
	db := openRetentionDB(t)
	now := time.Now().UTC()
	old := now.Add(-90 * 24 * time.Hour)
	alpha, beta := uuid.New(), uuid.New()
	for _, org := range []uuid.UUID{alpha, beta} {
		require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Org')`, org, org.String()).Error)
	}
	run := func(org uuid.UUID, started *time.Time, finished time.Time) {
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, log_key, created_at, started_at, finished_at) VALUES (?, ?, 'test', 'succeeded', 'container', '', ?, ?, ?)`,
			uuid.New(), org, finished, started, finished).Error)
	}
	deleted := func(org uuid.UUID) float64 {
		var seconds float64
		require.NoError(t, db.Raw(`SELECT COALESCE(sum(run_seconds), 0) FROM org_deleted_runs WHERE org_id = ?`, org).Scan(&seconds).Error)
		return seconds
	}
	started := old.Add(-10 * time.Minute)
	run(alpha, &started, old)
	run(beta, &started, old)
	run(alpha, nil, old) // failed before it started
	fresh := now.Add(-time.Hour)
	run(alpha, &fresh, now)

	report, err := Run(t.Context(), db, Stores{}, now)
	require.NoError(t, err)
	assert.Equal(t, 3, report.SandboxRuns)
	assert.InDelta(t, 600, deleted(alpha), 0.001, "only the deleted runs, each as long as it ran")
	assert.InDelta(t, 600, deleted(beta), 0.001)

	earlier := old.Add(-5 * time.Minute)
	run(alpha, &earlier, old)
	_, err = Run(t.Context(), db, Stores{}, now)
	require.NoError(t, err)
	assert.InDelta(t, 900, deleted(alpha), 0.001, "a later pass adds to what earlier ones kept")
}

func TestRunReportsAnInvalidWindow(t *testing.T) {
	db := openRetentionDB(t)
	setProperty(t, "retention.job_logs", "two months")
	_, err := Run(context.Background(), db, Stores{}, time.Now())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "retention.job_logs=two months")
}

func TestRunHonoursConfiguredWindows(t *testing.T) {
	db := openRetentionDB(t)
	setProperty(t, "retention.linter_executions", "1h")
	now := time.Now().UTC()
	require.NoError(t, db.Exec(`INSERT INTO linter_executions (linter_name, work_dir, executed_at, duration_ms, violation_count, success) VALUES ('x', '/w', ?, 1, 0, true)`, now.Add(-2*time.Hour)).Error)

	report, err := Run(context.Background(), db, Stores{}, now)
	require.NoError(t, err)
	assert.Equal(t, 1, report.LinterExecutions, "two hours is past a one-hour window")
}

func TestRunReportsAMissingBlobStore(t *testing.T) {
	db := openRetentionDB(t)
	require.NoError(t, db.Exec(`INSERT INTO job_log_caches (org_id, job_id, repo, log_key, fetched_at) VALUES (?, 1, 'a/b', 'joblogs/1.log.gz', ?)`,
		tenant.LocalOrgID, time.Now().Add(-90*24*time.Hour)).Error)

	_, err := Run(context.Background(), db, Stores{Org: func(uuid.UUID) blob.Store { return nil }}, time.Now())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no blob store for organization "+tenant.LocalOrgID.String())
	assert.Equal(t, 1, countRows(t, db, `SELECT count(*) FROM job_log_caches`), "the row stays with its blob")
}

func TestRunKeepsStorageHoursThreeDaysAndStorageDaysOverAYear(t *testing.T) {
	db := openRetentionDB(t)
	now := time.Now().UTC()
	peak := func(table string, age time.Duration) {
		require.NoError(t, db.Exec(`INSERT INTO `+table+` (org_id, start, max_bytes) VALUES (?, ?, 1)`, tenant.LocalOrgID, now.Add(-age)).Error)
	}
	day := 24 * time.Hour
	peak("org_storage_hours", 4*day)
	peak("org_storage_hours", 2*day)
	peak("org_storage_days", 401*day)
	peak("org_storage_days", 399*day)

	report, err := Run(context.Background(), db, Stores{}, now)
	require.NoError(t, err)
	assert.Equal(t, 1, report.StorageHours)
	assert.Equal(t, 1, report.StorageDays)
	assert.Equal(t, 1, countRows(t, db, `SELECT count(*) FROM org_storage_hours`), "hours chart windows of up to two days")
	assert.Equal(t, 1, countRows(t, db, `SELECT count(*) FROM org_storage_days`), "days chart longer windows, up to a year")
}

func TestRunKeepsUsageRollupsAsFarBackAsBudgetsReachAndDaysOverAYear(t *testing.T) {
	db := openRetentionDB(t)
	now := time.Now().UTC()
	day := 24 * time.Hour
	row := func(table string, age time.Duration, keys string, args ...any) {
		require.NoError(t, db.Exec(`INSERT INTO `+table+` (`+keys+`, start) VALUES (`+strings.Repeat("?, ", len(args))+`?)`,
			append(args, now.Add(-age))...).Error)
	}
	for _, age := range []time.Duration{33 * day, 31 * day} {
		row("org_model_turn_usage", age, "turn_id, model, org_id", uuid.New(), "claude", tenant.LocalOrgID)
		row("org_model_usage_hours", age, "org_id, model", tenant.LocalOrgID, "claude")
		row("org_usage_hours", age, "org_id", tenant.LocalOrgID)
	}
	for _, age := range []time.Duration{401 * day, 399 * day} {
		row("org_model_usage_days", age, "org_id, model", tenant.LocalOrgID, "claude")
		row("org_usage_days", age, "org_id", tenant.LocalOrgID)
	}

	report, err := Run(context.Background(), db, Stores{}, now)
	require.NoError(t, err)
	assert.Equal(t, 1, report.TurnUsage)
	assert.Equal(t, 2, report.UsageHours, "model and compute hours")
	assert.Equal(t, 2, report.UsageDays, "model and compute days")
	for _, table := range []string{"org_model_turn_usage", "org_model_usage_hours", "org_usage_hours"} {
		assert.Equal(t, 1, countRows(t, db, `SELECT count(*) FROM `+table), "%s: a budget reaches back up to 31 days", table)
	}
	for _, table := range []string{"org_model_usage_days", "org_usage_days"} {
		assert.Equal(t, 1, countRows(t, db, `SELECT count(*) FROM `+table), "%s: the chart's longest windows", table)
	}
}

// Retention deletes each of these by start in batches; without an index on it, each batch would
// scan the whole table.
func TestUsageTablesAreIndexedByWhenTheyStart(t *testing.T) {
	db := openRetentionDB(t)
	for _, table := range []string{"org_model_turn_usage", "org_model_usage_hours", "org_model_usage_days",
		"org_usage_hours", "org_usage_days", "org_storage_hours", "org_storage_days"} {
		assert.Equal(t, 1, countRows(t, db, `SELECT count(*) FROM pg_indexes WHERE tablename = ? AND indexdef LIKE '%USING btree (start)'`, table),
			"%s is indexed by start", table)
	}
}
