// Package agents delivers comment threads to Claude and Codex sessions through
// Captain: into a live session, or into a new managed session started from a prompt.
package agents

import (
	"context"
	"errors"
	"fmt"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/gavel/internal/database"
)

// Bridge reaches Captain's sessions; Captain is the in-process implementation.
type Bridge interface {
	Live(context.Context) ([]captaincli.SessionRecord, error)
	// Recent are the sessions, live or ended, active at or after since.
	Recent(ctx context.Context, since time.Time) ([]captaincli.SessionRecord, error)
	// Session is session id with the last tail rows of its transcript.
	Session(ctx context.Context, id string, tail int) (captaincli.SessionGetResult, error)
	// Deliver sends a message into a session, or resumes it with the message, as captaincli.DeliverOrResume.
	Deliver(context.Context, captaincli.SessionDelivery) (captaincli.SessionDelivered, error)
	// Launch starts a managed session from a prompt, as captaincli.LaunchPrompt.
	Launch(context.Context, captaincli.PromptInvocation) (captaincli.PromptRunResult, error)
	// Render resolves a session's prompt without starting it, as captaincli.RenderPrompt.
	Render(context.Context, captaincli.PromptInvocation) (captaincli.PromptRenderResult, error)
	// Status is how a launched run stands, whichever process launched it, as captaincli.GetPromptRunStatus.
	Status(ctx context.Context, runID string) (captaincli.PromptRunStatus, error)
	// Stop ends a run this process launched and waits for it to end.
	Stop(ctx context.Context, runID string) error
}

// OpenCaptain opens gavel's process database first, which hands its pool to
// captain: a captain call that ran first would open a second pool on its own,
// and captain then refuses gavel's, failing every later comments request.
func OpenCaptain(ctx context.Context) error {
	_, err := database.Require(ctx, "Agent sessions")
	return err
}

// Captain is the Bridge to Captain in this process, over gavel's database.
type Captain struct{}

var _ Bridge = Captain{}

func (Captain) Live(ctx context.Context) ([]captaincli.SessionRecord, error) {
	if err := OpenCaptain(ctx); err != nil {
		return nil, err
	}
	result, err := captaincli.RunSessionList(ctx, captaincli.SessionListOptions{Live: true, Source: "all", All: true, Full: true})
	return result.Sessions, err
}

func (Captain) Recent(ctx context.Context, since time.Time) ([]captaincli.SessionRecord, error) {
	if err := OpenCaptain(ctx); err != nil {
		return nil, err
	}
	options := captaincli.SessionListOptions{Source: "all", All: true, From: since, Limit: 200}
	var sessions []captaincli.SessionRecord
	for {
		page, err := captaincli.RunSessionList(ctx, options)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, page.Sessions...)
		if page.NextCursor == "" {
			return sessions, nil
		}
		options.Cursor = page.NextCursor
	}
}

func (Captain) Session(ctx context.Context, id string, tail int) (captaincli.SessionGetResult, error) {
	if err := OpenCaptain(ctx); err != nil {
		return captaincli.SessionGetResult{}, err
	}
	return captaincli.RunSessionGet(ctx, captaincli.SessionGetOptions{ID: id, Primary: true, Tail: tail})
}

func (Captain) Deliver(ctx context.Context, request captaincli.SessionDelivery) (captaincli.SessionDelivered, error) {
	if err := OpenCaptain(ctx); err != nil {
		return captaincli.SessionDelivered{}, err
	}
	return captaincli.DeliverOrResume(ctx, request)
}

func (Captain) Status(ctx context.Context, runID string) (captaincli.PromptRunStatus, error) {
	if err := OpenCaptain(ctx); err != nil {
		return captaincli.PromptRunStatus{}, err
	}
	return captaincli.GetPromptRunStatus(ctx, runID)
}

// stopTimeout bounds how long Stop waits for the run to end.
const stopTimeout = 10 * time.Second

func (Captain) Stop(ctx context.Context, runID string) error {
	if err := captaincli.StopPromptRun(runID); err != nil {
		if errors.Is(err, captaincli.ErrPromptRunTerminal) {
			return nil
		}
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, stopTimeout)
	defer cancel()
	// The run's own error is that it was stopped.
	if _, err := captaincli.AwaitPromptRun(ctx, runID); err != nil && ctx.Err() != nil {
		return fmt.Errorf("agent run %s did not stop within %s: %w", runID, stopTimeout, err)
	}
	return nil
}

// Current is the live session this process runs inside, as captain detects
// it; nil outside an agent. The database opens only inside one, so a process
// that is not an agent's child needs none.
func (Captain) Current(ctx context.Context) (*captaincli.SessionRecord, error) {
	if captaincli.CurrentEnvironmentSession() == nil {
		return nil, nil
	}
	if err := OpenCaptain(ctx); err != nil {
		return nil, err
	}
	return captaincli.CurrentLiveSession(ctx)
}

func (Captain) Launch(ctx context.Context, invocation captaincli.PromptInvocation) (captaincli.PromptRunResult, error) {
	if err := OpenCaptain(ctx); err != nil {
		return captaincli.PromptRunResult{}, err
	}
	return captaincli.LaunchPrompt(ctx, invocation)
}

func (Captain) Render(ctx context.Context, invocation captaincli.PromptInvocation) (captaincli.PromptRenderResult, error) {
	if err := OpenCaptain(ctx); err != nil {
		return captaincli.PromptRenderResult{}, err
	}
	return captaincli.RenderPrompt(ctx, invocation)
}
