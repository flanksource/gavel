package fixtures

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/task"
	flanksourceContext "github.com/flanksource/commons/context"

	"github.com/flanksource/gavel/fixtures/records"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/traces"
)

// defaultFixtureTimeout caps a markdown fixture that declares no timeout.
const defaultFixtureTimeout = 2 * time.Minute

// fileScope is the StepScope one fixture file's steps share — or, in a DAG
// file, one document's (doc set).
type fileScope struct {
	file  *FixtureNode
	scope *StepScope
	doc   *documentRun
}

type fixtureRun = func(flanksourceContext.Context, *task.Task) (FixtureResult, error)

// addFixtureTasks queues every test node, one StepScope per file. A file with
// typed steps runs them in order, each task depending on the one before:
// exports, `steps.<id>` references and background steps only mean anything in
// sequence, so MaxWorkers parallelises across files and markdown rows only. A
// DAG file (DocumentSpec) instead gets a scope per document, its documents
// running side by side once those they wait for are done.
func (r *Runner) addFixtureTasks(group task.TypedGroup[FixtureResult], parent context.Context) ([]fileScope, []queuedFixture, error) {
	var scopes []fileScope
	var queued []queuedFixture
	for _, file := range r.tree.Children {
		docs, err := documentRuns(file)
		if err != nil {
			return scopes, queued, fmt.Errorf("%s: %w", nodeFile(file), err)
		}
		if docs != nil {
			docScopes, docQueued := r.addDocumentTasks(group, parent, file, docs)
			scopes, queued = append(scopes, docScopes...), append(queued, docQueued...)
			continue
		}
		scope := r.newFileScope(file)
		scopes = append(scopes, fileScope{file: file, scope: scope})
		// group.Add can immediately start a task that appends result children.
		var nodes []*FixtureNode
		sequential := false
		file.Walk(func(node *FixtureNode) {
			nodes = append(nodes, node)
			sequential = sequential || node.Test.Step != nil
		})
		var previous *task.Task
		for _, node := range nodes {
			env := r.envForNode(node)
			env.scope = scope
			var deps []*task.Task
			if sequential && previous != nil {
				deps = append(deps, previous)
			}
			q := r.queueFixture(group, parent, node, scope, r.fixtureTask(node, env), deps)
			queued = append(queued, q)
			previous = q.task.Task
		}
	}
	return scopes, queued, nil
}

// addDocumentTasks queues a DAG file's documents, each after those it waits
// for: a scope per document, its steps in order, its first step depending on
// the last step of every needed document (and of the group member maxParallel
// starts it after). The queued fixtures come back in tree order.
func (r *Runner) addDocumentTasks(group task.TypedGroup[FixtureResult], parent context.Context, file *FixtureNode, docs []*documentRun) ([]fileScope, []queuedFixture) {
	var scopes []fileScope
	byNode := map[*FixtureNode]queuedFixture{}
	rebuild := map[*documentRun]bool{}
	// A document's outputs may carry a credential to those that need it.
	secrets := &secretSet{}
	for _, doc := range docs {
		doc.scope = NewStepScope(scopeSeed(r.setups.get(nodeFile(file)), firstFrontMatter([]*FixtureNode{doc.node}), r.options.ProcessRuntime.Env, r.fileTraceEnv(file)))
		doc.scope.recordsFile = nodeFile(file) + "#" + doc.name
		doc.scope.secrets = secrets
		r.setups.get(nodeFile(file)).addSecrets(doc.scope)
		if resume := r.options.Resume; resume != nil {
			for _, need := range doc.needs {
				doc.scope.resumed = doc.scope.resumed || rebuild[need]
			}
			rebuild[doc] = doc.scope.resumed
			doc.node.Walk(func(node *FixtureNode) {
				if step := node.Test.Step; step != nil && step.ID == resume.FromStep {
					rebuild[doc] = true
				}
			})
			doc.reused = !rebuild[doc]
		}
		scopes = append(scopes, fileScope{file: doc.node, scope: doc.scope, doc: doc})
	}
	for _, doc := range docs {
		var nodes []*FixtureNode
		doc.node.Walk(func(node *FixtureNode) { nodes = append(nodes, node) })
		deps := doc.waitsFor()
		for i, node := range nodes {
			env := r.envForNode(node)
			env.scope = doc.scope
			run := documentStep(doc, node, r.fixtureTask(node, env), i == len(nodes)-1)
			q := r.queueFixture(group, parent, node, doc.scope, run, deps)
			doc.mu.Lock()
			doc.tasks = append(doc.tasks, q.task.Task)
			doc.mu.Unlock()
			byNode[node] = q
			deps = []*task.Task{q.task.Task}
		}
	}
	var queued []queuedFixture
	file.Walk(func(node *FixtureNode) { queued = append(queued, byNode[node]) })
	return scopes, queued
}

