package fixtures

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/captainconfig"
	"github.com/flanksource/clicky/prompt"
	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/fixtures/internal/prmutation"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/slots"
	"github.com/google/uuid"
)

const WorkerCommand = "__fixture-worker"
const WorkerMutationsFlag = "--allow-pr-mutations"

type workerSpec struct {
	Layers       []api.SpecLayer
	Saved        *captainconfig.AIDefaults
	RequireModel bool
}

type workerRequest struct {
	StreamOutput bool `json:",omitempty"`
	SlotLimits   slots.Limits
	Options      RunnerOptions
	Spec         *workerSpec
	Nodes        []*FixtureNode
	NodeOptions  *RunOptions
	// Prompts reports that the parent has a Prompter: the worker's form steps
	// relay their prompts to it. NodeParams and NodePrefill are
	// NodeOptions.Params and Prefill, which RunOptions does not serialize.
	Prompts     bool
	NodeParams  map[string]any
	NodePrefill FormPrefill
	// PageExports reports that the parent has a PageExporter: the worker's
	// runtime-mode facet steps relay their exports to it.
	PageExports bool
	// ScopeSeed is the parent's fixture scope a remote step runs in: the
	// worker runs the nodes in a scope holding it and returns what they added.
	ScopeSeed *ScopeSeed
	// Connections is RunOptions.SentConnections, which it does not serialize.
	Connections []map[string]string `json:",omitempty"`
	// Traces are the test-scope traces the parent armed for a remote step:
	// the worker arms them on its own trace host and returns their rows.
	Traces *remoteTraceRequest
	// Deadline is the parent run's deadline: the worker's own context ends
	// then, so a step it cuts short reports the run timed out rather than
	// that the worker was stopped. Only a local worker gets one: a remote gavel
	// may be older and refuses a field it does not know.
	Deadline *time.Time `json:",omitempty"`
}

// workerProtocolVersion is the version every worker event and answer carries;
// either side refuses any other.
const workerProtocolVersion = 3

// WorkerIO are the descriptors of the worker protocol: the request on Input,
// events on Output, and the parent's prompt answers on Answers — or, with
// Stdio, on Input after the request.
type WorkerIO struct {
	AllowPRMutations bool
	Input            io.Reader
	Output           io.Writer
	Answers          io.Reader
	Stdio            bool
	// Runners resolves the runsOn runners of the steps this worker runs, which
	// RunOptions.Runners cannot carry across the process boundary: set for a
	// local isolated worker, nil for one on a runner (its steps run there).
	Runners runnerapi.Resolver
}

// WorkerProcessIO is the worker protocol of a process started as
// WorkerCommand: the request on stdin, events on fd 3, answers on fd 4.
func WorkerProcessIO() (WorkerIO, error) {
	output := os.NewFile(3, "fixture-worker-protocol")
	answers := os.NewFile(4, "fixture-worker-answers")
	if output == nil || answers == nil {
		return WorkerIO{}, fmt.Errorf("fixture worker protocol descriptors 3 and 4 are missing")
	}
	return WorkerIO{Input: os.Stdin, Output: output, Answers: answers}, nil
}

type workerEvent struct {
	Version       int                `json:"version"`
	Kind          string             `json:"kind"`
	Snapshot      *ExecutionSnapshot `json:"snapshot,omitempty"`
	Tree          *FixtureNode       `json:"tree,omitempty"`
	Benchmark     *BenchmarkReport   `json:"benchmark,omitempty"`
	BenchmarkPath string             `json:"benchmark_path,omitempty"`
	Results       []FixtureResult    `json:"results,omitempty"`
	PromptID      string             `json:"prompt_id,omitempty"`
	Prompt        *prompt.Prompt     `json:"prompt,omitempty"`
	LookupID      string             `json:"lookup_id,omitempty"`
	LookupResult  json.RawMessage    `json:"lookup_result,omitempty"`
	PageExportID  string             `json:"page_export_id,omitempty"`
	PageExport    *PageExportRequest `json:"page_export,omitempty"`
	Error         string             `json:"error,omitempty"`
	// ErrorCode carries the identity of a sentinel error across the process
	// boundary, which Error's text alone loses.
	ErrorCode string `json:"error_code,omitempty"`
	// Outputs and Exports are what a seeded run (ScopeSeed) added to its
	// scope: the outputs of its steps by id, and the variables they exported.
	Outputs map[string]map[string]any `json:"outputs,omitempty"`
	Exports map[string]ExportRecord   `json:"exports,omitempty"`
	// StepID, Stream and Chunk are an `output` event: what the remote step
	// wrote to its stdout or stderr since the last one.
	StepID string `json:"step_id,omitempty"`
	Stream string `json:"stream,omitempty"`
	Chunk  []byte `json:"chunk,omitempty"`
	// Traces are the windows and rows of the traces a seeded run armed.
	Traces *remoteTraceHarvest `json:"traces,omitempty"`
	// AI is what the calls to models of the worker used in all so far. An older worker does not tell.
	AI []client.AIUsage `json:"ai,omitempty"`
}

