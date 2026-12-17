package main

import (
	"context"
	"fmt"

	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/todos/bulk"
)

// failOnBulkFailures wraps the entity layer's render hook so a bulk result
// that reports failed items still renders in full — every item, the ones that
// landed included — and then fails the command. A bulk action answers a partial
// batch with a result rather than an error (see bulk.Result), which over HTTP
// is a 200 carrying per-item errors; at a terminal or in a script it must be a
// non-zero exit, or `gavel todo check` would pass a TODO that failed.
//
// A result that reports its own failure, like a PR status that is not green,
// fails the command the same way: `gavel pr status` is a verification gate.
func failOnBulkFailures() {
	render := entity.RenderResult
	entity.RenderResult = func(ctx context.Context, result any) error {
		if err := render(ctx, result); err != nil {
			return err
		}
		if failing, ok := result.(interface{ Failure() error }); ok {
			return failing.Failure()
		}
		return bulkFailure(result)
	}
}

// bulkFailure is the error a rendered bulk result with failed items exits with.
func bulkFailure(rendered any) error {
	var result bulk.Result
	switch value := rendered.(type) {
	case bulk.Result:
		result = value
	case *bulk.Result:
		if value == nil {
			return nil
		}
		result = *value
	default:
		return nil
	}
	if result.Failed == 0 {
		return nil
	}
	return fmt.Errorf("%s: %d of %d TODOs failed", result.Action, result.Failed, result.Applied+result.Failed)
}
