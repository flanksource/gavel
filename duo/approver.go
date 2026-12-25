package duo

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	// Attempts is how many pushes one request gets before it is left to the other places that can
	// answer it.
	Attempts = 3
	// Interval is the pause between two pushes for the same request.
	Interval = 5 * time.Minute
)

// ErrAnswered reports a request that stopped waiting before the next push.
var ErrAnswered = errors.New("the request no longer waits for an answer")

// Approver asks one person, one push at a time.
type Approver struct {
	Client Client
	User   string
	// Attempts and Interval default to the package's constants when zero.
	Attempts int
	Interval time.Duration
}

// Ask pushes until the person decides, or attempts run out. It ends with ErrAnswered once pending
// reports that the request no longer waits, for example because it was answered elsewhere, and with
// the error of a push that can't be sent.
func (a Approver) Ask(ctx context.Context, push Push, pending func(context.Context) (bool, error)) (Answer, string, error) {
	attempts, interval := a.Attempts, a.Interval
	if attempts == 0 {
		attempts = Attempts
	}
	if interval == 0 {
		interval = Interval
	}
	reason := ""
	for attempt := range attempts {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return Unanswered, reason, ctx.Err()
			case <-time.After(interval):
			}
		}
		answer, said, err := a.once(ctx, push, pending)
		if said != "" {
			reason = said
		}
		if err != nil || answer != Unanswered {
			return answer, reason, err
		}
	}
	return Unanswered, reason, nil
}

// once sends one push in the person's turn, unless the request has stopped waiting.
func (a Approver) once(ctx context.Context, push Push, pending func(context.Context) (bool, error)) (Answer, string, error) {
	release, err := a.turn(ctx)
	if err != nil {
		return Unanswered, "", err
	}
	defer release()
	waiting, err := pending(ctx)
	if err != nil {
		return Unanswered, "", fmt.Errorf("check whether the request still waits: %w", err)
	}
	if !waiting {
		return Unanswered, "", ErrAnswered
	}
	return a.Client.Send(ctx, a.User, push)
}

// turns holds one slot per person, so requests raised together reach a phone one after another.
var turns sync.Map

func (a Approver) turn(ctx context.Context) (release func(), err error) {
	stored, _ := turns.LoadOrStore(a.Client.Host+"\n"+a.User, make(chan struct{}, 1))
	slot := stored.(chan struct{})
	select {
	case slot <- struct{}{}:
		return func() { <-slot }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
