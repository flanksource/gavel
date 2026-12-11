package fixtures

import (
	"context"
	"errors"

	"github.com/flanksource/gavel/remote/targetapi"
)

func prepareExecutable(ctx context.Context, kind Kind, step *StepContext, runner targetapi.Target) (func(context.Context) error, error) {
	prepare, ok := kind.(ExecutableKind)
	if !ok || step.Opts.PreparedExecutable != "" {
		return func(context.Context) error { return nil }, nil
	}
	executable, cleanup, err := prepare.PrepareExecutable(ctx, step, runner)
	if cleanup == nil {
		cleanup = func(context.Context) error { return nil }
	}
	if err != nil {
		return nil, errors.Join(err, cleanup(context.WithoutCancel(ctx)))
	}
	step.Opts.PreparedExecutable = executable
	return cleanup, nil
}
