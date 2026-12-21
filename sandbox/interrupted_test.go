// A test, lint or push-check run serve was following when it stopped is failed when serve starts,
// and the environment that is the run's alone is deleted; queued, ended and agent runs are left.
package sandbox

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestTheRunsServeWasFollowingWhenItStoppedAreFailed(t *testing.T) {
	dispatcher, db, _, org := newDispatcher(t, &memoryExecutor{})
	test := insertRunOfKind(t, db, org, "test", "running")
	lint := insertRunOfKind(t, db, org, "lint", "provisioning")
	pushCheck := insertRunOfKind(t, db, org, "push-check", "running")
	// A sticky sandbox's environment outlives its runs, so the run is failed and the environment kept.
	sticky := insertRunOfKind(t, db, org, "test", "running")
	stickySandbox := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sticky_sandboxes (id, org_id, name, environment, status) VALUES (?, ?, 'cache', ?, 'ready')`,
		stickySandbox, org, "gavel-sticky-"+stickySandbox.String()).Error)
	require.NoError(t, db.Exec(`UPDATE sandbox_runs SET sticky_sandbox_id = ? WHERE id = ?`, stickySandbox, sticky).Error)
	// An agent run follows its prompt run, which Captain reclaims once its driver stops reporting.
	agent := insertRunOfKind(t, db, org, "agent", "running")
	queued := insertRunOfKind(t, db, org, "test", "queued")
	ended := insertRunOfKind(t, db, org, "lint", "succeeded")

	failed, environments, err := dispatcher.FailInterruptedRuns(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(4), failed)
	assert.ElementsMatch(t, []uuid.UUID{test, lint, pushCheck}, environments)
	for _, id := range []uuid.UUID{test, lint, pushCheck, sticky} {
		status, message := runMessage(t, db, id)
		assert.Equal(t, "failed", status, "sandbox run %s", id)
		assert.Equal(t, "serve restarted while the run ran", message)
		var event struct{ Kind, Message string }
		require.NoError(t, db.Raw(`SELECT kind, message FROM sandbox_run_events WHERE run_id = ? AND source = 'gavel' ORDER BY at DESC, id DESC LIMIT 1`, id).Scan(&event).Error)
		assert.Equal(t, "failed", event.Kind)
		assert.Equal(t, "serve restarted while the run ran", event.Message)
		var finished bool
		require.NoError(t, db.Raw(`SELECT finished_at IS NOT NULL FROM sandbox_runs WHERE id = ?`, id).Scan(&finished).Error)
		assert.True(t, finished, "sandbox run %s is recorded as finished", id)
	}
	for id, want := range map[uuid.UUID]string{agent: "running", queued: "queued", ended: "succeeded"} {
		status, _ := runMessage(t, db, id)
		assert.Equal(t, want, status, "sandbox run %s is left as it was", id)
	}

	failed, environments, err = dispatcher.FailInterruptedRuns(context.Background())
	require.NoError(t, err)
	assert.Zero(t, failed, "a failed run is failed once")
	assert.Empty(t, environments)
}

func TestTheEnvironmentsOfInterruptedRunsAreDeleted(t *testing.T) {
	executor := &deletingExecutor{}
	dispatcher, _, _, _ := newDispatcher(t, executor)
	runs := []uuid.UUID{uuid.New(), uuid.New()}

	require.NoError(t, dispatcher.DeleteEnvironments(context.Background(), runs))
	assert.Equal(t, runs, executor.deleted)
}

func TestEveryEnvironmentThatCannotBeDeletedIsNamed(t *testing.T) {
	dispatcher, _, _, _ := newDispatcher(t, &deletingExecutor{err: errors.New("another operation is in progress")})
	first, second := uuid.New(), uuid.New()

	err := dispatcher.DeleteEnvironments(context.Background(), []uuid.UUID{first, second})
	require.Error(t, err)
	for _, run := range []uuid.UUID{first, second} {
		assert.Contains(t, err.Error(), "delete the environment of sandbox run "+run.String()+", which serve stopped following: another operation is in progress")
	}
}

func TestAnExecutorThatCannotDeleteHasNoEnvironmentsToDelete(t *testing.T) {
	dispatcher, _, _, _ := newDispatcher(t, &memoryExecutor{})

	assert.NoError(t, dispatcher.DeleteEnvironments(context.Background(), []uuid.UUID{uuid.New()}))
}

func insertRunOfKind(t *testing.T, db *gorm.DB, org uuid.UUID, kind, status string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend) VALUES (?, ?, ?, ?, 'substrate')`, id, org, kind, status).Error)
	return id
}
