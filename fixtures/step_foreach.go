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
	type itemRun struct {
		result            FixtureResult
		outputs, reported map[string]any
	}
	runs := make([]itemRun, len(items))
	limit := max(step.Spec.Concurrency, 1)
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, value := range items {
		item := step.forItem(i, value)
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			runs[i].result = foreachCancelled(item, context.Cause(ctx))
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			result, outputs := runItem(ctx, kind, item)
			runs[i] = itemRun{result: result, outputs: outputs, reported: reportOutputs(kind, outputs)}
		}()
	}
	wg.Wait()

	outputs := map[string]any{"items": make([]any, len(runs)), "count": len(runs)}
	reported := map[string]any{"items": make([]any, len(runs)), "count": len(runs)}
	children := make([]*FixtureNode, len(runs))
	results := make([]FixtureResult, len(runs))
	for i, run := range runs {
		outputs["items"].([]any)[i], reported["items"].([]any)[i] = run.outputs, run.reported
		children[i] = &FixtureNode{Name: run.result.Name, Type: TestNode, Results: &runs[i].result}
		results[i] = run.result
	}
	result := foreachVerdict(step, results)
	result.Children = children
	if err := step.Scope.SetOutputs(step.Spec.ID, outputs, reported); err != nil {
		result = result.Errorf(err, "record outputs")
	}
	result = withRecordWarnings(result, step.Scope.takeRecordWarnings())
	stampStepMetadata(&result, step.Spec, reported, map[string]ExportRecord{}, nil, nil)
	return result
}

// runItem renders the item's config and runs its attempts, wait and cel,
// returning its result — named for its child node — and outputs.
func runItem(ctx context.Context, kind Kind, item *StepContext) (FixtureResult, map[string]any) {
	var result FixtureResult
	var outputs map[string]any
	if err := renderStepConfig(kind, item); err != nil {
		result = stepError(item, err)
	} else if run, err := runAttempts(ctx, kind, item); err != nil {
		result = stepError(item, err)
	} else {
		result, outputs = run.result, run.outputs
		if result.CELVars != nil {
			result.CELVars = item.Scope.reportedVars(result.CELVars, outputs, reportOutputs(kind, outputs))
		}
		stampStepMetadata(&result, item.Spec, reportOutputs(kind, outputs), map[string]ExportRecord{}, run.waited, run.attempts)
		result = recordFinalAttempt(result, run.attempts)
	}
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
	item.Test.Name = fmt.Sprintf("%d: %s", index, foreachItemName(value))
	item.evidence = nil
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
