package fixtures

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"time"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// echoKind echoes its rendered `say` config as the output `said`; a `fail`
// config fails it, and `sleep` (a duration) holds it that long first. It
// tracks how many of its executions overlap.
type echoKind struct {
	fakeKind
	running, peak *atomic.Int32
}

func newEchoKind() echoKind {
	k := echoKind{running: &atomic.Int32{}, peak: &atomic.Int32{}}
	k.fakeKind = fakeKind{name: "echo", execute: func(ctx context.Context, step *StepContext) (StepOutcome, error) {
		var cfg struct {
			Say   string `json:"say"`
			Fail  string `json:"fail"`
			Sleep string `json:"sleep"`
		}
		if err := json.Unmarshal(step.Spec.Config, &cfg); err != nil {
			return StepOutcome{}, err
		}
		now := k.running.Add(1)
		defer k.running.Add(-1)
		for peak := k.peak.Load(); now > peak && !k.peak.CompareAndSwap(peak, now); peak = k.peak.Load() {
		}
		if cfg.Sleep != "" {
			d, err := time.ParseDuration(cfg.Sleep)
			if err != nil {
				return StepOutcome{}, err
			}
			select {
			case <-time.After(d):
			case <-ctx.Done():
				return StepOutcome{}, context.Cause(ctx)
			}
		}
		if cfg.Fail == "true" {
			return StepOutcome{}, errors.New("told to fail: " + cfg.Say)
		}
		return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}, Outputs: map[string]any{"said": cfg.Say}}, nil
	}}
	return k
}

func childNames(result FixtureResult) []string {
	names := []string{}
	for _, child := range result.Children {
		names = append(names, child.Name)
	}
	return names
}

func childResultStatuses(result FixtureResult) []task.Status {
	statuses := []task.Status{}
	for _, child := range result.Children {
		statuses = append(statuses, child.Results.Status)
	}
	return statuses
}

