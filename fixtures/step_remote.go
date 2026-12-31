package fixtures

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/api"

	"github.com/flanksource/gavel/connectionuse/prepare"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/remote/runnerapi"
)

// RunsOnReport is Metadata["runsOn"] on a step that ran on a remote runner:
// the runner and the sync strategy that carried the workspace to it.
type RunsOnReport struct {
	Runner string `json:"runner"`
	Syncer string `json:"syncer"`
	// Running are the steps the runner's worker is running, on the live view
	// only.
	Running   []string      `json:"running,omitempty"`
	Phase     string        `json:"phase,omitempty"`
	StartedAt *time.Time    `json:"startedAt,omitempty"`
	Phases    []RemotePhase `json:"phases,omitempty"`
}

type RemotePhase struct {
	Name       string `json:"name"`
	DurationMs int64  `json:"durationMs"`
}

// remoteStep is one step dispatched to its runsOn runner: the workspace under
// localRoot syncs up to the runner's SourceDir, the runner's gavel worker runs
// the step's node in a scope seeded from this one, and its outputs, exports
// and down paths come back.
type remoteStep struct {
	step              *StepContext
	kind              Kind
	runner            runnerapi.Runner
	localRoot         string
	syncUp            []string
	syncDown          []string
	syncPrivate       string
	copiedCredentials bool
	foreachStarted    bool
	// granted are the connections resolved here for the step's processes.
	granted []prepare.Grant
}

// placeStep decides where the step runs from its effective runsOn: it returns
// the remote runner to dispatch it to, or "" to run it here. A HostKind step
// runs here even on a remote runsOn, with that runner resolved onto its
// StepContext (Runner).
func placeStep(ctx context.Context, kind Kind, step *StepContext) (string, error) {
	runsOn := step.Test.EffectiveRunsOn()
	_, hostKind := kind.(HostKind)
	if step.Spec.Sync != nil && (hostKind || !runnerapi.IsRemote(runsOn)) {
		return "", fmt.Errorf("sync requires a step that executes on a remote runner")
	}
	if !runnerapi.IsRemote(runsOn) {
		return "", nil
	}
	if _, ok := kind.(HostOnlyKind); ok {
		return "", fmt.Errorf("runsOn: %s: kind %q only runs on this host; set runsOn: local on the step", runsOn, kind.Name())
	}
	if err := validateRunsOn(runsOn, step.Opts.Runners); err != nil {
		return "", err
	}
	if !hostKind {
		return runsOn, nil
	}
	runner, err := step.Opts.Runners.Resolve(ctx, runsOn)
	if err != nil {
		return "", fmt.Errorf("runsOn: %s: %w", runsOn, err)
	}
	step.runner = runner
	return "", nil
}

// runRemoteStep runs the step on its runsOn runner. Its retry, wait and cel:
// run in the worker, since the whole node is sent; its config renders there
// too, against the seeded scope, so `{{.fixture.dir}}` and `{{.tmp}}` are the
// runner's paths rather than the host's.
func runRemoteStep(ctx context.Context, kind Kind, step *StepContext, runsOn string) (result FixtureResult) {
	step.startEvidence(ctx)
	ctx = runnerapi.WithToolOutput(ctx, step.evidence.toolOutput)
	step.evidence.remote = &RunsOnReport{Runner: runsOn}
	defer func() { step.evidence.remote.stamp(&result) }()
	step.ReportPhase("Resolving runner")
	remote, err := newRemoteStep(ctx, kind, step, runsOn)
	if err != nil {
		return stepError(step, err)
	}
	step.evidence.remote.Syncer = remote.runner.Syncer()
	result, err = remote.run(ctx)
	if err != nil {
		return stepError(step, fmt.Errorf("runsOn: %s: %w", runsOn, err))
	}
	result.ResolvedSource = step.resolveSource(ctx)
	remote.stampGranted(&result)
	return result
}

