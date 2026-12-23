package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/gavel/comments"
)

const (
	// sessionTail and sessionTextLimit bound what get_session answers.
	sessionTail      = 40
	sessionTextLimit = 12000
	partTextLimit    = 1000
	// promptLimit bounds each first prompt list_sessions answers.
	promptLimit = 400
)

// tools are what a routing run works with: it can read the project's sessions
// and threads, and hand its own threads on. It cannot reach another project's
// sessions, choose the edits policy, or change a thread any other way.
func (r *router) tools() []api.ToolDefinition {
	readOnly := true
	threads := map[string]any{"type": "array", "minItems": 1, "items": map[string]any{"type": "string"}, "description": "The ids of the threads to deliver together"}
	reason := map[string]any{"type": "string", "description": "One sentence for the reviewer on why the threads go there"}
	object := func(required []string, properties map[string]any) map[string]any {
		return map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
	}
	return []api.ToolDefinition{
		{
			Name: "list_sessions", ReadOnlyHint: &readOnly, DefaultPermission: api.ToolPolicyAllow, Handler: r.listSessions,
			Description: "List the agent sessions of this project and its git worktrees that a thread can be delivered to: live ones, and ones that ended recently, which a delivery resumes.",
			InputSchema: object([]string{}, map[string]any{}),
		},
		{
			Name: "get_session", ReadOnlyHint: &readOnly, DefaultPermission: api.ToolPolicyAllow, Handler: r.getSession,
			Description: "Read the latest messages and tool calls of a listed session, to see what it is working on.",
			InputSchema: stringsSchema(map[string]string{"sessionId": "The session's id from list_sessions"}),
		},
		{
			Name: "list_related_threads", ReadOnlyHint: &readOnly, DefaultPermission: api.ToolPolicyAllow, Handler: r.listRelated,
			Description: "List the other comment threads on the same pages or files, and the session each was delivered to.",
			InputSchema: object([]string{}, map[string]any{}),
		},
		{
			Name: "deliver_to_session", DefaultPermission: api.ToolPolicyAllow, Handler: r.deliverToSession,
			Description: "Deliver threads to a listed session in one message, resuming it if it has ended. Each thread can be delivered once.",
			InputSchema: object([]string{"threads", "sessionId", "reason"}, map[string]any{
				"threads": threads, "sessionId": map[string]any{"type": "string", "description": "The session's id from list_sessions"}, "reason": reason,
			}),
		},
		{
			Name: "start_session", DefaultPermission: api.ToolPolicyAllow, Handler: r.startSession,
			Description: "Start a new session for threads no listed session fits. Each thread can be delivered once.",
			InputSchema: object([]string{"threads", "reason"}, map[string]any{"threads": threads, "reason": reason}),
		},
	}
}

func (r *router) sessions() ([]candidate, error) {
	return r.delivery.candidates(r.ctx, r.lead.TenantID, r.lead.Target.ScopeURI)
}

// session is the candidate the call names; any other session is refused.
func (r *router) session(input map[string]any) (candidate, error) {
	id, err := requiredString(input, "sessionId")
	if err != nil {
		return candidate{}, err
	}
	found, err := r.sessions()
	if err != nil {
		return candidate{}, err
	}
	i := slices.IndexFunc(found, func(c candidate) bool { return c.ID == id })
	if i < 0 {
		return candidate{}, fmt.Errorf("session %s is not one of this project's live or recent sessions; choose one from list_sessions", id)
	}
	return found[i], nil
}

func (r *router) listSessions(context.Context, map[string]any) (any, error) {
	found, err := r.sessions()
	r.mu.Lock()
	defer r.mu.Unlock()
	if err != nil {
		r.failure = err
		return nil, err
	}
	r.listed = true
	for i := range found {
		found[i].InitialPrompt = clip(found[i].InitialPrompt, promptLimit)
	}
	return found, nil
}

// sessionMessageText is one message of a session as get_session answers it.
type sessionMessageText struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

func (r *router) getSession(_ context.Context, input map[string]any) (any, error) {
	session, err := r.session(input)
	if err != nil {
		return nil, err
	}
	result, err := r.delivery.Bridge.Session(r.ctx, session.ID, sessionTail)
	if err != nil {
		return nil, fmt.Errorf("read session %s: %w", session.ID, err)
	}
	return map[string]any{"session": session, "messages": latestMessages(result)}, nil
}

