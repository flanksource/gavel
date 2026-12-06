// Tests serve's usage rollups loop: it recounts Captain's model calls and rolls closed hours of runs
// into the rollups at startup and every usage.rollup.interval, and refuses an interval it can't read.
package main

import (
	"context"
	"testing"
	"time"

	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/commons/properties"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestStartUsageRollupsRecountsModelCallsAtStartupAndThenEveryInterval(t *testing.T) {
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_serve_usage_rollups"}).DSN())
	t.Setenv(database.EnvDisable, "")
	opened, err := database.Open(t.Context(), database.WithMigrations())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	properties.Set("usage.rollup.interval", "200ms")
	t.Cleanup(func() { properties.Set("usage.rollup.interval", "") })

	session := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO captain_sessions (id, source) VALUES (?, 'test')`, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO session_owners (session_id, org_id) VALUES (?, ?)`, session, tenant.LocalOrgID).Error)
	call := func(index int) {
		t.Helper()
		turn := uuid.New()
		require.NoError(t, db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, ?, 'ended')`, turn, session, index).Error)
		require.NoError(t, db.Exec(`INSERT INTO captain_model_calls (turn_id, call_index, model, provider, currency, input_tokens, input_cost)
			VALUES (?, 0, 'claude-sonnet', 'anthropic', 'USD', 10, 1)`, turn).Error)
	}
	counted := func() int {
		var input int
		require.NoError(t, db.Raw(`SELECT COALESCE(sum(input), 0) FROM org_model_usage_hours WHERE org_id = ?`, tenant.LocalOrgID).Scan(&input).Error)
		return input
	}
	call(0)
	// An hour at one core, two hours ago.
	started := time.Now().UTC().Truncate(time.Hour).Add(-2 * time.Hour)
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, cpu_millicores, memory_bytes, started_at, finished_at)
		VALUES (?, ?, 'agent', 'succeeded', 'substrate', 1000, 1073741824, ?, ?)`, uuid.New(), tenant.LocalOrgID, started, started.Add(time.Hour)).Error)
	coreSeconds := func() float64 {
		var seconds float64
		require.NoError(t, db.Raw(`SELECT COALESCE(sum(core_seconds), 0) FROM org_usage_hours WHERE org_id = ?`, tenant.LocalOrgID).Scan(&seconds).Error)
		return seconds
	}

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	require.NoError(t, startUsageRollups(ctx, db, 6*time.Hour))
	require.Eventually(t, func() bool { return counted() == 10 }, 5*time.Second, 20*time.Millisecond, "the startup pass counts it")
	require.Eventually(t, func() bool { return coreSeconds() == 3600 }, 5*time.Second, 20*time.Millisecond, "and rolls the closed hours")

	call(1)
	require.Eventually(t, func() bool { return counted() == 20 }, 5*time.Second, 20*time.Millisecond, "a later pass counts the next one")
}

func TestStartUsageRollupsReportsAnInvalidInterval(t *testing.T) {
	properties.Set("usage.rollup.interval", "often")
	t.Cleanup(func() { properties.Set("usage.rollup.interval", "") })
	err := startUsageRollups(context.Background(), (*gorm.DB)(nil), time.Hour)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "usage.rollup.interval=often")
}
