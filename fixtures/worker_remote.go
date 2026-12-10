package fixtures

import (
	"context"
	"errors"
	"fmt"
	"os"
)

// runSeededNodes runs a remote step's node in a scope seeded from the
// parent's, streaming what it writes as `output` events. A background step it
// started stays running: the worker sends `started` with what the start
// added, waits for the parent's Stop (or for its answers to end, the parent
// gone), then tears the scope down and returns the step's verdict as its
// result.
func runSeededNodes(ctx context.Context, request workerRequest, opts RunOptions, send func(workerEvent) error, relay *workerPrompter) workerEvent {
	event := workerEvent{Version: workerProtocolVersion, Kind: "result"}
	if len(request.Nodes) != 1 || request.Nodes[0].Test == nil {
		event.setError(fmt.Errorf("a remote step request carries exactly one test node, got %d nodes", len(request.Nodes)))
		return event
	}
	scope, err := seededScope(*request.ScopeSeed, os.Environ())
	if err != nil {
		event.setError(err)
		return event
	}
	opts.Scope = scope
	output := newOutputRelay(send, remoteStepID(*request.Nodes[0].Test))
	ctx = withStepOutput(ctx, output.write)
	if opts.Traces, err = armRemoteTraces(ctx, request.Traces, opts.WorkDir); err != nil {
		event.Results = teardownResults(ctx, scope)
		event.setError(errors.Join(err, output.close()))
		return event
	}
	results, snapshot, runErr := RunNodes(WithProgressSink(ctx, request.Options.ProgressSink), request.Nodes, opts)
	event.Outputs, event.Exports = scopeChanges(scope, *request.ScopeSeed)
	event.Results, event.Snapshot = results, snapshot
	event.Traces, err = opts.Traces.exportRemote(ctx)
	if runErr = errors.Join(runErr, err); runErr == nil && holdsBackground(scope) {
		event.Kind = workerEventStarted
		output.flush()
		if runErr = send(event); runErr == nil {
			select {
			case <-relay.stopped:
			case <-ctx.Done():
			}
		}
		event = workerEvent{Version: workerProtocolVersion, Kind: "result"}
	}
	event.Results = append(event.Results, teardownResults(ctx, scope)...)
	event.setError(errors.Join(runErr, output.close()))
	return event
}

// holdsBackground reports whether a background step is running in scope.
func holdsBackground(scope *StepScope) bool {
	scope.mu.Lock()
	defer scope.mu.Unlock()
	return len(scope.background) > 0
}

// remoteStepID names a remote step in its `output` events: its id, else its
// test name.
func remoteStepID(test FixtureTest) string {
	if test.Step != nil && test.Step.ID != "" {
		return test.Step.ID
	}
	return test.Name
}
