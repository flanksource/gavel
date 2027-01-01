package records

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"time"

	"github.com/flanksource/commons-db/recordstore"
	"github.com/flanksource/commons-db/recordstore/owner"
	"github.com/flanksource/commons-db/recordstore/recordresults"
)

const (
	eventKind  = "trigger_event"
	batchKind  = "trigger_batch"
	eventsLock = "consumer"
)

// eventStorePattern matches the store names EventStoreName makes, whose kinds
// are declared rather than inferred.
var eventStorePattern = regexp.MustCompile(`^events-[a-z0-9-]+-[0-9a-f]{8}$`)

// Event is one event a fixture's `on:` source received.
type Event struct {
	// Key is what makes an event one: its source and id.
	Key    string    `json:"key"`
	ID     string    `json:"id"`
	Source string    `json:"source"`
	Time   time.Time `json:"time"`
	// Group is the event's batch.groupBy value.
	Group   string            `json:"group"`
	Headers map[string]string `json:"headers"`
	Params  map[string]string `json:"params"`
	Content string            `json:"content"`
	// Cursor is where its source resumes after it.
	Cursor string `json:"cursor"`
}

// BatchStatus is how far a batch got.
type BatchStatus string

const (
	BatchQueued  BatchStatus = "queued"
	BatchRunning BatchStatus = "running"
	BatchPassed  BatchStatus = "passed"
	BatchFailed  BatchStatus = "failed"
	// BatchAbandoned is a batch whose runs were interrupted too often to start another.
	BatchAbandoned BatchStatus = "abandoned"
)

// Finished reports whether no run of the batch is still to come.
func (s BatchStatus) Finished() bool { return s != BatchQueued && s != BatchRunning }

// Batch is one batch of events and the run it started.
type Batch struct {
	ID       string      `json:"id"`
	Group    string      `json:"group"`
	Status   BatchStatus `json:"status"`
	Attempt  int         `json:"attempt"`
	Events   []string    `json:"events"`
	Created  time.Time   `json:"created"`
	Started  *time.Time  `json:"started"`
	Finished *time.Time  `json:"finished"`
	// Run is the saved run of the last attempt.
	Run   string `json:"run"`
	Error string `json:"error"`
}

// EventStore keeps the events and batches of one fixture file. One process
// consumes a file's events at a time.
type EventStore struct {
	path    string
	results *recordresults.Results
	release func() error
}

// EventStoreName names the store of a fixture file's events: like every named
// store it is never pruned; its rows expire on their own.
func EventStoreName(fixtureFile string) (string, error) {
	path, err := filepath.Abs(fixtureFile)
	if err != nil {
		return "", fmt.Errorf("event store of %s: %w", fixtureFile, err)
	}
	digest := sha256.Sum256([]byte(path))
	slug := RunName("events", path)
	if slug == "events" {
		slug = "events-fixture"
	}
	return fmt.Sprintf("%.60s-%x", slug, digest[:4]), nil
}

// OpenEvents opens the event store of fixtureFile under workDir and holds it
// for this process; another process consuming it is an *owner.LockedError.
func OpenEvents(workDir, fixtureFile string) (*EventStore, error) {
	name, err := EventStoreName(fixtureFile)
	if err != nil {
		return nil, err
	}
	path, err := filepath.Abs(filepath.Join(workDir, Dir, name))
	if err != nil {
		return nil, fmt.Errorf("event store %s: %w", name, err)
	}
	release, err := owner.Exclusive(filepath.Join(path, eventsLock), "gavel")
	if err != nil {
		return nil, fmt.Errorf("events of %s are consumed by another gavel: %w", fixtureFile, err)
	}
	results, err := share(path, name)
	if err != nil {
		return nil, errors.Join(err, release())
	}
	return &EventStore{path: path, results: results, release: release}, nil
}

// Close releases the store.
func (s *EventStore) Close() error { return errors.Join(unshare(s.path), s.release()) }

// Append stores event, reporting false when one of its key was stored before.
func (s *EventStore) Append(ctx context.Context, event Event) (bool, error) {
	result, err := recordstore.AppendTyped(ctx, s.results.Backend, eventKind, eventKind, []Event{event})
	if err != nil {
		return false, fmt.Errorf("store event %s: %w", event.Key, err)
	}
	return result.Skipped == 0, nil
}

// Save stores batch over what was stored of it before.
func (s *EventStore) Save(ctx context.Context, batch Batch) error {
	if _, err := recordstore.AppendTyped(ctx, s.results.Backend, batchKind, batchKind, []Batch{batch}); err != nil {
		return fmt.Errorf("store batch %s: %w", batch.ID, err)
	}
	return nil
}

// Batches is every stored batch, in the order they were last saved.
func (s *EventStore) Batches(ctx context.Context) ([]Batch, error) {
	var batches []Batch
	err := scanRows(ctx, s.results.Backend, batchKind, func(batch Batch) error {
		batches = append(batches, batch)
		return nil
	})
	return batches, err
}

// ScanEvents calls fn with every stored event, oldest first.
func (s *EventStore) ScanEvents(ctx context.Context, fn func(Event) error) error {
	return scanRows(ctx, s.results.Backend, eventKind, fn)
}

// Follow calls fn with every stored event and then each one as it is stored,
// until ctx ends or fn fails. A stream that does not exist yet, or that
// expired since, is waited for.
func (s *EventStore) Follow(ctx context.Context, fn func(Event) error) error {
	for {
		err := s.results.Backend.Tail(ctx, eventKind, 0, func(_ int64, row recordstore.Row) error {
			event, err := decodeRow[Event](row)
			if err != nil {
				return err
			}
			return fn(event)
		})
		if ctx.Err() != nil {
			return nil
		}
		if !errors.Is(err, recordstore.ErrNotFound) {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func scanRows[T any](ctx context.Context, backend recordstore.Backend, stream string, fn func(T) error) error {
	err := backend.Scan(ctx, stream, 0, func(_ int64, row recordstore.Row) error {
		item, err := decodeRow[T](row)
		if err != nil {
			return err
		}
		return fn(item)
	})
	if errors.Is(err, recordstore.ErrNotFound) {
		return nil
	}
	return err
}

func registerEventKinds(registry *recordresults.Registry) error {
	return errors.Join(
		recordresults.RegisterResultType(registry, recordresults.ResultType[Event]{
			Kind: eventKind, Title: "Events", TimeColumn: "time", KeyColumn: "key", Retention: recordstore.RetainRows,
		}),
		recordresults.RegisterResultType(registry, recordresults.ResultType[Batch]{
			Kind: batchKind, Title: "Event batches", TimeColumn: "created", KeyColumn: "id",
			Retention: recordstore.RetainRows, OnConflict: recordstore.OnConflictReplace,
		}),
	)
}

func decodeRow[T any](row recordstore.Row) (T, error) {
	var item T
	encoded, err := json.Marshal(row)
	if err == nil {
		err = json.Unmarshal(encoded, &item)
	}
	if err != nil {
		return item, fmt.Errorf("decode a stored %T: %w", item, err)
	}
	return item, nil
}
