// Package aiuse counts what the calls to models of a run use, by model.
package aiuse

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/clicky/sse"

	"github.com/flanksource/gavel/builder/client"
)

// Meter adds up what one run's calls to models use. The run's context carries it
// (With) to where the calls are made. A nil Meter counts nothing.
type Meter struct {
	changed sse.Notifier

	mu     sync.Mutex
	calls  []client.AIUsage
	others map[string][]client.AIUsage
}

type meterKey struct{}

// With has the calls to models that are made with the context counted by meter.
func With(ctx context.Context, meter *Meter) context.Context {
	return context.WithValue(ctx, meterKey{}, meter)
}

// From is the run's meter, nil without one.
func From(ctx context.Context) *Meter {
	if ctx == nil {
		return nil
	}
	meter, _ := ctx.Value(meterKey{}).(*Meter)
	return meter
}

// Usage is what the run used so far, by model, and nil when it called none.
func (m *Meter) Usage() []client.AIUsage {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return Sum(append(slices.Collect(maps.Values(m.others)), m.calls)...)
}

// Report replaces what source, another process that does a part of the run, has
// used in all so far.
func (m *Meter) Report(source string, totals []client.AIUsage) {
	if m == nil {
		return
	}
	m.mu.Lock()
	if m.others == nil {
		m.others = map[string][]client.AIUsage{}
	}
	m.others[source] = totals
	m.mu.Unlock()
	m.changed.Notify()
}

// Event counts a call by the event that ends its stream. model is the one that
// was asked, for an event that names none.
func (m *Meter) Event(event api.Event, model string) {
	if (event.Kind == api.EventResult || event.Kind == api.EventError) && event.Usage != nil {
		m.count(event.Model, model, *event.Usage, event.CostUSD)
	}
}

func (m *Meter) count(model, asked string, usage api.Usage, cost float64) {
	if m == nil || usage.TotalTokens() == 0 && cost == 0 {
		return
	}
	model = cmp.Or(model, asked, "unknown model")
	m.mu.Lock()
	m.calls = Sum(m.calls, []client.AIUsage{{Model: model, InputTokens: usage.InputTokens, OutputTokens: usage.OutputTokens + usage.ReasoningTokens,
		CacheReadTokens: usage.CacheReadTokens, CacheWriteTokens: usage.CacheWriteTokens, CostUSD: cost}})
	m.mu.Unlock()
	m.changed.Notify()
}

// Follow has each called with the totals after they change, at most once per
// pause, until stop, which first has it called with a change not told yet.
func (m *Meter) Follow(pause time.Duration, each func([]client.AIUsage)) (stop func()) {
	if m == nil {
		return func() {}
	}
	wake, unsubscribe := m.changed.Subscribe()
	stopping, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		var told []client.AIUsage
		tell := func() {
			if totals := m.Usage(); !reflect.DeepEqual(totals, told) {
				told = totals
				each(totals)
			}
		}
		defer tell()
		for {
			select {
			case <-stopping:
				return
			case <-wake:
			}
			tell()
			select {
			case <-stopping:
				return
			case <-time.After(pause):
			}
		}
	}()
	return sync.OnceFunc(func() {
		unsubscribe()
		close(stopping)
		<-stopped
	})
}

// Sum adds lists up by model. The cost of a model is unknown, which is 0, as
// soon as one of its parts is.
func Sum(lists ...[]client.AIUsage) []client.AIUsage {
	byModel := map[string]client.AIUsage{}
	for _, list := range lists {
		for _, used := range list {
			sum, known := byModel[used.Model]
			cost := used.CostUSD
			if known && sum.CostUSD != 0 && cost != 0 {
				cost += sum.CostUSD
			} else if known {
				cost = 0
			}
			byModel[used.Model] = client.AIUsage{Model: used.Model, InputTokens: sum.InputTokens + used.InputTokens, OutputTokens: sum.OutputTokens + used.OutputTokens,
				CacheReadTokens: sum.CacheReadTokens + used.CacheReadTokens, CacheWriteTokens: sum.CacheWriteTokens + used.CacheWriteTokens, CostUSD: cost}
		}
	}
	var out []client.AIUsage
	for _, model := range slices.Sorted(maps.Keys(byModel)) {
		out = append(out, byModel[model])
	}
	return out
}

// meteredProvider counts what its calls use with their context's Meter. Its place
// is outside of captain's middleware, whose answers include the use of retries
// and say when they come from the cache.
type meteredProvider struct{ api.Provider }

// Metered is provider with its calls counted by the Meter of their context.
func Metered(provider api.Provider) api.StreamingProvider { return meteredProvider{provider} }

func (p meteredProvider) Unwrap() api.Provider { return p.Provider }

func (p meteredProvider) Execute(ctx context.Context, req api.Spec) (*api.Response, error) {
	resp, err := p.Provider.Execute(ctx, req)
	if resp != nil && !resp.CacheHit {
		From(ctx).count(resp.Model, p.GetModel(), resp.Usage, resp.CostUSD)
	}
	return resp, err
}

func (p meteredProvider) ExecuteStream(ctx context.Context, req api.Spec) (<-chan api.Event, error) {
	streamer, ok := p.Provider.(api.StreamingProvider)
	if !ok {
		return nil, fmt.Errorf("provider %s/%s does not support streaming", p.GetRuntime(), p.GetModel())
	}
	events, err := streamer.ExecuteStream(ctx, req)
	meter := From(ctx)
	if err != nil || meter == nil {
		return events, err
	}
	out := make(chan api.Event)
	go func() {
		defer close(out)
		for event := range events {
			meter.Event(event, p.GetModel())
			select {
			case out <- event:
			case <-ctx.Done():
				// The provider still ends its stream, whose last word counts.
			}
		}
	}()
	return out, nil
}
