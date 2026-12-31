package fixtures

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// remoteStopGrace is how long a remote worker has, once told to stop its
// background step, to send the step's verdict before it is killed.
const remoteStopGrace = 2 * time.Minute

// workerHooks route the remote step events of one worker (`started`,
// `output`) to its remote step, and hold the relay a Stop is sent over.
type workerHooks struct {
	event func(workerEvent) error
	mu    sync.Mutex
	relay *promptRelay
}

func (h *workerHooks) attach(relay *promptRelay) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.relay = relay
}

// handle passes a remote step event on; any other kind is not its. A worker
// that is not a remote step's sends none.
func (h *workerHooks) handle(event workerEvent) error {
	if event.Kind != workerEventStarted && event.Kind != workerEventOutput {
		return nil
	}
	if h == nil || h.event == nil {
		return fmt.Errorf("fixture worker sent a %s event, which only a remote step's worker sends", event.Kind)
	}
	return h.event(event)
}

func (h *workerHooks) stop() error {
	h.mu.Lock()
	relay := h.relay
	h.mu.Unlock()
	if relay == nil {
		return fmt.Errorf("the remote worker has no answer channel to send stop on")
	}
	return relay.stopWorker()
}

// remoteSession is one remote step's worker, run in the background: it ended
// (done, with result and err) or holds a background step running
// (startedEvent), which Stop ends.
type remoteSession struct {
	hooks        *workerHooks
	started      chan workerEvent
	startedEvent *workerEvent
	done         chan struct{}
	result       *workerEvent
	err          error
	cancel       context.CancelFunc
}

// startSession runs request in the runner's worker and returns once the
// worker exited or started a background step. Until then ctx ending kills the
// worker; after, only its stop, the fixture's teardown, does — and teardown
// always runs, so nothing outlives the fixture on the runner.
func (r *remoteStep) startSession(ctx context.Context, request workerRequest) (*remoteSession, error) {
	carrier, input, err := r.carrier(ctx, request)
	if err != nil {
		return nil, err
	}
	workerCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	detach := context.AfterFunc(ctx, cancel)
	context.AfterFunc(r.step.Scope.Context(), cancel)
	s := &remoteSession{hooks: carrier.workerHooks, started: make(chan workerEvent, 1), done: make(chan struct{}), cancel: cancel}
	carrier.workerHooks.event = func(event workerEvent) error { return r.onEvent(s, event) }
	go func() {
		defer close(s.done)
		s.result, s.err = carrier.runWorker(workerCtx, input, &runnerWorker{runner: r.runner})
	}()
	select {
	case event := <-s.started:
		s.startedEvent = &event
	case <-s.done:
		select {
		case event := <-s.started:
			s.startedEvent = &event
		default:
			cancel()
		}
	}
	detach()
	return s, nil
}

func (r *remoteStep) onEvent(s *remoteSession, event workerEvent) error {
	if event.Kind == workerEventOutput {
		return r.relayOutput(event)
	}
	select {
	case s.started <- event:
		return nil
	default:
		return fmt.Errorf("the remote worker sent a second started event for step %s", stepLabel(r.step))
	}
}

// relayOutput writes an `output` event's chunk to the step's own stream,
// which shows it on the step's live view and task.
func (r *remoteStep) relayOutput(event workerEvent) error {
	if want := remoteStepID(r.step.Test); event.StepID != want {
		return fmt.Errorf("the remote worker sent output of step %q to step %q", event.StepID, want)
	}
	switch event.Stream {
	case outputStdout:
		_, err := r.step.Stdout().Write(event.Chunk)
		return err
	case outputStderr:
		_, err := r.step.Stderr().Write(event.Chunk)
		return err
	}
	return fmt.Errorf("the remote worker sent output on unknown stream %q", event.Stream)
}