func newRemoteStep(ctx context.Context, kind Kind, step *StepContext, runsOn string) (*remoteStep, error) {
	root := step.Opts.Setup.Dir(step.Opts.WorkDir)
	if root == "" {
		return nil, fmt.Errorf("runsOn: %s: the run has no work dir to sync to the runner", runsOn)
	}
	localRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("runsOn: %s: resolve %s: %w", runsOn, root, err)
	}
	if scoped, ok := step.Opts.Runners.(interface {
		WorkspaceRoot(context.Context, string, string) (string, error)
	}); ok {
		localRoot, err = scoped.WorkspaceRoot(ctx, runsOn, localRoot)
		if err != nil {
			return nil, err
		}
	}
	remote := &remoteStep{step: step, kind: kind, localRoot: localRoot}
	if spec := step.Spec.Sync; spec != nil {
		if remote.folderMode() {
			if err := remote.selectFolder(spec.Folder); err != nil {
				return nil, err
			}
		}
		if remote.syncUp, err = remote.syncPaths("up", spec.Up); err != nil {
			return nil, err
		}
		if remote.syncDown, err = remote.syncPaths("down", spec.Down); err != nil {
			return nil, err
		}
		if spec.Private != "" {
			if remote.syncPrivate, err = remote.privateSyncPath(spec.Private); err != nil {
				return nil, err
			}
		}
	}
	if scoped, ok := step.Opts.Runners.(interface {
		ResolveAt(context.Context, string, runnerapi.WorkspaceInput) (runnerapi.Runner, error)
	}); ok {
		remote.runner, err = scoped.ResolveAt(ctx, runsOn, runnerapi.WorkspaceInput{Root: localRoot, Private: remote.syncPrivate, Up: remote.syncUp, Down: remote.syncDown})
	} else {
		remote.runner, err = step.Opts.Runners.Resolve(ctx, runsOn)
	}
	if err != nil {
		return nil, fmt.Errorf("runsOn: %s: %w", runsOn, err)
	}
	if remote.folderMode() {
		provider, ok := remote.runner.(folderProvider)
		if !ok {
			return nil, fmt.Errorf("runner %s does not support folder sync", runsOn)
		}
		// A templated folder may live in a different temporary directory on every run.
		identity := firstNonEmpty(step.Test.SourceDir, localRoot) + "\x00" + step.Spec.Sync.Folder
		remote.runner, err = provider.Folder(ctx, identity)
		if err != nil {
			return nil, err
		}
	}
	return remote, nil
}

// run syncs the workspace up, runs the step in the runner's worker, syncs its
// down paths back and lands its result, outputs and exports here.
func (r *remoteStep) run(ctx context.Context) (FixtureResult, error) {
	r.step.ReportPhase("Syncing workspace (" + r.runner.Syncer() + ")")
	if err := r.runner.SyncUp(ctx, r.localRoot, r.syncUp); err != nil {
		return FixtureResult{}, fmt.Errorf("sync %s up with %s: %w", r.localRoot, r.runner.Syncer(), err)
	}
	r.step.ReportPhase("Preparing worker request")
	request, err := r.request(ctx)
	if err != nil {
		return FixtureResult{}, err
	}
	cleanupProgram, err := prepareExecutable(ctx, r.kind, r.step, r.runner)
	if err != nil {
		return FixtureResult{}, err
	}
	request.NodeOptions.PreparedExecutable = r.step.Opts.PreparedExecutable
	cleanupConnections, err := r.materializeConnections(ctx, &request)
	if err != nil {
		return FixtureResult{}, errors.Join(err, cleanupProgram(context.WithoutCancel(ctx)))
	}
	cleanup := func(ctx context.Context) error {
		if r.copiedCredentials || request.NodeOptions.PreparedExecutable != "" {
			r.step.ReportPhase("Cleaning up")
		}
		return errors.Join(cleanupConnections(ctx), cleanupProgram(ctx))
	}
	r.step.ReportPhase("Starting worker")
	session, err := r.startSession(ctx, request)
	if err != nil {
		return FixtureResult{}, errors.Join(err, cleanup(context.WithoutCancel(ctx)))
	}
	if session.startedEvent != nil {
		return r.holdBackground(ctx, session, cleanup)
	}
	cleanupErr := cleanup(context.WithoutCancel(ctx))
	return r.finish(ctx, session.result, errors.Join(session.err, cleanupErr),
		func(event workerEvent) (FixtureResult, error) { return r.landTraced(ctx, event) })
}

// finish syncs the runner's down paths back and lands the worker's last event
// with land; runErr, the worker's or its cleanup's failure, errors the result.
func (r *remoteStep) finish(ctx context.Context, event *workerEvent, runErr error, land func(workerEvent) (FixtureResult, error)) (FixtureResult, error) {
	if event == nil {
		return FixtureResult{}, errors.Join(fmt.Errorf("the remote worker returned no result"), runErr)
	}
	if r.syncDown == nil || len(r.syncDown) > 0 {
		r.step.ReportPhase("Downloading results")
	}
	if err := r.runner.SyncDown(ctx, r.localRoot, r.syncDown); err != nil {
		return FixtureResult{}, errors.Join(runErr, fmt.Errorf("sync down with %s: %w", r.runner.Syncer(), err))
	}
	result, err := land(*event)
	if err != nil {
		return FixtureResult{}, errors.Join(err, runErr)
	}
	if runErr != nil {
		result = result.Errorf(runErr, "remote worker")
	}
	return result, nil
}

