package comments

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

var (
	// ErrDelivery is an agent delivery that ran and failed; the failure is also
	// recorded on the comment (content.agentRun) by the host's Delivery.
	ErrDelivery = errors.New("agent delivery failed")
	// ErrUnsupported is a request the host did not opt into, e.g. agent delivery.
	ErrUnsupported = errors.New("comment host does not support this")
	// ErrNoWorkdir is a scope with no local working directory for an agent
	// session: its threads can start no managed session and mention none.
	ErrNoWorkdir = errors.New("scope has no local working directory")
	// ErrAgentBusy is a thread handed to another agent while the one it was
	// handed to may still be working on it; DeliverTarget.Takeover sends it anyway.
	ErrAgentBusy = errors.New("another agent may still be working on this")
	// ErrNotSent marks a delivery that failed before anything reached an agent,
	// so sending it again cannot have two turns act on it.
	ErrNotSent = errors.New("nothing was sent to an agent")
)

// DeliverAgent is the operation kind that hands a thread to an agent.
const DeliverAgent = "deliver-agent"

const (
	// deliveryLease bounds one inline delivery: a live-session send or a session launch.
	deliveryLease = 5 * time.Minute
	// deliveryTimeout ends an inline delivery while its lease still lets its outcome be recorded.
	deliveryTimeout = deliveryLease - 30*time.Second
)

// DeliverAI is the target kind that has an AI choose the session a thread
// belongs to, or start the target's run when none fits.
const DeliverAI = "ai"

// DeliverTarget is where a thread goes: a live session, a new managed run, or
// wherever an AI finds it belongs. An AI target's Prompt and RunOptions are the
// run it starts when no session fits; each, when empty, is the comment agent
// rule's.
type DeliverTarget struct {
	Kind      string `json:"kind"`
	SessionID string `json:"sessionId,omitempty"`
	Prompt    string `json:"prompt,omitempty"`
	SpecHash  string `json:"specHash,omitempty"`
	// RunOptions are the host Delivery's own run choices, decoded strictly by it.
	RunOptions json.RawMessage `json:"runOptions,omitempty"`
	// GroupKey reuses the live session recorded for it in the target's scope.
	GroupKey string `json:"groupKey,omitempty"`
	// Fresh always launches a new session, never reusing GroupKey's; the launched
	// session becomes the group's, so the group's later deliveries reuse it.
	Fresh bool `json:"fresh,omitempty"`
	// Edits is EditsDirect or EditsPropose: the agent answers with a proposed
	// patch and must not edit the project's files. Empty inherits the policy of
	// the target's comment agent rule (AgentRules), EditsDirect when it sets none;
	// the service resolves it before a delivery reaches the host's Delivery.
	Edits string `json:"edits,omitempty"`
	// Takeover hands the thread over although the agent it was handed to may
	// still be working on it. The host stops that agent first when it runs it
	// for these threads alone; any other agent keeps running.
	Takeover bool `json:"takeover,omitempty"`
}

// EffectiveGroupKey is the group a run reuses when no explicit group is configured.
func (t DeliverTarget) EffectiveGroupKey() string {
	if t.GroupKey == "" {
		return "comments:shared"
	}
	return t.GroupKey
}

func (t DeliverTarget) Validate() error {
	if t.Edits != "" && t.Edits != EditsDirect && t.Edits != EditsPropose {
		return fmt.Errorf("%w: edits must be %q or %q, not %q", ErrInvalid, EditsDirect, EditsPropose, t.Edits)
	}
	switch {
	case t.Kind == "session" && strings.TrimSpace(t.SessionID) != "" && t.Prompt == "" && len(t.RunOptions) == 0 && t.GroupKey == "" && !t.Fresh:
		return nil
	case t.Kind == "run" && strings.TrimSpace(t.Prompt) != "" && t.SessionID == "",
		t.Kind == DeliverAI && t.SessionID == "" && t.GroupKey == "" && !t.Fresh:
		if len(t.RunOptions) > 0 && !json.Valid(t.RunOptions) {
			return fmt.Errorf("%w: runOptions must be JSON", ErrInvalid)
		}
		return nil
	}
	return fmt.Errorf("%w: target must be {kind:\"session\", sessionId}, {kind:\"run\", prompt, runOptions?, groupKey?, fresh?} or {kind:\"ai\", prompt?, runOptions?}", ErrInvalid)
}

