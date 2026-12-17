package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/follow"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/run"
	"github.com/flanksource/gavel/todos/types"
	"github.com/spf13/cobra"
)

type TodosPlanApproveOptions struct {
	TodoTargetOptions
	Run bool `flag:"run" help:"Implement the approved plan immediately"`
}

type TodosPlanReviseOptions struct {
	TodoTargetOptions
	Feedback string `flag:"feedback" required:"true" help:"Change request for the agent to fold into the plan"`
}

// The review commands hang under the todo entity's `plan` action, which
// dispatches the plan step; these act on the plan it produced. They are plain
// commands, not entity operations: they follow their run in this terminal.
func init() {
	clicky.RegisterSubCommandFn("todo/plan", addTodoPlanCommands, clicky.SubCommandOptions{Plain: true})
}

func addTodoPlanCommands(plan *cobra.Command) {
	plan.Long = `Plan TODOs with the lifecycle's plan step, then act on a plan awaiting review:
approve (the plan becomes the one a run implements, optionally chaining that run
with --run), reject (the plan stays in history but is no longer active, so the
pending todo can be planned again) and revise (the agent folds your --feedback into
the plan and returns it to review). Recover backfills the plan from the todo's
latest terminal plan-step run; to write one yourself use 'gavel todo edit --plan'.`
	plan.Example = `  gavel todo plan 3f2a1b
  gavel todo plan approve 3f2a1b --run
  gavel todo plan reject 3f2a1b
  gavel todo plan revise 3f2a1b --feedback "split the migration into two steps"
  gavel todo plan recover 3f2a1b`
	clicky.AddNamedCommand("approve", plan, TodosPlanApproveOptions{}, func(opts TodosPlanApproveOptions) (any, error) { return nil, runTodosPlanApprove(opts) }).
		Short = "Approve a plan awaiting review, optionally implementing it with --run"
	clicky.AddNamedCommand("reject", plan, TodoTargetOptions{}, func(opts TodoTargetOptions) (any, error) { return nil, runTodosPlanReject(opts) }).
		Short = "Reject a plan awaiting review; the TODO returns to pending"
	clicky.AddNamedCommand("revise", plan, TodosPlanReviseOptions{}, func(opts TodosPlanReviseOptions) (any, error) { return nil, runTodosPlanRevise(opts) }).
		Short = "Have the agent fold --feedback into a plan awaiting review"
	clicky.AddNamedCommand("recover", plan, TodoTargetOptions{}, func(opts TodoTargetOptions) (any, error) { return nil, runTodosPlanRecover(opts) }).
		Short = "Backfill a TODO's plan from its latest terminal plan-step run"
}

func resolvePlanTODO(ctx context.Context, target TodoTargetOptions) (string, todos.Provider, *types.TODO, error) {
	ref, err := target.One()
	if err != nil {
		return "", nil, nil, err
	}
	workDir, err := processWorkingDir()
	if err != nil {
		return "", nil, nil, fmt.Errorf("failed to get working directory: %w", err)
	}
	provider, err := newTodosProvider(workDir)
	if err != nil {
		return "", nil, nil, err
	}
	todo, err := resolveWorkspaceTODO(ctx, provider, workDir, ref)
	if err != nil {
		return "", nil, nil, fmt.Errorf("failed to discover TODOs: %w", err)
	}
	return workDir, provider, todo, nil
}

// resolveReviewTODO loads the todo named by target and confirms it is in
// review — the precondition for every plan action but recover — and that its
// provider stores plan reviews.
func resolveReviewTODO(ctx context.Context, target TodoTargetOptions) (string, todos.Provider, todos.PlanReviewProvider, *types.TODO, error) {
	workDir, provider, todo, err := resolvePlanTODO(ctx, target)
	if err != nil {
		return "", nil, nil, nil, err
	}
	if todo.Status != types.StatusReview {
		return "", nil, nil, nil, fmt.Errorf("todo is not awaiting plan review (status: %s)", todo.Status)
	}
	reviewer, ok := provider.(todos.PlanReviewProvider)
	if !ok {
		return "", nil, nil, nil, fmt.Errorf("native PostgreSQL TODO provider does not support durable plan review")
	}
	return workDir, provider, reviewer, todo, nil
}