// latestMessages are the newest messages that fit sessionTextLimit, oldest first.
func latestMessages(result captaincli.SessionGetResult) []sessionMessageText {
	found := []sessionMessageText{}
	if len(result.Sessions) == 0 || result.Sessions[0].Detail == nil {
		return found
	}
	size := 0
	for _, message := range slices.Backward(result.Sessions[0].Detail.Messages) {
		var lines []string
		for _, part := range message.Parts {
			switch {
			case part.ToolName != "":
				lines = append(lines, clip("["+part.ToolName+"] "+string(part.Input), partTextLimit))
			case strings.TrimSpace(part.Text) != "":
				lines = append(lines, clip(part.Text, partTextLimit))
			}
		}
		if len(lines) == 0 {
			continue
		}
		text := strings.Join(lines, "\n")
		if len(found) == 0 {
			text = clip(text, sessionTextLimit)
		}
		if size += len([]rune(text)); size > sessionTextLimit && len(found) > 0 {
			break
		}
		found = append(found, sessionMessageText{Role: message.Role, Text: text})
	}
	slices.Reverse(found)
	return found
}

// relatedThread is another thread on a routed thread's target.
type relatedThread struct {
	ID        string    `json:"id"`
	Target    string    `json:"target"`
	Status    string    `json:"status"`
	Body      string    `json:"body"`
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	SessionID string    `json:"sessionId,omitempty"`
}

func (r *router) listRelated(context.Context, map[string]any) (any, error) {
	var targets []string
	for _, id := range r.order {
		thread, err := r.delivery.service.Get(r.ctx, id)
		if err != nil {
			return nil, fmt.Errorf("read thread %s: %w", id, err)
		}
		if !slices.Contains(targets, thread.Target.URI) {
			targets = append(targets, thread.Target.URI)
		}
	}
	found := []relatedThread{}
	for _, uri := range targets {
		threads, err := r.delivery.service.List(r.ctx, comments.Filter{ScopeURI: r.lead.Target.ScopeURI, TargetURI: uri, Limit: 200})
		if err != nil {
			return nil, fmt.Errorf("list the threads on %s: %w", uri, err)
		}
		for _, thread := range threads {
			if slices.Contains(r.order, thread.ID) {
				continue
			}
			run, err := AgentRunOf(thread)
			if err != nil {
				return nil, err
			}
			related := relatedThread{ID: thread.ID, Target: uri, Status: thread.Status, Body: clip(thread.Body, promptLimit), UpdatedAt: thread.UpdatedAt}
			if run != nil {
				related.SessionID = run.SessionID
			}
			found = append(found, related)
		}
	}
	return found, nil
}

// routed is what a delivering tool answers.
type routed struct {
	Session   string   `json:"session"`
	SessionID string   `json:"sessionId,omitempty"`
	State     string   `json:"state"`
	Remaining []string `json:"remaining"`
}

func (r *router) deliverToSession(_ context.Context, input map[string]any) (any, error) {
	session, err := r.session(input)
	if err != nil {
		return nil, err
	}
	return r.deliver(input, comments.DeliverTarget{Kind: "session", SessionID: session.ID, Prompt: r.target.Prompt, RunOptions: r.target.RunOptions, Edits: r.target.Edits})
}

func (r *router) startSession(_ context.Context, input map[string]any) (any, error) {
	r.mu.Lock()
	listed := r.listed
	r.mu.Unlock()
	if !listed {
		return nil, errors.New("call list_sessions first: a new session is only for threads no listed session fits; if it keeps failing, stop and say so")
	}
	return r.deliver(input, r.newSession())
}

func (r *router) deliver(input map[string]any, target comments.DeliverTarget) (any, error) {
	reason, err := requiredString(input, "reason")
	if err != nil {
		return nil, err
	}
	raw, ok := input["threads"].([]any)
	if !ok || len(raw) == 0 {
		return nil, fmt.Errorf("threads is required and must be a non-empty array of thread ids")
	}
	ids := make([]string, 0, len(raw))
	for _, value := range raw {
		id, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("threads must be thread ids, not %T", value)
		}
		ids = append(ids, id)
	}
	run, err := r.handOff(ids, target, strings.TrimSpace(reason))
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return routed{Session: run.Target.Label, SessionID: run.SessionID, State: run.State, Remaining: r.left()}, nil
}

// clip is text cut to at most limit runes.
func clip(text string, limit int) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + "…"
}
