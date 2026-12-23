// Takes over, for the serve that starts after a deploy, the agent runs the serve before it left
// running: each todo step runs on through this serve, as the user who started it.
package ui

import (
	"context"
	"fmt"

	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/remote"
	"github.com/flanksource/gavel/todos/run"
)

// TakeOverRun takes over detached, one of the organization's agent runs that runs on in its
// environment with no serve following it, so its todo's step runs on through this serve as the
// user who started it: its prompt run and sandbox run carry on, and the step's outcome is
// recorded once it ends. The take-over is recorded on the sandbox run first, so no later pass
// takes it over again.
func (s *Server) TakeOverRun(ctx context.Context, detached sandbox.DetachedRun) error {
	if detached.Org != s.org {
		return fmt.Errorf("take over sandbox run %s: it is organization %s's, not %s's", detached.SandboxRun, detached.Org, s.org)
	}
	if detached.Todo == nil || detached.Repo == nil || detached.User == nil {
		return fmt.Errorf("take over sandbox run %s: it names no todo, repository or user to run its step as", detached.SandboxRun)
	}
	if !s.hasAgentSandbox() {
		return fmt.Errorf("take over sandbox run %s: %w", detached.SandboxRun, errAgentRunsNeedSubstrate)
	}
	var step string
	if err := s.orgDB.WithContext(ctx).Raw(`SELECT step_kind FROM todo_issue_prompt_runs WHERE prompt_run_id = ?`, detached.PromptRun).Scan(&step).Error; err != nil {
		return fmt.Errorf("take over sandbox run %s: find the step of prompt run %s: %w", detached.SandboxRun, detached.PromptRun, err)
	}
	if step == "" {
		return fmt.Errorf("take over sandbox run %s: prompt run %s is no todo step's", detached.SandboxRun, detached.PromptRun)
	}
	// Who started the run is the user it runs as; their role isn't kept, so they act as a member.
	ctx = tenant.WithScope(ctx, tenant.Scope{OrgID: detached.Org, UserID: detached.User, Role: "org:member"})
	ref := detached.Todo.String()
	payload := todoRunPayload{Dir: "repo:" + detached.Repo.String(), Ref: ref, Step: step}
	provider, source, todoList, opts, _, err := s.resolveTodoRunPayload(ctx, payload, []string{ref}, todoSource{}, "")
	if err != nil {
		return fmt.Errorf("take over sandbox run %s: %w", detached.SandboxRun, err)
	}
	opts.TakeOver = detached.PromptRun
	req := todoRunRequest{Provider: provider, Registry: todoRuns(), Todo: todoList[0], Dir: source.Dir, Options: opts, Approvals: true}
	req.OnComplete = s.touchGitOnComplete(req)
	if err := s.attachRemote(ctx, source, &req); err != nil {
		return fmt.Errorf("take over sandbox run %s: %w", detached.SandboxRun, err)
	}
	runner, ok := req.Remote.(*remote.SubstrateRunner)
	if !ok {
		return fmt.Errorf("take over sandbox run %s: its step runs through %T, which can't take a run over", detached.SandboxRun, req.Remote)
	}
	runner.TakeOver = detached.SandboxRun
	if err := s.agentRuns.Dispatcher.Adopted(ctx, detached.SandboxRun); err != nil {
		return err
	}
	if _, err := run.Start(req); err != nil {
		return fmt.Errorf("take over sandbox run %s: %w", detached.SandboxRun, err)
	}
	return nil
}
