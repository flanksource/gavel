// The agent runs a serve after the one that drove them takes over: those its serve detached from,
// and those whose serve stopped without, which still run where they reported they live.
package sandbox

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// withEvents records kinds as run's events, in order.
func withEvents(t *testing.T, db *gorm.DB, run uuid.UUID, kinds ...string) {
	t.Helper()
	for _, kind := range kinds {
		require.NoError(t, db.Exec(`INSERT INTO sandbox_run_events (run_id, source, kind, message) VALUES (?, 'gavel', ?, ?)`, run, kind, kind).Error)
	}
}

// drivenSince records prompt run id as driven by another serve that last reported ago.
func drivenSince(t *testing.T, db *gorm.DB, id uuid.UUID, ago time.Duration) {
	t.Helper()
	require.NoError(t, db.Exec(`UPDATE captain_prompt_runs SET owner_host_id = 'gavel-old-pod', owner_pid = 1, owner_started_at = now(),
		owner_token = ?, owner_heartbeat_at = now() - make_interval(secs => ?) WHERE id = ?`, uuid.New(), ago.Seconds(), id).Error)
}

func TestTheRunsToTakeOverAreThoseLeftRunningWithoutTheirServe(t *testing.T) {
	_, db, _, org := newDispatcher(t, &memoryExecutor{})
	run := func(sandboxStatus, promptState string, ago time.Duration, kinds ...string) (sandboxRun, promptRun uuid.UUID) {
		sandboxRun, promptRun = insertSandboxRun(t, db, org, sandboxStatus), uuid.New()
		insertPromptRun(t, db, promptRun, promptState, "", sandboxRun)
		drivenSince(t, db, promptRun, ago)
		withEvents(t, db, sandboxRun, kinds...)
		return sandboxRun, promptRun
	}
	detached, detachedPrompt := run("running", "running", time.Second, "attached", "resumed", "detached", "suspended")
	crashed, crashedPrompt := run("running", "running", 5*time.Minute, "attached")
	// Its process started, but it had said nothing yet when its serve detached.
	quiet, quietPrompt := run("provisioning", "running", time.Second, "attached", "detached")
	run("provisioning", "running", 5*time.Minute) // its process never started
	// It waits on a question, which still stands, as its serve detached.
	asking, askingPrompt := run("running", "waiting", time.Second, "attached", "detached")
	run("running", "waiting", time.Second, "attached")                        // its serve still waits on the answer
	run("running", "running", time.Second, "attached")                        // its serve still drives it
	run("running", "running", time.Second, "attached", "detached", "adopted") // already being taken over
	run("running", "running", 5*time.Minute)                                  // never said where it runs
	run("running", "succeeded", 5*time.Minute, "attached", "detached")        // its prompt run finished
	run("failed", "running", 5*time.Minute, "attached", "detached")           // its sandbox run ended
	retaken, retakenPrompt := run("running", "running", time.Second, "attached", "detached", "taken-over", "detached")

	runs, err := DetachedRuns(context.Background(), db)
	require.NoError(t, err)

	assert.ElementsMatch(t, []DetachedRun{
		{SandboxRun: detached, PromptRun: detachedPrompt, Org: org, Detached: true},
		{SandboxRun: crashed, PromptRun: crashedPrompt, Org: org},
		{SandboxRun: quiet, PromptRun: quietPrompt, Org: org, Detached: true},
		{SandboxRun: asking, PromptRun: askingPrompt, Org: org, Detached: true},
		{SandboxRun: retaken, PromptRun: retakenPrompt, Org: org, Detached: true},
	}, runs)
}
