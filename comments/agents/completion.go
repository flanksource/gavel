package agents

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/comments"
)

type runRecorder struct {
	mu       sync.Mutex
	delivery delivery
	ctx      context.Context
	tenant   string
	threads  []comments.Comment
	run      AgentRun
	session  comments.ManagedSession
	// reported is the session the run reported; a resume captain replaced reports another.
	reported string
	finished bool
	// started, when set, receives the reported session once it is recorded, or
	// why the run ended without reporting one; it is buffered for that one outcome.
	started chan<- startOutcome
}

// launched records captain's run on the threads, unless it already ended, and
// answers the run as it now is.
func (r *runRecorder) launched(runID string) AgentRun {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.run.RunID = runID
	if !r.finished {
		if err := r.delivery.setRuns(r.ctx, r.threads, r.run); err != nil {
			// The agent has the threads: failing the delivery would have them sent twice.
			logger.Errorf("recording agent run %s of %s: %v", runID, threadIDs(r.threads), err)
		}
	}
	return r.run
}

// startOutcome is the session a started run reported, or why it reported none.
type startOutcome struct {
	session comments.ManagedSession
	err     error
}

func (r *runRecorder) signal(outcome startOutcome) {
	if r.started != nil {
		r.started <- outcome
		r.started = nil
	}
}

func (r *runRecorder) event(_ int, event api.Event) {
	if event.Kind != api.EventSystem || event.SessionID == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.reported == event.SessionID || r.finished {
		return
	}
	r.reported = event.SessionID
	r.run.SessionID, r.run.State = event.SessionID, "sent"
	if r.session.ID != event.SessionID {
		r.session.StartedAt = r.run.RequestedAt
	}
	r.session.ID, r.session.Model, r.session.LastDeliveredAt = event.SessionID, event.Model, time.Now().UTC()
	// The session is recorded even when a thread cannot be: it runs regardless,
	// and its group's next delivery must find it.
	err := errors.Join(r.delivery.setRuns(r.ctx, r.threads, r.run), r.delivery.Groups.RecordSession(r.ctx, r.tenant, r.session))
	if err != nil {
		err = fmt.Errorf("recording session %s for %s: %w", event.SessionID, threadIDs(r.threads), err)
		logger.Errorf("%v", err)
	}
	r.signal(startOutcome{session: r.session, err: err})
}

func (r *runRecorder) complete(summary captaincli.PromptRunSummary) {
	if summary.Success && summary.SessionID != "" {
		r.event(0, api.Event{Kind: api.EventSystem, SessionID: summary.SessionID, Model: summary.Model})
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.finished {
		return
	}
	r.finished = true
	r.settle(summary)
	if r.reported == "" {
		r.signal(startOutcome{err: fmt.Errorf("agent run ended before reporting a session id: %s", r.run.Error)})
	}
	if err := r.delivery.setRuns(r.ctx, r.threads, r.run); err != nil {
		logger.Errorf("recording completion of the agent run on %s: %v", threadIDs(r.threads), err)
	}
}

// stoppedRun is the error captain reports for a run someone stopped.
const stoppedRun = "stopped"

// settle is the run's outcome; a run that ended before any agent started, other
// than by being stopped, is retried.
func (r *runRecorder) settle(summary captaincli.PromptRunSummary) {
	if r.run.SessionID == "" {
		r.run.SessionID = summary.SessionID
	}
	if summary.Success {
		r.run.State, r.run.Error = "done", summary.Error
		return
	}
	r.run.State, r.run.Error = "error", summary.Error
	if r.run.Error == "" {
		r.run.Error = "agent run ended without a successful outcome"
	}
	if r.reported == "" && summary.Error != stoppedRun {
		r.run.RetryAt = r.delivery.retryAt()
	}
}