// request is the worker request that runs the step's node on the runner, in a
// scope seeded from this one.
func (r *remoteStep) request(ctx context.Context) (workerRequest, error) {
	node, err := r.node(ctx)
	if err != nil {
		return workerRequest{}, err
	}
	opts, err := r.nodeOptions(node.Test.Setup != nil)
	if err != nil {
		return workerRequest{}, err
	}
	traces, err := r.step.Opts.Traces.remoteRequest(r.runner.Name())
	if err != nil {
		return workerRequest{}, err
	}
	seed := captureScopeSeed(r.step.Scope, os.Environ())
	if hosted, ok := r.runner.(interface {
		WorkerEnv() (map[string]string, error)
	}); ok {
		env, err := hosted.WorkerEnv()
		if err != nil {
			return workerRequest{}, err
		}
		for name, value := range env {
			if _, set := seed.Env[name]; !set {
				seed.Env[name] = value
			}
		}
	}
	return workerRequest{Nodes: []*FixtureNode{node}, NodeOptions: &opts, NodeParams: r.step.Opts.Params,
		NodePrefill: r.step.Opts.Prefill, ScopeSeed: &seed, Traces: traces}, nil
}

// node is the step's test as the runner runs it: on the host (its runsOn
// cleared, or the worker would dispatch it again), with no setup of its own
// but its runsOn: remote connections (the host prepared the rest: its
// environment is in the seed, its tree synced) and its paths under the
// runner's SourceDir.
func (r *remoteStep) node(ctx context.Context) (*FixtureNode, error) {
	test, err := withoutEnvReferences(r.step.Test)
	if err != nil {
		return nil, err
	}
	if test.Step != nil {
		spec := *test.Step
		spec.RunsOn = ""
		spec.Sync = nil
		// Presentation belongs to the host. Older workers strictly decode the spec.
		spec.Icon = ""
		test.Step = &spec
	}
	test.RunsOn = ""
	setup, err := r.remoteSetup()
	if err != nil {
		return nil, err
	}
	test.Setup = setup
	if r.folderMode() {
		test.SourceDir = r.localRoot
	}
	sourceDir, err := r.remotePath(test.SourceDir)
	if err != nil {
		return nil, err
	}
	test.SourceDir = sourceDir
	node := &FixtureNode{Name: test.Name, Type: TestNode, Test: &test}
	if tracked := fixtureExecution(ctx); tracked != nil && tracked.node.Origin != nil {
		origin := *tracked.node.Origin
		if r.folderMode() && origin.File != "" {
			origin.File = filepath.Join(r.localRoot, filepath.Base(origin.File))
		}
		if origin.File, err = r.remotePath(origin.File); err != nil {
			return nil, err
		}
		node.Origin = &origin
	}
	return node, nil
}

// nodeOptions are the step's run options as the runner's worker runs them:
// its paths rebased, without the host's process limits, resume point or
// executable, recording into the host's record run. A node with a setup of
// its own (remoteSetup) prepares it there, in the setup's directory.
func (r *remoteStep) nodeOptions(nodeSetup bool) (RunOptions, error) {
	opts := r.step.Opts
	if r.folderMode() {
		opts.WorkDir = r.localRoot
	}
	workDir, err := r.remotePath(opts.WorkDir)
	if err != nil {
		return RunOptions{}, err
	}
	opts.WorkDir = workDir
	if opts.Setup != nil && opts.Setup.Cwd != "" && !nodeSetup {
		cwd, err := r.remotePath(opts.Setup.Cwd)
		if err != nil {
			return RunOptions{}, err
		}
		opts.Setup = &PreparedSetup{Cwd: cwd}
	} else {
		opts.Setup = nil
	}
	opts.ProcessRuntime = processruntime.Options{}
	opts.ExecutablePath = r.runner.GavelPath()
	opts.Resume = nil
	opts.RecordsRun = r.step.Scope.recordsRunID(opts.RecordsRun)
	return opts, nil
}

// remotePath is a host path under localRoot as the runner sees it; a path
// outside it never reaches the runner, so it is an error.
func (r *remoteStep) remotePath(local string) (string, error) {
	if local == "" {
		return "", nil
	}
	absolute, err := filepath.Abs(local)
	if err != nil {
		return "", fmt.Errorf("resolve fixture path %s: %w", local, err)
	}
	rel, err := filepath.Rel(r.localRoot, absolute)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("%s is outside %s, the directory synced to runner %s", local, r.localRoot, r.runner.Name())
	}
	return path.Join(r.runner.SourceDir(), filepath.ToSlash(rel)), nil
}

