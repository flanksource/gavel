// Fails the test, lint and push-check runs serve was following when it stopped, which can no longer
// report how they ended, and deletes the environments that were theirs alone.
package sandbox

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// FailInterruptedRuns fails the test, lint and push-check runs still provisioning or running when
// serve starts that it can't take over. Serve runs as one pod, replaced whole on a deploy, so each
// such run was followed by a serve that is gone: how it ends reaches no one, unless the run said
// where it runs, and this serve takes it over there (DetachedJobs). An agent run is left to its
// prompt run, which Captain reclaims once its driver stops reporting. It returns how many runs it failed, and those of
// them whose environment was theirs alone, to delete; a sticky sandbox's environment outlives its
// runs.
func (d *Dispatcher) FailInterruptedRuns(ctx context.Context) (int64, []uuid.UUID, error) {
	const message = "serve restarted while the run ran"
	var failed []struct {
		ID     uuid.UUID
		Sticky bool
	}
	if err := d.DB.WithContext(ctx).Raw(`WITH run AS (
			UPDATE sandbox_runs r SET status = 'failed', status_message = ?, finished_at = now()
			WHERE r.status IN ('provisioning', 'running') AND r.kind <> 'agent' AND NOT (`+takeableJob+`)
			RETURNING r.id, r.sticky_sandbox_id
		), event AS (
			INSERT INTO sandbox_run_events (run_id, source, kind, message) SELECT id, 'gavel', 'failed', ? FROM run
		)
		SELECT id, sticky_sandbox_id IS NOT NULL AS sticky FROM run`, message, message).Scan(&failed).Error; err != nil {
		return 0, nil, fmt.Errorf("fail the sandbox runs serve was following when it stopped: %w", err)
	}
	var environments []uuid.UUID
	for _, run := range failed {
		if !run.Sticky {
			environments = append(environments, run.ID)
		}
	}
	return int64(len(failed)), environments, nil
}

// DeleteEnvironments deletes the environment of each of runs, whose runs serve stopped following,
// and names every one it could not delete.
func (d *Dispatcher) DeleteEnvironments(ctx context.Context, runs []uuid.UUID) error {
	var failures []error
	for _, run := range runs {
		if err := d.deleteEnvironment(ctx, run); err != nil {
			failures = append(failures, fmt.Errorf("delete the environment of sandbox run %s, which serve stopped following: %w", run, err))
		}
	}
	return errors.Join(failures...)
}

// deleteEnvironment deletes run's environment when the executor is a Deleter, and does nothing
// otherwise.
func (d *Dispatcher) deleteEnvironment(ctx context.Context, run uuid.UUID) error {
	deleter, ok := d.Executor.(Deleter)
	if !ok {
		return nil
	}
	return deleter.Delete(ctx, run)
}
