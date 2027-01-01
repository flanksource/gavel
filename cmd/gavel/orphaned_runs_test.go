// Hosted serve reclaims the prompt runs whose driver is gone, such as the runs a deploy's old pod
// left running, and leaves the runs a live process drives or that wait on an answer.
package main

import (
	"context"
	"strings"
	"testing"
	"time"

	captaindb "github.com/flanksource/captain/pkg/database"
	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/logtest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestHostedServeReclaimsTheRunsADeployLeftWithoutADriver(t *testing.T) {
	original := orphanedRunInterval
	orphanedRunInterval = 50 * time.Millisecond
	t.Cleanup(func() { orphanedRunInterval = original })
	logged := logtest.Capture(t)
	fixture := newHostedFixture(t)
	db := fixture.db.Gorm()

	orphaned := insertDrivenRun(t, db, captaindb.PromptRunStateRunning, 5*time.Minute)
	driven := insertDrivenRun(t, db, captaindb.PromptRunStateRunning, 10*time.Second)
	waiting := insertDrivenRun(t, db, captaindb.PromptRunStateWaiting, 5*time.Minute)

	runs, err := captaindb.Use(db)
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		run, err := runs.GetPromptRun(t.Context(), orphaned)
		require.NoError(t, err)
		return run.State == captaindb.PromptRunStateCancelled
	}, 10*time.Second, 50*time.Millisecond, "hosted serve reclaims the run whose driver stopped reporting")
	run, err := runs.GetPromptRun(t.Context(), orphaned)
	require.NoError(t, err)
	assert.Contains(t, run.Error, "reclaimed: ")
	assert.Contains(t, run.Error, "gavel-old-pod")
	require.Eventually(t, func() bool {
		return strings.Contains(logged.String(), "reclaimed 1 prompt runs whose driver is gone")
	}, 10*time.Second, 50*time.Millisecond, "hosted serve says how many runs it reclaimed: %s", logged.String())
	assert.Contains(t, logged.String(), "reclaimed orphaned prompt run "+orphaned.String())

	for id, state := range map[uuid.UUID]captaindb.PromptRunState{driven: captaindb.PromptRunStateRunning, waiting: captaindb.PromptRunStateWaiting} {
		run, err := runs.GetPromptRun(t.Context(), id)
		require.NoError(t, err)
		assert.Equal(t, state, run.State, "run %s is left as it was", id)
	}
}

// insertDrivenRun records a prompt run in state, driven from pod gavel-old-pod, which last
// reported heartbeatAge ago.
func insertDrivenRun(t *testing.T, db *gorm.DB, state captaindb.PromptRunState, heartbeatAge time.Duration) uuid.UUID {
	t.Helper()
	session, run := uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO captain_sessions (id, source, provider, host_id) VALUES (?, 'test', 'test', 'gavel-old-pod')`, session).Error)
	heartbeat := time.Now().Add(-heartbeatAge)
	require.NoError(t, db.Exec(`INSERT INTO captain_prompt_runs (id, session_id, root_session_id, origin, state,
		owner_host_id, owner_pid, owner_started_at, owner_token, owner_heartbeat_at)
		VALUES (?, ?, ?, 'gavel.todos', ?, 'gavel-old-pod', 1, ?, ?, ?)`,
		run, session, session, string(state), heartbeat.Add(-time.Hour), uuid.New(), heartbeat).Error)
	return run
}

func TestReclaimingTheRunsWithoutADriverReleasesTheirSandboxesAfterward(t *testing.T) {
	original := orphanedRunInterval
	orphanedRunInterval = 50 * time.Millisecond
	t.Cleanup(func() { orphanedRunInterval = original })
	logged := logtest.Capture(t)
	// The database alone, so no other sweep than the one under test reclaims the run.
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_orphaned_runs"}).DSN())
	opened, err := database.Open(t.Context(), database.WithMigrations())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	runs, err := captaindb.Use(db)
	require.NoError(t, err)
	orphaned := insertDrivenRun(t, db, captaindb.PromptRunStateRunning, 5*time.Minute)

	// The release reads the orphaned run's state as it is when the release runs.
	states := make(chan captaindb.PromptRunState, 100)
	release := func(ctx context.Context) (int, error) {
		run, err := runs.GetPromptRun(ctx, orphaned)
		if err != nil {
			return 0, err
		}
		states <- run.State
		if run.State != captaindb.PromptRunStateCancelled {
			return 0, nil
		}
		return 1, nil
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		reclaimOrphanedRunsEvery(ctx, runs, nil, release)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	select {
	case state := <-states:
		assert.Equal(t, captaindb.PromptRunStateCancelled, state, "the first release sees the run already reclaimed")
	case <-time.After(10 * time.Second):
		t.Fatal("serve never released the sandboxes of the runs it reclaimed")
	}
	require.Eventually(t, func() bool {
		return strings.Contains(logged.String(), "released the sandboxes of 1 runs whose prompt run was reclaimed")
	}, 10*time.Second, 50*time.Millisecond, "serve says how many sandboxes it released: %s", logged.String())
}

func TestServeTakesOverTheRunsItCanBeforeReclaimingTheRest(t *testing.T) {
	original := orphanedRunInterval
	orphanedRunInterval = 50 * time.Millisecond
	t.Cleanup(func() { orphanedRunInterval = original })
	logged := logtest.Capture(t)
	// The database alone, so no other sweep than the one under test reclaims the runs.
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_orphaned_runs"}).DSN())
	opened, err := database.Open(t.Context(), database.WithMigrations())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	runs, err := captaindb.Use(db)
	require.NoError(t, err)
	takenOver := insertDrivenRun(t, db, captaindb.PromptRunStateRunning, 5*time.Minute)
	orphaned := insertDrivenRun(t, db, captaindb.PromptRunStateRunning, 5*time.Minute)

	// Taking a run over claims it for this serve, as Captain admits it again.
	takeOver := func(ctx context.Context) (int, error) {
		return 1, db.WithContext(ctx).Exec(`UPDATE captain_prompt_runs SET owner_host_id = 'gavel-new-pod', owner_token = ?,
			owner_heartbeat_at = now() WHERE id = ? AND owner_host_id = 'gavel-old-pod'`, uuid.New(), takenOver).Error
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		reclaimOrphanedRunsEvery(ctx, runs, takeOver, nil)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	require.Eventually(t, func() bool {
		run, err := runs.GetPromptRun(t.Context(), orphaned)
		require.NoError(t, err)
		return run.State == captaindb.PromptRunStateCancelled
	}, 10*time.Second, 50*time.Millisecond, "serve reclaims the run it didn't take over")
	run, err := runs.GetPromptRun(t.Context(), takenOver)
	require.NoError(t, err)
	assert.Equal(t, captaindb.PromptRunStateRunning, run.State, "the run serve took over runs on: %s", run.Error)
	require.Eventually(t, func() bool {
		return strings.Contains(logged.String(), "took over 1 agent runs the serve before left running")
	}, 10*time.Second, 50*time.Millisecond, "serve says how many runs it took over: %s", logged.String())
}
