package fixtures

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/flanksource/clicky/task"

	"github.com/flanksource/gavel/testrunner/parsers"
)

type executionTracker struct {
	mu        sync.Mutex
	publishMu sync.Mutex
	published int64
	root      *ExecutionNode
	fixture   map[*FixtureNode]*ExecutionNode
	byKey     map[string]*ExecutionNode
	sink      ProgressSink
	iteration int64
	// outputErr is the first failure each fixture's output stream met,
	// returned by its Complete.
	outputErr map[*FixtureNode]error
}

func newExecutionTracker(root *FixtureNode, workDir string, steps []ExecutionStep, sink ProgressSink) *executionTracker {
	t := &executionTracker{
		root:    &ExecutionNode{Key: "fixtures", Name: "Fixtures", Kind: ExecutionKindRoot, State: ExecutionQueued},
		fixture: make(map[*FixtureNode]*ExecutionNode),
		byKey:   make(map[string]*ExecutionNode),
		sink:    sink,
	}
	t.byKey[t.root.Key] = t.root
	for _, step := range steps {
		node := &ExecutionNode{Key: step.Key, Name: step.Name, Kind: step.Kind, State: ExecutionQueued, Origin: cloneOrigin(step.Origin)}
		t.root.Children = append(t.root.Children, node)
		t.byKey[node.Key] = node
	}
	for i, child := range root.Children {
		t.root.Children = append(t.root.Children, t.fromFixture(child, t.root.Key, workDir, i))
	}
	t.rollup()
	return t
}

func (t *executionTracker) fromFixture(source *FixtureNode, parentKey, workDir string, ordinal int) *ExecutionNode {
	key := executionKey(source, parentKey, workDir, ordinal)
	node := &ExecutionNode{Key: key, Name: source.Name, Kind: executionKind(source), State: ExecutionQueued, Origin: cloneOrigin(source.Origin)}
	if source.Test != nil && source.Test.Step != nil {
		node.Step = &StepRef{ID: source.Test.Step.ID, Kind: source.Test.Step.Kind}
	}
	if source.Origin != nil {
		if span := (parsers.SourceRange{File: source.Origin.File, Line: source.Origin.Line, EndLine: source.Origin.EndLine}); span.Valid() {
			snippet := span.Read()
			node.Source = &snippet
		}
	}
	t.fixture[source] = node
	t.byKey[key] = node
	for i, child := range source.Children {
		node.Children = append(node.Children, t.fromFixture(child, key, workDir, i))
	}
	return node
}

func (t *executionTracker) Snapshot() ExecutionSnapshot {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.snapshotLocked()
}

func (t *executionTracker) Publish(ctx context.Context) error {
	return t.mutateAndPublish(ctx, nil)
}

func (t *executionTracker) Start(ctx context.Context, fixture *FixtureNode) error {
	return t.mutateAndPublish(ctx, func(now time.Time) error {
		node, ok := t.fixture[fixture]
		if !ok {
			return fmt.Errorf("fixture progress node not found: %q", fixture.Name)
		}
		if node.Iteration != nil && node.FinishedAt != nil {
			return nil
		}
		startNode(node, now)
		return nil
	})
}

// Complete lands fixture's result on its node, and fails with any error
// streaming its output met (see outputStream).
func (t *executionTracker) Complete(ctx context.Context, fixture *FixtureNode, result FixtureResult) error {
	return errors.Join(t.complete(ctx, fixture, result), t.takeOutputError(fixture))
}

func (t *executionTracker) complete(ctx context.Context, fixture *FixtureNode, result FixtureResult) error {
	return t.mutateAndPublish(ctx, func(now time.Time) error {
		node, ok := t.fixture[fixture]
		if !ok {
			return fmt.Errorf("fixture progress node not found: %q", fixture.Name)
		}
		if node.Iteration != nil && node.FinishedAt != nil {
			return nil
		}
		completeNode(node, executionState(result), result.Error, result.Duration, now)
		if node.Foreach != nil {
			for _, child := range node.Children {
				if child.FinishedAt == nil {
					completeNode(child, ExecutionCancelled, result.Error, 0, now)
				}
			}
			// The iterations already have their own execution nodes and results.
			result.Children = nil
		}
		node.Traces = slices.Clone(result.Traces)
		node.Result = progressResult(fixture, result)
		node.Output, node.OutputTruncated, node.Metadata = "", false, nil
		return nil
	})
}

