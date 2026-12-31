package fixtures

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gomplate/v4"
)

// foreachNameRunes bounds an item's JSON in its child node's name.
const foreachNameRunes = 80

type ForeachProgress struct {
	Completed int `json:"completed"`
	Count     int `json:"count"`
}

type foreachItem struct {
	step              *StepContext
	node              *FixtureNode
	input             json.RawMessage
	outputs, reported map[string]any
}

// runForeach runs the step once per item of its `foreach:` list, up to
// `concurrency:` at a time: each item renders the step's config with `item`
// and `index` in scope and runs its attempts, wait and cel (runAttempts) as a
// child node. Every item runs whatever another's verdict; the step takes the
// worst of them, and its outputs are {items: [each item's outputs], count}.
// An item the run's cancellation or the step's timeout stopped before it
// started is skipped.
func runForeach(ctx context.Context, kind Kind, step *StepContext) FixtureResult {
	items, err := evalForeach(step)
	if err != nil {
		return stepError(step, err)
	}
	tracked := fixtureExecution(ctx)
	runs := make([]foreachItem, len(items))
	for i, value := range items {
		input, err := json.Marshal(value)
		if err != nil {
			return stepError(step, fmt.Errorf("encode foreach item %d: %w", i, err))
		}
		item := step.forItem(i, value)
		child := &FixtureNode{Name: item.Test.Name, Type: TestNode, Test: &item.Test}
		if tracked != nil {
			child.Origin = tracked.node.Origin
		}
		runs[i] = foreachItem{step: item, node: child, input: scrubbed(step.Scope, json.RawMessage(input))}
	}
	if tracked != nil {
		if err := tracked.tracker.addIterations(ctx, tracked.node, runs); err != nil {
			return stepError(step, err)
		}
	}
	if err := runItems(ctx, kind, tracked, runs, max(step.Spec.Concurrency, 1)); err != nil {
		return stepError(step, err)
	}
	return finishForeach(step, runs)
}

func runItems(ctx context.Context, kind Kind, tracked *trackedFixture, items []foreachItem, limit int) error {
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	errs := make([]error, len(items))
	for i := range items {
		item := &items[i]
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			errs[i] = item.execute(ctx, kind, tracked)
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			errs[i] = item.execute(ctx, kind, tracked)
		}()
	}
	wg.Wait()
	return errors.Join(errs...)
}

func (item *foreachItem) execute(ctx context.Context, kind Kind, tracked *trackedFixture) error {
	var result FixtureResult
	if ctx.Err() != nil {
		result = foreachCancelled(item.step, context.Cause(ctx))
	} else {
		ctx = withFixtureTask(ctx, nil)
		if tracked != nil {
			if err := tracked.tracker.Start(ctx, item.node); err != nil {
				return err
			}
			ctx = tracked.tracker.bindFixture(ctx, item.node)
			item.step.Opts.Progress = fixtureProgressFromContext(ctx)
		}
		result, item.outputs = runItem(ctx, kind, item.step)
		item.reported = reportOutputs(kind, item.outputs)
	}
	result = item.step.Scope.scrubResult(result)
	result.Metadata["iteration"] = item.step.Iteration.Index
	result.Metadata["iterationInput"] = item.input
	item.node.Results = &result
	if tracked != nil {
		return tracked.tracker.Complete(context.WithoutCancel(ctx), item.node, result)
	}
	return nil
}

func finishForeach(step *StepContext, runs []foreachItem) FixtureResult {
	outputs := map[string]any{"items": make([]any, len(runs)), "count": len(runs)}
	reported := map[string]any{"items": make([]any, len(runs)), "count": len(runs)}
	results := make([]FixtureResult, len(runs))
	children := make([]*FixtureNode, len(runs))
	for i, run := range runs {
		outputs["items"].([]any)[i], reported["items"].([]any)[i] = run.outputs, run.reported
		results[i] = *run.node.Results
		children[i] = run.node
	}
	result := foreachVerdict(step, results)
	result.Children = children
	if err := step.Scope.SetOutputs(step.Spec.ID, outputs, reported); err != nil {
		result = result.Errorf(err, "record outputs")
	}
	result = withRecordWarnings(result, step.Scope.takeRecordWarnings())
	stampStepMetadata(&result, step.Spec, reported, map[string]ExportRecord{}, nil, nil)
	result.Metadata["foreach"] = ForeachProgress{Completed: len(runs), Count: len(runs)}
	return result
}

