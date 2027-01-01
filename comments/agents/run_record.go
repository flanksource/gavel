package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/flanksource/gavel/comments"
	commentapi "github.com/flanksource/gavel/comments/clicky"
)

// AgentRun is a thread's hand-off to an agent session, kept under "agentRun" in
// the comment's content in clicky-ui's CommentAgentRun shape.
type AgentRun struct {
	ActorID     string         `json:"actorId,omitempty"`
	Unconfirmed bool           `json:"unconfirmed,omitempty"`
	Routing     bool           `json:"routing,omitempty"`
	SessionID   string         `json:"sessionId"`
	RequestedAt time.Time      `json:"requestedAt"`
	State       string         `json:"state"`
	Error       string         `json:"error,omitempty"`
	Target      AgentRunTarget `json:"target"`
	// Edits is the delivery's edits policy, comments.EditsDirect or EditsPropose:
	// a propose run answers with a proposal and never resolves the thread itself.
	Edits string `json:"edits,omitempty"`
	// Reason is why AI delivery chose this session.
	Reason string `json:"reason,omitempty"`
	// RunID is the captain run launched for the thread; none when a session that
	// was already running received it.
	RunID string `json:"runId,omitempty"`
	// OperationID is the delivery that made the run, and Attempt how many
	// automatic retries led to it.
	OperationID string `json:"operationId,omitempty"`
	Attempt     int    `json:"attempt,omitempty"`
	// RetryAt is when gavel delivers a failed run's threads again; none when it will not.
	RetryAt *time.Time `json:"retryAt,omitempty"`
}

// unsettled reports whether the run has no outcome yet.
func (r AgentRun) unsettled() bool {
	return r.Unconfirmed || r.State == "queued" || r.State == "sent" || r.State == "delivered"
}

// holder names who the run handed its thread to.
func (r AgentRun) holder() string {
	if r.Target.Label != "" {
		return r.Target.Label
	}
	return "session " + r.SessionID
}

// AgentRunOf is the hand-off recorded on c, nil when it has none.
func AgentRunOf(c comments.Comment) (*AgentRun, error) {
	var content struct {
		AgentRun *AgentRun `json:"agentRun"`
	}
	if err := decodeOptional(c.Content, &content); err != nil {
		return nil, fmt.Errorf("comment %s agentRun: %w", c.ID, err)
	}
	return content.AgentRun, nil
}

// requireEdits refuses a target that reached the host without an edits
// policy: the comments service resolves an empty one from the target's comment
// agent rule before every delivery and preview. A delivery refused here is
// still recorded on its threads as an errored agentRun.
func requireEdits(target comments.DeliverTarget) error {
	if target.Edits != comments.EditsDirect && target.Edits != comments.EditsPropose {
		return fmt.Errorf("delivery target has edits policy %q, not the %q or %q the comments service resolves", target.Edits, comments.EditsDirect, comments.EditsPropose)
	}
	return nil
}

// AgentRunTarget is where the thread went, and the channel captain delivered it through.
type AgentRunTarget struct {
	Label   string `json:"label"`
	Channel string `json:"channel,omitempty"`
}

// claimForAgent assigns the thread to agent as the requesting user, unless it
// already is, then acknowledges it as that agent, so the agent holds it while
// it works. Each step runs on the thread's latest version, so the creator's own
// follow-up changes (attachments) do not fail the claim.
func claimForAgent(ctx context.Context, service *comments.Service, id string, agent comments.Actor) (comments.Comment, error) {
	_, err := service.WithLatest(ctx, id, func(c comments.Comment) (comments.Comment, error) {
		if c.Assignee != nil && c.Assignee.Kind == agent.Kind && c.Assignee.ID == agent.ID {
			return c, nil
		}
		return service.Act(ctx, comments.ActionRequest{ID: id, ExpectedVersion: c.Version, Action: "assign", Assignee: &agent})
	})
	if err != nil {
		return comments.Comment{}, fmt.Errorf("assigning thread %s to %s: %w", id, agent.ID, err)
	}
	asAgent := commentapi.WithActor(ctx, agent)
	asAgent = context.WithValue(asAgent, hostedClaimKey{}, hostedClaim{thread: id, actor: agent})
	comment, err := service.WithLatest(asAgent, id, func(c comments.Comment) (comments.Comment, error) {
		return service.Act(asAgent, comments.ActionRequest{ID: id, ExpectedVersion: c.Version, Action: "acknowledge"})
	})
	if err != nil {
		return comments.Comment{}, fmt.Errorf("acknowledging thread %s as %s: %w", id, agent.ID, err)
	}
	return comment, nil
}

