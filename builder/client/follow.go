package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"

	"github.com/flanksource/clicky/sse"
)

// firstRetry and lastRetry bound the pause before following a job again.
const (
	firstRetry = 100 * time.Millisecond
	lastRetry  = 5 * time.Second
)

// follower gives emit each event of a job once and in order, however many connections that takes.
type follower struct {
	after int64
	emit  func(Event) error
	// final is the job once EventDone was emitted, and failed why no other connection could help.
	final  *Job
	failed error
}

func (f *follower) deliver(event Event) error {
	if event.Sequence <= f.after || event.Name != EventTruncated && event.Sequence != f.after+1 {
		return fmt.Errorf("event %d of the job came after event %d", event.Sequence, f.after)
	}
	if err := f.emit(event); err != nil {
		return err
	}
	f.after = event.Sequence
	if event.Name != EventDone {
		return nil
	}
	var final Job
	if err := json.Unmarshal(event.Data, &final); err != nil {
		return fmt.Errorf("decode the job's last event: %w", err)
	}
	f.final = &final
	return nil
}

// Follow gives up only for an answer that no other attempt would change.
func (a *api) Follow(ctx context.Context, id string, after int64, emit func(Event) error) (Job, error) {
	f := &follower{after: after, emit: emit}
	// trouble is why it had to try again.
	var trouble error
	pause := firstRetry
	for {
		before := f.after
		err := a.follow(ctx, id, f)
		switch {
		case f.final != nil:
			return *f.final, nil
		case f.failed != nil:
			return Job{}, f.failed
		case ctx.Err() != nil && trouble != nil:
			return Job{}, fmt.Errorf("%w while the builder was out of reach: %w", ctx.Err(), trouble)
		case ctx.Err() != nil:
			return Job{}, ctx.Err()
		case !passing(err):
			return Job{}, err
		}
		if trouble = err; f.after > before {
			pause = firstRetry
		}
		select {
		// The next attempt fails at once.
		case <-ctx.Done():
		case <-time.After(pause/2 + rand.N(pause/2)):
		}
		pause = min(2*pause, lastRetry)
	}
}

// passing reports whether err can go away by itself.
func passing(err error) bool {
	var refused Failure
	return errors.Is(err, ErrUnreachable) || errors.As(err, &refused) && refused.Code == CodeLimited
}

// follow reads one stream, which also ends when the API stops or the token it began with does.
func (a *api) follow(ctx context.Context, id string, f *follower) error {
	in := request{method: http.MethodGet, path: path("job", id, "events")}
	if f.after > 0 {
		in.header = http.Header{"Last-Event-Id": {strconv.FormatInt(f.after, 10)}}
	}
	answer, err := a.send(ctx, in, a.RoundTrip)
	if err != nil {
		return err
	}
	defer answer.Close()
	if answer.StatusCode == http.StatusNoContent {
		// The caller already has the last event.
		var job Job
		if err := a.call(ctx, request{method: http.MethodGet, path: path("job", id)}, &job); err != nil {
			return err
		}
		f.final = &job
		return nil
	}
	err = sse.Read(answer, func(raw sse.Event) error {
		event, err := ParseEvent(raw)
		if err == nil {
			err = f.deliver(event)
		}
		f.failed = err
		return err
	})
	if err == nil {
		err = fmt.Errorf("%w: the job's events stopped", ErrUnreachable)
	}
	return err
}
