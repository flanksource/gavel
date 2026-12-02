// Tests how much each sticky sandbox ran and was used over the last day, week and month: its
// environment's spans for up time, the runs in it for busy time, capped where they overlap a window.
package sandbox

import (
	"testing"
	"time"

	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStickyUtilizationCountsUpAndBusyTimePerWindow(t *testing.T) {
	sticky, _, sandbox := stickySandboxOn(t)
	db, org := sticky.DB, sandbox.OrgID
	idle, err := sticky.Create(t.Context(), tenant.Scope{OrgID: org}, "idle")
	require.NoError(t, err)
	require.NoError(t, db.Exec(`DELETE FROM sticky_sandbox_spans WHERE org_id = ?`, org).Error)

	span := func(started, ended string) {
		require.NoError(t, db.Exec(`INSERT INTO sticky_sandbox_spans (sandbox_id, org_id, cpu_millicores, memory_bytes, started_at, ended_at)
			VALUES (?, ?, 1000, 1073741824, now() - ?::interval, now() - NULLIF(?, '')::interval)`, sandbox.ID, org, started, ended).Error)
	}
	span("10 days", "2 days")
	span("6 hours", "")
	run := func(status, started, finished string) {
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, sticky_sandbox_id, started_at, finished_at)
			VALUES (?, ?, 'test', ?, 'substrate', ?, now() - ?::interval, now() - NULLIF(?, '')::interval)`,
			uuid.New(), org, status, sandbox.ID, started, finished).Error)
	}
	run("succeeded", "3 days", "3 days -2 hours")
	run("succeeded", "2 hours", "1 hour")
	run("succeeded", "40 days", "40 days -1 hour")
	run("running", "30 minutes", "")
	run("running", "3 days", "")

	got, err := sticky.Utilization(t.Context(), org, 3*time.Hour)
	require.NoError(t, err)
	require.Len(t, got, 2, "every sandbox the organization has, by name")
	assert.Equal(t, "cache", got[0].Name)
	assert.Equal(t, "idle", got[1].Name)

	hours := func(h float64) float64 { return h * 3600 }
	want := []UtilizationWindow{
		{Window: "1d", UpSeconds: hours(6), BusySeconds: hours(1.5), Runs: 2},
		{Window: "7d", UpSeconds: hours(5*24 + 6), BusySeconds: hours(6.5), Runs: 4},
		{Window: "30d", UpSeconds: hours(8*24 + 6), BusySeconds: hours(6.5), Runs: 4},
	}
	require.Len(t, got[0].Windows, len(want))
	for i, w := range want {
		gotWindow := got[0].Windows[i]
		assert.Equal(t, w.Window, gotWindow.Window)
		assert.InDelta(t, w.UpSeconds, gotWindow.UpSeconds, 5, "%s up: the spans' overlap with the window", w.Window)
		assert.InDelta(t, w.BusySeconds, gotWindow.BusySeconds, 5, "%s busy: the runs' overlap, a run serve left running capped at the run lifetime", w.Window)
		assert.Equal(t, w.Runs, gotWindow.Runs, "%s runs started in the window", w.Window)
	}
	for _, w := range got[1].Windows {
		assert.Equal(t, UtilizationWindow{Window: w.Window}, w, "%s: a sandbox that never ran", idle.Name)
	}
}

func TestStickyUtilizationLeavesOutDeletedSandboxes(t *testing.T) {
	sticky, _, sandbox := stickySandboxOn(t)
	require.NoError(t, sticky.DB.Exec(`UPDATE sticky_sandboxes SET status = 'deleted', deleted_at = now() WHERE id = ?`, sandbox.ID).Error)

	got, err := sticky.Utilization(t.Context(), sandbox.OrgID, time.Hour)
	require.NoError(t, err)
	assert.Empty(t, got)
}
