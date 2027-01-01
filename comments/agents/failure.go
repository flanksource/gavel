package agents

import (
	"errors"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/gavel/comments"
)

// retryDelays are the waits before each automatic retry of a delivery that
// reached no agent; after the last, a person decides.
var retryDelays = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute}

// sessionGone is a chosen session captain neither runs nor gavel can resume.
type sessionGone string

func (id sessionGone) Error() string {
	return "agent session " + string(id) + " is no longer live; choose another"
}

// unsent is a delivery that failed before anything reached an agent.
type unsent struct{ error }

func (u unsent) Unwrap() []error { return []error{comments.ErrNotSent, u.error} }

// failed is run ended by cause, and cause marked comments.ErrNotSent unless
// captain could not confirm the agent did not get the message. Only a delivery
// that reached nobody is retried, and only when the same one could succeed.
func (d delivery) failed(run AgentRun, cause error) (AgentRun, error) {
	if run.RequestedAt.IsZero() {
		run.RequestedAt = time.Now().UTC()
	}
	run.State, run.Error = "error", cause.Error()
	run.OperationID, run.Attempt = d.operation, d.attempt
	if errors.Is(cause, captaincli.ErrDeliveryUnconfirmed) {
		run.Unconfirmed = true
		return run, cause
	}
	if retryable(cause) {
		run.RetryAt = d.retryAt()
	}
	return run, unsent{cause}
}

// retryAt is when this delivery's next attempt is due; nil when none is left,
// it is not an operation's and so cannot be run again, or it is a hosted one,
// whose sandbox run a person starts again.
func (d delivery) retryAt() *time.Time {
	if d.exclusive || d.operation == "" || d.attempt >= len(retryDelays) {
		return nil
	}
	at := time.Now().UTC().Add(retryDelays[d.attempt])
	return &at
}

func retryable(cause error) bool {
	var gone sessionGone
	if errors.As(cause, &gone) {
		return false
	}
	for _, permanent := range []error{comments.ErrInvalid, comments.ErrForbidden, comments.ErrNotFound, comments.ErrNoWorkdir, comments.ErrAgentBusy, comments.ErrConflict} {
		if errors.Is(cause, permanent) {
			return false
		}
	}
	return true
}
