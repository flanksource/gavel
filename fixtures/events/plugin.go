package events

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/flanksource/commons-db/plugin/eventsource"
	"github.com/google/uuid"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/fixtures/kinds/stepplugin"
)

// Plugins are the event-<kind> executables; nil for none.
var Plugins func() *eventsource.Registry

type pluginSource struct {
	registry    *eventsource.Registry
	info        eventsource.Info
	source      fixtures.EventSource
	connections *dbconn.Connections
}

// KindTaken is why a plugin may not add kind, "" when it may.
func KindTaken(kind string) string {
	if _, ok := Kinds[kind]; ok {
		return "it is a built-in kind"
	}
	return ""
}

func openPlugin(ctx context.Context, source fixtures.EventSource, host Host) (Source, error) {
	var registry *eventsource.Registry
	kinds := slices.Collect(maps.Keys(Kinds))
	if Plugins != nil {
		registry = Plugins()
		kinds = append(kinds, registry.Kinds()...)
	}
	if registry == nil || !slices.Contains(registry.Kinds(), source.Kind) {
		slices.Sort(kinds)
		return nil, fmt.Errorf("no such kind (have %s): one is added by an event-%s executable in %s or on $PATH", strings.Join(kinds, ", "), source.Kind, eventsource.DirVariable)
	}
	info, err := registry.Info(ctx, source.Kind)
	if err != nil {
		return nil, err
	}
	if len(source.Config) == 0 {
		source.Config = json.RawMessage(`{}`)
	}
	if err := fixtures.ValidateEventConfig(source, info.Schema); err != nil {
		return nil, err
	}
	connections, err := host.connections(context.WithoutCancel(ctx))
	if err != nil {
		return nil, err
	}
	p := &pluginSource{registry: registry, info: info, source: source, connections: connections}
	_, err = p.request("")
	return p, err
}

func (p *pluginSource) request(cursor string) (eventsource.SubscribeRequest, error) {
	request := eventsource.SubscribeRequest{RunID: uuid.NewString(), Source: p.source.ID, Config: p.source.Config, Cursor: cursor}
	if len(p.info.Connections) == 0 {
		return request, nil
	}
	var err error
	request.Connections, request.Config, err = stepplugin.Connections(p.connections, p.info.Connections, request.Config)
	return request, err
}

func (p *pluginSource) Subscribe(ctx context.Context, cursor string, emit Emit) error {
	request, err := p.request(cursor)
	if err != nil {
		return err
	}
	return p.registry.Subscribe(ctx, p.source.Kind, request, func(ctx context.Context, event eventsource.Event) error {
		return emit(ctx, Message{ID: event.ID, Time: event.Time, Content: string(event.Data), Cursor: event.Cursor})
	})
}
