package fixtures

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"time"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/slots"
)

// StepRef identifies a step on its result: Metadata["step"].
type StepRef struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Icon string `json:"icon,omitempty"`
}

func (s StepSpec) ref() StepRef { return StepRef{ID: s.ID, Kind: s.Kind, Icon: s.Icon} }

// runStep runs one fixture test through its Kind. It is the one execution path
// for every frontend: render the step's config, Execute it (or Start it in the
// background) under its retry policy, wait on its Observer, evaluate its
// `cel:`, record its outputs under steps.<id>, apply its exports and register
// its cleanup — all within the step's timeout. Its result is scrubbed of the
// credentials the fixture was given; what later steps read of it is not.
func runStep(ctx context.Context, test FixtureTest, opts RunOptions) FixtureResult {
	return opts.Scope.scrubResult(runScopedStep(ctx, test, opts))
}

func runScopedStep(ctx context.Context, test FixtureTest, opts RunOptions) FixtureResult {
	spec := test.StepSpec()
	if spec.Kind == "" {
		return nodeError(test, fmt.Sprintf("unable to determine fixture type for %q: it declares no command, query, runner fence, ai step or kind", test.Name))
	}
	kind, err := DefaultKinds.Lookup(spec.Kind)
	if err != nil {
		return nodeError(test, err.Error())
	}
	if opts.DaemonPort > 0 {
		test.TemplateVars = maps.Clone(test.TemplateVars)
		if test.TemplateVars == nil {
			test.TemplateVars = map[string]any{}
		}
		test.TemplateVars["port"] = strconv.Itoa(opts.DaemonPort)
	}
	if test.Step == nil && opts.Scope != nil {
		test.TemplateVars = withStepRoots(test.TemplateVars, opts.Scope)
	}
	step, err := newStepContext(test, spec, opts)
	if err != nil {
		return nodeError(test, err.Error())
	}
	if test.Step != nil && opts.Resume != nil && step.Scope.beforeResume(spec.ID, opts.Resume.FromStep) {
		return reuseStep(kind, step, *opts.Resume)
	}
	// A typed step depends on the ones before it (their services, exports and
	// todo state), so once one fails the rest are skipped, naming the cause,
	// instead of each failing on a consequence of it. A markdown node is skipped
	// too: only a typed step marks the scope failed, and in a markdown file that
	// is the `params:` form every row reads. A status-aware if: (always(),
	// failure(), cancelled()) runs anyway: teardown and failure reports.
	if runsAfterFailure(spec.If) {
		step.handler()
	}
	if blocked := step.Scope.skipReason(statusAwareIf(spec.If)); blocked != "" {
		result := normalizeResult(FixtureResult{Type: spec.Kind, Status: task.StatusSKIP, Error: "skipped: " + blocked}, step)
		if test.Step != nil {
			stampStepMetadata(&result, spec, nil, map[string]ExportRecord{}, nil, nil)
		}
		return recordSkipped(result, step, blocked)
	}
	result := runKind(ctx, kind, step)
	if test.Step != nil && (result.Status == task.StatusFAIL || result.Status == task.StatusERR) && !spec.ContinueOnError {
		step.Scope.MarkFailed(StepFailure{Step: stepLabel(step), Error: result.Error})
	}
	return result
}

// errStepTimeout is the cancellation cause of a step's own deadline, telling it
// apart from its run being cancelled or reaching a deadline of its own.
var errStepTimeout = errors.New("step timed out")

// runKind runs the step under its own declared timeout; a step that did not
// pass once that deadline fired is failed as timed out.
func runKind(ctx context.Context, kind Kind, step *StepContext) FixtureResult {
	timeout := step.Test.DeclaredTimeout()
	if timeout == nil {
		timeout = step.Opts.UndeclaredTimeout
	}
	if timeout == nil {
		return runKindUntimed(ctx, kind, step)
	}
	ctx, cancel := slots.Timeout(ctx, slots.TimeoutOptions{Limits: step.Opts.ProcessRuntime.Slots, Duration: *timeout, Cause: errStepTimeout})
	defer cancel()
	result := runKindUntimed(ctx, kind, step)
	if isPassingStatus(result.Status) || !errors.Is(context.Cause(ctx), errStepTimeout) {
		return result
	}
	result.TimedOut = true
	message := fmt.Sprintf("step %s timed out after %s", stepLabel(step), *timeout)
	if result.Error != "" {
		message += ": " + result.Error
	}
	result = result.Failf("%s", message)
	if attempts, ok := result.Metadata["attempts"].([]AttemptReport); ok {
		result = recordFinalAttempt(result, attempts)
	}
	return result
}

