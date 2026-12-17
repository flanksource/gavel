// Tests that a sticky sandbox no run used for IdleSuspend is suspended, so it stops holding its
// size, stays suspended while no run wants it, and is resumed by the next run that does.
package sandbox

import (
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// idleFor makes sandbox look created, and its environment started, ago, with no run since.
func idleFor(t *testing.T, sticky *StickySandboxes, sandbox StickySandbox, ago time.Duration) {
	t.Helper()
	since := time.Now().Add(-ago)
	require.NoError(t, sticky.DB.Exec(`UPDATE sticky_sandboxes SET created_at = ? WHERE id = ?`, since, sandbox.ID).Error)
	require.NoError(t, sticky.DB.Exec(`UPDATE sticky_sandbox_spans SET started_at = ? WHERE sandbox_id = ?`, since, sandbox.ID).Error)
}

// actorState is the state of sandbox's environment's actor.
func actorState(t *testing.T, sticky *StickySandboxes, sandbox StickySandbox) string {
	t.Helper()
	actor, err := sticky.Client.GetActor(t.Context(), sandbox.Environment)
	require.NoError(t, err)
	return actor.State
}

// openSpans counts sandbox's spans still running, and all of them.
func openSpans(t *testing.T, sticky *StickySandboxes, sandbox StickySandbox) (open, all int) {
	t.Helper()
	require.NoError(t, sticky.DB.Raw(`SELECT count(*) FILTER (WHERE ended_at IS NULL), count(*) FROM sticky_sandbox_spans WHERE sandbox_id = ?`, sandbox.ID).
		Row().Scan(&open, &all))
	return open, all
}

func TestMaintainSuspendsAStickySandboxNoRunUsedForIdleSuspend(t *testing.T) {
	stubDF(t)
	sticky, server, sandbox := stickySandboxOn(t)
	sticky.IdleSuspend = time.Hour
	idleFor(t, sticky, sandbox, 2*time.Hour)

	sticky.Maintain(t.Context())

	assert.Equal(t, 1, server.Suspensions("ate-env", sandbox.Environment))
	assert.Equal(t, "suspended", actorState(t, sticky, sandbox))
	got, err := sticky.Get(t.Context(), sandbox.OrgID, sandbox.ID)
	require.NoError(t, err)
	assert.Equal(t, "suspended", got.Status)
	assert.Equal(t, "suspended: no run used it for 1h0m0s; the next run that does resumes it", got.StatusMessage)
	assert.False(t, got.Running, "a suspended sandbox holds no CPU or memory")
	size, err := StickySize(t.Context(), sticky.DB, sandbox.OrgID)
	require.NoError(t, err)
	assert.Equal(t, substrate.Size{}, size)

	sticky.Maintain(t.Context())
	assert.Equal(t, "suspended", actorState(t, sticky, sandbox), "Maintain leaves it suspended until a run wants it")
	assert.Equal(t, 1, server.Suspensions("ate-env", sandbox.Environment))
}

func TestAStickySandboxARunUsedRecentlyIsNotSuspended(t *testing.T) {
	stubDF(t)
	sticky, server, sandbox := stickySandboxOn(t)
	sticky.IdleSuspend = time.Hour
	idleFor(t, sticky, sandbox, 2*time.Hour)
	finished := time.Now().Add(-10 * time.Minute)
	require.NoError(t, sticky.DB.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, sticky_sandbox_id, started_at, finished_at)
		VALUES (?, ?, 'test', 'succeeded', 'substrate', ?, ?, ?)`, uuid.New(), sandbox.OrgID, sandbox.ID, finished.Add(-time.Minute), finished).Error)

	sticky.Maintain(t.Context())
	assert.Zero(t, server.Suspensions("ate-env", sandbox.Environment), "a run finished in it 10 minutes ago")

	sticky.IdleSuspend = 0
	require.NoError(t, sticky.DB.Exec(`DELETE FROM sandbox_runs WHERE sticky_sandbox_id = ?`, sandbox.ID).Error)
	sticky.Maintain(t.Context())
	assert.Zero(t, server.Suspensions("ate-env", sandbox.Environment), "without IdleSuspend no sandbox is suspended")
}

func TestTheNextRunResumesAnIdleSuspendedStickySandbox(t *testing.T) {
	stubDF(t)
	sticky, _, sandbox := stickySandboxOn(t)
	sticky.IdleSuspend = time.Hour
	idleFor(t, sticky, sandbox, 2*time.Hour)
	sticky.Maintain(t.Context())

	assert.Equal(t, []promptrun.EnvironmentEvent{{Kind: "resumed", Message: "resuming sticky sandbox cache, which was suspended",
		Data: map[string]any{"environment": sandbox.Environment}}}, acquireReports(t, sticky, sandbox))

	got, err := sticky.Get(t.Context(), sandbox.OrgID, sandbox.ID)
	require.NoError(t, err)
	assert.Equal(t, "ready", got.Status)
	assert.True(t, got.Running)
	open, all := openSpans(t, sticky, sandbox)
	assert.Equal(t, 1, open, "it holds its size again")
	assert.Equal(t, 2, all, "from when it resumed, not across the time it was suspended")
}