// AgentSession is a deliverable destination: a live agent session, or an ended
// managed session that a delivery resumes.
type AgentSession struct {
	ID       string `json:"id"`
	Source   string `json:"source"`
	Title    string `json:"title"`
	Model    string `json:"model,omitempty"`
	Provider string `json:"provider,omitempty"`
	CWD      string `json:"cwd,omitempty"`
	Status   string `json:"status,omitempty"`
	InCmux   bool   `json:"inCmux"`
	// Managed is a session the host launched for the scope's threads.
	Managed bool `json:"managed,omitempty"`
	// Resumable is an ended managed session a delivery resumes with its recorded prompt.
	Resumable bool `json:"resumable,omitempty"`

	StartedAt time.Time `json:"startedAt,omitzero"`
	// LastUsedAt is the latest known activity, delivery or start time.
	LastUsedAt time.Time            `json:"lastUsedAt,omitzero"`
	Context    *AgentSessionContext `json:"context,omitempty"`
}

// ManagedSession is a session a host's Delivery launched for a scope's threads,
// recorded with what it runs so it is listed after it ends and resumed with the
// same prompt and run options.
type ManagedSession struct {
	ID         string          `json:"id"`
	ScopeURI   string          `json:"scopeUri"`
	GroupKey   string          `json:"groupKey,omitempty"`
	Prompt     string          `json:"prompt"`
	RunOptions json.RawMessage `json:"runOptions,omitempty"`
	// Label titles the session once it has ended: the first line of the thread it started for.
	Label           string    `json:"label"`
	CWD             string    `json:"cwd"`
	Source          string    `json:"source,omitempty"`
	Model           string    `json:"model,omitempty"`
	StartedAt       time.Time `json:"startedAt"`
	LastDeliveredAt time.Time `json:"lastDeliveredAt"`
}

// AgentSessionContext is how much of the model's context window the session currently fills.
type AgentSessionContext struct {
	UsedTokens   int `json:"usedTokens"`
	WindowTokens int `json:"windowTokens"`
}

// SessionQuery narrows live sessions to those working in ScopeURI's directory,
// unless All; with a ScopeURI the scope's managed sessions are listed too.
// GroupKey returns only the group's current session and requires ScopeURI.
// TenantID is the requesting principal's, set by Service.AgentSessions.
type SessionQuery struct {
	TenantID string
	ScopeURI string
	GroupKey string
	All      bool
	// SessionID requests the draft's exact destination, including outside the scope's picker results.
	SessionID string
}

// Delivery executes deliver-agent operations for a host that opted into agents.
type Delivery interface {
	Executor
	// NormalizeTarget validates host-specific options and resolves alternate forms of a target ID.
	NormalizeTarget(DeliverTarget) (DeliverTarget, error)
	Sessions(context.Context, SessionQuery) ([]AgentSession, error)
	// Mentionables are the agents, besides the rule's @agent, a comment on the
	// query's target addresses with an @name token, each with where it delivers:
	// the runtime families always, the scope's sessions only when the query asks.
	Mentionables(context.Context, MentionQuery) ([]Mentionable, error)
	// Preview renders what a run target would start for c without claiming or launching.
	Preview(context.Context, Comment, DeliverTarget) (json.RawMessage, error)
	// RecordFailure records on the thread an automatic delivery to target that
	// failed before its executor ran (a route lookup, or a queue that kept conflicting).
	RecordFailure(context.Context, DeliveryFailure) error
	// StartSession starts a named managed session for a page ahead of its
	// threads and answers it once the session reports its id; later deliveries
	// to that id resume it with their threads.
	StartSession(context.Context, StartSessionRequest) (AgentSession, error)
	// Admit answers ErrAgentBusy when target would put a second agent on
	// threads another may still be working on, unless target takes over; it runs
	// before a delivery is queued.
	Admit(ctx context.Context, threads []Comment, target DeliverTarget) error
	// Settle records the outcome of the tenant's hand-offs that nothing will
	// report on any more, and retries (RetryDelivery) those that are due.
	Settle(ctx context.Context, tenant string) error
}