// DeclaredTimeout is the deadline a node declares for itself: a typed step's
// `timeout:` (or the document default), a markdown fixture's `timeout`.
func (fixture FixtureTest) DeclaredTimeout() *time.Duration {
	if fixture.Step != nil {
		if timeout := fixture.Step.EffectiveTimeout(); timeout != nil {
			d := timeout.Std()
			return &d
		}
		return nil
	}
	if fixture.Expected.Timeout != nil {
		return fixture.Expected.Timeout
	}
	return fixture.Timeout
}

func runKindUntimed(ctx context.Context, kind Kind, step *StepContext) (result FixtureResult) {
	spec := step.Spec
	// The gate runs before the config renders: a gated step's config may read
	// outputs of a step that was itself skipped.
	if spec.If != "" {
		run, trace, err := evalStepIf(step)
		if err != nil {
			result := stepError(step, err)
			result.CELExpression, result.CELTrace = spec.If, trace
			return result
		}
		if !run {
			return recordSkipped(skippedByIf(step), step, "if: "+spec.If)
		}
	}
	if len(spec.FixtureMonitors)+len(spec.Monitors) > 0 {
		return step.guarded(ctx, kind)
	}
	return runWorkload(ctx, kind, step)
}

func runWorkload(ctx context.Context, kind Kind, step *StepContext) (result FixtureResult) {
	spec := step.Spec
	remote, err := placeStep(ctx, kind, step)
	if err != nil {
		return stepError(step, err)
	}
	if remote != "" {
		if err := step.admit(ctx); err != nil {
			return stepError(step, err)
		}
		return runRemoteStep(ctx, kind, step, remote)
	}
	cleanup, err := prepareExecutable(ctx, kind, step, nil)
	if err != nil {
		return stepError(step, err)
	}
	defer func() {
		if err := cleanup(context.WithoutCancel(ctx)); err != nil {
			result = result.Errorf(err, "remove prepared executable")
		}
	}()
	if spec.Foreach != "" {
		return runForeach(ctx, kind, step)
	}
	if err := renderStepConfig(kind, step); err != nil {
		return stepError(step, err)
	}
	resolved := step.resolveSource(ctx)
	if spec.Background {
		result = startBackground(ctx, kind, step)
	} else {
		result = executeStep(ctx, kind, step)
	}
	result.ResolvedSource = resolved
	return result
}

// renderStepConfig renders the step's config (templates and {$cel:} values)
// against its scope, leaving the keys its kind reads raw.
func renderStepConfig(kind Kind, step *StepContext) error {
	spec := step.Spec
	if _, raw := kind.(SelfTemplating); !raw && len(spec.Config) > 0 {
		var raw []string
		if keys, ok := kind.(RawConfigKeys); ok {
			raw = keys.RawConfigKeys()
		}
		rendered, err := renderConfig(step, raw)
		if err != nil {
			return fmt.Errorf("step %s: %w", stepLabel(step), err)
		}
		step.Spec.Config = rendered
	}
	return nil
}

// withStepRoots gives a markdown node, whose kind templates and evaluates over
// its TemplateVars, the step-id roots a typed step's template sees: the
// `params:` form's `{{.params.x}}`. Its own TemplateVars win.
func withStepRoots(vars map[string]any, scope *StepScope) map[string]any {
	roots := stepIDRoots(scope)
	if len(roots) == 0 {
		return vars
	}
	maps.Copy(roots, vars)
	return roots
}

// StepIfMetadata is Metadata["if"] on a step its `if:` skipped.
type StepIfMetadata struct {
	Expression string `json:"expression"`
	Value      bool   `json:"value"`
}

// evalStepIf evaluates the step's `if:` against the roots its `cel:` would
// see before it has outputs of its own. When it does not evaluate, the trace
// shows the values it read (e.g. `null && null` over a skipped step).
func evalStepIf(step *StepContext) (bool, string, error) {
	run, trace, err := evalGate(step.Spec.If, stepCELVars(nil, step.Scope), step.Scope.RunStatus())
	if err != nil {
		return false, trace, fmt.Errorf("step %s: if: %s: %w", stepLabel(step), step.Spec.If, err)
	}
	return run, "", nil
}