const (
	workerErrorNoFixtures  = "no_fixtures"
	workerErrorNeedsEvents = "needs_events"
)

func (e *workerEvent) setError(err error) {
	if err == nil {
		return
	}
	e.Error = err.Error()
	switch {
	case errors.Is(err, ErrNoFixtures):
		e.ErrorCode = workerErrorNoFixtures
	case errors.Is(err, ErrNeedsEvents):
		e.ErrorCode = workerErrorNeedsEvents
	}
}

func (e *workerEvent) err() error {
	switch {
	case e.ErrorCode == workerErrorNoFixtures:
		return ErrNoFixtures
	case e.ErrorCode == workerErrorNeedsEvents:
		return fmt.Errorf("%s%w", strings.TrimSuffix(e.Error, ErrNeedsEvents.Error()), ErrNeedsEvents)
	case e.Error != "":
		return errors.New(e.Error)
	}
	return nil
}

// readWorkerRequest decodes the request, the first JSON value on input. With
// stdio the parent's answers follow it on input, returned as rest; otherwise
// the request must be all of input.
func readWorkerRequest(input io.Reader, stdio bool) (request workerRequest, rest io.Reader, err error) {
	decoder := json.NewDecoder(input)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return request, nil, fmt.Errorf("fixture worker input: %w", err)
	}
	if stdio {
		return request, io.MultiReader(decoder.Buffered(), input), nil
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return request, nil, fmt.Errorf("fixture worker input must contain exactly one request")
	}
	return request, nil, nil
}

