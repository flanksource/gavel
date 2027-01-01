package events

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/flanksource/gavel/fixtures/records"
)

const (
	shownEvents  = 100
	shownBatches = 50
	// keptBatches is how many can be replayed.
	keptBatches = 500
)

// ErrUnknown is a batch or source the listener does not have.
var ErrUnknown = errors.New("not found")

type SourceState string

const (
	SourceStarting  SourceState = "starting"
	SourceListening SourceState = "listening"
	// SourceRetrying is a source that failed and is to be subscribed again.
	SourceRetrying SourceState = "retrying"
)

// SourceStatus is one source as the UI shows it. Its counts are since gavel started.
type SourceStatus struct {
	ID    string      `json:"id"`
	Kind  string      `json:"kind"`
	State SourceState `json:"state"`
	// Error is the last failure, kept after the source recovers.
	Error string `json:"error,omitempty"`
	// Path is a webhook's.
	Path      string     `json:"path,omitempty"`
	Stored    int        `json:"stored"`
	Duplicate int        `json:"duplicate"`
	Filtered  int        `json:"filtered"`
	Refused   int        `json:"refused"`
	LastEvent *time.Time `json:"lastEvent,omitempty"`
}

// EventStatus is a stored event without what it carried.
type EventStatus struct {
	Key    string    `json:"key"`
	ID     string    `json:"id"`
	Source string    `json:"source"`
	Time   time.Time `json:"time"`
	Group  string    `json:"group,omitempty"`
	Bytes  int       `json:"bytes"`
}

// Status is the listener as the UI shows it, newest events and batches first.
type Status struct {
	File       string          `json:"file"`
	Paused     bool            `json:"paused"`
	Pending    int             `json:"pending"`
	MaxPending int             `json:"maxPending"`
	Sources    []SourceStatus  `json:"sources"`
	Batches    []records.Batch `json:"batches"`
	Events     []EventStatus   `json:"events"`
}

func (l *Listener) Status() Status {
	l.mu.Lock()
	defer l.mu.Unlock()
	status := Status{File: l.options.File, Paused: l.paused, Pending: l.pending, MaxPending: l.options.On.MaxPending,
		Batches: append([]records.Batch{}, l.batches[max(0, len(l.batches)-shownBatches):]...), Events: append([]EventStatus{}, l.recent...)}
	slices.Reverse(status.Batches)
	slices.Reverse(status.Events)
	for _, source := range l.sources {
		shown := source.status
		if hook, ok := source.opened.(*webhook); ok {
			shown.Path = "/webhooks/" + hook.path
		}
		status.Sources = append(status.Sources, shown)
	}
	return status
}

// Pause holds back the runs of new batches; events are still received.
func (l *Listener) Pause(paused bool) { l.update(func() { l.paused = paused }) }

// Replay runs the events of a finished batch again, as a batch of their own.
func (l *Listener) Replay(ctx context.Context, id string) error {
	l.mu.Lock()
	index := slices.IndexFunc(l.batches, func(batch records.Batch) bool { return batch.ID == id })
	var batch records.Batch
	if index >= 0 {
		batch = l.batches[index]
	}
	l.mu.Unlock()
	switch {
	case index < 0:
		return fmt.Errorf("batch %s: %w", id, ErrUnknown)
	case !batch.Status.Finished():
		return fmt.Errorf("batch %s is %s: it can be replayed once it finished", id, batch.Status)
	}
	var events []records.Event
	err := l.store.ScanEvents(ctx, func(event records.Event) error {
		if slices.Contains(batch.Events, event.Key) {
			events = append(events, event)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(events) < len(batch.Events) {
		return fmt.Errorf("batch %s: %d of its %d events have expired", id, len(batch.Events)-len(events), len(batch.Events))
	}
	l.update(func() { l.pending += len(events) })
	if err := l.enqueue(ctx, batch.Group, events); err != nil {
		l.update(func() { l.pending -= len(events) })
		return err
	}
	return nil
}

// Send gives a source an event as if it had received it.
func (l *Listener) Send(ctx context.Context, sourceID string, message Message) (Outcome, error) {
	source := l.source(sourceID)
	if source == nil {
		return "", fmt.Errorf("event source %s: %w", sourceID, ErrUnknown)
	}
	return l.receive(ctx, source, message, false)
}

// received counts what became of a message.
func (l *Listener) received(source *source, message Message, outcome Outcome, err error) {
	l.update(func() {
		if err != nil {
			source.status.Refused++
			source.status.Error = err.Error()
			return
		}
		source.status.LastEvent = new(time.Now().UTC())
		if message.Cursor != "" {
			source.cursor = message.Cursor
		}
		switch outcome {
		case Stored:
			source.status.Stored++
		case Duplicate:
			source.status.Duplicate++
		case Filtered:
			source.status.Filtered++
		}
	})
}

// remember keeps event among the recent ones, without what it carried.
func (l *Listener) remember(event records.Event) {
	l.recent = append(l.recent, EventStatus{Key: event.Key, ID: event.ID, Source: event.Source, Time: event.Time, Group: event.Group, Bytes: len(event.Content)})
	if len(l.recent) > shownEvents {
		l.recent = slices.Delete(l.recent, 0, len(l.recent)-shownEvents)
	}
}
