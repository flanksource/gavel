package events

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/records"
)

// maxAttempts is how many runs of a batch may be interrupted before it is
// abandoned: whatever stops gavel each time may be the batch itself.
const maxAttempts = 3

// ErrFull is an event refused because too many wait for a run.
var ErrFull = errors.New("too many events are waiting for a run")

// errRejected is an event that its source's CEL could not be evaluated over.
var errRejected = errors.New("event rejected")

// Outcome is what became of an event.
type Outcome string

const (
	Stored    Outcome = "stored"
	Duplicate Outcome = "duplicate"
	Filtered  Outcome = "filtered"
)

// Run is one finished run of a batch: ID is the saved run, Err why it failed.
type Run struct {
	ID  string
	Err error
}

type Options struct {
	// File is the fixture file, and WorkDir what its event store is kept under.
	File    string
	WorkDir string
	Host    Host
	On      fixtures.Triggers
	// Run runs the fixture with a batch. Ending ctx interrupts it.
	Run func(ctx context.Context, batch *fixtures.EventBatch) Run
	// Changed is called after anything Status shows changes.
	Changed func()
}

// Listener starts the runs of one fixture file.
type Listener struct {
	options Options
	store   *records.EventStore
	sources []*source
	// assigned are the stored events a batch already holds, by key.
	assigned map[string]bool

	mu      sync.Mutex
	pending int
	paused  bool
	queue   []queued
	batches []records.Batch
	recent  []EventStatus
	// changed is closed, and replaced, when pending, paused or queue change.
	changed chan struct{}
}

type queued struct {
	batch  records.Batch
	events []records.Event
}

type source struct {
	fixtures.EventSource
	opened Source
	status SourceStatus
	cursor string
}

// Open checks every source, takes the file's event store for this process and
// picks up the batches and events a previous one left.
func Open(ctx context.Context, options Options) (_ *Listener, err error) {
	if options.Changed == nil {
		options.Changed = func() {}
	}
	l := &Listener{options: options, assigned: map[string]bool{}, changed: make(chan struct{})}
	for _, declared := range options.On.Sources {
		opened, err := openSource(ctx, declared, options.Host)
		if err != nil {
			return nil, err
		}
		l.sources = append(l.sources, &source{EventSource: declared, opened: opened, status: SourceStatus{ID: declared.ID, Kind: declared.Kind, State: SourceStarting}})
	}
	if l.store, err = records.OpenEvents(options.WorkDir, options.File); err != nil {
		return nil, err
	}
	if err := l.recover(ctx); err != nil {
		return nil, errors.Join(err, l.store.Close())
	}
	return l, nil
}

// Close releases the store. Serve must have returned.
func (l *Listener) Close() error { return l.store.Close() }

// recover queues the batches that did not finish and counts the events that
// wait for one.
func (l *Listener) recover(ctx context.Context) error {
	batches, err := l.store.Batches(ctx)
	if err != nil {
		return fmt.Errorf("read event batches: %w", err)
	}
	slices.SortStableFunc(batches, func(a, b records.Batch) int { return a.Created.Compare(b.Created) })
	unfinished := map[string]records.Event{}
	for _, batch := range batches {
		for _, key := range batch.Events {
			l.assigned[key] = true
			if !batch.Status.Finished() {
				unfinished[key] = records.Event{}
			}
		}
	}
	err = l.store.ScanEvents(ctx, func(event records.Event) error {
		if _, wanted := unfinished[event.Key]; wanted {
			unfinished[event.Key] = event
		}
		if !l.assigned[event.Key] {
			l.pending++
		}
		if source := l.source(event.Source); source != nil && event.Cursor != "" {
			source.cursor = event.Cursor
		}
		l.remember(event)
		return nil
	})
	if err != nil {
		return fmt.Errorf("read stored events: %w", err)
	}
	for _, batch := range batches {
		if batch.Status.Finished() {
			l.batches = append(l.batches, batch)
			continue
		}
		if err := l.resume(ctx, batch, unfinished); err != nil {
			return err
		}
	}
	return nil
}

func (l *Listener) resume(ctx context.Context, batch records.Batch, events map[string]records.Event) error {
	item := queued{batch: batch}
	for _, key := range batch.Events {
		if event := events[key]; event.Key != "" {
			item.events = append(item.events, event)
		}
	}
	switch {
	case len(item.events) < len(batch.Events):
		item.batch.Status = records.BatchFailed
		item.batch.Error = fmt.Sprintf("%d of its %d events have expired", len(batch.Events)-len(item.events), len(batch.Events))
	case batch.Attempt >= maxAttempts:
		item.batch.Status = records.BatchAbandoned
		item.batch.Error = fmt.Sprintf("gavel stopped during each of its %d runs", batch.Attempt)
	default:
		item.batch.Status = records.BatchQueued
	}
	if item.batch.Status == records.BatchQueued {
		l.queue = append(l.queue, item)
		l.pending += len(item.events)
	} else {
		logger.Warnf("event batch %s of %s: %s: %s", batch.ID, l.options.File, item.batch.Status, item.batch.Error)
		item.batch.Finished = new(time.Now().UTC())
	}
	return l.save(ctx, item.batch)
}

