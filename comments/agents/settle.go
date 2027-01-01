package agents

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/flanksource/gavel/comments"
)

// settleGrace is how long a hand-off captain has not been given yet stays as it
// is: the longest an inline delivery holds its operation.
const settleGrace = 5 * time.Minute

// Settle records the outcome of tenant's hand-offs whose agent ended without
// reporting one here, as when the gavel that launched it exited, and retries
// those whose retry is due.
func (d delivery) Settle(ctx context.Context, tenant string) error {
	threads, err := d.Groups.UnsettledRuns(ctx, tenant)
	if err != nil {
		return fmt.Errorf("listing unsettled agent runs: %w", err)
	}
	var failures error
	for _, thread := range threads {
		err := d.settle(ctx, thread)
		// A thread of a scope this host no longer serves is not its to settle.
		if err != nil && !errors.Is(err, comments.ErrForbidden) && !errors.Is(err, comments.ErrNotFound) {
			failures = errors.Join(failures, fmt.Errorf("settling comment %s: %w", thread.ID, err))
		}
	}
	return failures
}

func (d delivery) settle(ctx context.Context, thread comments.Comment) error {
	run, err := AgentRunOf(thread)
	if err != nil || run == nil {
		return err
	}
	if run.State == "error" && !run.Unconfirmed {
		if run.RetryAt == nil || run.RetryAt.After(time.Now()) {
			return nil
		}
		return d.service.RetryDelivery(ctx, run.OperationID, run.Attempt+1)
	}
	settled, ended, err := d.outcome(ctx, thread, *run)
	if err != nil || !ended {
		return err
	}
	settled.Unconfirmed = false
	_, err = d.setAgentRun(ctx, runUpdate{Thread: thread.ID, Run: settled, Replaces: run})
	return err
}

// outcome is run as it ended; ended is false while its agent may still report.
func (d delivery) outcome(ctx context.Context, thread comments.Comment, run AgentRun) (settled AgentRun, ended bool, err error) {
	failure := run.holder() + " ended without replying"
	switch {
	case run.RunID != "":
		status, err := d.status(ctx, run.RunID)
		if err != nil || status.Running {
			return run, false, err
		}
		if status.Success && run.Routing {
			run.State, run.Error = "error", undelivered
			return run, true, nil
		}
		if status.Success {
			run.State, run.Error = "done", ""
			return run, true, nil
		}
		if status.Error != "" {
			failure = status.Error
		}
	case time.Since(run.RequestedAt) < settleGrace:
		return run, false, nil
	case run.State == "queued":
		failure = "the delivery was interrupted before an agent confirmed it"
	default:
		live, err := d.live(ctx, run.SessionID)
		if err != nil || live != nil {
			return run, false, err
		}
	}
	latest, err := d.service.Get(ctx, thread.ID)
	if err != nil {
		return run, false, err
	}
	if replied(latest, run) {
		run.State, run.Error = "done", ""
		return run, true, nil
	}
	run.State, run.Error = "error", failure
	return run, true, nil
}