func RunWorker(wio WorkerIO) error {
	request, rest, err := readWorkerRequest(wio.Input, wio.Stdio)
	if err != nil {
		return err
	}
	if wio.Stdio {
		wio.Answers = rest
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if !wio.Stdio && wio.AllowPRMutations {
		ctx = prmutation.Authorize(ctx)
	}
	if request.Deadline != nil {
		var cancelDeadline context.CancelFunc
		ctx, cancelDeadline = context.WithDeadline(ctx, *request.Deadline)
		defer cancelDeadline()
	}
	meter := &aiuse.Meter{}
	ctx = aiuse.With(ctx, meter)
	request.Options.Context = ctx
	request.Options.Runners = wio.Runners
	if request.NodeOptions != nil {
		request.NodeOptions.Runners = wio.Runners
	}
	request.Options.worker = true
	request.Options.ProcessRuntime.Slots = request.SlotLimits
	request.Options.ProcessRuntime.CPU = nil
	request.Options.ProcessRuntime.Mem = nil
	if !request.SlotLimits.Enabled() {
		request.Options.ProcessRuntime.Timeout = nil
	}
	zeroNice := 0
	request.Options.ProcessRuntime.Nice = &zeroNice
	if request.Spec != nil {
		request.Options.ResolveSpec = func(context.Context) (api.ResolveSpecOptions, error) {
			return api.ResolveSpecOptions{Layers: request.Spec.Layers, Saved: request.Spec.Saved, RequireModel: request.Spec.RequireModel}, nil
		}
	}
	var lock sync.Mutex
	encoder := json.NewEncoder(wio.Output)
	send := func(event workerEvent) error {
		event.AI = meter.Usage()
		lock.Lock()
		defer lock.Unlock()
		return encoder.Encode(event)
	}
	request.Options.ProgressSink = func(_ context.Context, snapshot ExecutionSnapshot) error {
		return send(workerEvent{Version: workerProtocolVersion, Kind: "progress", Snapshot: &snapshot})
	}
	// The result is the last event: no lookup result may follow it.
	relay, err := startWorkerRelay(ctx, &request, send, wio.Answers)
	if err != nil {
		return err
	}
	if request.NodeOptions != nil {
		event := runWorkerNodes(ctx, request, send, relay)
		relay.stopLookups()
		return send(event)
	}
	runner, err := NewRunner(request.Options)
	if err != nil {
		return err
	}
	if request.StreamOutput {
		runner.output = newOutputRelay(send, "")
	}
	tree, runErr := runner.Run()
	relay.stopLookups()
	event := workerEvent{Version: workerProtocolVersion, Kind: "result", Tree: tree, Benchmark: runner.BenchmarkReport()}
	if event.Benchmark != nil {
		event.BenchmarkPath = event.Benchmark.Path
	}
	if runner.progress != nil {
		snapshot := runner.ExecutionSnapshot()
		event.Snapshot = &snapshot
	}
	event.setError(runErr)
	return send(event)
}

// startWorkerRelay installs the relays to the parent's Prompter and
// PageExporter the request reports. A seeded (remote step) request always
// reads the parent's answers: its Stop ends a background step. Nil when the
// request reads no answers; a nil relay's stopLookups does nothing.
func startWorkerRelay(ctx context.Context, request *workerRequest, send func(workerEvent) error, answers io.Reader) (*workerPrompter, error) {
	if !request.Prompts && !request.PageExports && request.ScopeSeed == nil {
		return nil, nil
	}
	relay, err := startWorkerPrompter(ctx, send, answers)
	if err != nil {
		return nil, err
	}
	if request.Prompts {
		request.Options.Prompter = relay
	}
	if request.PageExports {
		request.Options.PageExporter = relay.pageExporter()
	}
	return relay, nil
}

// runWorkerNodes runs a RunNodes request with the worker's runtime, spec,
// prompt and page export relays over the node options the parent sent.
func runWorkerNodes(ctx context.Context, request workerRequest, send func(workerEvent) error, relay *workerPrompter) workerEvent {
	// The origin already crosses the wire. Keep the strict StepSpec protocol
	// unchanged and recover positions before RunNodes creates its tracker.
	for _, root := range request.Nodes {
		if root != nil {
			root.Walk(restoreStepPosition)
		}
	}
	opts := *request.NodeOptions
	opts.ProcessRuntime = request.Options.ProcessRuntime
	opts.Context = ctx
	opts.ResolveSpec = request.Options.ResolveSpec
	opts.Prompter = request.Options.Prompter
	opts.PageExporter = request.Options.PageExporter
	opts.Params = request.NodeParams
	opts.Prefill = request.NodePrefill
	opts.SentConnections = request.Connections
	if request.ScopeSeed == nil {
		results, snapshot, runErr := RunNodes(WithProgressSink(ctx, request.Options.ProgressSink), request.Nodes, opts)
		event := workerEvent{Version: workerProtocolVersion, Kind: "result", Results: results, Snapshot: snapshot}
		event.setError(runErr)
		return event
	}
	return runSeededNodes(ctx, request, opts, send, relay)
}

func (r *Runner) runIsolated() (*FixtureNode, error) {
	stream := r.options.Stdout != nil || r.options.Stderr != nil
	if stream {
		r.workerHooks = &workerHooks{event: r.writeOutput}
	}
	result, err := r.runWorkerRequest(workerRequest{Options: r.options, StreamOutput: stream})
	if result == nil {
		return nil, err
	}
	r.tree, r.benchmark = result.Tree, result.Benchmark
	if r.benchmark != nil {
		r.benchmark.Path = result.BenchmarkPath
	}
	if r.tree != nil {
		restoreWorkerTree(r.tree, nil, r.options.Display)
	}
	return r.tree, err
}

func (r *Runner) runWorkerRequest(request workerRequest) (*workerEvent, error) {
	ctx := r.options.Context
	if ctx == nil {
		ctx = context.Background()
	}
	if deadline, ok := ctx.Deadline(); ok {
		request.Deadline = &deadline
	}
	input, err := r.workerInput(ctx, request)
	if err != nil {
		return nil, err
	}
	if r.options.ExecutablePath == "" {
		return nil, fmt.Errorf("fixture isolation requires a worker-capable executable")
	}
	return r.runWorker(ctx, input, &processWorker{options: r.options, slots: request.SlotLimits})
}

// runWorker runs one worker over transport: it relays the worker's prompts
// and page exports to the run's host, forwards its progress, and returns its
// result event once it exited.
func (r *Runner) runWorker(ctx context.Context, input []byte, transport workerTransport) (*workerEvent, error) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("fixture worker protocol pipe: %w", err)
	}
	defer reader.Close()
	answerWriter, err := transport.openAnswers()
	if err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("fixture worker answer pipe: %w", err)
	}
	// The result is the worker's last event: once it arrived nothing is
	// answered, and a transport that waits for its input to end may return.
	var closeAnswers sync.Once
	finish := func() { closeAnswers.Do(func() { _ = answerWriter.Close() }) }
	done := make(chan error, 1)
	var result *workerEvent
	relay := newPromptRelay(ctx, answerWriter, relayHost{Prompter: r.options.Prompter, PageExporter: r.options.PageExporter})
	if r.workerHooks != nil {
		r.workerHooks.attach(relay)
	}
	source := "fixture worker " + uuid.NewString()
	used := func(totals []client.AIUsage) { aiuse.From(ctx).Report(source, totals) }
	go func() {
		done <- r.readWorkerEvents(ctx, reader, &result, workerEvents{kill: transport.kill, finish: finish, used: used}, relay)
	}()
	runErr := transport.run(ctx, workerWire{input: input, events: writer})
	finish()
	closeErr := writer.Close()
	protocolErr := <-done
	relayErr := relay.close()
	if runErr != nil || protocolErr != nil || closeErr != nil || relayErr != nil {
		return result, fmt.Errorf("fixture worker: %w", errors.Join(runErr, protocolErr, closeErr, relayErr))
	}
	if result == nil {
		return nil, fmt.Errorf("fixture worker exited without a result")
	}
	return result, result.err()
}

