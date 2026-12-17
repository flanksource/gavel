package follow

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/bulk"
	"github.com/flanksource/gavel/todos/run"
)

// Spec is a followed batch: the TODOs to run one after another, and what every
// one of their runs shares.
type Spec struct {
	Targets  []bulk.Target
	Options  run.Options
	Policy   Policy
	Registry *run.Registry
}

// Run follows each target's run to completion in turn and reports each as an
// item of the result. A run that fails is that item's failure and the loop moves
// on; an interrupt fails the interrupted item, leaves the rest unrun and stops;
// any other error — a resolution every run shares — aborts the batch.
func Run(ctx context.Context, spec Spec) (bulk.Result, error) {
	if spec.Registry == nil {
		return bulk.Result{}, fmt.Errorf("follow: a run registry is required")
	}
	result := bulk.Result{Action: "run", Results: make([]bulk.ItemResult, 0, len(spec.Targets))}
	// Every run is told the whole selection, so a triage pass can see which
	// backlog entries are having their verdicts decided alongside it.
	batch := make([]string, 0, len(spec.Targets))
	for _, target := range spec.Targets {
		batch = append(batch, todos.TODOReference(target.Todo))
	}
	for i, target := range spec.Targets {
		fmt.Println(clicky.Text(fmt.Sprintf("=== TODO %d/%d: %s ===", i+1, len(spec.Targets), target.Todo.Filename()), "text-blue-600 font-bold").ANSI())
		item, err := followOne(ctx, spec, target, batch)
		item.Ref, item.Title, item.Dir = target.Ref, target.Todo.Title, target.Todo.CWD
		var failure *Failure
		switch {
		case err == nil:
		case errors.Is(err, ErrInterrupted):
			fmt.Println(clicky.Text("Execution interrupted by user", "text-red-600 font-bold").ANSI())
			item.Error = err.Error()
			appendItem(&result, item)
			skipRemaining(&result, spec.Targets[i+1:])
			return result, nil
		case errors.As(err, &failure):
			logger.Errorf("TODO execution failed: %v", failure.Err)
			item.Error = failure.Err.Error()
		default:
			return result, err
		}
		appendItem(&result, item)
	}
	return result, nil
}

func followOne(ctx context.Context, spec Spec, target bulk.Target, batch []string) (bulk.ItemResult, error) {
	dir := strings.TrimSpace(target.Todo.CWD)
	if !filepath.IsAbs(dir) {
		return bulk.ItemResult{}, &Failure{Todo: target.Todo, Err: fmt.Errorf("names no absolute workspace directory (got %q)", dir)}
	}
	opts := spec.Options
	opts.Batch = batch
	return Step(ctx, run.Request{
		Provider: target.Provider, Registry: spec.Registry, Todo: target.Todo,
		Dir: filepath.Clean(dir), Options: opts,
	}, spec.Policy)
}

func appendItem(result *bulk.Result, item bulk.ItemResult) {
	if item.Error != "" {
		result.Failed++
	} else {
		result.Applied++
	}
	result.Results = append(result.Results, item)
}

func skipRemaining(result *bulk.Result, rest []bulk.Target) {
	for _, target := range rest {
		appendItem(result, bulk.ItemResult{Ref: target.Ref, Title: target.Todo.Title, Dir: target.Todo.CWD, Error: "not run: the batch was interrupted"})
	}
}