// runItem renders the item's config and runs its attempts, wait and cel,
// returning its result — named for its child node — and outputs.
func runItem(ctx context.Context, kind Kind, item *StepContext) (FixtureResult, map[string]any) {
	var result FixtureResult
	var outputs map[string]any
	var resolved *ResolvedSource
	var run stepRun
	err := renderStepConfig(kind, item)
	if err == nil {
		resolved = item.resolveSource(ctx)
		run, err = runAttempts(ctx, kind, item)
	}
	if err != nil {
		result = stepError(item, err)
	} else {
		result, outputs = run.result, run.outputs
		if result.CELVars != nil {
			result.CELVars = item.Scope.reportedVars(result.CELVars, outputs, reportOutputs(kind, outputs))
		}
		stampStepMetadata(&result, item.Spec, reportOutputs(kind, outputs), map[string]ExportRecord{}, run.waited, run.attempts)
		result = recordFinalAttempt(result, run.attempts)
	}
	result.ResolvedSource = resolved
	result.Name = item.Test.Name
	result.Test.Name = item.Test.Name
	return result, outputs
}

// forItem is the step's context for one foreach item: the same scope and
// spec, its config still unrendered, with the item bound as its Iteration
// and its node named `<index>: <item>`.
func (s *StepContext) forItem(index int, value any) *StepContext {
	item := *s
	item.Iteration = &Iteration{Index: index, Value: value}
	item.Test.Name = fmt.Sprintf("%d: %s", index, foreachItemName(scrubbed(s.Scope, value)))
	item.evidence, item.given = nil, &given{}
	return &item
}

// foreachItemName shows an item in its node's name: a string as itself,
// anything else as compact JSON, cut to foreachNameRunes.
func foreachItemName(value any) string {
	name, ok := value.(string)
	if !ok {
		raw, err := json.Marshal(value)
		if err != nil {
			name = fmt.Sprintf("%v", value)
		} else {
			name = string(raw)
		}
	}
	if runes := []rune(name); len(runes) > foreachNameRunes {
		name = string(runes[:foreachNameRunes-1]) + "…"
	}
	return name
}

// evalForeach is the step's foreach list, evaluated over the roots its `if:`
// sees.
func evalForeach(step *StepContext) ([]any, error) {
	expression := step.Spec.Foreach
	vars := stepCELVars(nil, step.Scope)
	done := WatchRecordedReads(vars, expression)
	output, err := gomplate.RunExpression(vars, gomplate.Template{Expression: expression, CelEnvs: ANSICelFunctions()})
	if err = errors.Join(err, done()); err != nil {
		return nil, fmt.Errorf("step %s: foreach %s: %w", stepLabel(step), expression, err)
	}
	plain, err := PlainValue(output)
	if err != nil {
		return nil, fmt.Errorf("step %s: foreach %s: %w", stepLabel(step), expression, err)
	}
	items, ok := plain.([]any)
	if !ok {
		return nil, fmt.Errorf("step %s: foreach %s returned %T, want a list", stepLabel(step), expression, plain)
	}
	return items, nil
}

// foreachCancelled is an item the run's cancellation or the step's timeout
// stopped before it started.
func foreachCancelled(item *StepContext, cause error) FixtureResult {
	result := normalizeResult(FixtureResult{Status: task.StatusSKIP, Error: fmt.Sprintf("skipped (foreach cancelled: %v)", cause)}, item)
	result.Test.Name = item.Test.Name
	stampStepMetadata(&result, item.Spec, nil, map[string]ExportRecord{}, nil, nil)
	return result
}

// foreachVerdict is the step's result over its items': the worst status —
// ERR over FAIL over a warning over a pass, skipped items counting as neither
// — and, when any failed, how many and the first one's error.
func foreachVerdict(step *StepContext, items []FixtureResult) FixtureResult {
	result := normalizeResult(FixtureResult{Status: task.StatusPASS}, step)
	var failed []FixtureResult
	warned := false
	for _, item := range items {
		switch {
		case isFailureStatus(item.Status):
			failed = append(failed, item)
		case item.Status == task.StatusWarning:
			warned = true
		}
	}
	switch {
	case len(failed) > 0:
		result.Status = task.StatusFAIL
		for _, item := range failed {
			if item.Status == task.StatusERR {
				result.Status = task.StatusERR
			}
		}
		first := failed[0]
		result.Error = fmt.Sprintf("%d of %d item(s) failed: %s: %s", len(failed), len(items), first.Name, firstLine(first.Error))
	case warned:
		result.Status = task.StatusWarning
	}
	return result
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}