var _ = Describe("step foreach", func() {
	var kind echoKind
	BeforeEach(func() {
		kind = newEchoKind()
		useKind(kind)
		// countries outputs two country rows for a foreach to loop over.
		useKind(fakeKind{name: "countries", execute: passing(map[string]any{"rows": []any{
			map[string]any{"name": "kenya"}, map[string]any{"name": "uganda"}}}, nil)})
	})

	It("runs the step once per item, each a child node with its own cel, and outputs every item's outputs in order", func() {
		results := runSteps(
			StepSpec{ID: "say", Kind: "echo", Foreach: "['a', 'b', 'c']", CEL: "said == item + '-' + string(index)",
				Config: json.RawMessage(`{"say":"{{.item}}-{{.index}}"}`)},
			StepSpec{ID: "check", Kind: "echo", CEL: "say.count == 3 && say.items.map(i, i.said) == ['a-0', 'b-1', 'c-2']",
				Config: json.RawMessage(`{"say":"ok"}`)},
		)

		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		Expect(childNames(results[0])).To(Equal([]string{"0: a", "1: b", "2: c"}))
		Expect(childResultStatuses(results[0])).To(Equal([]task.Status{task.StatusPASS, task.StatusPASS, task.StatusPASS}))
		Expect(metadataJSON(results[0])["outputs"]).To(Equal(map[string]any{
			"items": []any{map[string]any{"said": "a-0"}, map[string]any{"said": "b-1"}, map[string]any{"said": "c-2"}}, "count": float64(3)}))
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error+results[1].CELTrace)
	})

	It("runs every item when one fails, failing the step with how many failed", func() {
		results := runSteps(StepSpec{ID: "say", Kind: "echo", Foreach: "['a', 'b', 'c']",
			Config: json.RawMessage(`{"say":"{{.item}}","fail":"{{ eq .item \"b\" }}"}`)})

		Expect(results[0].Status).To(Equal(task.StatusERR))
		Expect(results[0].Error).To(And(ContainSubstring("1 of 3 item(s) failed"), ContainSubstring("told to fail: b")))
		Expect(childResultStatuses(results[0])).To(Equal([]task.Status{task.StatusPASS, task.StatusERR, task.StatusPASS}))
	})

	It("runs items one at a time by default, and up to concurrency at once", func() {
		sequential := runSteps(StepSpec{ID: "say", Kind: "echo", Foreach: "[1, 2, 3, 4]", Config: json.RawMessage(`{"say":"x","sleep":"50ms"}`)})
		Expect(sequential[0].Status).To(Equal(task.StatusPASS), sequential[0].Error)
		Expect(kind.peak.Load()).To(BeEquivalentTo(1))

		kind.peak.Store(0)
		concurrent := runSteps(StepSpec{ID: "say", Kind: "echo", Foreach: "[1, 2, 3, 4]", Concurrency: 2, Config: json.RawMessage(`{"say":"{{.item}}","sleep":"50ms"}`)})
		Expect(concurrent[0].Status).To(Equal(task.StatusPASS), concurrent[0].Error)
		Expect(kind.peak.Load()).To(BeEquivalentTo(2))
		Expect(childNames(concurrent[0])).To(Equal([]string{"0: 1", "1: 2", "2: 3", "3: 4"}))
	})

	It("loops over an earlier step's rows, templating fields of each map item", func() {
		results := runSteps(
			StepSpec{ID: "countries", Kind: "countries", Config: json.RawMessage(`{}`)},
			StepSpec{ID: "say", Kind: "echo", Foreach: "countries.rows", Config: json.RawMessage(`{"say":"{{.item.name}}"}`)},
		)
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error)
		Expect(childNames(results[1])).To(Equal([]string{`0: {"name":"kenya"}`, `1: {"name":"uganda"}`}))
	})

	It("passes an empty list with no children and a zero count", func() {
		results := runSteps(StepSpec{ID: "say", Kind: "echo", Foreach: "[]", Config: json.RawMessage(`{"say":"x"}`)})
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		Expect(results[0].Children).To(BeEmpty())
		Expect(metadataJSON(results[0])["outputs"]).To(Equal(map[string]any{"items": []any{}, "count": float64(0)}))
	})

	It("fails a foreach that is not a list", func() {
		results := runSteps(StepSpec{ID: "say", Kind: "echo", Foreach: "'abc'", Config: json.RawMessage(`{"say":"x"}`)})
		Expect(results[0].Status).To(Equal(task.StatusERR))
		Expect(results[0].Error).To(ContainSubstring("want a list"))
	})

	It("never evaluates the foreach of a step its if: skips", func() {
		results := runSteps(StepSpec{ID: "say", Kind: "echo", If: "false", Foreach: "nope.rows", Config: json.RawMessage(`{"say":"x"}`)})
		Expect(results[0].Status).To(Equal(task.StatusSKIP), results[0].Error)
	})

	It("bounds every item by the step's timeout, skipping the items it never started", func() {
		timeout := Duration(120 * time.Millisecond)
		results := runSteps(StepSpec{ID: "say", Kind: "echo", Foreach: "[1, 2, 3, 4]", Timeout: &timeout,
			Config: json.RawMessage(`{"say":"x","sleep":"100ms"}`)})
		Expect(results[0].Status).To(Equal(task.StatusFAIL))
		Expect(results[0].Error).To(ContainSubstring("timed out"))
		statuses := childResultStatuses(results[0])
		Expect(statuses).To(HaveLen(4))
		Expect(statuses[0]).To(Equal(task.StatusPASS))
		Expect(statuses[3]).To(Equal(task.StatusSKIP))
		Expect(results[0].Children[3].Results.Error).To(ContainSubstring("foreach cancelled"))
		Expect(results[0].Children[3].Results.Metadata).To(HaveKeyWithValue("iteration", 3))
	})
})