// progressResult is the copy of a finished fixture's result its node keeps,
// stamped with its source as the tree's is: the runner goes on to own and
// stamp the original's metadata, and a snapshot is marshalled concurrently.
func progressResult(fixture *FixtureNode, result FixtureResult) *FixtureResult {
	copied := cloneResult(result)
	stampSource(fixture, copied)
	return copied
}

// cloneResult copies result down through its child nodes, which the runner
// re-parents and rolls stats up on after the fixture finished.
func cloneResult(result FixtureResult) *FixtureResult {
	result.Metadata = maps.Clone(result.Metadata)
	result.Children = cloneResultNodes(result.Children)
	return &result
}

func cloneResultNodes(nodes []*FixtureNode) []*FixtureNode {
	var clones []*FixtureNode
	for _, node := range nodes {
		clone := *node
		clone.Parent, clone.Stats = nil, nil
		if node.Results != nil {
			clone.Results = cloneResult(*node.Results)
		}
		clone.Children = cloneResultNodes(node.Children)
		clones = append(clones, &clone)
	}
	return clones
}

func (t *executionTracker) Update(ctx context.Context, fixture *FixtureNode, done, total int) error {
	return t.mutateAndPublish(ctx, func(now time.Time) error {
		node, ok := t.fixture[fixture]
		if !ok {
			return fmt.Errorf("fixture progress node not found: %q", fixture.Name)
		}
		if node.State == ExecutionQueued {
			startNode(node, now)
		}
		node.Done = done
		node.Total = total
		return nil
	})
}

// SetWaiting moves a running fixture to waiting (blocked on a person) and back.
func (t *executionTracker) SetWaiting(ctx context.Context, fixture *FixtureNode, waiting bool) error {
	return t.mutateAndPublish(ctx, func(now time.Time) error {
		node, ok := t.fixture[fixture]
		if !ok {
			return fmt.Errorf("fixture progress node not found: %q", fixture.Name)
		}
		if node.Iteration != nil && node.FinishedAt != nil {
			return nil
		}
		if node.State == ExecutionQueued {
			startNode(node, now)
		}
		node.State = ExecutionRunning
		if waiting {
			node.State = ExecutionWaiting
		}
		return nil
	})
}

func (t *executionTracker) AddProcess(ctx context.Context, fixture *FixtureNode, pid int) error {
	return t.mutateAndPublish(ctx, func(time.Time) error {
		node, ok := t.fixture[fixture]
		if !ok {
			return fmt.Errorf("fixture progress node not found: %q", fixture.Name)
		}
		if !slices.Contains(node.PIDs, pid) {
			node.PIDs = append(node.PIDs, pid)
		}
		return nil
	})
}

func (t *executionTracker) StartStep(ctx context.Context, key string) error {
	return t.mutateAndPublish(ctx, func(now time.Time) error {
		node, ok := t.byKey[key]
		if !ok {
			return fmt.Errorf("execution progress node not found: %q", key)
		}
		startNode(node, now)
		return nil
	})
}

func (t *executionTracker) UpdateStep(ctx context.Context, key string, done, total int) error {
	return t.mutateAndPublish(ctx, func(now time.Time) error {
		node, ok := t.byKey[key]
		if !ok {
			return fmt.Errorf("execution progress node not found: %q", key)
		}
		if node.State == ExecutionQueued {
			startNode(node, now)
		}
		node.Done = done
		node.Total = total
		return nil
	})
}

func (t *executionTracker) CompleteStep(ctx context.Context, key string, state ExecutionState, stepErr error) error {
	return t.completeStep(ctx, key, state, stepErr, nil)
}

// completeStep ends step key, with the windows of the traces it armed.
func (t *executionTracker) completeStep(ctx context.Context, key string, state ExecutionState, stepErr error, traces []parsers.TraceResult) error {
	return t.mutateAndPublish(ctx, func(now time.Time) error {
		node, ok := t.byKey[key]
		if !ok {
			return fmt.Errorf("execution progress node not found: %q", key)
		}
		message := ""
		if stepErr != nil {
			message = stepErr.Error()
		}
		completeNode(node, state, message, 0, now)
		node.Traces = slices.Clone(traces)
		return nil
	})
}

func (t *executionTracker) CancelQueued(ctx context.Context, cause error) error {
	return t.mutateAndPublish(ctx, func(now time.Time) error {
		walkExecution(t.root, func(node *ExecutionNode) {
			if isWorkNode(node) && node.State == ExecutionQueued {
				completeNode(node, ExecutionCancelled, cause.Error(), 0, now)
			}
		})
		return nil
	})
}

