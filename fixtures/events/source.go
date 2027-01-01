// Package events starts fixture runs from events: the `on:` of a fixture file.
//
// Each source hands what it receives to a Listener, which filters it, stores
// it (records.EventStore), gathers it into batches and runs the fixture once
// for each, one at a time. An event is acknowledged only once it is stored, and
// a batch is recorded before its run starts, so what gavel was doing when it
// stopped is done again: delivery is at least once.
package events

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/flanksource/commons-db/types"
	"github.com/flanksource/gomplate/v4"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/fixtures/records"
)

// Message is one event as its source received it.
type Message struct {
	// ID identifies the event within its source; one is made up without it.
	ID      string
	Time    time.Time
	Headers map[string]string
	Params  map[string]string
	Content string
	// Cursor is where the source resumes after this event.
	Cursor string
}

// Emit returns once the message is stored, holding its source back while too
// many events wait for a run.
type Emit func(ctx context.Context, message Message) error

// Source emits events until ctx ends or it fails; it is then subscribed again.
type Source interface {
	Subscribe(ctx context.Context, cursor string, emit Emit) error
}

// Host is what a source is opened with.
type Host struct {
	// SourceDir is the fixture's directory, which connections resolve from.
	SourceDir string
	// Connections is the fixture's own `connections:`.
	Connections *fixtures.ConnectionSet
	// Loopback reports that only this machine can reach the server.
	Loopback bool
}

// OpenSource checks a source's config and makes it ready to subscribe.
type OpenSource func(ctx context.Context, source fixtures.EventSource, host Host) (Source, error)

// Kinds are the built-in kinds of source. Any other is a plugin's.
var Kinds = map[string]OpenSource{"webhook": openWebhook, "pgnotify": openPGNotify}

func openSource(ctx context.Context, source fixtures.EventSource, host Host) (Source, error) {
	open, ok := Kinds[source.Kind]
	if !ok {
		open = openPlugin
	}
	opened, err := open(ctx, source, host)
	if err != nil {
		return nil, fmt.Errorf("event source %q (%s): %w", source.ID, source.Kind, err)
	}
	return opened, nil
}

func decodeConfig(source fixtures.EventSource, config any) error {
	if len(source.Config) == 0 {
		return nil
	}
	strict := json.NewDecoder(bytes.NewReader(source.Config))
	strict.DisallowUnknownFields()
	return strict.Decode(config)
}

func (h Host) connections(ctx context.Context) (*dbconn.Connections, error) {
	return dbconn.OpenConnections(ctx, dbconn.OpenOptions{WorkDir: h.SourceDir, Set: h.Connections})
}

func (h Host) secret(ctx context.Context) func(types.EnvVar) (string, error) {
	return func(value types.EnvVar) (string, error) {
		dbctx, err := dbconn.AttachCatalog(ctx, h.SourceDir, nil, dbconn.Options{})
		if err != nil {
			return "", err
		}
		return dbctx.GetEnvValueFromCache(value, "")
	}
}

// triggerEvent is a stored event as a run reads it.
func triggerEvent(event records.Event) fixtures.TriggerEvent {
	out := fixtures.TriggerEvent{ID: event.ID, Source: event.Source, Time: event.Time, Headers: event.Headers, Params: event.Params, Content: event.Content}
	if json.Valid([]byte(event.Content)) {
		out.JSON = json.RawMessage(event.Content)
	}
	return out
}

// evaluate runs a source's or batch's CEL over one event.
func evaluate(name, expression string, event records.Event) (any, error) {
	plain, err := fixtures.PlainValue(triggerEvent(event))
	if err != nil {
		return nil, err
	}
	value, err := gomplate.RunExpression(plain.(map[string]any), gomplate.Template{Expression: expression})
	if err != nil {
		return nil, fmt.Errorf("%s: %s: %w", name, expression, err)
	}
	return value, nil
}

func evaluateText(name, expression string, event records.Event) (string, error) {
	value, err := evaluate(name, expression, event)
	if err != nil {
		return "", err
	}
	if value == nil || value == "" {
		return "", fmt.Errorf("%s: %s is empty", name, expression)
	}
	return fmt.Sprint(value), nil
}
