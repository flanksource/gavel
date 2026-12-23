// Package agentstest is an in-memory agents.Bridge for tests and test hosts.
package agentstest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/captain/pkg/session/deliver"
)

// Delivery is one message delivered into a session.
type Delivery struct{ SessionID, Text string }

// Bridge serves Sessions (those with a Live record are live), records
// deliveries and launches, and makes every launch report a live session in
// Dir: a new "managed-<n>", or the session it resumes. End ends one.
type Bridge struct {
	mu       sync.Mutex
	Sessions []captaincli.SessionRecord
	// Dir is the cwd of the sessions launches start.
	Dir       string
	Delivered []Delivery
	Launched  []captaincli.PromptInvocation
	// FailDeliver makes every delivery fail with this message.
	FailDeliver string
	// FailDeliverErr is the error FailDeliver wraps, if any.
	FailDeliverErr error
	// FailRecent, when set, is the error Recent returns.
	FailRecent error
	// BeforeLive, when set, runs as Live starts.
	BeforeLive func()
	// BeforeDeliver, when set, runs as Deliver starts, before anything is sent.
	BeforeDeliver func()
	// Details are what Session answers, by session id.
	Details map[string]captaincli.SessionGetResult
	// DeferEvents leaves provider events to the test driving the invocation.
	DeferEvents bool
	hold        func(stage string)
}

// SetHold calls hold with "live" before every live listing returns and with
// "deliver" before every delivery is made, so a test can pause a delivery
// mid-flight; nil removes it.
func (b *Bridge) SetHold(hold func(stage string)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.hold = hold
}

func (b *Bridge) pause(stage string) {
	b.mu.Lock()
	hold := b.hold
	b.mu.Unlock()
	if hold != nil {
		hold(stage)
	}
}

func (b *Bridge) Live(context.Context) ([]captaincli.SessionRecord, error) {
	b.pause("live")
	if b.BeforeLive != nil {
		b.BeforeLive()
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]captaincli.SessionRecord(nil), b.Sessions...), nil
}

// Recent answers every session last active (its EndedAt, or StartedAt) at or
// after since; a live one always is.
func (b *Bridge) Recent(_ context.Context, since time.Time) ([]captaincli.SessionRecord, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.FailRecent != nil {
		return nil, b.FailRecent
	}
	var recent []captaincli.SessionRecord
	for _, session := range b.Sessions {
		active := session.EndedAt
		if active == nil {
			active = session.StartedAt
		}
		if session.Live != nil || active != nil && !active.Before(since) {
			recent = append(recent, session)
		}
	}
	return recent, nil
}

func (b *Bridge) Session(_ context.Context, id string, _ int) (captaincli.SessionGetResult, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	detail, ok := b.Details[id]
	if !ok {
		return captaincli.SessionGetResult{}, fmt.Errorf("no transcript for session %s", id)
	}
	return detail, nil
}

func (b *Bridge) Deliver(_ context.Context, sessionID, text string) (deliver.Result, error) {
	b.pause("deliver")
	if b.BeforeDeliver != nil {
		b.BeforeDeliver()
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.FailDeliver != "" {
		return deliver.Result{}, errors.Join(errors.New(b.FailDeliver), b.FailDeliverErr)
	}
	b.Delivered = append(b.Delivered, Delivery{SessionID: sessionID, Text: text})
	return deliver.Result{Channel: deliver.ChannelClaudeSocket, Status: deliver.StatusSent}, nil
}

// Launch records the invocation (its Options.Resume is the session it resumes)
// and makes the session live: a resumed session is live again under its own
// id, any other launch reports a new session "managed-<n>".
func (b *Bridge) Launch(_ context.Context, invocation captaincli.PromptInvocation) (captaincli.PromptRunResult, error) {
	b.mu.Lock()
	b.Launched = append(b.Launched, invocation)
	id := invocation.Options.Resume
	if id == "" {
		id = fmt.Sprintf("managed-%d", len(b.Launched))
	}
	var vars struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal([]byte(invocation.Options.Vars), &vars); err != nil {
		b.mu.Unlock()
		return captaincli.PromptRunResult{}, fmt.Errorf("launch variables: %w", err)
	}
	live := &captaincli.SessionLiveWire{CWD: b.Dir}
	if i := b.index(id); i >= 0 {
		b.Sessions[i].Live = live
	} else {
		b.Sessions = append(b.Sessions, captaincli.SessionRecord{ID: id, Source: "claude", Slug: id, InitialPrompt: vars.Message, Live: live})
	}
	b.mu.Unlock()
	if invocation.OnEvent != nil && !b.DeferEvents {
		invocation.OnEvent(0, api.Event{Kind: api.EventSystem, SessionID: id})
	}
	return captaincli.PromptRunResult{RunID: "run-" + id}, nil
}

// End makes session id no longer live, as when its run exits; an unknown id is an error.
func (b *Bridge) End(id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	i := b.index(id)
	if i < 0 {
		return fmt.Errorf("no agent session %s to end", id)
	}
	b.Sessions[i].Live = nil
	return nil
}

func (b *Bridge) index(id string) int {
	for i, session := range b.Sessions {
		if session.ID == id {
			return i
		}
	}
	return -1
}

// Render resolves the prompt with captain, without the process database the in-process bridge opens first.
func (b *Bridge) Render(ctx context.Context, invocation captaincli.PromptInvocation) (captaincli.PromptRenderResult, error) {
	return captaincli.RenderPrompt(ctx, invocation)
}

// Snapshot returns what was delivered and launched so far.
func (b *Bridge) Snapshot() ([]Delivery, []captaincli.PromptInvocation) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]Delivery(nil), b.Delivered...), append([]captaincli.PromptInvocation(nil), b.Launched...)
}