// StartSessionRequest starts a managed session for the page Target of
// ScopeURI before any thread is delivered to it, titled <Prefix>-<6 random
// lowercase letters or digits>. Prompt defaults to the host's comment agent
// prompt, GroupKey to Target, and an empty Edits inherits the target's comment
// agent rule as a delivery's does.
type StartSessionRequest struct {
	ScopeURI   string          `json:"scope"`
	Target     string          `json:"target"`
	Prefix     string          `json:"prefix"`
	Prompt     string          `json:"prompt,omitempty"`
	RunOptions json.RawMessage `json:"runOptions,omitempty"`
	GroupKey   string          `json:"groupKey,omitempty"`
	Edits      string          `json:"edits,omitempty"`
	// TenantID is the requesting principal's, set by Service.StartAgentSession.
	TenantID string `json:"-"`
}

// StartAgentSession starts req's session as the principal's, once the
// principal may deliver threads on its target.
func (s *Service) StartAgentSession(ctx context.Context, req StartSessionRequest) (AgentSession, error) {
	if err := s.requireDelivery(); err != nil {
		return AgentSession{}, err
	}
	if strings.TrimSpace(req.Prefix) == "" || req.ScopeURI == "" || req.Target == "" {
		return AgentSession{}, fmt.Errorf("%w: starting a session needs scope, target and a non-blank prefix", ErrInvalid)
	}
	if req.Edits != "" && req.Edits != EditsDirect && req.Edits != EditsPropose {
		return AgentSession{}, fmt.Errorf("%w: edits must be %q or %q, not %q", ErrInvalid, EditsDirect, EditsPropose, req.Edits)
	}
	p, err := s.principal(ctx)
	if err != nil {
		return AgentSession{}, err
	}
	target := Target{ScopeURI: req.ScopeURI, URI: req.Target}
	if err = s.access.Authorize(ctx, p, DeliverAgent, target); err != nil {
		return AgentSession{}, err
	}
	resolved, err := s.withRuleEdits(ctx, target, DeliverTarget{Edits: req.Edits})
	if err != nil {
		return AgentSession{}, err
	}
	req.Prefix, req.Edits, req.TenantID = strings.TrimSpace(req.Prefix), resolved.Edits, p.TenantID
	return s.delivery.StartSession(ctx, req)
}

type DeliverRequest struct {
	CommentID       string        `json:"-"`
	ExpectedVersion int64         `json:"expectedVersion"`
	RequestID       string        `json:"requestId"`
	Target          DeliverTarget `json:"target"`
}

// DeliverBatchRequest hands several threads of one scope to Target in one
// delivery: one message, one session.
type DeliverBatchRequest struct {
	RequestID string          `json:"requestId"`
	Target    DeliverTarget   `json:"target"`
	Threads   []DeliverThread `json:"threads"`
}

// DeliverThread is one thread of a batch at the version the caller last read.
type DeliverThread struct {
	ID              string `json:"id"`
	ExpectedVersion int64  `json:"expectedVersion"`
}

// DeliverOperation is a deliver-agent operation's payload: its target and, for
// a batch, every thread delivered with it, the operation's own first.
type DeliverOperation struct {
	DeliverTarget
	Threads []string `json:"threads,omitempty"`
	// Expected records each batch member's hand-off at admission, including no hand-off.
	Expected map[string]time.Time `json:"expected,omitempty"`
	// Routed marks automatic deliveries (including mentions) that have no confirmation dialog.
	Routed bool `json:"routed,omitempty"`
	// Attempt counts the automatic retries that led to this delivery.
	Attempt int `json:"attempt,omitempty"`
}

type DeliveryFailure struct {
	CommentID   string
	Target      DeliverTarget
	Cause       error
	RequestedAt time.Time
}

