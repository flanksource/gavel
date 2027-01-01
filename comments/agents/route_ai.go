package agents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
)

const (
	// routePrompt is the captain prompt that chooses where threads go.
	routePrompt = "comments-route"
	// routeMarker opens every routing run's message, so the run is recognised in
	// captain's sessions and never offered as a place to deliver to.
	routeMarker = "<!-- gavel:comments-route -->"
	routeLabel  = "Choosing a session"
	undelivered = "the AI ended without delivering this comment"
)

func isRoutingRun(record captaincli.SessionRecord) bool {
	return strings.Contains(record.InitialPrompt, routeMarker)
}

// router is one AI delivery: a run whose tools deliver Threads to the sessions
// it chooses. The threads are not claimed until one of them does.
type router struct {
	delivery delivery
	// ctx outlives the request and acts as the principal who asked for the
	// delivery, whatever context a tool is called with.
	ctx    context.Context
	target comments.DeliverTarget
	lead   comments.Comment

	mu     sync.Mutex
	closed bool
	// listed is whether the run has seen the sessions: until then it cannot know
	// that none fits.
	listed bool
	// pending are the threads not delivered yet, each with the time of the last
	// hand-off this run recorded: a later one on the thread is someone else's.
	pending map[string]time.Time
	order   []string
	// failure is why the last delivery this run tried did not go through.
	failure error
}

// route starts the run that chooses where threads go and returns without
// waiting for it; the threads it leaves undelivered are recorded as failed.
func (d delivery) route(ctx context.Context, threads []comments.Comment, target comments.DeliverTarget) (AgentRun, error) {
	run := d.stamp(AgentRun{Routing: true, RequestedAt: time.Now().UTC(), State: "queued", Target: AgentRunTarget{Label: routeLabel}, Edits: target.Edits})
	dir, err := d.Workdir(ctx, threads[0].Target)
	if err != nil {
		return run, err
	}
	message, err := routeMessage(threads, d.BaseURL)
	if err != nil {
		return run, err
	}
	vars, err := json.Marshal(map[string]any{"dir": dir, "scope": threads[0].Target.ScopeURI, "message": message})
	if err != nil {
		return run, fmt.Errorf("encode the routing run's variables: %w", err)
	}
	background, err := d.promptRunContext(context.WithoutCancel(ctx), dir)
	if err != nil {
		return run, err
	}
	r := &router{delivery: d, ctx: background, target: target, lead: threads[0], pending: map[string]time.Time{}}
	for _, thread := range threads {
		r.order = append(r.order, thread.ID)
		r.pending[thread.ID] = run.RequestedAt
	}
	if err = d.setRuns(ctx, threads, run); err != nil {
		return run, err
	}
	launched, err := d.Bridge.Launch(background, captaincli.PromptInvocation{
		Reference: routePrompt, Name: routePrompt, Options: captaincli.AIPromptOptions{Vars: string(vars)},
		Stdin: strings.NewReader(""), Tools: r.tools(), OnComplete: r.complete,
	})
	if err != nil {
		return run, fmt.Errorf("choosing a session for %s: %w", threadIDs(threads), err)
	}
	run.RunID = launched.RunID
	r.launched(run)
	return run, nil
}

// routeMessage is what a routing run is given: every thread under its id.
func routeMessage(threads []comments.Comment, baseURL string) (string, error) {
	sections := []string{routeMarker, "Deliver each of these comment threads to the session it belongs to, or to a new one."}
	for _, thread := range threads {
		markdown, err := threadMarkdown(thread, baseURL)
		if err != nil {
			return "", err
		}
		sections = append(sections, "# Thread "+thread.ID+"\n\n"+markdown)
	}
	return strings.Join(sections, "\n\n"), nil
}

// launched records captain's run on the threads it has yet to deliver, so they
// are not taken for interrupted however long choosing takes.
func (r *router) launched(run AgentRun) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	for id := range r.pending {
		if _, err := r.delivery.setAgentRun(r.ctx, runUpdate{Thread: id, Run: run}); err != nil {
			logger.Errorf("recording the routing run %s on thread %s: %v", run.RunID, id, err)
		}
	}
}