// stop sends the worker Stop and waits for its verdict; a worker that does
// not send it within remoteStopGrace, or once ctx ends, is killed.
func (s *remoteSession) stop(ctx context.Context) (*workerEvent, error) {
	select {
	case <-s.done:
		return s.result, errors.Join(fmt.Errorf("the remote worker exited before teardown stopped its background step"), s.err)
	default:
	}
	if err := s.hooks.stop(); err != nil {
		s.cancel()
		<-s.done
		return s.result, errors.Join(fmt.Errorf("stop the remote background step: %w", err), s.err)
	}
	grace := time.NewTimer(remoteStopGrace)
	defer grace.Stop()
	select {
	case <-s.done:
		return s.result, s.err
	case <-grace.C:
		s.cancel()
		<-s.done
		return nil, errors.Join(fmt.Errorf("the remote worker did not stop its background step within %s and was killed", remoteStopGrace), s.err)
	case <-ctx.Done():
		s.cancel()
		<-s.done
		return nil, errors.Join(fmt.Errorf("stop the remote background step: %w", context.Cause(ctx)), s.err)
	}
}

// holdBackground lands the start of a remote background step and registers
// its stop at teardown, as startBackground does a local one's.
func (r *remoteStep) holdBackground(ctx context.Context, s *remoteSession, cleanup func(context.Context) error) (FixtureResult, error) {
	r.step.ReportPhase("Background ready")
	handle := remoteBackground{remote: r, session: s, cleanup: cleanup}
	result, err := r.landTraced(ctx, *s.startedEvent)
	if err != nil {
		if verdict := handle.Stop(context.WithoutCancel(ctx)); verdict.Error != "" {
			err = errors.Join(err, fmt.Errorf("stopping it: %s", verdict.Error))
		}
		return FixtureResult{}, err
	}
	if stopped := r.step.Scope.AddBackground(stepLabel(r.step), stampedBackground{handle: handle, spec: r.step.Spec}); stopped != nil {
		return result.Failf("background step %s started after fixture teardown: %s", stepLabel(r.step), stopped.Error), nil
	}
	return result, nil
}

// landTraced lands a step's start or run and imports its traces.
func (r *remoteStep) landTraced(ctx context.Context, event workerEvent) (FixtureResult, error) {
	result, err := r.land(event)
	if err != nil {
		return FixtureResult{}, err
	}
	if err := r.step.Opts.Traces.adoptRemote(ctx, event.Traces); err != nil {
		result = result.Errorf(err, "import remote traces")
	}
	return result, nil
}

// landStopped lands a stopped background step's verdict: the worker's
// teardown, its first result the step's and the rest folded into it.
func (r *remoteStep) landStopped(event workerEvent) (FixtureResult, error) {
	event, err := rebaseRemotePaths(event, r.runner.SourceDir(), r.localRoot)
	if err != nil {
		return FixtureResult{}, err
	}
	if len(event.Results) == 0 {
		return FixtureResult{}, errors.Join(fmt.Errorf("the remote worker returned no verdict for background step %s", stepLabel(r.step)), event.err())
	}
	result := normalizeResult(foldTeardown(event.Results[0], event.Results[1:]), r.step)
	result.Test = r.step.Test
	return result, nil
}

// remoteBackground is a background step running in a remote worker: Stop
// sends the worker Stop, then syncs the runner's down paths back and lands
// the verdict the worker's teardown reached.
type remoteBackground struct {
	remote  *remoteStep
	session *remoteSession
	cleanup func(context.Context) error
}

func (b remoteBackground) Stop(ctx context.Context) (result FixtureResult) {
	defer func() {
		e := b.remote.step.evidence
		report := e.remote.stamp(&result)
		if stream, ok := e.live.(*outputStream); ok {
			stream.updateBackground(report)
		}
	}()
	b.remote.step.ReportPhase("Stopping background worker")
	event, err := b.session.stop(ctx)
	err = errors.Join(err, b.cleanup(context.WithoutCancel(ctx)))
	result, err = b.remote.finish(ctx, event, err, b.remote.landStopped)
	if err != nil {
		return stepError(b.remote.step, fmt.Errorf("runsOn: %s: %w", b.remote.runner.Name(), err))
	}
	return result
}

// runningSteps are the names of the typed steps tree is running or waiting on.
func runningSteps(node *ExecutionNode, names []string) []string {
	if node == nil {
		return names
	}
	if node.Step != nil && (node.State == ExecutionRunning || node.State == ExecutionWaiting) {
		names = append(names, node.Name)
	}
	for _, child := range node.Children {
		names = runningSteps(child, names)
	}
	return names
}
