package agents

import (
	"context"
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
	if live != nil {
		return d.toLive(ctx, threads, *live, edits)
	}
	managed, err := d.managed(ctx, threads[0], id)
	if err != nil {
		return run, err
	}
	if managed == nil {
		if managed, err = d.recentSession(ctx, threads[0], target); err != nil {
			return run, err
		}
	}
	if managed == nil {
		return run, fmt.Errorf("agent session %s is no longer live; choose another", id)
	}
	// An explicit session selection follows that conversation even after its
	// group has been switched to a fresh one.
	managed.GroupKey = ""
	return d.resume(ctx, threads, *managed, edits)
}

// toLive hands threads to a live session as its agent (the user assigns, the
// agent acknowledges) and delivers them into it in one message.
func (d delivery) toLive(ctx context.Context, threads []comments.Comment, session comments.AgentSession, edits string) (AgentRun, error) {
	run := AgentRun{SessionID: session.ID, RequestedAt: time.Now().UTC(), State: "queued", Target: AgentRunTarget{Label: session.Title}, Edits: edits}
	agent := comments.Actor{Kind: "agent", ID: session.Source + ":" + session.ID, Label: session.Model}
	if agent.Label == "" {
		agent.Label = session.Source
	}
	options := messageOptions{Agent: agent, BaseURL: d.BaseURL, Edits: edits}
	if edits == comments.EditsPropose {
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
	result, err := d.Bridge.Deliver(ctx, session.ID, message)
	if err != nil {
		return run, fmt.Errorf("delivering %s to session %s: %w", threadIDs(threads), session.ID, err)
	}
	run.State, run.Target.Channel = string(result.Status), string(result.Channel)
	lead := threads[0]
	if err = d.Groups.TouchSession(ctx, lead.TenantID, lead.Target.ScopeURI, session.ID, time.Now().UTC()); err != nil {
		return run, fmt.Errorf("%w: recording the delivery into session %s: %w", captaincli.ErrDeliveryUnconfirmed, session.ID, err)
	}
	if err = d.setRuns(ctx, threads, run); err != nil {
		return run, fmt.Errorf("%w: %w", captaincli.ErrDeliveryUnconfirmed, err)
	}
	return run, nil
}

// claim assigns every thread to agent and records run as its agentRun,
// answering the threads as they now are. A delivery that expects a hand-off
// records run first, so a thread someone else handed on keeps their agent.
func (d delivery) claim(ctx context.Context, threads []comments.Comment, agent comments.Actor, run AgentRun) ([]comments.Comment, error) {
	claimed := make([]comments.Comment, 0, len(threads))
	for _, thread := range threads {
		if d.expected != nil {
			if _, err := d.setAgentRun(ctx, thread.ID, run); err != nil {
				return nil, err
			}
		}
		if _, err := claimForAgent(ctx, d.service, thread.ID, agent); err != nil {
			return nil, err
		}
		updated, err := d.setAgentRun(ctx, thread.ID, run)
		if err != nil {
			return nil, err
		}
		claimed = append(claimed, updated)
	}
	return claimed, nil
}

// setRuns records run as every thread's agentRun.
func (d delivery) setRuns(ctx context.Context, threads []comments.Comment, run AgentRun) error {
	for _, thread := range threads {
		if _, err := d.setAgentRun(ctx, thread.ID, run); err != nil {
			return err
		}
	}
	return nil
}