func runTodosPlanRecover(target TodoTargetOptions) error {
	ctx := context.Background()
	_, provider, todo, err := resolvePlanTODO(ctx, target)
	if err != nil {
		return err
	}
	recovery, ok := provider.(todos.PlanRecoveryProvider)
	if !ok {
		return fmt.Errorf("native PostgreSQL TODO provider does not support durable plan recovery")
	}
	todo, err = recovery.RecoverPlan(ctx, todo)
	if err != nil {
		return err
	}
	logger.Infof("Recovered plan for %s — %s", todo.Filename(), todo.Status.Pretty().ANSI())
	return nil
}

// followTodoStep follows one step run for a plan action in this terminal; a var
// so the review transitions can be tested without spawning an agent.
var followTodoStep = func(ctx context.Context, workDir string, todo *types.TODO, provider todos.Provider, opts run.Options) error {
	_, err := follow.Step(ctx, run.Request{Provider: provider, Registry: run.Shared(), Todo: todo, Dir: workDir, Options: opts},
		follow.Policy{AllowCommit: true})
	return err
}

func runTodosPlanApprove(target TodosPlanApproveOptions) error {
	ctx := context.Background()
	workDir, provider, reviewer, todo, err := resolveReviewTODO(ctx, target.TodoTargetOptions)
	if err != nil {
		return err
	}
	// Read the plan's prompt run before approving: the approval retires it, and it
	// is the record of the runtime the implement run continues.
	planRun, err := run.PriorRun(ctx, provider, todo)
	if err != nil {
		return err
	}
	// The implement run is placed in the lifecycle before the plan is approved,
	// so a continuation the lifecycle refuses changes nothing. It is a fresh turn
	// rather than a continuation of the planning conversation; only the runtime
	// the plan run resolved carries over.
	var opts run.Options
	if target.Run {
		opts, err = run.Continue(run.Continuation{
			Dir: workDir, Provider: provider, Todo: todo, Prior: planRun,
			Override: run.Options{Host: lifecycle.HostCLI}, Step: string(types.RunPhase),
		})
		if err != nil {
			return err
		}
	}
	todo, err = reviewer.ApprovePlan(ctx, todo, "gavel-cli", "")
	if err != nil {
		return err
	}
	logger.Infof("Approved plan for %s", todo.Filename())
	if !target.Run {
		logger.Infof("Run it with: gavel todo run %s --follow", todo.DisplayID())
		return nil
	}
	return followTodoStep(ctx, workDir, todo, provider, opts)
}

func runTodosPlanReject(target TodoTargetOptions) error {
	ctx := context.Background()
	_, _, reviewer, todo, err := resolveReviewTODO(ctx, target)
	if err != nil {
		return err
	}
	todo, err = reviewer.RejectPlan(ctx, todo, "gavel-cli", "")
	if err != nil {
		return err
	}
	logger.Infof("Rejected plan for %s — back to pending", todo.Filename())
	return nil
}

func runTodosPlanRevise(target TodosPlanReviseOptions) error {
	feedback := strings.TrimSpace(target.Feedback)
	if feedback == "" {
		return fmt.Errorf("--feedback is required")
	}
	ctx := context.Background()
	workDir, provider, reviewer, todo, err := resolveReviewTODO(ctx, target.TodoTargetOptions)
	if err != nil {
		return err
	}
	// Read the plan's prompt run before the revision transition retires it.
	planRun, err := run.PriorRun(ctx, provider, todo)
	if err != nil {
		return err
	}
	// Revise re-enters the plan step on the plan run's own runtime. When that
	// runtime can continue the recorded session it resumes it with the feedback as
	// the next turn; otherwise it plans afresh with the feedback in the prompt.
	opts, err := run.Revise(ctx, run.Continuation{
		Dir: workDir, Provider: provider, Todo: todo, Prior: planRun,
		Override: run.Options{Host: lifecycle.HostCLI}, Step: string(types.PlanPhase),
	}, feedback)
	if err != nil {
		return err
	}
	todo, err = reviewer.RequestPlanRevision(ctx, todo, "gavel-cli", feedback)
	if err != nil {
		return err
	}
	if !opts.Resume {
		if todo.Prompt, err = run.RevisionPrompt(ctx, workDir, feedback); err != nil {
			return err
		}
	}
	if err := followTodoStep(ctx, workDir, todo, provider, opts); err != nil {
		return fmt.Errorf("revise plan: %w", err)
	}
	logger.Infof("Revised plan for %s — %s", todo.Filename(), todo.Status.Pretty().ANSI())
	return nil
}