// complete records the threads the run ended without delivering as failed.
func (r *router) complete(summary captaincli.PromptRunSummary) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	r.closed = true
	cause := undelivered
	if detail := strings.TrimSpace(summary.Error); detail != "" {
		cause += ": " + detail
	} else if r.failure != nil {
		cause += ": " + r.failure.Error()
	} else if detail = firstLine(summary.Text); detail != "" {
		cause += ": " + detail
	}
	for _, id := range r.order {
		requested, pending := r.pending[id]
		if !pending {
			continue
		}
		run := AgentRun{RequestedAt: requested, State: "error", Error: cause, Target: AgentRunTarget{Label: routeLabel}, Edits: r.target.Edits}
		if _, err := r.delivery.setAgentRun(r.ctx, runUpdate{Thread: id, Run: run}); err != nil {
			logger.Errorf("recording the undelivered thread %s: %v", id, err)
		}
	}
}

// handOff delivers the threads ids names through target, once each. A thread
// someone handed on since is refused, and so is one a failed delivery may have
// reached: a second agent must not get it too.
func (r *router) handOff(ids []string, target comments.DeliverTarget, reason string) (AgentRun, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return AgentRun{}, errors.New("this routing run has ended")
	}
	threads := make([]comments.Comment, 0, len(ids))
	for i, id := range ids {
		requested, pending := r.pending[id]
		if !pending || slices.Contains(ids[:i], id) {
			return AgentRun{}, fmt.Errorf("thread %s is not one of the threads left to deliver: %s", id, strings.Join(r.left(), ", "))
		}
		thread, err := r.delivery.service.Get(r.ctx, id)
		if err != nil {
			return AgentRun{}, fmt.Errorf("read thread %s: %w", id, err)
		}
		current, err := AgentRunOf(thread)
		if err != nil {
			return AgentRun{}, err
		}
		if thread.Phase != comments.Active {
			return AgentRun{}, fmt.Errorf("thread %s is %s now; leave it and deliver the others", id, thread.Status)
		}
		if current != nil && current.RequestedAt.After(requested) {
			delete(r.pending, id)
			return AgentRun{}, fmt.Errorf("thread %s was handed to another agent meanwhile; leave it and deliver the others", id)
		}
		threads = append(threads, thread)
	}
	d := r.delivery
	d.reason, d.expected = reason, maps.Clone(r.pending)
	run, err := d.deliver(r.ctx, threads, comments.DeliverOperation{DeliverTarget: target})
	if err == nil {
		for _, id := range ids {
			delete(r.pending, id)
		}
		return run, nil
	}
	if run.RequestedAt.IsZero() {
		run.RequestedAt = time.Now().UTC()
	}
	r.failure = err
	unconfirmed := errors.Is(err, captaincli.ErrDeliveryUnconfirmed)
	for _, id := range ids {
		if unconfirmed {
			delete(r.pending, id)
		} else if err := r.refresh(id, run.RequestedAt); err != nil {
			return run, errors.Join(r.failure, err)
		}
	}
	if unconfirmed {
		run, err = d.failed(run, err)
		run.Edits = target.Edits
		err = errors.Join(fmt.Errorf("%w; the session may already have it, so do not deliver it again", err), d.setRuns(r.ctx, threads, run))
	}
	return run, err
}

// refresh is after a failed attempt at requested: thread id is still this run's
// to deliver unless someone else has handed it on since.
func (r *router) refresh(id string, requested time.Time) error {
	thread, err := r.delivery.service.Get(r.ctx, id)
	if err != nil {
		return fmt.Errorf("read thread %s: %w", id, err)
	}
	current, err := AgentRunOf(thread)
	switch {
	case err != nil || current == nil:
		return err
	case current.RequestedAt.Equal(requested):
		r.pending[id] = requested
	case current.RequestedAt.After(r.pending[id]):
		delete(r.pending, id)
	}
	return nil
}

func (r *router) left() []string {
	return slices.DeleteFunc(slices.Clone(r.order), func(id string) bool { _, ok := r.pending[id]; return !ok })
}

// newSession is the target of a session started because none fits, in a group
// of its own so it does not become the scope's shared session.
func (r *router) newSession() comments.DeliverTarget {
	return comments.DeliverTarget{
		Kind: "run", Prompt: verify.CommentAgent{Prompt: r.target.Prompt}.PromptOrDefault(), RunOptions: r.target.RunOptions,
		GroupKey: "ai:" + uuid.NewString(), Fresh: true, Edits: r.target.Edits,
	}
}
