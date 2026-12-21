// Releases the sandbox runs whose prompt run was reclaimed: nothing drives such a run any more, so
// its environment is deleted and the run failed with the reason, instead of waiting out its lifetime.
package sandbox

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// Deleter is an executor that can delete one run's environment.
type Deleter interface {
	Delete(ctx context.Context, run uuid.UUID) error
}

// ReleaseReclaimedRuns deletes the environment of each provisioning or running run whose prompt
// run Captain reclaimed, when the executor is a Deleter, and fails the run with the reason. A todo's
// prompt run names its sandbox run in its metadata; a pull request action's sandbox run is its
// prompt run. A run whose environment can't be deleted is left for the next pass. It returns how
// many runs it released.
func (d *Dispatcher) ReleaseReclaimedRuns(ctx context.Context) (int, error) {
	var reclaimed []struct {
		ID    uuid.UUID
		Error string
	}
	if err := d.DB.WithContext(ctx).Raw(`SELECT sr.id, pr.error FROM sandbox_runs sr
		JOIN captain_prompt_runs pr ON pr.metadata->'substrate'->>'sandboxRun' = sr.id::text OR pr.id = sr.id
		WHERE sr.status IN ('provisioning', 'running') AND sr.sticky_sandbox_id IS NULL
			AND pr.state = 'cancelled' AND pr.error LIKE 'reclaimed: %'`).Scan(&reclaimed).Error; err != nil {
		return 0, fmt.Errorf("list the sandbox runs whose prompt run was reclaimed: %w", err)
	}
	deleter, _ := d.Executor.(Deleter)
	released := 0
	var failures []error
	for _, run := range reclaimed {
		if deleter != nil {
			if err := deleter.Delete(ctx, run.ID); err != nil {
				failures = append(failures, fmt.Errorf("delete the environment of sandbox run %s, whose prompt run was reclaimed: %w", run.ID, err))
				continue
			}
		}
		message := "its prompt run was " + run.Error
		if err := d.DB.WithContext(ctx).Exec(withEvent(`UPDATE sandbox_runs SET status = 'failed', status_message = ?, finished_at = now()
			WHERE id = ? AND status IN ('provisioning', 'running')`), message, run.ID, "failed", message).Error; err != nil {
			failures = append(failures, fmt.Errorf("fail sandbox run %s, whose prompt run was reclaimed: %w", run.ID, err))
			continue
		}
		released++
	}
	return released, errors.Join(failures...)
}
