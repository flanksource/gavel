package client

import (
	"bytes"
	"encoding/json"
	"slices"
	"sort"
	"sync"
)

const (
	// logLimit caps what each output stream of a job over SSH keeps in memory, for a Follow that starts late or
	// starts again.
	logLimit = 16 << 20
	// eventCost is what a line costs besides its text.
	eventCost = 64
	// maxLine bounds a line, which is held in memory until it ends. The API has the same limit.
	maxLine = 64 << 20
	// batchEvents is how many events are read at once.
	batchEvents = 256
)

// logged is an event that is kept, or the count of those that were dropped in its place.
type logged struct {
	Event
	dropped Truncated
}

// jobLog has the events of a job over SSH. Like the API's, it drops the oldest lines of a stream over its limit, but
// neither the newest one nor any state.
type jobLog struct {
	limit int

	mu     sync.Mutex
	events []logged
	used   map[string]int
	// more closes when there are more events, and is then replaced.
	more  chan struct{}
	ended bool
	// err is why there will be no EventDone.
	err error
}

func newJobLog(limit int) *jobLog {
	return &jobLog{limit: limit, used: map[string]int{}, more: make(chan struct{})}
}

func (l *jobLog) append(name string, data []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	last := int64(0)
	if n := len(l.events); n > 0 {
		last = l.events[n-1].Sequence
	}
	l.events = append(l.events, logged{Event: Event{Sequence: last + 1, Name: name, Data: data}})
	if name == EventStdout || name == EventStderr {
		if l.used[name] += len(data) + eventCost; l.used[name] > l.limit {
			l.trim(name)
		}
	}
	l.wake()
}

func (l *jobLog) wake() {
	close(l.more)
	l.more = make(chan struct{})
}

// end follows the last event, or replaces it with an error.
func (l *jobLog) end(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.ended, l.err = true, err
	l.wake()
}

// trim drops the oldest lines of a stream down to three quarters of the limit, so that it is rarely needed again.
func (l *jobLog) trim(name string) {
	excess := l.used[name] - l.limit*3/4
	newest := len(l.events) - 1
	kept := l.events[:0]
	for i, e := range l.events {
		if cost := len(e.Data) + eventCost; e.Name == name && excess > 0 && i < newest {
			excess -= cost
			l.used[name] -= cost
			e = logged{Event: Event{Sequence: e.Sequence, Name: EventTruncated}, dropped: Truncated{Events: 1, Bytes: int64(len(e.Data))}}
		}
		if n := len(kept); e.Name == EventTruncated && n > 0 && kept[n-1].Name == EventTruncated {
			gap := &kept[n-1]
			gap.Sequence = e.Sequence
			gap.dropped.Events += e.dropped.Events
			gap.dropped.Bytes += e.dropped.Bytes
			continue
		}
		kept = append(kept, e)
	}
	clear(l.events[len(kept):])
	l.events = kept
}

// after returns the next events after a sequence number. Without any, more tells when there could be, unless the log
// has ended.
func (l *jobLog) after(sequence int64) (events []Event, more <-chan struct{}, ended bool, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	first := sort.Search(len(l.events), func(i int) bool { return l.events[i].Sequence > sequence })
	for _, e := range l.events[first:min(len(l.events), first+batchEvents)] {
		if e.Name == EventTruncated {
			if e.Data, err = json.Marshal(e.dropped); err != nil {
				return nil, nil, true, err
			}
		}
		events = append(events, e.Event)
	}
	if len(events) > 0 {
		return events, l.more, false, nil
	}
	return nil, l.more, l.ended, l.err
}

// lineWriter turns a stream into whole lines, without their line feeds.
type lineWriter struct {
	partial []byte
	emit    func(line []byte)
}

func (w *lineWriter) Write(p []byte) (int, error) {
	rest := p
	for {
		line, after, found := bytes.Cut(rest, []byte("\n"))
		if len(w.partial)+len(line) > maxLine {
			return 0, ErrLineTooLong
		}
		if !found {
			w.partial = append(w.partial, rest...)
			return len(p), nil
		}
		w.emit(slices.Concat(w.partial, line))
		w.partial, rest = nil, after
	}
}

// flush emits a last line that has no line feed.
func (w *lineWriter) flush() {
	if len(w.partial) > 0 {
		w.emit(w.partial)
		w.partial = nil
	}
}