func (t *executionTracker) mutateAndPublish(ctx context.Context, mutate func(time.Time) error) error {
	t.mu.Lock()
	if mutate != nil {
		if err := mutate(time.Now()); err != nil {
			t.mu.Unlock()
			return err
		}
	}
	t.rollup()
	t.iteration++
	snapshot := t.snapshotLocked()
	t.mu.Unlock()
	if t.sink == nil {
		return nil
	}
	t.publishMu.Lock()
	defer t.publishMu.Unlock()
	if snapshot.Iteration <= t.published {
		return nil
	}
	t.published = snapshot.Iteration
	return t.sink(ctx, snapshot)
}

func (t *executionTracker) snapshotLocked() ExecutionSnapshot {
	root := cloneExecutionNode(t.root)
	return ExecutionSnapshot{
		Version: ExecutionSnapshotVersion, Iteration: t.iteration, State: root.State,
		StartedAt: root.StartedAt, EndedAt: root.FinishedAt, Summary: summarizeExecution(root), Root: root,
	}
}

func (t *executionTracker) rollup() {
	rollupExecutionNode(t.root)
}

func startNode(node *ExecutionNode, now time.Time) {
	node.State = ExecutionRunning
	node.StartedAt = &now
	node.FinishedAt = nil
	node.Error = ""
}

func completeNode(node *ExecutionNode, state ExecutionState, message string, duration time.Duration, now time.Time) {
	if node.StartedAt == nil {
		node.StartedAt = &now
	}
	node.State = state
	node.FinishedAt = &now
	node.Error = message
	if duration > 0 {
		node.Duration = duration
	} else {
		node.Duration = now.Sub(*node.StartedAt)
	}
}

// executionState maps a finished result onto its progress state. A failed or
// errored result killed by a deadline is timed out, as the final report says.
func executionState(result FixtureResult) ExecutionState {
	state := statusExecutionState(result.Status)
	if result.TimedOut && (state == ExecutionFailed || state == ExecutionErrored) {
		return ExecutionTimedOut
	}
	return state
}

func statusExecutionState(status task.Status) ExecutionState {
	switch status {
	case task.StatusPASS, task.StatusSuccess:
		return ExecutionPassed
	case task.StatusFAIL, task.StatusFailed:
		return ExecutionFailed
	case task.StatusERR:
		return ExecutionErrored
	case task.StatusWarning:
		return ExecutionWarned
	case task.StatusSKIP:
		return ExecutionSkipped
	case task.StatusCancelled:
		return ExecutionCancelled
	case task.StatusRunning:
		return ExecutionRunning
	default:
		return ExecutionQueued
	}
}

func executionKind(node *FixtureNode) ExecutionKind {
	switch node.Type {
	case FileNode:
		return ExecutionKindFile
	case SectionNode:
		return ExecutionKindSection
	case TableNode:
		return ExecutionKindTable
	}
	if node.Test == nil {
		return ExecutionKindCommand
	}
	switch node.Test.KindName() {
	case RunnerKindTest:
		return ExecutionKindTest
	case RunnerKindLint:
		return ExecutionKindLint
	case "ai":
		return ExecutionKindAI
	}
	return ExecutionKindCommand
}

func executionKey(node *FixtureNode, parentKey, workDir string, ordinal int) string {
	if node.Origin == nil {
		return fmt.Sprintf("%s/%s:%d", parentKey, executionKind(node), ordinal)
	}
	file := filepath.Clean(node.Origin.File)
	if workDir != "" {
		if relative, err := filepath.Rel(workDir, file); err == nil {
			file = relative
		}
	}
	file = filepath.ToSlash(file)
	return fmt.Sprintf("%s/%s|%s|%s|table:%d|row:%d|line:%d|ordinal:%d",
		parentKey, file, node.Origin.SectionPath, node.Origin.Kind, node.Origin.TableIndex, node.Origin.RowIndex, node.Origin.Line, ordinal)
}

func rollupExecutionNode(node *ExecutionNode) ExecutionState {
	if len(node.Children) == 0 {
		return node.State
	}
	states := make([]ExecutionState, 0, len(node.Children))
	for _, child := range node.Children {
		states = append(states, rollupExecutionNode(child))
	}
	if node.Foreach != nil {
		node.Foreach.Completed = 0
		for _, child := range node.Children {
			if child.FinishedAt != nil {
				node.Foreach.Completed++
			}
		}
		return node.State
	}
	node.State = rolledState(states)
	node.StartedAt, node.FinishedAt = executionBounds(node.Children)
	if node.StartedAt != nil && node.FinishedAt != nil {
		node.Duration = node.FinishedAt.Sub(*node.StartedAt)
	}
	return node.State
}

