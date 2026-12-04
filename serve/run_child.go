package serve

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
	"time"

	"github.com/flanksource/commons/logger"
)

// sessionOutput copies a child's output to the session. Once the session
// stops taking it (the client went away) the rest is read and discarded: the
// child never writes to a closed pipe, so it lives on to handle SIGTERM and
// stop its own subprocesses instead of dying of SIGPIPE.
type sessionOutput struct {
	to     io.Writer
	closed bool
}

func (o *sessionOutput) Write(p []byte) (int, error) {
	if !o.closed {
		if _, err := o.to.Write(p); err != nil {
			o.closed = true
			logger.Infof("gavel-run: child output no longer reaches the session (%v); discarding the rest", err)
		}
	}
	return len(p), nil
}

// pipeOutput returns the write end of a pipe for the child's stdout or stderr,
// copied to w until every holder of the write end has closed it; drained is
// closed then.
func pipeOutput(w io.Writer) (writeEnd *os.File, drained <-chan struct{}, err error) {
	r, writeEnd, err := os.Pipe()
	if err != nil {
		return nil, nil, fmt.Errorf("child output pipe: %w", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if _, err := io.Copy(&sessionOutput{to: w}, r); err != nil {
			logger.Infof("gavel-run: read child output: %v", err)
		}
		if err := r.Close(); err != nil {
			logger.Infof("gavel-run: close child output: %v", err)
		}
	}()
	return writeEnd, done, nil
}

// awaitDrained waits for the child's output to drain. A process outside the
// child's group that still holds the output is not waited on past grace.
func awaitDrained(grace time.Duration, drained ...<-chan struct{}) {
	deadline := time.After(grace)
	for _, done := range drained {
		select {
		case <-done:
		case <-deadline:
			logger.Infof("gavel-run: child output still open %s after the child exited; no longer waiting for it", grace)
			return
		}
	}
}

// stopChildGroup stops the process group the child leads once ctx ends:
// SIGTERM, then SIGKILL after childStopGrace if the child is still running.
// The returned func is called once the child has exited; for a stopped child
// it SIGKILLs whatever is left of the group, so no grandchild outlives the run.
func stopChildGroup(ctx context.Context, pid int) (childExited func() error) {
	exited := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		select {
		case <-exited:
			result <- nil
			return
		case <-ctx.Done():
		}
		termErr := signalChildGroup(pid, syscall.SIGTERM)
		select {
		case <-exited:
		case <-time.After(childStopGrace):
			logger.Infof("gavel-run: child %d still running %s after SIGTERM; killing its process group", pid, childStopGrace)
		}
		result <- errors.Join(termErr, signalChildGroup(pid, syscall.SIGKILL))
	}()
	return func() error {
		close(exited)
		return <-result
	}
}