// recordSkipped binds a skipped step's id to {skipped: true, reason}, so a
// later `if:` naming it compiles: `false && approval.approved` short-circuits,
// while a bare `approval.approved` still fails on the missing key.
func recordSkipped(result FixtureResult, step *StepContext, reason string) FixtureResult {
	if err := step.Scope.SetOutputs(step.Spec.ID, map[string]any{"skipped": true, "reason": reason}, nil); err != nil {
		return result.Errorf(err, "record outputs")
	}
	return result
}

func skippedByIf(step *StepContext) FixtureResult {
	result := normalizeResult(FixtureResult{Type: step.Spec.Kind, Status: task.StatusSKIP,
		Error: fmt.Sprintf("skipped (if: %s = false)", step.Spec.If)}, step)
	if step.Test.Step != nil {
		stampStepMetadata(&result, step.Spec, nil, map[string]ExportRecord{}, nil, nil)
	}
	if result.Metadata == nil {
		result.Metadata = map[string]interface{}{}
	}
	result.Metadata["if"] = StepIfMetadata{Expression: step.Spec.If, Value: false}
	return result
}

func newStepContext(test FixtureTest, spec StepSpec, opts RunOptions) (*StepContext, error) {
	if opts.Scope == nil {
		return nil, fmt.Errorf("fixtures: step %q has no fixture scope", test.Name)
	}
	sourceDir := test.SourceDir
	if sourceDir == "" {
		sourceDir = opts.WorkDir
	}
	step := &StepContext{Test: test, Spec: spec, Opts: opts, Scope: opts.Scope, WorkDir: opts.Setup.Dir(sourceDir), given: &given{}}
	// A hook keeps its per-attempt state (file commands) under the step's temp
	// dir, so a hooked markdown row gets one as a typed step does.
	if test.Step != nil || len(spec.Hooks) > 0 {
		tmp, err := opts.Scope.TempDir()
		if err != nil {
			return nil, err
		}
		step.TmpDir = tmp
	}
	return step, nil
}

func executeStep(ctx context.Context, kind Kind, step *StepContext) FixtureResult {
	scope := step.Scope
	run, err := runAttempts(ctx, kind, step)
	if err != nil {
		return stepError(step, err)
	}
	result, outputs, waited := run.result, run.outputs, run.waited
	reported := reportOutputs(kind, outputs)
	if err := scope.SetOutputs(step.Spec.ID, outputs, reported); err != nil {
		result = result.Errorf(err, "record outputs")
	}
	if result.CELVars != nil {
		result.CELVars = scope.reportedVars(result.CELVars, outputs, reported)
	}
	exports := map[string]ExportRecord{}
	if completedStatus(result.Status) {
		if exports, err = applyExports(step, run.exports, outputs); err != nil {
			result = result.Errorf(err, "export")
		}
	}
	result = withRecordWarnings(result, scope.takeRecordWarnings())
	if step.Test.Step != nil {
		stampStepMetadata(&result, step.Spec, reported, exports, waited, run.attempts)
		result = recordFinalAttempt(result, run.attempts)
	}
	return result
}

// stepRun is what one run of a step's attempts, wait and cel produced, before
// it is recorded as the step's outputs and exports: what a step and each of a
// foreach step's items share.
type stepRun struct {
	result   FixtureResult
	outputs  map[string]any
	exports  map[string]string
	waited   *WaitReport
	attempts []AttemptReport
}