// threads are the operation's threads: its batch, or its own comment.
func (o DeliverOperation) threads(commentID string) []string {
	if len(o.Threads) == 0 {
		return []string{commentID}
	}
	return o.Threads
}

func (s *Service) requireDelivery() error {
	if s.delivery == nil {
		return fmt.Errorf("%w: agent delivery is not enabled on this comments host", ErrUnsupported)
	}
	return nil
}

func (s *Service) normalizeDeliveryTarget(t DeliverTarget) (DeliverTarget, error) {
	if err := s.requireDelivery(); err != nil {
		return t, err
	}
	if err := t.Validate(); err != nil {
		return t, err
	}
	return s.delivery.NormalizeTarget(t)
}

// Deliver queues deliver-agent for one thread and processes exactly that
// operation inline. A failed delivery returns the updated comment with ErrDelivery.
func (s *Service) Deliver(ctx context.Context, req DeliverRequest) (Comment, error) {
	return s.deliver(ctx, req, false)
}

func (s *Service) deliver(ctx context.Context, req DeliverRequest, routed bool) (Comment, error) {
	target, err := s.normalizeDeliveryTarget(req.Target)
	if err != nil {
		return Comment{}, err
	}
	req.Target = target
	c, err := s.Get(ctx, req.CommentID)
	if err != nil {
		return Comment{}, err
	}
	if req.Target, err = s.withRuleEdits(ctx, c.Target, req.Target); err != nil {
		return Comment{}, err
	}
	if req.Target, err = s.withRuleRun(ctx, c.Target, req.Target); err != nil {
		return Comment{}, err
	}
	delivered, err := s.runDelivery(ctx, deliveryRun{CommentID: req.CommentID, ExpectedVersion: req.ExpectedVersion, RequestID: req.RequestID, Operation: DeliverOperation{DeliverTarget: req.Target, Routed: routed}})
	if len(delivered) == 0 {
		return Comment{}, err
	}
	return delivered[0], err
}

// DeliverBatch hands req's threads, all of one scope, to req.Target in one
// delivery: one message into one session, recorded as every thread's
// agentRun. Unless the target sets an edits policy, every thread's rule must
// resolve to the same one (ErrInvalid otherwise). Every thread is checked
// before anything is queued, so one stale (ErrConflict) or closed thread fails
// the whole batch. It is one deliver-agent operation on the first thread,
// idempotent by RequestID as Deliver is.
func (s *Service) DeliverBatch(ctx context.Context, req DeliverBatchRequest) ([]Comment, error) {
	target, err := s.normalizeDeliveryTarget(req.Target)
	if err != nil {
		return nil, err
	}
	req.Target = target
	ids, err := s.checkBatch(ctx, req)
	if err != nil {
		return nil, err
	}
	if req.Target, err = s.batchEdits(ctx, ids, req.Target); err != nil {
		return nil, err
	}
	if req.Target, err = s.batchRuleRun(ctx, ids, req.Target); err != nil {
		return nil, err
	}
	return s.runDelivery(ctx, deliveryRun{CommentID: ids[0], ExpectedVersion: req.Threads[0].ExpectedVersion, RequestID: req.RequestID, Operation: DeliverOperation{DeliverTarget: req.Target, Threads: ids}})
}

// batchEdits is target with an empty edits policy resolved from each thread's
// rule; threads whose rules disagree need the target to choose one.
func (s *Service) batchEdits(ctx context.Context, ids []string, target DeliverTarget) (DeliverTarget, error) {
	if target.Edits != "" {
		return target, nil
	}
	policies := map[string][]string{}
	for _, id := range ids {
		c, err := s.Get(ctx, id)
		if err != nil {
			return target, err
		}
		resolved, err := s.withRuleEdits(ctx, c.Target, target)
		if err != nil {
			return target, err
		}
		policies[resolved.Edits] = append(policies[resolved.Edits], id)
	}
	if len(policies) > 1 {
		return target, fmt.Errorf("%w: the batch's threads inherit different edits policies %v; set the target's edits", ErrInvalid, policies)
	}
	for edits := range policies {
		target.Edits = edits
	}
	return target, nil
}

