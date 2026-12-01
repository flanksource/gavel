// Tests that what captain reports of a run's environment, from its creation to its deletion, is
// recorded as the run's events with their details, for jobs and for runs that execute elsewhere.
package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// detailedEvents are run id's events that carry details, oldest first, without their times.
func detailedEvents(t *testing.T, db *gorm.DB, id uuid.UUID) []RunEvent {
	t.Helper()
	var rows []struct {
		Source, Kind, Message, Data string
	}
	require.NoError(t, db.Raw(`SELECT source, kind, message, data::text AS data FROM sandbox_run_events
		WHERE run_id = ? AND data IS NOT NULL ORDER BY at, id`, id).Scan(&rows).Error)
	events := []RunEvent{}
	for _, row := range rows {
		event := RunEvent{Source: row.Source, Kind: row.Kind, Message: row.Message}
		require.NoError(t, json.Unmarshal([]byte(row.Data), &event.Data))
		events = append(events, event)
	}
	return events
}

func TestARunExecutingElsewhereRecordsWhatHappensToItsEnvironment(t *testing.T) {
	dispatcher, db, _, org := newDispatcher(t, &memoryExecutor{})
	id := uuid.New()
	run, err := dispatcher.RecordRun(t.Context(), id, tenant.Scope{OrgID: org}, RunSpec{Kind: "test"})
	require.NoError(t, err)

	run.EnvironmentEvent(promptrun.EnvironmentEvent{Kind: "created", Message: "created environment gavel-run-1",
		Data: map[string]any{"environment": "gavel-run-1", "atespace": "ate-env", "template": "gavel-runner"}})
	run.Finish(nil)
	// captain deletes the environment once the run's program has ended, after the run finished.
	run.EnvironmentEvent(promptrun.EnvironmentEvent{Kind: "deleted", Message: "deleted environment gavel-run-1",
		Data: map[string]any{"environment": "gavel-run-1"}})

	assert.Equal(t, []RunEvent{
		{Source: "gavel", Kind: "created", Message: "created environment gavel-run-1",
			Data: map[string]any{"environment": "gavel-run-1", "atespace": "ate-env", "template": "gavel-runner"}},
		{Source: "gavel", Kind: "deleted", Message: "deleted environment gavel-run-1", Data: map[string]any{"environment": "gavel-run-1"}},
	}, detailedEvents(t, db, id))
}

func TestAJobRecordsWhatHappensToItsEnvironment(t *testing.T) {
	executor := &memoryExecutor{}
	dispatcher, db, _, org := newDispatcher(t, executor)
	run, err := dispatcher.Start(context.Background(), tenant.Scope{OrgID: org}, RunSpec{Kind: "test"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(context.Background())
	require.NoError(t, err)

	require.Len(t, executor.submitted, 1)
	require.NotNil(t, executor.submitted[0].OnEnvironmentEvent, "the job is given somewhere to report its environment's events")
	executor.submitted[0].OnEnvironmentEvent(promptrun.EnvironmentEvent{Kind: "exited", Message: "the run's program exited 2 without a result",
		Data: map[string]any{"code": 2}})

	assert.Equal(t, []RunEvent{
		{Source: "gavel", Kind: "exited", Message: "the run's program exited 2 without a result", Data: map[string]any{"code": float64(2)}},
	}, detailedEvents(t, db, run.ID))
}

func TestASweptEnvironmentIsRecordedOnTheRunThatLeftIt(t *testing.T) {
	dispatcher, db, _, org := newDispatcher(t, &memoryExecutor{})
	id := uuid.New()
	run, err := dispatcher.RecordRun(t.Context(), id, tenant.Scope{OrgID: org}, RunSpec{Kind: "test"})
	require.NoError(t, err)
	run.Finish(errors.New("serve lost track of the run"))

	dispatcher.RecordSwept(t.Context(), []string{JobName(id), JobName(uuid.New()), "gavel-run-not-a-run"})

	assert.Equal(t, []RunEvent{{Source: "gavel", Kind: "swept", Message: "serve deleted the environment " + JobName(id) + " the run left behind",
		Data: map[string]any{"environment": JobName(id)}}}, detailedEvents(t, db, id))
}