// runAttempts executes the step under its retry policy, waits on its Observer
// and judges its `cel:` over its outputs, registering its cleanup. An error is
// a wait policy the kind cannot honour.
func runAttempts(ctx context.Context, kind Kind, step *StepContext) (stepRun, error) {
	scope := step.Scope
	policy, err := effectiveWait(kind, step.Spec)
	if err != nil {
		return stepRun{}, err
	}
	retry := retrier{policy: effectiveRetry(step.Spec), check: evalStepCEL, clock: realClock{}, rand: defaultRand,
		report: func(outputs map[string]any) map[string]any { return reportOutputs(kind, outputs) },
		vars: func(outcome StepOutcome, err error) map[string]any {
			vars := retryVarsFor(outcome, err)
			vars["env"], vars["steps"] = scope.Env.Map(), scope.StepOutputs()
			return step.Iteration.addTo(vars)
		}}
	outcome, attempts := retry.run(ctx, func(ctx context.Context) (StepOutcome, error) {
		if err := step.admit(ctx); err != nil {
			return StepOutcome{}, err
		}
		step.startEvidence(ctx)
		if err := step.connect(ctx); err != nil {
			return StepOutcome{}, err
		}
		return runHooked(ctx, step, func(ctx context.Context) (StepOutcome, error) {
			outcome, err := kind.Execute(ctx, step)
			outcome = step.landWorkflowOutputs(outcome)
			outcome.Result = step.evidence.fill(outcome.Result)
			return outcome, err
		})
	})
	finalStarted := time.Now()
	result := normalizeResult(outcome.Result, step)
	step.stampConnections(&result)
	keepsConnections := outcome.Cleanup != nil && !outcome.Reconnects
	if keepsConnections {
		if err := scope.AddCleanup(stepLabel(step)+" connections", step.finish); err != nil {
			result = result.Errorf(err, "release connections")
		}
	}
	if outcome.Cleanup != nil {
		if err := scope.AddCleanup(stepLabel(step), outcome.Cleanup); err != nil {
			result = result.Errorf(err, "register cleanup")
		}
	}
	outputs := outcome.Outputs
	var waited *WaitReport
	if policy != nil && isPassingStatus(result.Status) {
		result, outputs, waited = awaitStep(ctx, kind, step, outcome, result, *policy)
	}
	if step.Spec.CEL != "" && completedStatus(result.Status) {
		result = applyStepCEL(result, step.Spec.CEL, stepCELVarsWithTraces(step, outputs, step.Opts.Traces.Collect(ctx).CELVars))
	}
	if waited != nil {
		waited.Outputs = reportOutputs(kind, waited.Outputs)
	}
	if !keepsConnections {
		if err := step.finish(ctx); err != nil {
			result = result.Errorf(err, "release connections")
		}
	}
	if step.Test.Step != nil {
		for i := range attempts {
			attempts[i].Result.Type = step.Spec.Kind
			attempts[i].Result.Name = step.Test.Name
			attempts[i].Result.Metadata["step"] = step.Spec.ref()
		}
		if len(attempts) > 0 {
			attempts[len(attempts)-1].DurationMs += time.Since(finalStarted).Milliseconds()
		}
	}
	return stepRun{result: result, outputs: outputs, exports: outcome.Exports, waited: waited, attempts: attempts}, nil
}

// reportOutputs is what of outputs the step's report carries: what an
// OutputReporter kind reports of them, else all of them.
func reportOutputs(kind Kind, outputs map[string]any) map[string]any {
	if reporter, ok := kind.(OutputReporter); ok && outputs != nil {
		return reporter.ReportOutputs(outputs)
	}
	return outputs
}

// completedStatus reports whether a step ran to completion: it passed, or it
// only warned (a query whose findings are all warnings), so its cel: is still
// judged and its exports still reach the steps after it.
func completedStatus(status task.Status) bool {
	return isPassingStatus(status) || status == task.StatusWarning
}

// effectiveWait merges the step's wait over the document defaults over the
// kind's DefaultWait over the built-in timing, and checks the kind can honour
// it. Nil when neither the step nor its kind asks for a wait.
func effectiveWait(kind Kind, spec StepSpec) (*WaitPolicy, error) {
	var kindDefault, file *WaitPolicy
	if waiter, ok := kind.(DefaultWaiter); ok {
		kindDefault = waiter.DefaultWait(spec)
	}
	if spec.Wait == nil && kindDefault == nil {
		return nil, nil
	}
	if _, ok := kind.(Observer); !ok {
		return nil, fmt.Errorf("kind %q cannot wait: it does not implement Observe", kind.Name())
	}
	if spec.Defaults != nil {
		file = spec.Defaults.Wait
	}
	policy := mergeWait(spec.Wait, file, mergeWait(kindDefault, nil, builtinWait(spec.EffectiveTimeout())))
	if err := validateWait(*policy); err != nil {
		return nil, fmt.Errorf("step %q: %w", spec.ID, err)
	}
	return policy, nil
}

