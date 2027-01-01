package events

import (
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/records"
)

func TestEvents(t *testing.T) {
	servePlugin()
	RegisterFailHandler(Fail)
	RunSpecs(t, "Fixture events")
}

var _ = Describe("the batcher", func() {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	at := func(seconds int) time.Time { return start.Add(time.Duration(seconds) * time.Second) }
	seconds := func(n int) *fixtures.Duration { return new(fixtures.Duration(time.Duration(n) * time.Second)) }
	event := func(key, group string) records.Event { return records.Event{Key: key, Group: group} }
	keys := func(batches ...*openBatch) [][]string {
		var all [][]string
		for _, batch := range batches {
			var of []string
			for _, e := range batch.events {
				of = append(of, e.Key)
			}
			all = append(all, of)
		}
		return all
	}

	It("closes at maxEvents, and starts the next batch empty", func() {
		b := &batcher{policy: fixtures.BatchPolicy{MaxEvents: 2, MaxWait: seconds(60)}}
		Expect(b.add(event("1", ""), at(0))).To(BeNil())
		Expect(keys(b.add(event("2", ""), at(1)))).To(Equal([][]string{{"1", "2"}}))
		_, open := b.next()
		Expect(open).To(BeFalse())
		Expect(b.add(event("3", ""), at(2))).To(BeNil())
	})

	It("closes maxWait after its first event, however many follow", func() {
		b := &batcher{policy: fixtures.BatchPolicy{MaxEvents: 100, MaxWait: seconds(10)}}
		b.add(event("1", ""), at(0))
		b.add(event("2", ""), at(9))
		next, _ := b.next()
		Expect(next).To(Equal(at(10)))
		Expect(b.due(at(9))).To(BeEmpty())
		Expect(keys(b.due(at(10))...)).To(Equal([][]string{{"1", "2"}}))
	})

	It("closes after quiet, which each event starts again, but no later than maxWait", func() {
		b := &batcher{policy: fixtures.BatchPolicy{MaxEvents: 100, MaxWait: seconds(10), Quiet: seconds(4)}}
		b.add(event("1", ""), at(0))
		next, _ := b.next()
		Expect(next).To(Equal(at(4)))
		b.add(event("2", ""), at(3))
		next, _ = b.next()
		Expect(next).To(Equal(at(7)))
		b.add(event("3", ""), at(6))
		b.add(event("4", ""), at(9))
		next, _ = b.next()
		Expect(next).To(Equal(at(10)))
	})

	It("keeps a batch for each group", func() {
		b := &batcher{policy: fixtures.BatchPolicy{MaxEvents: 2, Quiet: seconds(5)}}
		b.add(event("a1", "a"), at(0))
		b.add(event("b1", "b"), at(1))
		Expect(keys(b.add(event("a2", "a"), at(2)))).To(Equal([][]string{{"a1", "a2"}}))
		Expect(keys(b.due(at(6))...)).To(Equal([][]string{{"b1"}}))
	})
})