// runUpdate records Run on Thread, unless the thread has since been handed on.
type runUpdate struct {
	Thread string
	Run    AgentRun
	// Replaces, when set, is the only run the update may replace: one that
	// reported its own outcome meanwhile keeps it.
	Replaces *AgentRun
}

func (u runUpdate) supersedes(current AgentRun) bool {
	if u.Replaces != nil {
		return current.RequestedAt.Equal(u.Replaces.RequestedAt) && current.State == u.Replaces.State
	}
	return !current.RequestedAt.After(u.Run.RequestedAt)
}

// setAgentRun records update under "agentRun" in the latest comment's content, keeping its other keys.
func (d delivery) setAgentRun(ctx context.Context, update runUpdate) (comments.Comment, error) {
	id, run := update.Thread, update.Run
	if d.reason != "" {
		run.Reason = d.reason
	}
	encoded, err := json.Marshal(run)
	if err != nil {
		return comments.Comment{}, err
	}
	comment, err := d.service.WithLatest(ctx, id, func(c comments.Comment) (comments.Comment, error) {
		content := map[string]json.RawMessage{}
		if len(c.Content) > 0 && string(c.Content) != "null" {
			if err := json.Unmarshal(c.Content, &content); err != nil {
				return comments.Comment{}, fmt.Errorf("comment %s content is not a JSON object: %w", id, err)
			}
		}
		var current AgentRun
		if raw := content["agentRun"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &current); err != nil {
				return comments.Comment{}, fmt.Errorf("comment %s agentRun: %w", id, err)
			}
			// Reserve the hosted session in the same versioned write that records
			// it. A competing delivery's error must not replace the active run.
			if d.exclusive && current.SessionID != run.SessionID && (current.State == "queued" || current.State == "sent") {
				if run.State == "error" {
					return c, nil
				}
				return comments.Comment{}, fmt.Errorf("%w: this thread already has an active agent run", comments.ErrConflict)
			}
		}
		if expected, ok := d.expected[id]; ok && !current.RequestedAt.Equal(run.RequestedAt) && !current.RequestedAt.Equal(expected) {
			return comments.Comment{}, fmt.Errorf("%w: thread %s was handed to another agent meanwhile", comments.ErrConflict, id)
		}
		if !update.supersedes(current) {
			if d.exclusive && run.State == "queued" {
				return comments.Comment{}, comments.ErrConflict
			}
			return c, nil
		}
		content["agentRun"] = encoded
		merged, err := json.Marshal(content)
		if err != nil {
			return comments.Comment{}, err
		}
		return d.service.Act(ctx, comments.ActionRequest{ID: id, ExpectedVersion: c.Version, Action: "metadata", Content: merged})
	})
	if err != nil {
		return comments.Comment{}, fmt.Errorf("recording agent run on comment %s: %w", id, err)
	}
	return comment, nil
}

// targetLabel names where target sends a thread before the session is known.
func targetLabel(target comments.DeliverTarget) string {
	switch target.Kind {
	case "run":
		return "New " + target.Prompt + " session"
	case comments.DeliverAI:
		return routeLabel
	}
	return target.SessionID
}
