package fixtures

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"time"
)

// Triggers is a fixture file's `on:`: the sources whose events start its runs,
// and how events are gathered into the batch each run is given.
type Triggers struct {
	Sources []EventSource `json:"sources"`
	Batch   BatchPolicy   `json:"batch,omitzero"`
	// MaxPending is how many events may wait for a run before sources are held
	// back: a webhook is refused, any other source waits.
	MaxPending int `json:"maxPending,omitempty"`
}

const (
	// DefaultMaxPending is MaxPending when a fixture declares none.
	DefaultMaxPending = 10000
	maxBatchEvents    = 10000
)

// EventSource is one source of events. Config holds the keys of its kind.
type EventSource struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Key is CEL over an event giving its id, so one sent twice runs once.
	Key string `json:"key,omitempty"`
	// If is CEL over an event; false drops it.
	If     string          `json:"if,omitempty"`
	Config json.RawMessage `json:"-"`
}

var eventSourceKeys = []string{"id", "kind", "key", "if"}

// BatchPolicy closes a batch at MaxEvents, MaxWait after its first event, or
// once Quiet passes with no other, whichever is first.
type BatchPolicy struct {
	MaxEvents int       `json:"maxEvents,omitempty"`
	MaxWait   *Duration `json:"maxWait,omitempty"`
	Quiet     *Duration `json:"quiet,omitempty"`
	// GroupBy is CEL over an event; events of different values share no batch.
	GroupBy string `json:"groupBy,omitempty"`
}

// EventBatch is the events one run is given: the `events` and `batch` roots.
type EventBatch struct {
	ID    string `json:"id"`
	Group string `json:"group,omitempty"`
	// Attempt counts the runs of the batch, from 1: it is run again when gavel
	// stopped during the last one.
	Attempt int            `json:"attempt"`
	Events  []TriggerEvent `json:"events"`
}

// TriggerEvent is one event as a run reads it.
type TriggerEvent struct {
	ID      string            `json:"id"`
	Source  string            `json:"source"`
	Time    time.Time         `json:"time"`
	Headers map[string]string `json:"headers"`
	Params  map[string]string `json:"params"`
	// JSON is the event's body when it is JSON, and Content its text.
	JSON    json.RawMessage `json:"json"`
	Content string          `json:"content"`
}

// ErrNeedsEvents reports a file whose runs its on: starts, run without events.
var ErrNeedsEvents = errors.New("it declares on:, so events start its runs: listen for them with --ui, or give it some with --event")

const (
	eventsRoot = "events"
	batchRoot  = "batch"
)

func (s EventSource) MarshalJSON() ([]byte, error) {
	type envelope EventSource
	encoded, err := json.Marshal(envelope(s))
	if err != nil || len(s.Config) == 0 {
		return encoded, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(s.Config, &fields); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return nil, err
	}
	return json.Marshal(fields)
}

func (s *EventSource) UnmarshalJSON(data []byte) error {
	tree, err := decodeOrderedJSON(data)
	if err != nil {
		return err
	}
	fields, ok := tree.(orderedObject)
	if !ok {
		return fmt.Errorf("an event source must be a mapping, got %s", data)
	}
	config := orderedObject{}
	for _, field := range fields {
		if !slices.Contains(eventSourceKeys, field.Key) {
			config = append(config, field)
		}
	}
	type envelope EventSource
	var source envelope
	if err := json.Unmarshal(data, &source); err != nil {
		return err
	}
	if source.Config, err = encodeOrderedJSON(config); err != nil {
		return err
	}
	*s = EventSource(source)
	return nil
}

// UnmarshalYAML reads front matter's on: as a YAML document's is.
func (t *Triggers) UnmarshalYAML(unmarshal func(any) error) error {
	var value any
	if err := unmarshal(&value); err != nil {
		return err
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("on: %w", err)
	}
	return t.UnmarshalJSON(encoded)
}

// UnmarshalJSON decodes on:, validates it and sets its defaults.
func (t *Triggers) UnmarshalJSON(data []byte) error {
	type plain Triggers
	var triggers plain
	strict := json.NewDecoder(bytes.NewReader(data))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&triggers); err != nil {
		return fmt.Errorf("on: %w", err)
	}
	if triggers.Batch.MaxEvents == 0 {
		triggers.Batch.MaxEvents = 1
	}
	if triggers.MaxPending == 0 {
		triggers.MaxPending = DefaultMaxPending
	}
	*t = Triggers(triggers)
	if err := t.validate(); err != nil {
		return fmt.Errorf("on: %w", err)
	}
	return nil
}

