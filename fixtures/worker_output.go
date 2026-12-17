package fixtures

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Live output of a remote step: the worker batches what the step writes to
// its StepContext.Stdout/Stderr into `output` events, which the parent writes
// to the step's own Stdout/Stderr there. The step's result still carries its
// whole output: the events only feed the live view, so nothing is counted twice.

const (
	workerEventStarted = "started"
	workerEventOutput  = "output"

	outputStdout = "stdout"
	outputStderr = "stderr"

	// outputRelayInterval is how long written output waits for more before it
	// is sent; outputRelayBatch sends it at once when that much is waiting.
	outputRelayInterval = 100 * time.Millisecond
	outputRelayBatch    = 32 << 10
	// outputRelayLimit bounds what one remote step streams; past it the live
	// view stops growing, and the step's result still has it all.
	outputRelayLimit = 4 << 20
)

type stepOutputKey struct{}

// withStepOutput has every step evidence started under ctx copy what it keeps
// of its stdout and stderr to relay.
func withStepOutput(ctx context.Context, relay func(stderr bool, p []byte)) context.Context {
	return context.WithValue(ctx, stepOutputKey{}, relay)
}

func stepOutput(ctx context.Context) func(stderr bool, p []byte) {
	relay, _ := ctx.Value(stepOutputKey{}).(func(stderr bool, p []byte))
	return relay
}

// outputRelay batches one remote step's output into `output` events, in the
// order its streams were written.
type outputRelay struct {
	send    func(workerEvent) error
	step    string
	mu      sync.Mutex
	pending []workerEvent
	waiting int
	sent    int
	timer   *time.Timer
	closed  bool
	err     error
}

func newOutputRelay(send func(workerEvent) error, step string) *outputRelay {
	return &outputRelay{send: send, step: step}
}

func (o *outputRelay) write(stderr bool, p []byte) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.closed || o.sent >= outputRelayLimit {
		return
	}
	p = p[:min(len(p), outputRelayLimit-o.sent)]
	o.sent += len(p)
	stream := outputStdout
	if stderr {
		stream = outputStderr
	}
	if last := len(o.pending) - 1; last >= 0 && o.pending[last].Stream == stream {
		o.pending[last].Chunk = append(o.pending[last].Chunk, p...)
	} else {
		o.pending = append(o.pending, workerEvent{Version: workerProtocolVersion, Kind: workerEventOutput, StepID: o.step,
			Stream: stream, Chunk: append([]byte(nil), p...)})
	}
	o.waiting += len(p)
	switch {
	case o.waiting >= outputRelayBatch:
		o.flushLocked()
	case o.timer == nil:
		o.timer = time.AfterFunc(outputRelayInterval, o.flush)
	}
}

func (o *outputRelay) flush() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.flushLocked()
}

func (o *outputRelay) flushLocked() {
	if o.timer != nil {
		o.timer.Stop()
		o.timer = nil
	}
	for _, event := range o.pending {
		if err := o.send(event); err != nil && o.err == nil {
			o.err = err
		}
	}
	o.pending, o.waiting = nil, 0
}

// close sends what is still waiting and refuses later output: the worker's
// last event follows. It returns the first send that failed.
func (o *outputRelay) close() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.flushLocked()
	o.closed = true
	if o.err != nil {
		return fmt.Errorf("relay output of step %s: %w", o.step, o.err)
	}
	return nil
}
