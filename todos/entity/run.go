package entity

import (
	"context"
	"fmt"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/todos/bulk"
	"github.com/flanksource/gavel/todos/follow"
)

// runAction is `run`. Without --follow it dispatches each TODO's step and
// returns the session it started under, as plan and triage do. With --follow
// it runs them one after another in the terminal it was started from, each to
// its outcome, answering approvals there.
func (d Deps) runAction(hints entity.MCPToolHints) clicky.EntityBulkAction {
	return clicky.BulkActionWithContext("run", func(ctx context.Context, ids []string, raw map[string]string) (bulk.Result, error) {
		flags, err := clicky.BuildOpts[bulk.StepRunFlags](raw)
		if err != nil {
			return bulk.Result{}, rejected(err)
		}
		if err := validateRun(ctx, flags); err != nil {
			return bulk.Result{}, rejected(err)
		}
		if flags.Follow {
			return d.followRun(ctx, ids, flags)
		}
		build := func(ctx context.Context, flags bulk.StepRunFlags, batch []string) (bulk.ItemFunc, error) {
			step := strings.TrimSpace(flags.Step)
			if step == "" {
				step = "run"
			}
			return d.startRun(ctx, bulk.RunSpec{Step: step, Flags: flags.RunFlags, Batch: batch, ForbidCommits: !flags.Commit})
		}
		return apply(ctx, d, "run", ids, raw, build, nil)
	}).
		WithShort("Run a lifecycle step for many TODOs; --follow runs them in this terminal").
		WithFlags(bulk.StepRunFlags{}).
		WithToolHints(hints)
}

// validateRun rejects what no surface can honour: following needs a terminal to
// follow in, and a dry run prints its resolution there.
func validateRun(ctx context.Context, flags bulk.StepRunFlags) error {
	if err := flags.Validate(); err != nil {
		return err
	}
	if flags.Follow && entity.OperationSurfaceFromContext(ctx) != "cli" {
		return fmt.Errorf("--follow runs in the terminal that started it and is only available from the CLI")
	}
	if flags.DryRun && !flags.Follow {
		return fmt.Errorf("--dry-run prints the resolved run in the terminal; add --follow")
	}
	return nil
}

// followRun resolves the selection and follows each TODO's run to completion.
// Without --step the lifecycle picks each TODO's next step.
func (d Deps) followRun(ctx context.Context, ids []string, flags bulk.StepRunFlags) (bulk.Result, error) {
	targets, unresolved, err := bulk.Resolve(ctx, d.lookup, ids)
	if err != nil {
		return bulk.Result{}, rejected(err)
	}
	opts, err := bulk.DefaultRunResolver(ctx, bulk.RunRequest{Step: strings.TrimSpace(flags.Step), Flags: flags.RunFlags})
	if err != nil {
		return bulk.Result{}, err
	}
	result, err := follow.Run(ctx, follow.Spec{
		Targets: targets, Options: opts, Registry: d.Registry,
		Policy: follow.Policy{DryRun: flags.DryRun, AllowCommit: flags.Commit},
	})
	if err != nil {
		return bulk.Result{}, err
	}
	for _, missing := range unresolved {
		result.Failed++
		result.Results = append(result.Results, missing)
	}
	return result, nil
}