func effectiveRetry(spec StepSpec) RetryPolicy {
	var file *RetryPolicy
	if spec.Defaults != nil {
		file = spec.Defaults.Retry
	}
	if merged := mergeRetry(spec.Retry, file); merged != nil {
		return *merged
	}
	return RetryPolicy{Attempts: 1}
}

// awaitStep waits on the step's Observer after its last attempt, and returns
// the result with the wait applied and the outputs its last observation saw.
func awaitStep(ctx context.Context, kind Kind, step *StepContext, outcome StepOutcome, result FixtureResult, policy WaitPolicy) (FixtureResult, map[string]any, *WaitReport) {
	outputs := outcome.Outputs
	report, last := waitOn(ctx, kind.(Observer), step, observedWith(outcome), policy)
	if causer, ok := kind.(FailureCauser); ok && report.Outcome != WaitSatisfied {
		report.Cause = causer.FailureCause(report.Outputs)
	}
	if last != nil {
		outputs = last
	}
	step.evidence.mu.Lock()
	if len(step.evidence.details) > 0 {
		if result.Metadata == nil {
			result.Metadata = map[string]any{}
		}
		maps.Copy(result.Metadata, step.evidence.details)
	}
	step.evidence.mu.Unlock()
	return applyWait(result, report), outputs, &report
}

// workflowOutputKeys are the maps a step's hooks and workflow commands land
// once per attempt (MergeOutputsKey); an observation does not produce them
// again.
var workflowOutputKeys = []string{"outputs", "state"}

// observation is what waitOn observes: the handle the attempt returned, and the
// workflow outputs it landed, carried into every observation that does not
// report those keys itself.
type observation struct {
	handle any
	landed map[string]any
}

func observedWith(outcome StepOutcome) observation {
	landed := map[string]any{}
	for _, key := range workflowOutputKeys {
		if value, ok := outcome.Outputs[key].(map[string]any); ok {
			landed[key] = value
		}
	}
	return observation{handle: outcome.Handle, landed: landed}
}

func (o observation) carry(observed map[string]any) map[string]any {
	if len(o.landed) == 0 || observed == nil {
		return observed
	}
	out := maps.Clone(observed)
	for key, value := range o.landed {
		if _, own := out[key]; !own {
			out[key] = value
		}
	}
	return out
}

func waitOn(ctx context.Context, observer Observer, step *StepContext, target observation, policy WaitPolicy) (WaitReport, map[string]any) {
	if step.evidence.relay != nil {
		step.ReportPhase("Waiting for completion")
	}
	return waiter{
		policy: policy,
		observe: func(ctx context.Context) (map[string]any, error) {
			observed, err := observer.Observe(ctx, step, target.handle)
			return target.carry(observed), err
		},
		vars:  step.CELVars,
		check: evalStepCEL,
		clock: realClock{},
		rand:  defaultRand,
	}.run(ctx)
}

func applyWait(result FixtureResult, report WaitReport) FixtureResult {
	if report.Outcome == WaitSatisfied {
		return result
	}
	result.CELExpression, result.CELTrace = report.Expression, report.Trace
	result.TimedOut = report.Outcome == WaitTimeout
	if report.celVars != nil {
		// As in applyStepCEL: the fixture Env never reaches reports.
		result.CELVars = maps.Clone(report.celVars)
		delete(result.CELVars, "env")
	}
	if report.Cause != "" {
		return result.Failf("%s\n(%s)", report.Cause, report.Error)
	}
	return result.Failf("%s", report.Error)
}

// stepCELVarsWithTraces are a step's CEL roots with its armed traces' summaries
// over its outputs, each under its kind (`http_proxy`, `terminal`, …).
func stepCELVarsWithTraces(step *StepContext, outputs map[string]any, traceVars map[string]any) map[string]any {
	vars := step.CELVars(outputs)
	maps.Copy(vars, traceVars)
	return vars
}

func applyStepCEL(result FixtureResult, expression string, vars map[string]any) FixtureResult {
	ok, trace, err := evalStepCEL(expression, vars)
	result.CELExpression = expression
	if err == nil && ok {
		result.CELResult = true
		return result
	}
	// The fixture Env is the process environment: keep it out of the recorded
	// variables, which reach reports and PR comments.
	delete(vars, "env")
	result.CELVars, result.CELTrace = vars, trace
	if err != nil {
		return result.Errorf(err, "evaluate cel %s", expression)
	}
	return result.Failf("%s is false", expression)
}

