package aiuse

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/flanksource/captain/pkg/api"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/builder/client"
)

// scriptedModel answers every call with response and err, and streams events.
type scriptedModel struct {
	response *api.Response
	err      error
	events   []api.Event
}

func (scriptedModel) GetModel() string        { return "configured" }
func (scriptedModel) GetRuntime() api.Runtime { return api.Runtime{} }
func (m scriptedModel) Execute(context.Context, api.Spec) (*api.Response, error) {
	return m.response, m.err
}
func (m scriptedModel) ExecuteStream(context.Context, api.Spec) (<-chan api.Event, error) {
	events := make(chan api.Event, len(m.events))
	for _, event := range m.events {
		events <- event
	}
	close(events)
	return events, m.err
}

var _ = Describe("Meter", func() {
	call := func(ctx context.Context, model scriptedModel) {
		_, err := Metered(model).Execute(ctx, api.Spec{})
		if model.err == nil {
			Expect(err).NotTo(HaveOccurred())
		} else {
			Expect(err).To(MatchError(model.err))
		}
	}
	answered := func(model string, cost float64) scriptedModel {
		return scriptedModel{response: &api.Response{Model: model, CostUSD: cost,
			Usage: api.Usage{InputTokens: 100, OutputTokens: 10, ReasoningTokens: 5, CacheReadTokens: 40, CacheWriteTokens: 2}}}
	}

	It("adds up the calls made with its context by model, reasoning with the output", func() {
		meter := &Meter{}
		ctx := With(context.Background(), meter)
		call(ctx, answered("b", 0.5))
		call(ctx, answered("b", 0.25))
		call(ctx, answered("", 0.125))
		call(context.Background(), answered("b", 9))
		Expect(meter.Usage()).To(Equal([]client.AIUsage{
			{Model: "b", InputTokens: 200, OutputTokens: 30, CacheReadTokens: 80, CacheWriteTokens: 4, CostUSD: 0.75},
			{Model: "configured", InputTokens: 100, OutputTokens: 15, CacheReadTokens: 40, CacheWriteTokens: 2, CostUSD: 0.125},
		}))
	})

	It("counts a failed call that was paid for, but no cached answer and no call without tokens", func() {
		meter := &Meter{}
		ctx := With(context.Background(), meter)
		cached := answered("a", 0)
		cached.response.CacheHit = true
		call(ctx, cached)
		call(ctx, scriptedModel{err: errors.New("refused")})
		call(ctx, scriptedModel{response: &api.Response{Model: "a"}})
		Expect(meter.Usage()).To(BeEmpty())

		paid := answered("a", 0.5)
		paid.err = errors.New("the answer does not fit the schema")
		call(ctx, paid)
		Expect(meter.Usage()).To(ConsistOf(And(HaveField("Model", "a"), HaveField("CostUSD", 0.5))))
	})

	It("counts a stream by its last word, also when that is a failure", func() {
		meter := &Meter{}
		events, err := Metered(scriptedModel{events: []api.Event{
			{Kind: api.EventText, Text: "hi", Usage: &api.Usage{InputTokens: 7}},
			{Kind: api.EventResult, Model: "a", Usage: &api.Usage{InputTokens: 10}, CostUSD: 0.5},
			{Kind: api.EventError, Usage: &api.Usage{OutputTokens: 3}, CostUSD: 0.25},
		}}).ExecuteStream(With(context.Background(), meter), api.Spec{})
		Expect(err).NotTo(HaveOccurred())
		var kinds []api.EventKind
		for event := range events {
			kinds = append(kinds, event.Kind)
		}
		Expect(kinds).To(Equal([]api.EventKind{api.EventText, api.EventResult, api.EventError}))
		Expect(meter.Usage()).To(Equal([]client.AIUsage{{Model: "a", InputTokens: 10, CostUSD: 0.5}, {Model: "configured", OutputTokens: 3, CostUSD: 0.25}}))
	})

	It("knows no cost for a model once one of its calls had none", func() {
		meter := &Meter{}
		ctx := With(context.Background(), meter)
		call(ctx, answered("a", 0.5))
		call(ctx, answered("a", 0))
		call(ctx, answered("a", 0.5))
		Expect(meter.Usage()).To(ConsistOf(And(HaveField("InputTokens", 300), HaveField("CostUSD", BeZero()))))
	})

	It("takes the totals of others once each, however often they are told", func() {
		meter := &Meter{}
		call(With(context.Background(), meter), answered("a", 0.5))
		meter.Report("shard-1", []client.AIUsage{{Model: "a", InputTokens: 1, CostUSD: 0.5}})
		meter.Report("shard-1", []client.AIUsage{{Model: "a", InputTokens: 5, CostUSD: 1}})
		meter.Report("shard-2", []client.AIUsage{{Model: "c", OutputTokens: 7}})
		Expect(meter.Usage()).To(Equal([]client.AIUsage{
			{Model: "a", InputTokens: 105, OutputTokens: 15, CacheReadTokens: 40, CacheWriteTokens: 2, CostUSD: 1.5}, {Model: "c", OutputTokens: 7}}))
	})

	It("tells each change, at most one per pause, and the last one when it is stopped", func() {
		meter := &Meter{}
		var told atomic.Int32
		var last atomic.Value
		stop := meter.Follow(time.Hour, func(totals []client.AIUsage) {
			told.Add(1)
			last.Store(totals)
		})
		report := func(tokens int) {
			meter.Report("x", []client.AIUsage{{Model: "a", InputTokens: tokens}})
		}
		report(1)
		Eventually(told.Load).Should(BeEquivalentTo(1))
		report(2)
		report(3)
		Consistently(told.Load, 50*time.Millisecond).Should(BeEquivalentTo(1))
		stop()
		Expect(told.Load()).To(BeEquivalentTo(2))
		Expect(last.Load()).To(Equal([]client.AIUsage{{Model: "a", InputTokens: 3}}))
		stop()
		Expect(told.Load()).To(BeEquivalentTo(2))
	})

	It("does nothing without a run", func() {
		var none *Meter
		none.Report("x", []client.AIUsage{{Model: "a", InputTokens: 1}})
		Expect(none.Usage()).To(BeNil())
		none.Follow(time.Second, func([]client.AIUsage) { Fail("nothing to tell") })()
	})
})
