// Folds a run's events into a summary of where and how its substrate environment ran: the
// environment, the worker it ran on, its snapshots, how its program ended and what became of the
// environment, as a hosted step's prompt run records it.
package sandbox

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/google/uuid"
)

// SubstrateSummary is where and how run id's substrate environment ran, from its events, oldest
// first:
//
//   - sandboxRun: the run;
//   - environment, atespace, template: the environment captain created or opened;
//   - workspace: what was written into it;
//   - worker: the worker it ran on last, its pool, node and pod;
//   - snapshots: the snapshots taken while it ran;
//   - state: suspended, running once resumed, reverting or crashed, with crash saying why;
//   - commits: the branch and head its commits came back on;
//   - exit, or stopped: how its program ended;
//   - end: deleted, kept, delete-failed or swept, with deleteError saying why a delete failed.
//
// A key is left out until an event says it.
func SubstrateSummary(id uuid.UUID, events []RunEvent) map[string]any {
	summary := map[string]any{"sandboxRun": id.String()}
	for _, event := range events {
		data := event.Data
		switch event.Kind {
		case "created", "opened":
			for _, key := range []string{"environment", "atespace", "template"} {
				if value, ok := data[key]; ok {
					summary[key] = value
				}
			}
		case "workspace", "commits":
			summary[event.Kind] = data
		case "assigned":
			summary["worker"] = maps.Clone(data)
		case "resumed":
			summary["worker"], summary["state"] = maps.Clone(data), "running"
		case "moved":
			worker, _ := summary["worker"].(map[string]any)
			if worker == nil {
				worker = map[string]any{}
			}
			worker["worker"], worker["pool"], worker["node"] = data["to"], data["pool"], data["node"]
			summary["worker"] = worker
		case "snapshotted":
			snapshots, _ := summary["snapshots"].([]any)
			summary["snapshots"] = append(snapshots, data)
		case "suspended", "reverting":
			summary["state"] = event.Kind
		case "crashed":
			summary["state"], summary["crash"] = "crashed", data["reason"]
		case "exited":
			summary["exit"] = data
		case "stopped":
			summary["stopped"] = data["reason"]
		case "delete-failed":
			summary["end"], summary["deleteError"] = event.Kind, data["error"]
		case "deleted", "kept", "swept":
			summary["end"] = event.Kind
		}
	}
	return summary
}

// RunEvents are run id's events, oldest first.
func (d *Dispatcher) RunEvents(ctx context.Context, id uuid.UUID) ([]RunEvent, error) {
	var encoded string
	if err := d.DB.WithContext(ctx).Raw(`SELECT COALESCE(json_agg(json_build_object('id', e.id::text, 'at', e.at, 'source', e.source, 'kind', e.kind, 'message', e.message, 'data', e.data)
		ORDER BY e.at, e.id), '[]')::text FROM sandbox_run_events AS e WHERE e.run_id = ?`, id).Scan(&encoded).Error; err != nil {
		return nil, fmt.Errorf("read the events of sandbox run %s: %w", id, err)
	}
	var events []RunEvent
	if err := json.Unmarshal([]byte(encoded), &events); err != nil {
		return nil, fmt.Errorf("decode the events of sandbox run %s: %w", id, err)
	}
	return events, nil
}
