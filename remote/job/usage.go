package job

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/flanksource/commons/logger"

	"github.com/flanksource/gavel/builder/client"
)

// eventWriter sends a job's events, one at a time.
type eventWriter struct {
	mu sync.Mutex
	to *json.Encoder
}

func newEventWriter(to io.Writer) *eventWriter { return &eventWriter{to: json.NewEncoder(to)} }

func (w *eventWriter) Encode(event Event) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.to.Encode(event)
}

// usageRelay sends what a child writes to its usage pipe, a line of totals after
// each change (WriteUsage), as events. A nil one is of a job that did not ask.
type usageRelay struct {
	read, write *os.File
	done        chan struct{}
}

func newUsageRelay(j Job) (*usageRelay, error) {
	if !j.ReportUsage {
		return nil, nil
	}
	read, write, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("usage pipe: %w", err)
	}
	return &usageRelay{read: read, write: write, done: make(chan struct{})}, nil
}

// files are the child's end of the pipe, for CommandSpec.ExtraFiles.
func (r *usageRelay) files() []*os.File {
	if r == nil {
		return nil
	}
	return []*os.File{r.write}
}

func (r *usageRelay) start(events *eventWriter) {
	if r == nil {
		return
	}
	go func() {
		defer close(r.done)
		defer r.read.Close()
		totals := json.NewDecoder(r.read)
		for {
			var ai []client.AIUsage
			if err := totals.Decode(&ai); errors.Is(err, io.EOF) {
				return
			} else if err != nil {
				logger.Errorf("gavel job: read what the run's models used: %v", err)
				_, _ = io.Copy(io.Discard, r.read) // the child must not block on it
				return
			}
			if err := events.Encode(Event{Event: EventUsage, AI: ai}); err != nil {
				logger.Infof("gavel job: send usage event: %v", err)
			}
		}
	}()
}

// wait returns once all of it was sent: the child closes the pipe before it writes its result, and ends otherwise.
func (r *usageRelay) wait() {
	if r != nil {
		<-r.done
	}
}

// WriteUsage writes the totals to a usage pipe.
func WriteUsage(to io.Writer, totals []client.AIUsage) error {
	return json.NewEncoder(to).Encode(totals)
}