// Serve listens and runs until ctx ends, or the store fails.
func (l *Listener) Serve(ctx context.Context) error {
	group, ctx := errgroup.WithContext(ctx)
	stored := make(chan records.Event)
	group.Go(func() error {
		return l.store.Follow(ctx, func(event records.Event) error {
			if l.assigned[event.Key] {
				return nil
			}
			select {
			case stored <- event:
			case <-ctx.Done():
			}
			return nil
		})
	})
	group.Go(func() error { return l.collect(ctx, stored) })
	group.Go(func() error { return l.runBatches(ctx) })
	for _, source := range l.sources {
		group.Go(func() error { l.supervise(ctx, source); return nil })
	}
	return group.Wait()
}

// collect batches the stored events.
func (l *Listener) collect(ctx context.Context, stored <-chan records.Event) error {
	batcher := &batcher{policy: l.options.On.Batch}
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		if at, open := batcher.next(); open {
			timer.Reset(time.Until(at))
		} else {
			timer.Stop()
		}
		var closed []*openBatch
		select {
		case <-ctx.Done():
			return nil
		case event := <-stored:
			if full := batcher.add(event, time.Now()); full != nil {
				closed = append(closed, full)
			}
		case now := <-timer.C:
			closed = batcher.due(now)
		}
		for _, batch := range closed {
			if err := l.enqueue(ctx, batch.group, batch.events); err != nil {
				return stopped(ctx, err)
			}
		}
	}
}

func (l *Listener) enqueue(ctx context.Context, group string, events []records.Event) error {
	now := time.Now().UTC()
	batch := records.Batch{ID: now.Format("20060102T150405.000Z-") + uuid.NewString()[:8], Group: group, Status: records.BatchQueued, Created: now}
	for _, event := range events {
		batch.Events = append(batch.Events, event.Key)
	}
	if err := l.save(ctx, batch); err != nil {
		return err
	}
	l.update(func() { l.queue = append(l.queue, queued{batch: batch, events: events}) })
	return nil
}

func (l *Listener) runBatches(ctx context.Context) error {
	for {
		item, ok := l.dequeue(ctx)
		if !ok {
			return nil
		}
		batch := item.batch
		batch.Status, batch.Attempt, batch.Started = records.BatchRunning, batch.Attempt+1, new(time.Now().UTC())
		if err := l.save(ctx, batch); err != nil {
			return stopped(ctx, err)
		}
		given := &fixtures.EventBatch{ID: batch.ID, Group: batch.Group, Attempt: batch.Attempt}
		for _, event := range item.events {
			given.Events = append(given.Events, triggerEvent(event))
		}
		run := l.options.Run(ctx, given)
		if ctx.Err() != nil && run.Err != nil {
			// Still running, as far as the store says: it starts again with gavel.
			return nil
		}
		batch.Status, batch.Run, batch.Finished = records.BatchPassed, run.ID, new(time.Now().UTC())
		if run.Err != nil {
			batch.Status, batch.Error = records.BatchFailed, run.Err.Error()
		}
		if err := l.save(context.WithoutCancel(ctx), batch); err != nil {
			return err
		}
	}
}

// dequeue waits for a batch to run, reporting false once ctx ends.
func (l *Listener) dequeue(ctx context.Context) (queued, bool) {
	for {
		l.mu.Lock()
		changed := l.changed
		if ctx.Err() == nil && !l.paused && len(l.queue) > 0 {
			item := l.queue[0]
			l.queue = l.queue[1:]
			l.pending -= len(item.events)
			l.signal()
			l.mu.Unlock()
			return item, true
		}
		l.mu.Unlock()
		select {
		case <-ctx.Done():
			return queued{}, false
		case <-changed:
		}
	}
}

// receive filters, identifies and stores one message. With wait it blocks while
// too many events are waiting; without, that is ErrFull.
func (l *Listener) receive(ctx context.Context, source *source, message Message, wait bool) (outcome Outcome, err error) {
	defer func() { l.received(source, message, outcome, err) }()
	event, keep, err := l.admit(source, message)
	if err != nil {
		return "", fmt.Errorf("%w: %w", errRejected, err)
	}
	if !keep {
		return Filtered, nil
	}
	if err := l.reserve(ctx, wait); err != nil {
		return "", err
	}
	isNew, err := l.store.Append(ctx, event)
	if err != nil || !isNew {
		l.update(func() { l.pending-- })
		return Duplicate, err
	}
	l.update(func() { l.remember(event) })
	return Stored, nil
}