// batchRuleRun is withRuleRun for the threads ids of one batch, which start at
// most one kind of run: threads whose rules differ need it set on the target.
func (s *Service) batchRuleRun(ctx context.Context, ids []string, target DeliverTarget) (DeliverTarget, error) {
	if target.Kind != DeliverAI {
		return target, nil
	}
	var first DeliverTarget
	for i, id := range ids {
		c, err := s.Get(ctx, id)
		if err != nil {
			return target, err
		}
		resolved, err := s.withRuleRun(ctx, c.Target, target)
		if err != nil {
			return target, err
		}
		if i == 0 {
			first = resolved
		} else if resolved.Prompt != first.Prompt || !bytes.Equal(resolved.RunOptions, first.RunOptions) {
			return target, fmt.Errorf("%w: threads %s and %s inherit different agent prompts or run options; set the target's prompt and runOptions", ErrInvalid, ids[0], id)
		}
	}
	return first, nil
}

// deliveryRun is one deliver-agent operation to queue on CommentID, its lead thread.
type deliveryRun struct {
	CommentID       string
	ExpectedVersion int64
	RequestID       string
	Operation       DeliverOperation
}

// runDelivery queues a deliver-agent operation, processes exactly it inline
// unless a replay finds it already run, and answers the delivered threads as
// they now are; a failed delivery answers them with ErrDelivery.
func (s *Service) runDelivery(ctx context.Context, run deliveryRun) ([]Comment, error) {
	threads := run.Operation.threads(run.CommentID)
	if err := s.admit(ctx, &run, threads); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(run.Operation)
	if err != nil {
		return nil, err
	}
	op, err := s.Queue(ctx, QueueRequest{CommentID: run.CommentID, ExpectedVersion: run.ExpectedVersion, Kind: DeliverAgent, RequestID: run.RequestID, Payload: payload})
	if err != nil {
		return nil, err
	}
	if op.State == "pending" {
		// A caller that gives up cannot take the message back from the agent, so
		// the delivery and its record finish without it.
		sending, cancel := context.WithTimeout(context.WithoutCancel(ctx), deliveryTimeout)
		defer cancel()
		if op, err = s.Process(sending, ProcessRequest{Executor: s.delivery, Lease: deliveryLease, OperationID: op.ID}); err != nil {
			return nil, fmt.Errorf("process delivery %s: %w", op.ID, err)
		}
	}
	delivered := make([]Comment, 0, len(threads))
	for _, id := range threads {
		c, err := s.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		delivered = append(delivered, c)
	}
	if op.Conflict {
		return delivered, fmt.Errorf("%w: %s", ErrConflict, op.Error)
	}
	if op.State != "done" {
		return delivered, fmt.Errorf("%w: %s", ErrDelivery, op.Error)
	}
	return delivered, nil
}

