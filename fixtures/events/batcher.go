package events

import (
	"slices"
	"time"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/records"
)

// batcher gathers events into batches by a policy. It holds no clock: each
// call is told the time.
type batcher struct {
	policy fixtures.BatchPolicy
	open   []*openBatch
}

type openBatch struct {
	group       string
	events      []records.Event
	first, last time.Time
}

// add puts event in its group's batch, returning the batch once that fills it.
func (b *batcher) add(event records.Event, now time.Time) *openBatch {
	index := slices.IndexFunc(b.open, func(open *openBatch) bool { return open.group == event.Group })
	if index < 0 {
		index = len(b.open)
		b.open = append(b.open, &openBatch{group: event.Group, first: now})
	}
	batch := b.open[index]
	batch.events, batch.last = append(batch.events, event), now
	if len(batch.events) < b.policy.MaxEvents {
		return nil
	}
	b.open = slices.Delete(b.open, index, index+1)
	return batch
}

// due removes and returns the batches whose time is up, in the order they opened.
func (b *batcher) due(now time.Time) []*openBatch {
	var due []*openBatch
	b.open = slices.DeleteFunc(b.open, func(batch *openBatch) bool {
		if b.closesAt(batch).After(now) {
			return false
		}
		due = append(due, batch)
		return true
	})
	return due
}

// next is when the next batch is due, reporting false when none is open.
func (b *batcher) next() (time.Time, bool) {
	var next time.Time
	for _, batch := range b.open {
		if at := b.closesAt(batch); next.IsZero() || at.Before(next) {
			next = at
		}
	}
	return next, len(b.open) > 0
}

func (b *batcher) closesAt(batch *openBatch) time.Time {
	var at time.Time
	if b.policy.MaxWait != nil {
		at = batch.first.Add(b.policy.MaxWait.Std())
	}
	if b.policy.Quiet != nil {
		if quiet := batch.last.Add(b.policy.Quiet.Std()); at.IsZero() || quiet.Before(at) {
			at = quiet
		}
	}
	return at
}