// documentStep runs one step of a DAG document: the document's needs and gate
// are settled before its first step, and a failure in a failFast group
// cancels the group's other documents.
func documentStep(doc *documentRun, node *FixtureNode, run fixtureRun, last bool) fixtureRun {
	return func(ctx flanksourceContext.Context, t *task.Task) (FixtureResult, error) {
		doc.start()
		result, err := run(ctx, t)
		continues := node.Test.Step != nil && node.Test.Step.ContinueOnError
		failed := err != nil || (isFailureStatus(result.Status) && !continues)
		if failed {
			name := node.Name
			if node.Test.Step != nil {
				name = stepID(*node.Test)
			}
			cause := result.Error
			if err != nil {
				cause = err.Error()
			}
			doc.scope.MarkFailed(StepFailure{Step: name, Error: cause})
		}
		if last {
			doc.end()
			failed = doc.result == "failure"
		}
		if doc.group != nil && doc.group.spec.FailFast && (failed || len(doc.errors()) > 0) {
			doc.group.cancelOthers(doc)
		}
		return result, err
	}
}

// queueFixture adds one fixture node's task to group, after deps, under its
// backstop deadline.
func (r *Runner) queueFixture(group task.TypedGroup[FixtureResult], parent context.Context, node *FixtureNode, scope *StepScope, run fixtureRun, deps []*task.Task) queuedFixture {
	opts := []task.Option{task.WithContext(parent)}
	var cancel context.CancelFunc
	var deadline context.Context
	if r.options.ProcessRuntime.Slots.Enabled() {
		timed, stop, start := slots.DeferredTimeout(parent, slots.TimeoutOptions{Limits: r.options.ProcessRuntime.Slots, Duration: fixtureTimeout(*node.Test, r.backstopGrace)})
		cancel, deadline = stop, timed
		opts = []task.Option{task.WithContext(timed)}
		inner := run
		run = func(ctx flanksourceContext.Context, t *task.Task) (FixtureResult, error) {
			start()
			return inner(ctx, t)
		}
	} else {
		opts = append(opts, clicky.WithTaskTimeout(fixtureTimeout(*node.Test, r.backstopGrace)))
	}
	if len(deps) > 0 {
		opts = append(opts, task.WithDependencies(deps...))
	}
	queuedTask := group.Add(node.Test.String(), run, opts...)
	return queuedFixture{node: node, task: queuedTask, scope: scope, cancel: cancel, deadline: deadline}
}

// newFileScope is the StepScope file's steps share, its record store named
// after the file.
func (r *Runner) newFileScope(file *FixtureNode) *StepScope {
	scope := NewStepScope(scopeSeed(r.setups.get(nodeFile(file)), firstFrontMatter([]*FixtureNode{file}), r.options.ProcessRuntime.Env, r.fileTraceEnv(file)))
	scope.recordsFile = nodeFile(file)
	r.setups.get(nodeFile(file)).addSecrets(scope)
	return scope
}

