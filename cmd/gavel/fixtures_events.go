package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/events"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/testrunner/ui/runs"
)

var fixturesEvents []string

// commandEventSource is the source of an event given by --event.
const commandEventSource = "cli"

// eventRunKind is the kind of a run that events started.
const eventRunKind = "events"

// fixtureRunEvents is the batch of a run given its events on the command line,
// one JSON body each; nil without any.
func fixtureRunEvents(bodies []string, now time.Time) (*fixtures.EventBatch, error) {
	if len(bodies) == 0 {
		return nil, nil
	}
	batch := &fixtures.EventBatch{ID: "cli-" + now.UTC().Format("20060102T150405.000Z"), Attempt: 1}
	for i, body := range bodies {
		if !json.Valid([]byte(body)) {
			return nil, fmt.Errorf("--event %q: want a JSON document, the event's body", body)
		}
		batch.Events = append(batch.Events, fixtures.TriggerEvent{
			ID: strconv.Itoa(i + 1), Source: commandEventSource, Time: now.UTC(), JSON: json.RawMessage(body), Content: body,
		})
	}
	return batch, nil
}

// splitEventFixtures takes the files that events start out of a UI run's own.
// Files that do not parse are left for the run to report.
func splitEventFixtures(opts *testrunner.RunOptions, detach bool) error {
	runner := *opts.FixtureRunner
	parser, err := fixtures.NewRunner(runner)
	if err != nil {
		return err
	}
	tree, err := parser.Parse()
	if err != nil {
		return nil
	}
	var others []string
	for _, file := range tree.Children {
		path, err := filepath.Abs(file.Origin.File)
		if err != nil {
			return err
		}
		if file.On == nil {
			others = append(others, path)
			continue
		}
		opts.FixtureEvents = append(opts.FixtureEvents, path)
	}
	switch {
	case len(opts.FixtureEvents) == 0:
		return nil
	case detach:
		return fmt.Errorf("%s is started by events (on:), which --ui listens for until it is stopped: it cannot be combined with --detach", opts.FixtureEvents[0])
	case opts.FixtureResume != nil:
		return fmt.Errorf("%s is started by events (on:): --from-step cannot resume it under --ui", opts.FixtureEvents[0])
	}
	runner.Paths = others
	opts.FixtureRunner, opts.FixtureFiles = &runner, others
	return nil
}

// eventRuns are the fixtures of a UI that events start. A nil one has none.
type eventRuns struct {
	server  events.Server
	history http.Handler
	// last is the batch whose run is on screen.
	last atomic.Pointer[eventRun]
	// release lets batches run once the UI's first run is done.
	release func()
}

type eventRun struct {
	file  string
	batch *fixtures.EventBatch
}

func (r *testCommandRun) openEvents() error {
	r.events = &eventRuns{release: func() {}}
	for _, file := range r.opts.FixtureEvents {
		node, err := fixtures.ParseFixtureFile(file, fixtures.ParseOptions{Includes: r.opts.FixtureRunner.Includes, BaseDir: r.opts.FixtureRunner.WorkDir, Origin: r.opts.FixtureRunner.IncludesOrigin})
		if err != nil {
			return errors.Join(err, r.events.close())
		}
		host := events.Host{SourceDir: filepath.Dir(file), Loopback: isLoopback(r.opts.Addr)}
		node.Walk(func(node *fixtures.FixtureNode) {
			if host.Connections == nil && node.Test != nil {
				host.Connections = node.Test.Connections
			}
		})
		if err := r.events.server.Add(r.opts.Context, events.Options{File: file, WorkDir: r.opts.WorkDir, Host: host, On: *node.On, Run: r.runEvents(file)}); err != nil {
			return errors.Join(err, r.events.close())
		}
	}
	return nil
}

func isLoopback(addr string) bool {
	return addr == "localhost" || net.ParseIP(addr).IsLoopback()
}

