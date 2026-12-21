// A run whose prompt run was reclaimed, which nothing drives any more, has its environment
// deleted and is failed with the reason; every other run is left as it is.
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

// deletingExecutor deletes environments by recording them, or fails with err.
type deletingExecutor struct {
	memoryExecutor
	deleted []uuid.UUID
	err     error
}

func (e *deletingExecutor) Delete(_ context.Context, run uuid.UUID) error {
	if e.err != nil {
		return e.err
	}
	e.deleted = append(e.deleted, run)
	return nil
}

func TestARunWhosePromptRunWasReclaimedIsDeletedAndFailedWithTheReason(t *testing.T) {
	executor := &deletingExecutor{}
	dispatcher, db, _, org := newDispatcher(t, executor)
	ctx := context.Background()

	// A todo's run names its sandbox run in its metadata; a pull request action's sandbox run is
	// its prompt run.
	agent := insertSandboxRun(t, db, org, "running")
	insertPromptRun(t, db, uuid.New(), "cancelled", "reclaimed: driver gavel-old-pod pid 1 last reported 5m0s ago", agent)
	action := insertSandboxRun(t, db, org, "provisioning")
	insertPromptRun(t, db, action, "cancelled", "reclaimed: driver gavel-old-pod pid 1 last reported 5m0s ago", uuid.Nil)
	stopped := insertSandboxRun(t, db, org, "running")
	insertPromptRun(t, db, uuid.New(), "cancelled", "stopped", stopped)
	driven := insertSandboxRun(t, db, org, "running")
	insertPromptRun(t, db, uuid.New(), "running", "", driven)
	ended := insertSandboxRun(t, db, org, "failed")
	insertPromptRun(t, db, uuid.New(), "cancelled", "reclaimed: driver gone", ended)
	// A sticky sandbox's environment outlives its runs; its runs are not this sweep's.
	sticky := insertSandboxRun(t, db, org, "running")
	insertPromptRun(t, db, uuid.New(), "cancelled", "reclaimed: driver gone", sticky)
	stickySandbox := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sticky_sandboxes (id, org_id, name, environment, status) VALUES (?, ?, 'cache', ?, 'ready')`,
		stickySandbox, org, "gavel-sticky-"+stickySandbox.String()).Error)
	require.NoError(t, db.Exec(`UPDATE sandbox_runs SET sticky_sandbox_id = ? WHERE id = ?`, stickySandbox, sticky).Error)

	released, err := dispatcher.ReleaseReclaimedRuns(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, released)
	assert.ElementsMatch(t, []uuid.UUID{agent, action}, executor.deleted)
	for _, id := range []uuid.UUID{agent, action} {
		status, message := runMessage(t, db, id)
		assert.Equal(t, "failed", status)
		assert.Equal(t, "its prompt run was reclaimed: driver gavel-old-pod pid 1 last reported 5m0s ago", message)
	}
	for id, want := range map[uuid.UUID]string{stopped: "running", driven: "running", ended: "failed", sticky: "running"} {
		status, _ := runMessage(t, db, id)
		assert.Equal(t, want, status, "sandbox run %s is left as it was", id)
	}

	released, err = dispatcher.ReleaseReclaimedRuns(ctx)
	require.NoError(t, err)
	assert.Zero(t, released, "a released run is released once")
}

func TestARunWhoseEnvironmentCannotBeDeletedStaysForTheNextPass(t *testing.T) {
	executor := &deletingExecutor{err: errors.New("another operation is in progress")}
	dispatcher, db, _, org := newDispatcher(t, executor)
	run := insertSandboxRun(t, db, org, "running")
	insertPromptRun(t, db, uuid.New(), "cancelled", "reclaimed: driver gone", run)

	released, err := dispatcher.ReleaseReclaimedRuns(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "delete the environment of sandbox run "+run.String()+", whose prompt run was reclaimed: another operation is in progress")
	assert.Zero(t, released)
	status, _ := runMessage(t, db, run)
	assert.Equal(t, "running", status)
}

func TestARunOnAnExecutorThatCannotDeleteIsFailedAlone(t *testing.T) {
	dispatcher, db, _, org := newDispatcher(t, &memoryExecutor{})
	run := insertSandboxRun(t, db, org, "running")
	insertPromptRun(t, db, uuid.New(), "cancelled", "reclaimed: driver gone", run)

	released, err := dispatcher.ReleaseReclaimedRuns(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 1, released)
	status, message := runMessage(t, db, run)
	assert.Equal(t, "failed", status)
	assert.Equal(t, "its prompt run was reclaimed: driver gone", message)
}

func insertSandboxRun(t *testing.T, db *gorm.DB, org uuid.UUID, status string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend) VALUES (?, ?, 'agent', ?, 'substrate')`, id, org, status).Error)
	return id
}

// insertPromptRun records prompt run id in state, ended with message, naming sandbox run
// sandboxRun in its metadata unless it is uuid.Nil.
func insertPromptRun(t *testing.T, db *gorm.DB, id uuid.UUID, state, message string, sandboxRun uuid.UUID) {
	t.Helper()
	session := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO captain_sessions (id, source, provider, host_id) VALUES (?, 'test', 'test', 'gavel-old-pod')`, session).Error)
	metadata := `{}`
	if sandboxRun != uuid.Nil {
		metadata = `{"substrate": {"sandboxRun": "` + sandboxRun.String() + `"}}`
	}
	require.NoError(t, db.Exec(`INSERT INTO captain_prompt_runs (id, session_id, root_session_id, origin, state, error, metadata)
		VALUES (?, ?, ?, 'gavel.todos', ?, NULLIF(?, ''), ?::jsonb)`, id, session, session, state, message, metadata).Error)
}