var eventSourceID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,62}$`)

func (t *Triggers) validate() error {
	if len(t.Sources) == 0 {
		return errors.New("sources needs at least one source")
	}
	var ids []string
	for i, source := range t.Sources {
		switch {
		case !eventSourceID.MatchString(source.ID):
			return fmt.Errorf("source #%d: id %q must start with a letter and be at most 63 letters, digits, - and _", i+1, source.ID)
		case source.Kind == "":
			return fmt.Errorf("source %q: kind is required", source.ID)
		case slices.Contains(ids, source.ID):
			return fmt.Errorf("source id %q is used twice", source.ID)
		}
		ids = append(ids, source.ID)
	}
	batch := t.Batch
	switch {
	case batch.MaxEvents < 1 || batch.MaxEvents > maxBatchEvents:
		return fmt.Errorf("batch.maxEvents %d must be from 1 to %d", batch.MaxEvents, maxBatchEvents)
	case batch.MaxWait != nil && *batch.MaxWait <= 0:
		return fmt.Errorf("batch.maxWait %s must be positive", batch.MaxWait.Std())
	case batch.Quiet != nil && *batch.Quiet <= 0:
		return fmt.Errorf("batch.quiet %s must be positive", batch.Quiet.Std())
	case batch.MaxEvents > 1 && batch.MaxWait == nil && batch.Quiet == nil:
		return fmt.Errorf("batch.maxEvents %d needs maxWait or quiet: a batch that never fills would never run", batch.MaxEvents)
	case batch.MaxEvents == 1 && (batch.MaxWait != nil || batch.Quiet != nil):
		return errors.New("batch.maxWait and batch.quiet need maxEvents above 1: each event is a batch of its own")
	case t.MaxPending < batch.MaxEvents:
		return fmt.Errorf("maxPending %d must be at least batch.maxEvents %d", t.MaxPending, batch.MaxEvents)
	}
	return nil
}

// validateEventRoots refuses a step id that takes a root on: adds.
func validateEventRoots(file *FixtureNode) error {
	if file.On == nil {
		return nil
	}
	var err error
	file.Walk(func(node *FixtureNode) {
		if err != nil || node.Test == nil || node.Test.Step == nil {
			return
		}
		if id := node.Test.Step.ID; id == eventsRoot || id == batchRoot {
			err = fmt.Errorf("step id %q collides with the root %q that on: adds", id, id)
		}
	})
	return err
}

// roots are the batch as templates and CEL read it.
func (b *EventBatch) roots() (map[string]any, error) {
	given := slices.Clone(b.Events)
	for i := range given {
		// A missing header reads as absent from a map, never as null's key.
		given[i].Headers = maps.Clone(given[i].Headers)
		if given[i].Headers == nil {
			given[i].Headers = map[string]string{}
		}
		if given[i].Params == nil {
			given[i].Params = map[string]string{}
		}
	}
	events, err := PlainValue(given)
	if err != nil {
		return nil, fmt.Errorf("events of batch %s: %w", b.ID, err)
	}
	return map[string]any{
		eventsRoot: events,
		batchRoot:  map[string]any{"id": b.ID, "group": b.Group, "attempt": int64(b.Attempt), "count": int64(len(b.Events))},
	}, nil
}

// checkEvents matches the run's events with the files that take them.
func (r *Runner) checkEvents() (map[string]any, error) {
	for _, file := range r.tree.Children {
		switch {
		case file.On != nil && r.options.Events == nil:
			return nil, fmt.Errorf("%s: %w", nodeFile(file), ErrNeedsEvents)
		case file.On == nil && r.options.Events != nil:
			return nil, fmt.Errorf("%s: it was given events and declares no on: to take them", nodeFile(file))
		}
	}
	if r.options.Events == nil {
		return nil, nil
	}
	return r.options.Events.roots()
}

// TriggersSchema is the JSON schema of on:. A source's own keys are checked by
// its kind when it is opened.
func TriggersSchema() map[string]any {
	cel := func(description string) map[string]any {
		return map[string]any{"type": "string", "format": celFormat, "minLength": 1, "description": description}
	}
	return map[string]any{
		"type": "object", "additionalProperties": false, "required": []string{"sources"},
		"description": "Events that start the fixture's runs, under `gavel fixtures --ui`. Each batch of events is one run, which reads them as `events` and `batch`.",
		"properties": map[string]any{
			"sources": map[string]any{"type": "array", "minItems": 1, "items": map[string]any{
				"type": "object", "additionalProperties": true, "required": []string{"id", "kind"},
				"properties": map[string]any{
					"id":   map[string]any{"type": "string", "pattern": eventSourceID.String(), "description": "Names the source: an event's `source`."},
					"kind": map[string]any{"type": "string", "minLength": 1, "description": "webhook, pgnotify, or a kind an event-<kind> plugin adds."},
					"key":  cel("CEL over the event (headers, params, json, content) giving its id: an event whose id was seen before is dropped."),
					"if":   cel("CEL over the event; false drops it."),
				},
			}},
			"batch": map[string]any{"type": "object", "additionalProperties": false, "description": "How events are gathered into one run. By default each event is a run.", "properties": map[string]any{
				"maxEvents": map[string]any{"type": "integer", "minimum": 1, "maximum": maxBatchEvents, "description": "Events that close a batch (default 1)."},
				"maxWait":   durationSchema,
				"quiet":     durationSchema,
				"groupBy":   cel("CEL over the event; events of different values share no batch."),
			}},
			"maxPending": map[string]any{"type": "integer", "minimum": 1, "description": fmt.Sprintf("Events that may wait for a run before webhooks are refused and other sources held back (default %d).", DefaultMaxPending)},
		},
	}
}
