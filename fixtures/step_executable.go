package fixtures

import (
	"context"
	"errors"

	"github.com/flanksource/gavel/remote/runnerapi"
)

func prepareExecutable(ctx context.Context, kind Kind, step *StepContext, runner runnerapi.Runner) (func(context.Context) error, error) {
	prepare, ok := kind.(ExecutableKind)
	if !ok || step.Opts.PreparedExecutable != "" {
		return func(context.Context) error { return nil }, nil
	}
	if step.evidence == nil {
		step.evidence = newStepEvidence(ctx, step.Opts.Progress)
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
