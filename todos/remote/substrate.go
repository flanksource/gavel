package remote

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/agent"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/google/uuid"
)

type SubstrateRunner struct {
	agent.Runner
	TodoID uuid.UUID
	// TakeOver is the sandbox run of the todo's step that a serve before this one started and
	// detached from, which Run takes over instead of starting a run; nil starts one.
	TakeOver uuid.UUID
}

func (r *SubstrateRunner) Run(ctx context.Context, run lifecycle.RemoteRun) (promptrun.Result, error) {
	id := uuid.New()
	if r.TakeOver != uuid.Nil {
		id = r.TakeOver
	}
	task := agent.Task{ID: id, Spec: sandbox.RunSpec{TodoID: &r.TodoID}, PublishBranch: sandbox.RunBranch(r.TodoID, id), TakeOver: r.TakeOver != uuid.Nil}
	if setup := run.Input.Resolved.Spec.Setup; setup != nil && setup.Checkout != nil {
		if wt := setup.Checkout.Worktree; wt != nil && wt.Mode == shell.WorktreeBranch && sandbox.RunBranchOf(r.TodoID, wt.Branch) {
			task.PublishBranch, task.Continue = wt.Branch, true
		}
	}
	return execute(ctx, &r.Runner, task, run)
}

// RunPR bundles the base for comparison. PR hooks alone push verified turns.
func RunPR(ctx context.Context, r *agent.Runner, run lifecycle.RemoteRun, base string) (promptrun.Result, error) {
	record := run.Input.Record
	return execute(ctx, r, agent.Task{ID: record.PromptRunID, Spec: sandbox.RunSpec{Step: record.SpecProfile}, BundleRef: base}, run)
}

func execute(ctx context.Context, r *agent.Runner, task agent.Task, run lifecycle.RemoteRun) (promptrun.Result, error) {
	if pr := run.Hooks.PR; pr != nil {
		task.Spec.Ref, task.Spec.SHA, task.Spec.PR = fmt.Sprintf("refs/pull/%d/head", pr.Number), pr.Target.HeadSHA, pr.URL
	}
	run.Hooks.Author = r.Author
	data, err := json.Marshal(run.Hooks)
	if err != nil {
		return promptrun.Result{}, fmt.Errorf("encode run hooks: %w", err)
	}
	task.Input, task.RunAPI = run.Input, true
	task.Input.HostData = data
	return r.Execute(ctx, task)
}