// serveEvents listens beside the UI's first run, whose batches wait for it, or
// alone when every file is started by events.
func (r *testCommandRun) serveEvents(first func() (any, error)) (any, error) {
	ctx, cancel := context.WithCancel(r.stop)
	defer cancel()
	r.stop = ctx
	if len(r.opts.FixtureRunner.Paths) == 0 {
		first = func() (any, error) {
			uiServer.MarkDone()
			r.succeeded = true
			<-ctx.Done()
			return nil, nil
		}
	} else {
		r.events.release = uiServer.LockRuns()
	}
	served := make(chan error, 1)
	go func() {
		err := r.events.server.Serve(ctx)
		cancel()
		served <- err
	}()
	value, err := first()
	r.events.initialDone()
	cancel()
	return value, errors.Join(err, <-served)
}

// runEvents runs file once for each batch, as the UI's current run.
func (r *testCommandRun) runEvents(file string) func(context.Context, *fixtures.EventBatch) events.Run {
	return func(ctx context.Context, batch *fixtures.EventBatch) events.Run {
		defer uiServer.LockRuns()()
		if err := ctx.Err(); err != nil {
			return events.Run{Err: err}
		}
		started := time.Now().UTC()
		runCtx, cancel := beginUIRun(ctx, r.opts, eventRunKind)
		defer cancel()
		r.events.last.Store(&eventRun{file: file, batch: batch})
		updates := make(chan []parsers.Test, 16)
		streamed := uiServer.StreamFrom(updates)
		opts := r.events.again(r.opts)
		opts.Context, opts.Updates, opts.RunKind = runCtx, updates, eventRunKind
		opts.FixtureRunID = uiServer.PromptOwner()
		value, err := testrunner.Run(opts)
		<-streamed
		tests, _ := value.([]parsers.Test)
		if err == nil && parsers.Tests(tests).Sum().Failed > 0 {
			err = errors.New("fixture tests failed")
		}
		if err != nil {
			uiServer.SetRunError(err)
			uiServer.MarkDone()
		}
		id, path := saveFixtureRerun(nil, finishedRun{Opts: opts, Tests: tests, Started: started, Trace: r.trace, Err: err}, testui.RerunMergeOptions{})
		uiServer.SetSavedRun(id, path)
		return events.Run{ID: id, Err: err}
	}
}

// again is opts for running the batch on screen, when an event run is.
func (e *eventRuns) again(opts testrunner.RunOptions) testrunner.RunOptions {
	if e == nil {
		return opts
	}
	last := e.last.Load()
	if last == nil {
		return opts
	}
	runner := *opts.FixtureRunner
	runner.Paths, runner.Events = []string{last.file}, last.batch
	opts.FixtureRunner, opts.FixtureFiles = &runner, runner.Paths
	return opts
}

// wrap serves the webhooks, the events API and the history of the runs they
// started over the UI; nil without events.
func (e *eventRuns) wrap(stateRoot string) func(*testui.Server) http.Handler {
	if e == nil {
		return nil
	}
	return func(server *testui.Server) http.Handler {
		e.history = runs.Handler(runs.Options{WorkDir: stateRoot, Latest: server.Handler()})
		return e.server.Handler(server.RequireToken, server.RequireToken(e.history))
	}
}

func (e *eventRuns) announce(addr string) {
	if e == nil {
		return
	}
	local, network := testui.URLs(addr, uiListener.Addr().(*net.TCPAddr).Port)
	for _, path := range e.server.Webhooks() {
		public := network
		if public != "" {
			public += path
		}
		fmt.Println(testui.Banner("Webhook", local+path, public))
	}
}

func (e *eventRuns) initialDone() {
	if e != nil {
		e.release()
	}
}

func (e *eventRuns) close() error {
	err := e.server.Close()
	if e.history != nil {
		err = errors.Join(err, runs.Close(e.history))
	}
	return err
}

func init() {
	fixturesCmd.Flags().StringArrayVar(&fixturesEvents, "event", nil, "Run a fixture that declares on: once, with this event: its body as JSON (repeatable; all of them are one batch)")
	fixturesCmd.Flags().IntVar(&fixturesUI.Port, "port", 0, "With --ui, the port to serve on, such as one webhooks are sent to (default: any free one)")
}