// admit has the host admit run's threads to its target. A replayed request,
// whose own agent may be the one working, is left to Queue to match, and a
// stale one conflicts before the host is asked.
func (s *Service) admit(ctx context.Context, run *deliveryRun, ids []string) error {
	store, ok := s.store.(OperationStore)
	if !ok {
		return fmt.Errorf("comment store does not support operations")
	}
	p, err := s.principal(ctx)
	if err != nil {
		return err
	}
	previous, err := store.OperationByRequest(ctx, p.TenantID, run.RequestID)
	if err == nil && previous.Kind == DeliverAgent {
		var saved DeliverOperation
		if err := json.Unmarshal(previous.Payload, &saved); err != nil {
			return err
		}
		run.Operation.Expected = saved.Expected
		return nil
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	run.Operation.Expected = make(map[string]time.Time, len(ids))
	threads := make([]Comment, 0, len(ids))
	for _, id := range ids {
		c, err := s.Get(ctx, id)
		if err != nil {
			return err
		}
		if err = s.access.Authorize(ctx, p, DeliverAgent, c.Target); err != nil {
			return err
		}
		var prior threadAgentRun
		if _, err := contentValue(c.Content, "agentRun", &prior); err != nil {
			return fmt.Errorf("comment %s agentRun: %w", id, err)
		}
		run.Operation.Expected[id] = prior.RequestedAt
		threads = append(threads, c)
	}
	if threads[0].Version != run.ExpectedVersion {
		return ErrConflict
	}
	return s.delivery.Admit(ctx, threads, run.Operation.DeliverTarget)
}

// checkBatch answers the batch's thread ids once each is an active thread of
// one scope the principal may deliver, at its expected version. A replayed
// request, whose operation is already queued, is left to Queue to match.
func (s *Service) checkBatch(ctx context.Context, req DeliverBatchRequest) ([]string, error) {
	if len(req.Threads) == 0 || req.RequestID == "" {
		return nil, fmt.Errorf("%w: a batch delivery needs a requestId and at least one thread", ErrInvalid)
	}
	ids := make([]string, 0, len(req.Threads))
	for _, t := range req.Threads {
		if slices.Contains(ids, t.ID) {
			return nil, fmt.Errorf("%w: thread %s is in the batch twice", ErrInvalid, t.ID)
		}
		ids = append(ids, t.ID)
	}
	store, ok := s.store.(OperationStore)
	if !ok {
		return nil, fmt.Errorf("comment store does not support operations")
	}
	p, err := s.principal(ctx)
	if err != nil {
		return nil, err
	}
	if _, err = store.OperationByRequest(ctx, p.TenantID, req.RequestID); !errors.Is(err, ErrNotFound) {
		return ids, err
	}
	scope := ""
	for _, t := range req.Threads {
		if scope, err = s.checkBatchThread(ctx, p, t, scope); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

// checkBatchThread checks one thread of a batch, answering its scope, which
// must be scope unless scope is empty.
func (s *Service) checkBatchThread(ctx context.Context, p Principal, t DeliverThread, scope string) (string, error) {
	c, err := s.Get(ctx, t.ID)
	if err != nil {
		return "", fmt.Errorf("thread %s: %w", t.ID, err)
	}
	if err = s.access.Authorize(ctx, p, DeliverAgent, c.Target); err != nil {
		return "", fmt.Errorf("thread %s: %w", t.ID, err)
	}
	switch {
	case c.Version != t.ExpectedVersion:
		return "", fmt.Errorf("%w: thread %s is at version %d, not %d", ErrConflict, t.ID, c.Version, t.ExpectedVersion)
	case c.Phase != Active:
		return "", fmt.Errorf("%w: thread %s is %s; assigning requires a human and active comment", ErrInvalid, t.ID, c.Status)
	case scope != "" && c.Target.ScopeURI != scope:
		return "", fmt.Errorf("%w: thread %s is in %s, not the batch's scope %s", ErrInvalid, t.ID, c.Target.ScopeURI, scope)
	}
	return c.Target.ScopeURI, nil
}

// AgentSessions lists the live agent sessions a principal can deliver threads to.
func (s *Service) AgentSessions(ctx context.Context, q SessionQuery) ([]AgentSession, error) {
	if q.GroupKey != "" && q.ScopeURI == "" {
		return nil, fmt.Errorf("group session lookup requires a scope: %w", ErrInvalid)
	}
	if err := s.requireDelivery(); err != nil {
		return nil, err
	}
	p, err := s.principal(ctx)
	if err != nil {
		return nil, err
	}
	if q.ScopeURI != "" {
		if err = s.access.Authorize(ctx, p, "agent-sessions", Target{ScopeURI: q.ScopeURI}); err != nil {
			return nil, err
		}
	}
	q.TenantID = p.TenantID
	return s.delivery.Sessions(ctx, q)
}

// PreviewDelivery renders a run target for a thread without claiming or launching it.
func (s *Service) PreviewDelivery(ctx context.Context, id string, target DeliverTarget) (json.RawMessage, error) {
	target, err := s.normalizeDeliveryTarget(target)
	if err != nil {
		return nil, err
	}
	if target.Kind != "run" {
		return nil, fmt.Errorf("%w: only run targets have a preview", ErrInvalid)
	}
	c, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if target, err = s.withRuleEdits(ctx, c.Target, target); err != nil {
		return nil, err
	}
	return s.delivery.Preview(ctx, c, target)
}