func (l *Listener) admit(source *source, message Message) (records.Event, bool, error) {
	event := records.Event{ID: message.ID, Source: source.ID, Time: message.Time.UTC(), Headers: message.Headers, Params: message.Params, Content: message.Content, Cursor: message.Cursor}
	if message.Time.IsZero() {
		event.Time = time.Now().UTC()
	}
	if event.Headers == nil {
		event.Headers = map[string]string{}
	}
	if event.Params == nil {
		event.Params = map[string]string{}
	}
	if source.If != "" {
		keep, err := evaluate("if", source.If, event)
		if err != nil {
			return event, false, err
		}
		if keep, ok := keep.(bool); !ok {
			return event, false, fmt.Errorf("if: %s is not a boolean", source.If)
		} else if !keep {
			return event, false, nil
		}
	}
	var err error
	if source.Key != "" {
		if event.ID, err = evaluateText("key", source.Key, event); err != nil {
			return event, false, err
		}
	}
	if event.ID == "" {
		event.ID = uuid.NewString()
	}
	event.Key = event.Source + ":" + event.ID
	if groupBy := l.options.On.Batch.GroupBy; groupBy != "" {
		if event.Group, err = evaluateText("batch.groupBy", groupBy, event); err != nil {
			return event, false, err
		}
	}
	return event, true, nil
}

// reserve counts one more waiting event, once there is room for it.
func (l *Listener) reserve(ctx context.Context, wait bool) error {
	for {
		l.mu.Lock()
		changed := l.changed
		if l.pending < l.options.On.MaxPending {
			l.pending++
			l.mu.Unlock()
			return nil
		}
		l.mu.Unlock()
		if !wait {
			return ErrFull
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-changed:
		}
	}
}

// supervise keeps source subscribed, waiting longer after each failure in a row.
func (l *Listener) supervise(ctx context.Context, source *source) {
	const longest = 30 * time.Second
	delay := time.Second
	for {
		l.update(func() { source.status.State = SourceListening })
		started := time.Now()
		l.mu.Lock()
		cursor := source.cursor
		l.mu.Unlock()
		err := source.opened.Subscribe(ctx, cursor, func(ctx context.Context, message Message) error {
			_, err := l.receive(ctx, source, message, true)
			if errors.Is(err, errRejected) {
				// Sent again it would be rejected again, holding up those after it.
				logger.Errorf("event source %s of %s: %v", source.ID, l.options.File, err)
				return nil
			}
			return err
		})
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			err = errors.New("the subscription ended")
		}
		if time.Since(started) > longest {
			delay = time.Second
		}
		logger.Errorf("event source %s of %s: %v; subscribing again in %s", source.ID, l.options.File, err, delay)
		l.update(func() { source.status.State, source.status.Error = SourceRetrying, err.Error() })
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		delay = min(delay*2, longest)
	}
}

// Webhooks are the handlers of the file's webhook sources, by path.
func (l *Listener) Webhooks() map[string]http.Handler {
	handlers := map[string]http.Handler{}
	for _, source := range l.sources {
		if hook, ok := source.opened.(*webhook); ok {
			handlers[hook.path] = hook.handler(func(ctx context.Context, message Message) (Outcome, error) {
				return l.receive(ctx, source, message, false)
			})
		}
	}
	return handlers
}

func (l *Listener) source(id string) *source {
	for _, source := range l.sources {
		if source.ID == id {
			return source
		}
	}
	return nil
}

func (l *Listener) save(ctx context.Context, batch records.Batch) error {
	if err := l.store.Save(ctx, batch); err != nil {
		return err
	}
	l.update(func() {
		index := slices.IndexFunc(l.batches, func(known records.Batch) bool { return known.ID == batch.ID })
		if index < 0 {
			l.batches = append(l.batches, batch)
		} else {
			l.batches[index] = batch
		}
		if len(l.batches) > keptBatches && l.batches[0].Status.Finished() {
			l.batches = slices.Delete(l.batches, 0, 1)
		}
	})
	return nil
}

// update changes what mu guards, wakes whoever waits on it and tells the host.
func (l *Listener) update(change func()) {
	l.mu.Lock()
	change()
	l.signal()
	l.mu.Unlock()
	l.options.Changed()
}

func (l *Listener) signal() {
	close(l.changed)
	l.changed = make(chan struct{})
}

// stopped is err, unless it only says that ctx ended.
func stopped(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return nil
	}
	return err
}
