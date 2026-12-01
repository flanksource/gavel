// Tests that a run's substrate actor is watched for as long as the run lasts, each change to where
// and how it runs becoming one event of the run with its details, and none once the run has ended.
package sandbox

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestActorChangesSayWhatHappenedToARunsEnvironmentSinceItWasLastRead(t *testing.T) {
	placed := substrate.Actor{State: "running", Worker: "worker-a", Pool: "default", Node: "node-1", WorkerPod: "worker-a-0",
		WorkerNamespace: "ate-system", SandboxRuntime: "gvisor", Generation: 0}
	snapshot := substrate.Snapshot{Generation: 1, Locality: "node-1", Durable: true}
	suspended := substrate.Actor{State: "suspended", AssignedNode: "node-1", Snapshots: []substrate.Snapshot{snapshot}}
	resumed := placed
	resumed.Worker, resumed.WorkerPod, resumed.Generation, resumed.Snapshots = "worker-b", "worker-b-0", 1, []substrate.Snapshot{snapshot}

	for _, test := range []struct {
		name           string
		before, actor  substrate.Actor
		want           []promptrun.EnvironmentEvent
	}{
		{name: "nothing changed", before: placed, actor: placed},
		{name: "not placed yet", actor: substrate.Actor{State: "resuming"}},
		{name: "placed on a worker", actor: placed, want: []promptrun.EnvironmentEvent{{Kind: "assigned",
			Message: "placed on worker worker-a in pool default on node node-1 (actor running)",
			Data: map[string]any{"worker": "worker-a", "pool": "default", "node": "node-1", "workerPod": "worker-a-0",
				"workerNamespace": "ate-system", "sandboxRuntime": "gvisor", "generation": 0}}}},
		{name: "snapshotted and suspended", before: placed, actor: suspended, want: []promptrun.EnvironmentEvent{
			{Kind: "snapshotted", Message: "took snapshot generation 1 on node node-1, stored durably",
				Data: map[string]any{"generation": 1, "locality": "node-1", "durable": true}},
			{Kind: "suspended", Message: "the environment was suspended", Data: map[string]any{"assignedNode": "node-1"}},
		}},
		{name: "resumed on another worker", before: suspended, actor: resumed, want: []promptrun.EnvironmentEvent{
			{Kind: "resumed", Message: "resumed from snapshot generation 1 on worker worker-b",
				Data: map[string]any{"generation": 1, "worker": "worker-b", "pool": "default", "node": "node-1", "workerPod": "worker-b-0",
					"workerNamespace": "ate-system", "sandboxRuntime": "gvisor"}},
		}},
		{name: "moved while it ran", before: placed, actor: substrate.Actor{State: "running", Worker: "worker-c", Pool: "default", Node: "node-2"},
			want: []promptrun.EnvironmentEvent{{Kind: "moved", Message: "moved from worker worker-a to worker worker-c in pool default on node node-2",
				Data: map[string]any{"from": "worker-a", "to": "worker-c", "pool": "default", "node": "node-2"}}}},
		{name: "reverting", before: placed, actor: substrate.Actor{State: "reverting"}, want: []promptrun.EnvironmentEvent{
			{Kind: "reverting", Message: "the environment is reverting to its last snapshot"}}},
		{name: "crashed", before: placed, actor: substrate.Actor{State: "crashed", Crash: "OOMKilled"}, want: []promptrun.EnvironmentEvent{
			{Kind: "crashed", Message: "the environment crashed: OOMKilled", Data: map[string]any{"reason": "OOMKilled"}}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, actorChanges(test.before, test.actor))
		})
	}
}

// watchedExecutor is an executor whose runs' actors are what the test last set.
type watchedExecutor struct {
	memoryExecutor
	mu    sync.Mutex
	actor substrate.Actor
	err   error
	read  []string
}

func (e *watchedExecutor) set(actor substrate.Actor, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.actor, e.err = actor, err
}

func (e *watchedExecutor) GetActor(_ context.Context, environment string) (substrate.Actor, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.read = append(e.read, environment)
	return e.actor, e.err
}

func (e *watchedExecutor) environmentsRead() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.Compact(slices.Clone(e.read))
}

// eventKinds are the kinds of run id's substrate events, oldest first.
func eventKinds(t *testing.T, dispatcher *Dispatcher, id uuid.UUID) []string {
	kinds := []string{}
	require.NoError(t, dispatcher.DB.Raw(`SELECT kind FROM sandbox_run_events WHERE run_id = ? AND source = 'substrate' ORDER BY at, id`, id).Scan(&kinds).Error)
	return kinds
}

func TestARunsActorIsWatchedUntilTheRunEnds(t *testing.T) {
	starting, running := actorPollStarting, actorPollRunning
	actorPollStarting, actorPollRunning = 5*time.Millisecond, 20*time.Millisecond
	t.Cleanup(func() { actorPollStarting, actorPollRunning = starting, running })
	executor := &watchedExecutor{}
	executor.set(substrate.Actor{}, errors.New("actor not found: it isn't created yet"))
	dispatcher, db, _, org := newDispatcher(t, executor)
	id := uuid.New()
	run, err := dispatcher.RecordRun(t.Context(), id, tenant.Scope{OrgID: org}, RunSpec{Kind: "test"})
	require.NoError(t, err)

	executor.set(substrate.Actor{State: "running", Worker: "worker-a", Pool: "default", Node: "node-1"}, nil)
	require.Eventually(t, func() bool { return slices.Equal(eventKinds(t, dispatcher, id), []string{"assigned"}) }, 10*time.Second, 5*time.Millisecond)
	run.Started()
	executor.set(substrate.Actor{State: "crashed", Crash: "OOMKilled"}, nil)
	require.Eventually(t, func() bool { return slices.Equal(eventKinds(t, dispatcher, id), []string{"assigned", "crashed"}) }, 10*time.Second, 5*time.Millisecond,
		"the actor is still watched once the run runs")
	assert.Equal(t, []RunEvent{{Source: "substrate", Kind: "crashed", Message: "the environment crashed: OOMKilled", Data: map[string]any{"reason": "OOMKilled"}}},
		detailedEvents(t, db, id)[1:])

	run.Finish(errors.New("the environment crashed"))
	executor.set(substrate.Actor{State: "running", Worker: "worker-b"}, nil)
	time.Sleep(10 * actorPollRunning)
	assert.Equal(t, []string{"assigned", "crashed"}, eventKinds(t, dispatcher, id), "a finished run's actor is no longer watched")
	assert.Equal(t, []string{JobName(id)}, executor.environmentsRead())
}