// mintRecordsRun names the run every file's record streams are recorded as:
// the trace host's run when traces are open, so the two read side by side.
func (r *Runner) mintRecordsRun() {
	if r.traceHost != nil {
		r.recordsRun = r.traceHost.RunID()
		return
	}
	r.recordsRun = traces.RunID(time.Now())
}

// pruneRecords bounds the per-run record stores once a run that may have
// recorded ends; a later call does nothing.
func (r *Runner) pruneRecords() error {
	if r.recordsRun == "" || r.options.WorkDir == "" {
		return nil
	}
	r.recordsRun = ""
	return records.Prune(r.options.WorkDir, records.KeepRuns)
}

// queuedFixture pairs a fixture node with the task that runs it and the scope
// its file's steps share.
type queuedFixture struct {
	deadline context.Context
	cancel   context.CancelFunc
	node     *FixtureNode
	task     task.TypedTask[FixtureResult]
	scope    *StepScope
}

func (r *Runner) fixtureTask(node *FixtureNode, env fixtureEnv) func(flanksourceContext.Context, *task.Task) (FixtureResult, error) {
	return func(ctx flanksourceContext.Context, t *task.Task) (FixtureResult, error) {
		if err := r.progress.Start(ctx, node); err != nil {
			return FixtureResult{}, fmt.Errorf("start fixture progress: %w", err)
		}
		runContext := flanksourceContext.NewContext(withFixtureTask(r.progress.bindFixture(ctx, node), t))
		// Read at run time, not queue time: a params-reading setup is prepared
		// only after the file's params step (afterParams).
		env.setup = r.setups.get(env.file)
		result, err := r.executeFixture(runContext, *node.Test, env)
		result = r.setups.afterParams(runContext, *node.Test, env.file, env.scope, result)
		cause := context.Cause(ctx)
		if errors.Is(cause, context.DeadlineExceeded) || r.options.ProcessRuntime.Slots.Enabled() && cause != nil {
			result = cutOffVerdict(result, cause, "")
			if node.Test.Step != nil && !node.Test.Step.ContinueOnError {
				env.scope.MarkFailed(StepFailure{Step: stepID(*node.Test), Error: result.Error})
			}
		}
		return result, errors.Join(err, r.completeFixture(ctx, node, result))
	}
}

// completeFixture lands a run function's result on its node and progress,
// unless the fixture was already cut off: a run function that ignored its
// deadline returns after the verdict was written.
func (r *Runner) completeFixture(ctx context.Context, node *FixtureNode, result FixtureResult) error {
	r.resultMu.Lock()
	defer r.resultMu.Unlock()
	if r.cutOff[node] {
		return nil
	}
	r.attachResult(node, result)
	return r.progress.Complete(ctx, node, result)
}

// collectFixtureResults reads every fixture task on its own, in tree order, so
// one task's error becomes that fixture's verdict instead of discarding the
// rest. It returns the result nodes and any error recording a verdict.
func (r *Runner) collectFixtureResults(ctx context.Context, queued []queuedFixture) ([]FixtureNode, error) {
	var tests []FixtureNode
	var errs []error
	for _, q := range queued {
		returned, taskErr := q.task.GetResult()
		if q.deadline != nil && q.deadline.Err() != nil {
			taskErr = errors.Join(taskErr, context.Cause(q.deadline))
		}
		if q.cancel != nil {
			q.cancel()
		}
		landed, err := r.settleFixture(ctx, q, returned, taskErr)
		errs = append(errs, err)
		tests = append(tests, FixtureNode{Name: landed.Name, Type: TestNode, Results: landed})
	}
	return tests, errors.Join(errs...)
}

