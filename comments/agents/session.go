package agents

import (
	"context"
	"errors"
	"fmt"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/gavel/comments"
)

// toSession delivers threads into target's session: live, or an ended one of
// their scope that is resumed, managed or recently used in its project. Any
// other session is an error.
func (d delivery) toSession(ctx context.Context, threads []comments.Comment, target comments.DeliverTarget) (AgentRun, error) {
	id, edits := target.SessionID, target.Edits
	run := AgentRun{SessionID: id, RequestedAt: time.Now().UTC(), State: "queued", Target: AgentRunTarget{Label: id}, Edits: edits}
	live, err := d.live(ctx, id)
	if err != nil {
		return run, err
	}
	managed, err := d.managed(ctx, threads[0], id)
	if err != nil {
		return run, err
	}
	if managed == nil && live == nil {
		if managed, err = d.recentSession(ctx, threads[0], target); err != nil {
			return run, err
		}
	}
	if managed != nil {
		// An explicit session selection follows that conversation even after its
		// group has been switched to a fresh one, and is never replaced by another.
		managed.GroupKey = ""
	}
	switch {
	case live != nil:
		return d.toLive(ctx, threads, liveTarget{Session: *live, Managed: managed, Edits: edits})
	case managed != nil:
		return d.resume(ctx, threads, *managed, edits)
	default:
		return run, sessionGone(id)
	}
}

// liveTarget is a live session threads go to. Managed, when gavel launched it,
// is how captain resumes it should it end before it takes them.
type liveTarget struct {
	Session comments.AgentSession
	Managed *comments.ManagedSession
	Edits   string
}

// toLive hands threads to a live session as its agent (the user assigns, the
// agent acknowledges) and has captain deliver them in one message.
func (d delivery) toLive(ctx context.Context, threads []comments.Comment, target liveTarget) (AgentRun, error) {
	session := target.Session
	run := d.stamp(AgentRun{SessionID: session.ID, RequestedAt: time.Now().UTC(), State: "queued", Target: AgentRunTarget{Label: session.Title}, Edits: target.Edits})
	agent := comments.Actor{Kind: "agent", ID: session.Source + ":" + session.ID, Label: session.Model}
	run.ActorID = agent.ID
	for _, thread := range threads {
		previous, err := AgentRunOf(thread)
		if err != nil {
			return run, err
		}
		if previous != nil && previous.SessionID == session.ID && previous.unsettled() && previous.RunID != "" {
			run.RunID = previous.RunID
			break
		}
	}
	if agent.Label == "" {
		agent.Label = session.Source
	}
	options := messageOptions{Agent: agent, BaseURL: d.BaseURL, Edits: target.Edits}
	if target.Edits == comments.EditsPropose {
		dir, err := d.Workdir(ctx, threads[0].Target)
		if err != nil {
			return run, err
		}
		options.Dir = dir
	}
	threads, err := d.claim(ctx, threads, agent, run)
	if err != nil {
		return run, err
	}
	message, err := threadMessage(threads, options)
	if err != nil {
		return run, err
	}
	request := captaincli.SessionDelivery{SessionID: session.ID, Text: message}
	var resume *preparedRun
	if target.Managed != nil {
		dir, err := d.sessionDir(ctx, threads[0].Target, *target.Managed)
		if err != nil {
			return run, err
		}
		if resume, err = d.prepare(ctx, threadStart(threads, *target.Managed, run, false), agent, dir); err != nil {
			return run, err
		}
		request.Resume = &resume.invocation
		if deadline, ok := ctx.Deadline(); ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(resume.ctx, deadline)
			defer cancel()
		} else {
			ctx = resume.ctx
		}
	}
	delivered, err := d.Bridge.Deliver(ctx, request)
	if err != nil {
		return run, fmt.Errorf("delivering %s to session %s: %w", threadIDs(threads), session.ID, err)
	}
	if delivered.Run != nil {
		return resume.recorder.launched(delivered.Run.RunID)
	}
	run.State, run.Target.Channel = string(delivered.Sent.Status), string(delivered.Sent.Channel)
	lead := threads[0]
	recorded := errors.Join(d.setRuns(ctx, threads, run), d.Groups.TouchSession(ctx, lead.TenantID, lead.Target.ScopeURI, session.ID, time.Now().UTC()))
	if recorded != nil {
		return run, fmt.Errorf("%w: recording the delivery into session %s: %w", captaincli.ErrDeliveryUnconfirmed, session.ID, recorded)
	}
	return run, nil
}

// stamp names the operation run is made by.
func (d delivery) stamp(run AgentRun) AgentRun {
	run.OperationID, run.Attempt = d.operation, d.attempt
	return run
}

// claim assigns every thread to agent and records run as its agentRun,
// answering the threads as they now are. A delivery that expects a hand-off
// records run first, so a thread someone else handed on keeps their agent.
func (d delivery) claim(ctx context.Context, threads []comments.Comment, agent comments.Actor, run AgentRun) ([]comments.Comment, error) {
	claimed := make([]comments.Comment, 0, len(threads))
	for _, thread := range threads {
		if _, err := d.setAgentRun(ctx, runUpdate{Thread: thread.ID, Run: run}); err != nil {
			return nil, err
		}
		updated, err := claimForAgent(ctx, d.service, thread.ID, agent)
		if err != nil {
			return nil, err
		}
		claimed = append(claimed, updated)
	}
	return claimed, nil
}

// setRuns records run as every thread's agentRun; a thread that cannot be
// updated does not keep the others from being.
func (d delivery) setRuns(ctx context.Context, threads []comments.Comment, run AgentRun) error {
	var failures error
	for _, thread := range threads {
		_, err := d.setAgentRun(ctx, runUpdate{Thread: thread.ID, Run: run})
		failures = errors.Join(failures, err)
	}
	return failures
}