func startBackground(ctx context.Context, kind Kind, step *StepContext) FixtureResult {
	background, ok := kind.(BackgroundKind)
	if !ok {
		return stepError(step, fmt.Errorf("kind %q cannot run in the background: it does not implement Start", kind.Name()))
	}
	if len(step.Spec.Hooks) > 0 {
		return stepError(step, fmt.Errorf("background step %s carries hooks: hooks cannot wrap a background step", stepLabel(step)))
	}
	policy, err := effectiveWait(kind, step.Spec)
	if err != nil {
		return stepError(step, err)
	}
	step.startEvidence(ctx)
	if err := step.connect(ctx); err != nil {
		return stepError(step, err)
	}
	// Teardown stops background steps before it runs cleanups.
	if err := step.Scope.AddCleanup(stepLabel(step)+" connections", step.finish); err != nil {
		return stepError(step, err)
	}
	handle, err := background.Start(ctx, step)
	if err != nil {
		return stepError(step, fmt.Errorf("start background step %s: %w", stepLabel(step), err))
	}
	if stopped := step.Scope.AddBackground(stepLabel(step), stampedBackground{handle: handle, spec: step.Spec}); stopped != nil {
		return stepError(step, fmt.Errorf("background step %s started after fixture teardown: %s", stepLabel(step), stopped.Error))
	}
	result := normalizeResult(FixtureResult{Status: task.StatusPASS}, step)
	step.stampConnections(&result)
	// A wait holds the step until the running work is ready; teardown stops
	// it whatever the wait concluded.
	var waited *WaitReport
	if policy != nil {
		report, _ := waitOn(ctx, kind.(Observer), step, observation{handle: handle}, *policy)
		waited = &report
		result = applyWait(result, report)
	}
	stampStepMetadata(&result, step.Spec, nil, map[string]ExportRecord{}, waited, nil)
	return result
}

// stampedBackground stamps the step's record onto a background verdict, merged
// over whatever the kind recorded (a watcher's events), so the teardown verdict
// carries the same step/outputs/exports contract as the step that started it.
type stampedBackground struct {
	handle BackgroundHandle
	spec   StepSpec
}

func (b stampedBackground) Stop(ctx context.Context) FixtureResult {
	result := b.handle.Stop(ctx)
	stampStepMetadata(&result, b.spec, nil, map[string]ExportRecord{}, nil, nil)
	return result
}

func normalizeResult(result FixtureResult, step *StepContext) FixtureResult {
	if result.Name == "" {
		result.Name = step.Test.Name
	}
	if result.Test.Name == "" {
		result.Test = step.Test
	}
	if result.Status == "" {
		result.Status = task.StatusERR
		result.Error = fmt.Sprintf("kind %q returned no status for step %s", step.Spec.Kind, stepLabel(step))
	}
	return result
}

func stepError(step *StepContext, err error) FixtureResult {
	result := nodeError(step.Test, err.Error())
	if step.Test.Step != nil {
		stampStepMetadata(&result, step.Spec, nil, map[string]ExportRecord{}, nil, nil)
	}
	return result
}

// stampStepMetadata writes the result contract the UI renders a typed step from.
func stampStepMetadata(result *FixtureResult, spec StepSpec, outputs map[string]any, exports map[string]ExportRecord, wait *WaitReport, attempts []AttemptReport) {
	result.Type = spec.Kind
	if result.Metadata == nil {
		result.Metadata = map[string]interface{}{}
	}
	if outputs == nil {
		outputs = map[string]any{}
	}
	if attempts == nil {
		attempts = []AttemptReport{}
	}
	result.Metadata["step"] = spec.ref()
	result.Metadata["outputs"] = outputs
	result.Metadata["exports"] = exports
	result.Metadata["attempts"] = attempts
	result.Metadata["background"] = spec.Background
	if wait != nil {
		result.Metadata["wait"] = *wait
	}
}

// stepLabel names a step in errors, export origins and teardown: its id, else
// its test name.
func stepLabel(step *StepContext) string {
	label := step.Test.Name
	if step.Spec.ID != "" {
		label = step.Spec.ID
	}
	if step.Iteration != nil {
		label += fmt.Sprintf("[%d]", step.Iteration.Index)
	}
	return label
}