// settleFixture gives every scheduled fixture exactly one result. A run
// function's own result stands when its task neither erred nor was cancelled;
// otherwise the task's outcome becomes the final verdict, built on whatever
// result already landed, and a failed typed step fails its file's scope so the
// steps after it skip.
func (r *Runner) settleFixture(ctx context.Context, q queuedFixture, returned FixtureResult, taskErr error) (*FixtureResult, error) {
	r.resultMu.Lock()
	defer r.resultMu.Unlock()
	node := q.node
	if taskErr == nil && node.Results != nil {
		return node.Results, nil
	}
	base := returned
	if node.Results != nil {
		base = *node.Results
	}
	base.Name, base.Test = node.Name, *node.Test
	result := cutOffVerdict(base, taskErr, q.failedStep())
	if _, recorded := result.Metadata["step"]; !recorded && node.Test.Step != nil {
		stampStepMetadata(&result, *node.Test.Step, nil, map[string]ExportRecord{}, nil, nil)
	}
	r.cutOff[node] = true
	r.attachResult(node, result)
	if node.Test.Step != nil && isFailureStatus(result.Status) && !node.Test.Step.ContinueOnError {
		q.scope.MarkFailed(StepFailure{Step: stepID(*node.Test), Error: result.Error})
	}
	return node.Results, r.progress.Complete(ctx, node, result)
}

// cutOffVerdict is the result of a fixture task that ended without its own
// result standing: cut off by its backstop deadline it fails as timed out;
// cancelled behind a failed typed step it skips like step_exec's skip; any
// other task error errors it; cancelled for any other reason it is cancelled.
func cutOffVerdict(base FixtureResult, taskErr error, failedStep string) FixtureResult {
	switch {
	case errors.Is(taskErr, context.DeadlineExceeded):
		result := base.Failf("%s exceeded its backstop deadline: %v", base.Name, taskErr)
		result.TimedOut = true
		return result
	case failedStep != "":
		base.Status, base.Error = task.StatusSKIP, fmt.Sprintf("skipped: step %s failed", failedStep)
		return base
	case taskErr != nil:
		return base.Errorf(taskErr, "fixture task failed")
	default:
		base.Status, base.Error = task.StatusCancelled, "cancelled before the fixture produced a result"
		return base
	}
}

// failedStep is the typed step that failed before this one in its file, when
// the task was cancelled because of it; empty otherwise.
func (q queuedFixture) failedStep() string {
	if q.node.Test.Step == nil || q.task.Status() != task.StatusCancelled {
		return ""
	}
	return q.scope.FailedStep()
}

func stepID(test FixtureTest) string {
	if test.Step.ID != "" {
		return test.Step.ID
	}
	return test.Name
}

// attachTeardownResults tears every file's scope down once its steps are done,
// last file first, adding background verdicts and teardown failures to the
// file they belong to.
func (r *Runner) attachTeardownResults(ctx context.Context, scopes []fileScope) {
	for i := len(scopes) - 1; i >= 0; i-- {
		var docResults []FixtureResult
		if doc := scopes[i].doc; doc != nil {
			doc.end()
			docResults = doc.errorResults()
		}
		for _, result := range append(docResults, teardownResults(ctx, scopes[i].scope)...) {
			r.resultMu.Lock()
			scopes[i].file.AddChild(&FixtureNode{Name: result.Name, Type: TestNode, Results: &result})
			r.resultMu.Unlock()
		}
	}
}

// declaredTimeoutGrace is how long a fixture's task deadline outlasts its
// declared timeout, so the declared one fires first and reads as a timeout.
const declaredTimeoutGrace = 10 * time.Second

// stepTaskTimeout is the deadline of a typed step that declares no
// timeout: room for its wait (declared, document default, or built-in) on top
// of the default fixture timeout.
func stepTaskTimeout(step StepSpec) time.Duration {
	wait := BuiltinWaitTimeout
	switch {
	case step.Wait != nil && step.Wait.Timeout != nil:
		wait = step.Wait.Timeout.Std()
	case step.Defaults != nil && step.Defaults.Wait != nil && step.Defaults.Wait.Timeout != nil:
		wait = step.Defaults.Wait.Timeout.Std()
	}
	return defaultFixtureTimeout + wait
}
