// Watches a run's substrate actor for as long as the run lasts, recording each change to where and
// how it runs, such as the worker substrate places it on, as a substrate event of the run with its
// details: substrate reports them only when asked.
package sandbox

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"
)

// ActorReader is an executor that reads the substrate actor of a run's environment.
type ActorReader interface {
	GetActor(ctx context.Context, environment string) (substrate.Actor, error)
}

// GetActor reads the actor of environment over the executor's connection.
func (e *substrateExecutor) GetActor(ctx context.Context, environment string) (substrate.Actor, error) {
	return e.client.GetActor(ctx, environment)
}

// actorPollStarting is how often a run's actor is read until the run starts, while substrate
// places it; actorPollRunning is how often once it runs, when its actor changes seldom.
var (
	actorPollStarting = 3 * time.Second
	actorPollRunning  = 15 * time.Second
)

// watchActor records each change to the actor of run id's environment as a substrate event of the
// run, until ctx ends: once the run ends. It reads the actor every actorPollStarting until started
// is closed, then every actorPollRunning. It does nothing when the dispatcher's executor can't read
// actors.
func (d *Dispatcher) watchActor(ctx context.Context, id uuid.UUID, environment string, started <-chan struct{}) {
	reader, ok := d.Executor.(ActorReader)
	if !ok {
		return
	}
	var last substrate.Actor
	read := false
	for {
		actor, err := reader.GetActor(ctx, environment)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			// The actor may not be created yet, or substrate may be briefly unreachable.
			logger.Debugf("sandbox run %s: %v", id, err)
		default:
			if !read {
				// Snapshots taken before the run, of a sticky sandbox's environment, are not its.
				last.Snapshots, read = actor.Snapshots, true
			}
			for _, event := range actorChanges(last, actor) {
				d.substrateEvent(ctx, id, event)
			}
			last = actor
		}
		interval := actorPollStarting
		select {
		case <-started:
			interval = actorPollRunning
		default:
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

// actorChanges are the events that say how actor differs from before, the same actor as last
// read: each snapshot taken since, the worker it was placed on, resumed on or moved to, and its
// suspension, reversion or crash.
func actorChanges(before, actor substrate.Actor) []promptrun.EnvironmentEvent {
	var events []promptrun.EnvironmentEvent
	for _, snapshot := range actor.Snapshots {
		if slices.ContainsFunc(before.Snapshots, func(s substrate.Snapshot) bool { return s.Generation == snapshot.Generation }) {
			continue
		}
		stored := "on its node only"
		if snapshot.Durable {
			stored = "stored durably"
		}
		events = append(events, promptrun.EnvironmentEvent{Kind: "snapshotted",
			Message: fmt.Sprintf("took snapshot generation %d on node %s, %s", snapshot.Generation, snapshot.Locality, stored),
			Data:    map[string]any{"generation": snapshot.Generation, "locality": snapshot.Locality, "durable": snapshot.Durable}})
	}
	placement := map[string]any{"worker": actor.Worker, "pool": actor.Pool, "node": actor.Node, "workerPod": actor.WorkerPod,
		"workerNamespace": actor.WorkerNamespace, "sandboxRuntime": actor.SandboxRuntime, "generation": actor.Generation}
	resuming := before.State == "suspended" || before.State == "resuming"
	switch {
	case actor.Worker == "" || actor.Worker == before.Worker && actor.State == before.State:
	case resuming && actor.State == "running":
		events = append(events, promptrun.EnvironmentEvent{Kind: "resumed",
			Message: fmt.Sprintf("resumed from snapshot generation %d on worker %s", actor.Generation, actor.Worker), Data: placement})
	case before.Worker == "":
		events = append(events, promptrun.EnvironmentEvent{Kind: "assigned",
			Message: fmt.Sprintf("placed on worker %s in pool %s on node %s (actor %s)", actor.Worker, actor.Pool, actor.Node, actor.State), Data: placement})
	case actor.Worker != before.Worker:
		events = append(events, promptrun.EnvironmentEvent{Kind: "moved",
			Message: fmt.Sprintf("moved from worker %s to worker %s in pool %s on node %s", before.Worker, actor.Worker, actor.Pool, actor.Node),
			Data:    map[string]any{"from": before.Worker, "to": actor.Worker, "pool": actor.Pool, "node": actor.Node}})
	}
	if actor.State != before.State {
		switch actor.State {
		case "suspended":
			events = append(events, promptrun.EnvironmentEvent{Kind: "suspended", Message: "the environment was suspended",
				Data: map[string]any{"assignedNode": actor.AssignedNode}})
		case "reverting":
			events = append(events, promptrun.EnvironmentEvent{Kind: "reverting", Message: "the environment is reverting to its last snapshot"})
		case "crashed":
			events = append(events, promptrun.EnvironmentEvent{Kind: "crashed", Message: "the environment crashed: " + actor.Crash,
				Data: map[string]any{"reason": actor.Crash}})
		}
	}
	return events
}

// substrateEvent records what substrate reported of run id's environment, with its details, while
// the run is still provisioning or running: holding the run's row, so an event never lands after
// the run has ended.
func (d *Dispatcher) substrateEvent(ctx context.Context, id uuid.UUID, event promptrun.EnvironmentEvent) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	data, err := eventData(event)
	if err != nil {
		logger.Warnf("record substrate event %s of sandbox run %s: %v", event.Kind, id, err)
		return
	}
	if err := d.DB.WithContext(ctx).Exec(`INSERT INTO sandbox_run_events (run_id, source, kind, message, data)
		SELECT id, 'substrate', ?, ?, ? FROM sandbox_runs WHERE id = ? AND status IN ('provisioning', 'running') FOR UPDATE`,
		event.Kind, event.Message, data, id).Error; err != nil {
		logger.Warnf("record substrate event %s of sandbox run %s: %v", event.Kind, id, err)
	}
}

// eventData is event's details as sandbox_run_events.data stores them: NULL for none.
func eventData(event promptrun.EnvironmentEvent) (*string, error) {
	if len(event.Data) == 0 {
		return nil, nil
	}
	encoded, err := json.Marshal(event.Data)
	if err != nil {
		return nil, fmt.Errorf("encode its details: %w", err)
	}
	return new(string(encoded)), nil
}