func rolledState(states []ExecutionState) ExecutionState {
	if containsExecutionState(states, ExecutionWaiting) && !containsExecutionState(states, ExecutionRunning) {
		return ExecutionWaiting
	}
	if containsExecutionState(states, ExecutionRunning) ||
		(containsTerminalState(states) && containsExecutionState(states, ExecutionQueued)) {
		return ExecutionRunning
	}
	if allExecutionState(states, ExecutionQueued) {
		return ExecutionQueued
	}
	for _, state := range []ExecutionState{ExecutionErrored, ExecutionFailed, ExecutionTimedOut, ExecutionCancelled, ExecutionWarned} {
		if containsExecutionState(states, state) {
			return state
		}
	}
	if allExecutionState(states, ExecutionSkipped) {
		return ExecutionSkipped
	}
	return ExecutionPassed
}

func executionBounds(children []*ExecutionNode) (*time.Time, *time.Time) {
	var started, finished *time.Time
	allFinished := true
	for _, child := range children {
		if child.StartedAt != nil && (started == nil || child.StartedAt.Before(*started)) {
			value := *child.StartedAt
			started = &value
		}
		if child.FinishedAt == nil {
			allFinished = false
			continue
		}
		if finished == nil || child.FinishedAt.After(*finished) {
			value := *child.FinishedAt
			finished = &value
		}
	}
	if !allFinished {
		finished = nil
	}
	return started, finished
}

func summarizeExecution(root *ExecutionNode) ExecutionSummary {
	var summary ExecutionSummary
	walkExecution(root, func(node *ExecutionNode) {
		if !isWorkNode(node) {
			return
		}
		summary.Total++
		switch node.State {
		case ExecutionQueued:
			summary.Queued++
		case ExecutionRunning:
			summary.Running++
		case ExecutionWaiting:
			summary.Waiting++
		case ExecutionPassed:
			summary.Passed++
		case ExecutionFailed:
			summary.Failed++
		case ExecutionErrored:
			summary.Errored++
		case ExecutionWarned:
			summary.Warned++
		case ExecutionSkipped:
			summary.Skipped++
		case ExecutionCancelled:
			summary.Cancelled++
		case ExecutionTimedOut:
			summary.TimedOut++
		}
	})
	return summary
}

func isWorkNode(node *ExecutionNode) bool {
	return len(node.Children) == 0 && node.Kind != ExecutionKindFile && node.Kind != ExecutionKindSection && node.Kind != ExecutionKindTable && node.Kind != ExecutionKindRoot
}

func containsTerminalState(states []ExecutionState) bool {
	for _, state := range states {
		if state != ExecutionQueued && state != ExecutionRunning && state != ExecutionWaiting {
			return true
		}
	}
	return false
}

func containsExecutionState(states []ExecutionState, target ExecutionState) bool {
	for _, state := range states {
		if state == target {
			return true
		}
	}
	return false
}

func allExecutionState(states []ExecutionState, target ExecutionState) bool {
	if len(states) == 0 {
		return false
	}
	for _, state := range states {
		if state != target {
			return false
		}
	}
	return true
}

func walkExecution(node *ExecutionNode, visit func(*ExecutionNode)) {
	visit(node)
	for _, child := range node.Children {
		walkExecution(child, visit)
	}
}

func cloneExecutionNode(node *ExecutionNode) *ExecutionNode {
	clone := *node
	clone.Origin = cloneOrigin(node.Origin)
	clone.StartedAt = cloneTime(node.StartedAt)
	clone.FinishedAt = cloneTime(node.FinishedAt)
	clone.PIDs = slices.Clone(node.PIDs)
	clone.Traces = slices.Clone(node.Traces)
	clone.Metadata = maps.Clone(node.Metadata)
	if node.Foreach != nil {
		foreach := *node.Foreach
		clone.Foreach = &foreach
	}
	clone.Children = make([]*ExecutionNode, len(node.Children))
	for i, child := range node.Children {
		clone.Children[i] = cloneExecutionNode(child)
	}
	return &clone
}

func cloneOrigin(origin *FixtureOrigin) *FixtureOrigin {
	if origin == nil {
		return nil
	}
	clone := *origin
	return &clone
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}
