package agents

import (
	"context"
	"errors"
	"fmt"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/comments"
)

// toSession delivers threads into session id: live, or an ended managed
// session of their scope, which is resumed. Any other session is an error.
func (d delivery) toSession(ctx context.Context, threads []comments.Comment, id, edits string) (AgentRun, error) {
	run := AgentRun{SessionID: id, RequestedAt: time.Now().UTC(), State: "queued", Target: AgentRunTarget{Label: id}, Edits: edits}
	live, err := d.live(ctx, id)
	if err != nil {
		return run, err
	}
	managed, err := d.managed(ctx, threads[0], id)
	if err != nil {
		return run, err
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
	if agent.Label == "" {
		agent.Label = session.Source
	}
	dir, err := d.liveDir(ctx, threads[0], target)
	if err != nil {
		return run, err
	}
	if threads, err = d.claim(ctx, threads, agent, run); err != nil {
		return run, err
	}
	message, err := threadMessage(threads, messageOptions{Agent: agent, BaseURL: d.BaseURL, Edits: target.Edits, Dir: dir})
	if err != nil {
		return run, err
	}
	request := captaincli.SessionDelivery{SessionID: session.ID, Text: message}
	var resume *preparedRun
	if target.Managed != nil {
		if resume, err = d.prepare(ctx, threadStart(threads, *target.Managed, run, false), agent, dir); err != nil {
			return run, err
		}
		ctx, request.Resume = resume.ctx, &resume.invocation
	}
	delivered, err := d.Bridge.Deliver(ctx, request)
	if err != nil {
		return run, fmt.Errorf("delivering %s to session %s: %w", threadIDs(threads), session.ID, err)
	}
	if delivered.Run != nil {
		return resume.recorder.launched(delivered.Run.RunID), nil
	}
	run.State, run.Target.Channel = string(delivered.Sent.Status), string(delivered.Sent.Channel)
	lead := threads[0]
	recorded := errors.Join(d.setRuns(ctx, threads, run), d.Groups.TouchSession(ctx, lead.TenantID, lead.Target.ScopeURI, session.ID, time.Now().UTC()))
	if recorded != nil {
		// The agent has the threads: reporting this as a failed delivery would have them sent twice.
		logger.Errorf("recording the delivery of %s into session %s: %v", threadIDs(threads), session.ID, recorded)
	}
	return run, nil
}

// liveDir is the directory a live session's message names its files in: only a
// proposal, or a resume, needs the scope to have one.
func (d delivery) liveDir(ctx context.Context, lead comments.Comment, target liveTarget) (string, error) {
	if target.Edits != comments.EditsPropose && target.Managed == nil {
		return "", nil
	}
	return d.Workdir(ctx, lead.Target)
}

// stamp names the operation run is made by.
func (d delivery) stamp(run AgentRun) AgentRun {
	run.OperationID, run.Attempt = d.operation, d.attempt
	return run
}

// claim assigns every thread to agent and records run as its agentRun,
// answering the threads as they now are.
func (d delivery) claim(ctx context.Context, threads []comments.Comment, agent comments.Actor, run AgentRun) ([]comments.Comment, error) {
	claimed := make([]comments.Comment, 0, len(threads))
	for _, thread := range threads {
		if _, err := claimForAgent(ctx, d.service, thread.ID, agent); err != nil {
			return nil, err
		}
		updated, err := setAgentRun(ctx, d.service, runUpdate{Thread: thread.ID, Run: run})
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
		_, err := setAgentRun(ctx, d.service, runUpdate{Thread: thread.ID, Run: run})
		failures = errors.Join(failures, err)
	}
	return failures
}
