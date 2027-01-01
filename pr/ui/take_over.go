// Takes over, for the serve that starts after a deploy, the runs the serve before it left running:
// each todo step runs on through this serve, as the user who started it, and each test, lint or
// push-check job is followed to its end, its GitHub checks completed.
package ui

import (
	"context"
	"fmt"

	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"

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
	scope := tenant.Scope{OrgID: detached.Org, UserID: detached.User}
	if err := s.orgDB.WithContext(ctx).Raw("SELECT role FROM org_memberships WHERE org_id = ? AND user_id = ?", scope.OrgID, *scope.UserID).Scan(&scope.Role).Error; err != nil {
		return fmt.Errorf("take over sandbox run %s: read membership: %w", detached.SandboxRun, err)
	}
	if scope.Role == "" {
		return fmt.Errorf("take over sandbox run %s: its user has no current organization membership", detached.SandboxRun)
	}
	ctx = tenant.WithScope(ctx, scope)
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

// TakeOverJob takes over test, lint or push-check run id, which the serve before this one left
// running, and follows it to its end, when its GitHub checks are completed: its own, and its
// group's once the group's last run ends. A job it can't take over is failed, and its checks
// completed with it.
func (s *Server) TakeOverJob(ctx context.Context, id uuid.UUID) error {
	if s.agentRuns == nil {
		return fmt.Errorf("take over sandbox run %s: %w", id, errProjectActionsNeedSandbox)
	}
	run, err := s.agentRuns.Dispatcher.ResumeJob(ctx, id, tenant.Scope{OrgID: s.org})
	if err != nil {
		s.completeEndedChecks(ctx)
		return err
	}
	go func() {
		_, _ = run.Wait(ctx)
		s.completeEndedChecks(ctx)
	}()
	return nil
}

// completeEndedChecks completes the checks of the organization's ended runs that no serve has.
func (s *Server) completeEndedChecks(ctx context.Context) {
	if err := s.RecoverHostedChecks(context.WithoutCancel(ctx)); err != nil {
		logger.Errorf("complete the checks of the runs serve took over: %v", err)
	}
}
