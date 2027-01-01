package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/comments"
)

// Admit refuses, with comments.ErrAgentBusy, handing threads to another agent
// while the one they were handed to may still be working on them: two agents
// would edit the same files.
func (d delivery) Admit(ctx context.Context, threads []comments.Comment, target comments.DeliverTarget) error {
	if target.Takeover {
		return nil
	}
	busy, err := d.busy(ctx, threads, target)
	if err != nil || len(busy) == 0 {
		return err
	}
	return fmt.Errorf("%w: %s, given comment %s at %s, has not finished", comments.ErrAgentBusy, busy[0].run.holder(), busy[0].thread, busy[0].run.RequestedAt.Format(time.RFC3339))
}

// handOff is a thread and the run it was handed to.
type handOff struct {
	thread string
	run    AgentRun
}

// busy are the hand-offs of threads whose agent, other than the one target
// reaches, may still be working.
func (d delivery) busy(ctx context.Context, threads []comments.Comment, target comments.DeliverTarget) ([]handOff, error) {
	destination, err := d.destination(ctx, threads[0], target)
	if err != nil {
		return nil, err
	}
	var busy []handOff
	for _, thread := range threads {
		run, err := AgentRunOf(thread)
		if err != nil {
			return nil, err
		}
		// A run still choosing a session yields to whoever hands the thread on.
		if run == nil || !run.unsettled() || run.Routing || (destination != "" && destination == run.SessionID) {
			continue
		}
		working, err := d.working(ctx, thread, *run)
		if err != nil {
			return nil, err
		}
		if working {
			busy = append(busy, handOff{thread: thread.ID, run: *run})
		}
	}
	return busy, nil
}

// destination is the session target reaches, or empty when it starts one or an
// AI has yet to choose it.
func (d delivery) destination(ctx context.Context, lead comments.Comment, target comments.DeliverTarget) (string, error) {
	if target.Kind == "session" {
		return target.SessionID, nil
	}
	if target.Fresh || target.Kind == comments.DeliverAI {
		return "", nil
	}
	session, err := d.Groups.GroupSession(ctx, lead.TenantID, lead.Target.ScopeURI, target.EffectiveGroupKey())
	if err != nil && !errors.Is(err, comments.ErrNotFound) {
		return "", fmt.Errorf("read the session of group %s: %w", target.EffectiveGroupKey(), err)
	}
	return session, nil
}

// working reports whether the agent run handed thread to may still act on it:
// captain's answer for a run it launched, else whether the session still runs
// and has not replied.
func (d delivery) working(ctx context.Context, thread comments.Comment, run AgentRun) (bool, error) {
	if run.RunID != "" {
		status, err := d.status(ctx, run.RunID)
		return status.Running, err
	}
	if run.State == "queued" {
		return time.Since(run.RequestedAt) < settleGrace, nil
	}
	if run.SessionID == "" || replied(thread, run) {
		return false, nil
	}
	live, err := d.live(ctx, run.SessionID)
	return live != nil, err
}

// status is how captain's run runID stands; one captain has no record of ended.
func (d delivery) status(ctx context.Context, runID string) (captaincli.PromptRunStatus, error) {
	status, err := d.Bridge.Status(ctx, runID)
	if errors.Is(err, captaincli.ErrUnknownPromptRun) {
		return captaincli.PromptRunStatus{Error: "the agent run ended and captain has no record of it"}, nil
	}
	if err != nil {
		return status, fmt.Errorf("reading agent run %s: %w", runID, err)
	}
	return status, nil
}

// takeOver stops the runs still working on threads that serve no others, so
// they cannot act alongside the next agent. An agent captain does not run in
// this process keeps running, which the sender accepted.
func (d delivery) takeOver(ctx context.Context, threads []comments.Comment, target comments.DeliverTarget) error {
	busy, err := d.busy(ctx, threads, target)
	if err != nil {
		return err
	}
	for _, held := range busy {
		shared, err := d.servesOthers(ctx, held.run, threads)
		if err != nil {
			return err
		}
		if shared || held.run.RunID == "" {
			logger.Infof("comment %s goes to another agent while %s keeps running", held.thread, held.run.holder())
			continue
		}
		if err := d.Bridge.Stop(ctx, held.run.RunID); err != nil && !errors.Is(err, captaincli.ErrUnknownPromptRun) {
			return fmt.Errorf("stopping %s: %w", held.run.holder(), err)
		}
	}
	return nil
}

// servesOthers reports whether run, or the session it runs, holds threads besides delivered.
func (d delivery) servesOthers(ctx context.Context, run AgentRun, delivered []comments.Comment) (bool, error) {
	unsettled, err := d.Groups.UnsettledRuns(ctx, delivered[0].TenantID)
	if err != nil {
		return false, fmt.Errorf("listing the comments %s works on: %w", run.holder(), err)
	}
	for _, thread := range unsettled {
		other, err := AgentRunOf(thread)
		if err != nil {
			return false, err
		}
		if other == nil {
			continue
		}
		same := (run.RunID != "" && other.RunID == run.RunID) || (run.SessionID != "" && other.SessionID == run.SessionID)
		if same && other.unsettled() && !slices.ContainsFunc(delivered, func(c comments.Comment) bool { return c.ID == thread.ID }) {
			return true, nil
		}
	}
	return false, nil
}

// replied reports whether an agent answered thread after run was requested.
func replied(thread comments.Comment, run AgentRun) bool {
	return slices.ContainsFunc(thread.Messages, func(message comments.Message) bool {
		return run.ActorID != "" && message.Author.Kind == "agent" && message.Author.ID == run.ActorID && message.CreatedAt.After(run.RequestedAt)
	})
}