// carrier is the Runner whose shared worker event loop runs request in the
// runner's worker, relaying prompts and page exports to the host's, its
// progress to the step's, and its `started` and `output` events to hooks.
func (r *remoteStep) carrier(ctx context.Context, request workerRequest) (*Runner, []byte, error) {
	opts := r.step.Opts
	carrier := &Runner{options: RunnerOptions{Context: ctx, Spec: opts.Spec, ResolveSpec: opts.ResolveSpec,
		Prompter: opts.Prompter, PageExporter: opts.PageExporter, ProgressSink: r.progress}, workerHooks: &workerHooks{}}
	if opts.Runtime != nil {
		runtime := *opts.Runtime
		carrier.options.ResolveSpec = func(context.Context) (api.ResolveSpecOptions, error) { return runtime, nil }
	}
	input, err := carrier.workerInput(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	return carrier, input, nil
}

// land rebases the worker's result to the host's paths, folds its teardown
// into it, records its outputs and exports in this scope and stamps where it
// ran.
func (r *remoteStep) land(event workerEvent) (FixtureResult, error) {
	event, err := rebaseRemotePaths(event, r.runner.SourceDir(), r.localRoot)
	if err != nil {
		return FixtureResult{}, err
	}
	var step *FixtureResult
	var teardown []FixtureResult
	for i := range event.Results {
		switch {
		case isTeardownResult(event.Results[i]):
			teardown = append(teardown, event.Results[i])
		case step != nil:
			return FixtureResult{}, fmt.Errorf("worker returned more than one result for step %s", stepLabel(r.step))
		default:
			step = &event.Results[i]
		}
	}
	if step == nil {
		return FixtureResult{}, errors.Join(fmt.Errorf("worker returned no result for step %s", stepLabel(r.step)), event.err())
	}
	result := normalizeResult(foldTeardown(*step, teardown), r.step)
	result.Test = r.step.Test
	if r.step.Spec.Icon != "" {
		ref := r.step.Spec.ref()
		result.setStepRef(ref)
		for _, child := range result.Children {
			if child != nil && child.Results != nil && child.Results.Metadata["iteration"] != nil {
				child.Results.setStepRef(ref)
			}
		}
	}
	if err := r.applyScope(event); err != nil {
		result = result.Errorf(err, "record remote outputs")
	}
	return result, nil
}

func (result *FixtureResult) setStepRef(ref StepRef) {
	if result.Metadata == nil {
		result.Metadata = map[string]any{}
	}
	result.Metadata["step"] = ref
}

// applyScope records the outputs and exports the worker's steps added, as
// executeStep records a local step's.
func (r *remoteStep) applyScope(event workerEvent) error {
	scope := r.step.Scope
	var errs []error
	for id, outputs := range event.Outputs {
		reported := reportOutputs(r.kind, outputs)
		if id == r.step.Spec.ID {
			// The worker redacted credentials that only the runner was given.
			for _, result := range event.Results {
				if own, ok := result.Metadata["outputs"].(map[string]any); ok && !isTeardownResult(result) {
					reported = own
				}
			}
		}
		errs = append(errs, scope.SetOutputs(id, outputs, reported))
	}
	for name, export := range event.Exports {
		// The runner's own setup (its runsOn: remote connections) holds its
		// paths and credentials: they are the runner's, never the host's.
		if export.Step == setupExportStep {
			continue
		}
		errs = append(errs, scope.Env.Export(export.Step, name, export.Value, r.step.Spec.Override))
	}
	return errors.Join(errs...)
}

// rebaseRemotePaths rewrites every path under from (the runner's SourceDir)
// in value to the same path under to (the host's synced root), at any depth:
// results, outputs and exports carry paths in fields, maps and text alike.
func rebaseRemotePaths[T any](value T, from, to string) (T, error) {
	var rebased T
	raw, err := json.Marshal(value)
	if err != nil {
		return rebased, fmt.Errorf("rebase remote paths: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var tree any
	if err := decoder.Decode(&tree); err != nil {
		return rebased, fmt.Errorf("rebase remote paths: %w", err)
	}
	if raw, err = json.Marshal(rebaseJSONPaths(tree, from, to)); err != nil {
		return rebased, fmt.Errorf("rebase remote paths: %w", err)
	}
	if err := json.Unmarshal(raw, &rebased); err != nil {
		return rebased, fmt.Errorf("rebase remote paths: %w", err)
	}
	return rebased, nil
}

// rebaseJSONPaths rebases every string and object key of a decoded JSON value.
func rebaseJSONPaths(v any, from, to string) any {
	switch v := v.(type) {
	case string:
		return runnerapi.RebasePath(v, from, to)
	case []any:
		for i := range v {
			v[i] = rebaseJSONPaths(v[i], from, to)
		}
		return v
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, value := range v {
			out[runnerapi.RebasePath(key, from, to)] = rebaseJSONPaths(value, from, to)
		}
		return out
	}
	return v
}