// workerInput encodes the request with what the worker cannot resolve itself:
// the resolved spec, the slot limits and whether a prompter and a page
// exporter answer it.
func (r *Runner) workerInput(ctx context.Context, request workerRequest) ([]byte, error) {
	if r.options.Spec == nil && r.options.ResolveSpec != nil {
		spec, err := r.options.ResolveSpec(ctx)
		if err != nil {
			return nil, fmt.Errorf("fixture worker spec: %w", err)
		}
		if spec.Normalize != nil {
			return nil, fmt.Errorf("fixture worker cannot serialize a spec normalization callback")
		}
		request.Spec = &workerSpec{Layers: spec.Layers, Saved: spec.Saved, RequireModel: spec.RequireModel}
	}
	request.SlotLimits = r.options.ProcessRuntime.Slots
	request.Prompts = r.options.Prompter != nil
	request.PageExports = r.options.PageExporter != nil
	input, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("fixture worker options: %w", err)
	}
	return input, nil
}

// workerEvents is what the event loop calls on its worker: kill when its
// stream is malformed or a relay fails, finish once its result arrived, and used
// with what its calls to models used in all so far.
type workerEvents struct {
	kill   func() error
	finish func()
	used   func([]client.AIUsage)
}

func (r *Runner) readWorkerEvents(ctx context.Context, reader io.Reader, result **workerEvent, worker workerEvents, relay *promptRelay) error {
	decoder := json.NewDecoder(reader)
	for {
		var event workerEvent
		if err := decoder.Decode(&event); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			_ = worker.kill()
			return fmt.Errorf("malformed fixture worker response: %w", err)
		}
		if event.Version != workerProtocolVersion || !slices.Contains(workerEventKinds, event.Kind) || *result != nil {
			_ = worker.kill()
			return fmt.Errorf("invalid fixture worker event version %d kind %q (want version %d)", event.Version, event.Kind, workerProtocolVersion)
		}
		if err := relay.handle(event); err != nil {
			_ = worker.kill()
			return err
		}
		if err := r.workerHooks.handle(event); err != nil {
			_ = worker.kill()
			return err
		}
		if len(event.AI) > 0 {
			worker.used(event.AI)
		}
		if event.Snapshot != nil {
			r.resultMu.Lock()
			r.workerSnapshot = event.Snapshot
			r.resultMu.Unlock()
			if r.options.ProgressSink != nil {
				if err := r.options.ProgressSink(ctx, *event.Snapshot); err != nil {
					_ = worker.kill()
					return err
				}
			}
		}
		if event.Kind == "result" {
			*result = &event
			worker.finish()
		}
	}
}

func restoreStepPosition(node *FixtureNode) {
	if node.Test == nil || node.Origin == nil || node.Origin.Kind != "step" {
		return
	}
	if spec := node.Test.Step; spec != nil && spec.ID == "" && spec.Name == "" {
		spec.position = node.Origin.RowIndex
	}
}

func restoreWorkerTree(node, parent *FixtureNode, display *DisplayOptions) {
	node.Parent = parent
	restoreStepPosition(node)
	if node.Results != nil {
		if node.Test != nil {
			node.Results.Test = *node.Test
		}
		node.Results.Display = display
	}
	for _, child := range node.Children {
		restoreWorkerTree(child, node, display)
	}
}
