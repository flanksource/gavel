package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/ai/agent"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/todos/types"
)

func (p *prExecution) Name() string          { return "gavel-pr-turn" }
func (p *prExecution) Phases() []agent.Phase { return []agent.Phase{agent.PhaseTurn} }

func (p *prExecution) PreRun(hc *agent.HookContext) error {
	snapshot, err := p.client.Status(hc.Context, p.number, model.StatusOptions{Threads: true})
	if err != nil {
		return err
	}
	if snapshot == nil || snapshot.PR == nil {
		return fmt.Errorf("linked PR provider returned no status before dispatch")
	}
	if snapshot.PR.State != "OPEN" || snapshot.PR.HeadRefName != p.target.Branch || snapshot.PR.HeadRepositoryURL != p.target.RepositoryURL {
		return fmt.Errorf("linked PR source changed since the run was prepared; refresh before dispatch")
	}
	previous, err := p.target.Refresh(hc.Context, p.workDir)
	if err != nil || previous == p.target.HeadSHA {
		return err
	}
	// The checkout setup materialises next starts from the refreshed head.
	if hc.Request == nil || hc.Request.Setup == nil {
		return fmt.Errorf("PR run has no setup to start from the refreshed head %s", p.target.HeadSHA)
	}
	if setup := hc.Request.Setup; setup.Checkout != nil && setup.Checkout.Worktree != nil {
		checkout, worktree := *setup.Checkout, *setup.Checkout.Worktree
		worktree.Base = p.target.HeadSHA
		checkout.Worktree = &worktree
		setup.Checkout = &checkout
	}
	hc.Notify("PR #%d source branch moved from %s to %s since the run was prepared; the run starts from the new head.", p.number, previous, p.target.HeadSHA)
	return nil
}

// refreshTurn moves the target to the PR's current head before the turn is pushed, replaying the
// turn's commits onto it when someone else pushed meanwhile.
func (p *prExecution) refreshTurn(hc *agent.HookContext, dir string) error {
	previous, err := p.target.Refresh(hc.Context, dir)
	if err != nil || previous == p.target.HeadSHA {
		return err
	}
	if err := p.target.Replay(hc.Context, dir, previous); err != nil {
		return err
	}
	hc.Notify("PR #%d source branch moved from %s to %s during the turn; the turn's commits are published on top of it.", p.number, previous, p.target.HeadSHA)
	return nil
}

// turnEnvelope is the envelope a PR turn ended with, held to the step's events.
func (p *prExecution) turnEnvelope(hc *agent.HookContext) (*types.Envelope, error) {
	if hc.Response == nil {
		return nil, fmt.Errorf("PR turn has no response")
	}
	if hc.Response.TerminalOutcome != nil && hc.Response.TerminalOutcome.Kind == api.TerminalOutcomeQuestions {
		return nil, fmt.Errorf("%s", errAskThroughTool)
	}
	raw := hc.Response.Text
	if hc.Response.StructuredData != nil {
		var err error
		raw, err = structuredDataText(hc.Response.StructuredData)
		if err != nil {
			return nil, err
		}
	}
	return ParseEnvelope(p.events, raw)
}

// completedTurn is the commit pipeline's ShouldCommit: only a turn whose
// envelope claims success is committed and pushed.
func (p *prExecution) completedTurn(hc *agent.HookContext) (bool, error) {
	if hc.Failed || hc.PostErr != nil || hc.Phase != agent.PhaseTurn {
		return false, nil
	}
	env, err := p.turnEnvelope(hc)
	return env != nil && env.Success, err
}

func (p *prExecution) Post(hc *agent.HookContext, phase agent.Phase) error {
	if !p.write || phase != agent.PhaseTurn {
		return nil
	}
	completed, err := p.completedTurn(hc)
	if err != nil || !completed {
		// A turn that is not pushed addressed nothing: its threads are not
		// carried into the next turn's push.
		if p.tools != nil {
			p.tools.TakeThreads()
		}
		return err
	}
	if hc.Request == nil || hc.Request.Setup == nil || hc.Request.Setup.Cwd == "" {
		return fmt.Errorf("PR turn has no worktree")
	}
	dir := hc.Request.Setup.Cwd
	if _, stopped, err := github.RebaseInProgress(dir); err != nil {
		return err
	} else if stopped {
		return fmt.Errorf("PR turn reported success with a rebase in progress")
	}
	cmd := exec.CommandContext(hc.Context, "git", "status", "--porcelain", "--untracked-files=normal")
	cmd.Dir = dir
	status, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("inspect PR turn worktree: %w: %s", err, status)
	}
	if strings.TrimSpace(string(status)) != "" {
		return fmt.Errorf("PR turn has uncommitted changes; refusing to push or resolve threads: %s", status)
	}
	if err := p.refreshTurn(hc, dir); err != nil {
		return err
	}
	base, published := p.target.RebaseBase, p.target.HeadSHA
	head, err := p.target.PushHead(hc.Context, dir)
	if errors.Is(err, provider.ErrPRAlreadyUpstream) {
		return p.closeSuperseded(hc, published, base)
	}
	if err != nil {
		return err
	}
	var addressed []string
	if p.tools != nil {
		addressed = p.tools.TakeThreads()
	}
	snapshot, err := p.pushedStatus(hc.Context, head)
	if err != nil {
		return err
	}
	if err := validateAddressedThreads(snapshot, head, addressed, p.openThreads); err != nil {
		return err
	}
	// Resolve every addressed thread before failing, so a thread GitHub refuses leaves
	// the others resolved and the error names each one that stayed open.
	var unresolved []string
	var resolveErrs []error
	for _, id := range addressed {
		if err := p.client.ResolveThread(hc.Context, p.number, id); err != nil {
			unresolved = append(unresolved, id)
			resolveErrs = append(resolveErrs, fmt.Errorf("%s: %w", id, err))
			continue
		}
		delete(p.openThreads, id)
	}
	if len(unresolved) > 0 {
		return fmt.Errorf("PR #%d pushed revision %s, but %d of %d addressed threads stayed open (%s): %w",
			p.number, head, len(unresolved), len(addressed), strings.Join(unresolved, ", "), errors.Join(resolveErrs...))
	}
	snapshot, err = p.client.Status(hc.Context, p.number, model.StatusOptions{Threads: true})
	if err != nil {
		return err
	}
	if err := validateAddressedThreads(snapshot, head, nil, p.openThreads); err != nil {
		return err
	}
	hc.Notify("PR #%d pushed revision %s; addressed threads: %s. The fixture will verify the entire PR at this revision.", p.number, head, strings.Join(addressed, ", "))
	return nil
}

// closeSuperseded closes a PR whose every commit already landed in its base:
// there is nothing left to publish, and the run's TODO completes through the
// lifecycle's run.superseded outcome.
func (p *prExecution) closeSuperseded(hc *agent.HookContext, published, base string) error {
	comment := fmt.Sprintf("Closing as superseded: every commit of %s is already in the base branch at %s, so rebasing leaves nothing to publish.", published, base)
	if err := p.client.ClosePR(hc.Context, p.number, comment); err != nil {
		return fmt.Errorf("close superseded PR #%d: %w", p.number, err)
	}
	if p.tools == nil {
		return fmt.Errorf("PR #%d closed as superseded, but the run has no tool state to record it", p.number)
	}
	p.tools.TakeThreads()
	p.tools.MarkPRSuperseded()
	hc.Notify("PR #%d closed as superseded: every commit of %s is already in %s.", p.number, published, base)
	return nil
}

// prHeadSync bounds how long pushedStatus waits for the provider to report a
// push: GitHub moves a PR's head asynchronously, so a status read straight after
// the push can still name the previous head.
var prHeadSync = struct{ Timeout, Interval time.Duration }{Timeout: time.Minute, Interval: 2 * time.Second}

// pushedStatus is the PR's status once the provider reports it open at head.
func (p *prExecution) pushedStatus(ctx context.Context, head string) (*model.StatusSnapshot, error) {
	deadline := time.Now().Add(prHeadSync.Timeout)
	for {
		snapshot, err := p.client.Status(ctx, p.number, model.StatusOptions{Threads: true})
		if err != nil {
			return nil, err
		}
		if snapshot == nil || snapshot.PR == nil {
			return nil, fmt.Errorf("PR #%d status is empty after pushing %s", p.number, head)
		}
		if snapshot.PR.State != "OPEN" {
			return nil, fmt.Errorf("PR #%d is %s after pushing %s", p.number, snapshot.PR.State, head)
		}
		if snapshot.PR.HeadRefOID == head {
			return snapshot, nil
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("PR #%d still reports head %s %s after pushing %s", p.number, snapshot.PR.HeadRefOID, prHeadSync.Timeout, head)
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("wait for PR #%d to report pushed head %s: %w", p.number, head, ctx.Err())
		case <-time.After(prHeadSync.Interval):
		}
	}
}

// validateAddressedThreads refuses to resolve anything unless the PR is open at
// the pushed head, and every ID is a thread of this PR that was open when the
// run was prepared (see openThreads).
func validateAddressedThreads(snapshot *model.StatusSnapshot, head string, ids []string, open map[string]bool) error {
	if snapshot == nil || snapshot.PR == nil || snapshot.PR.State != "OPEN" || snapshot.PR.HeadRefOID != head {
		return fmt.Errorf("PR status does not match the pushed open PR head %s", head)
	}
	threads := map[string]model.PRComment{}
	for _, thread := range snapshot.PR.ReviewThreads {
		threads[thread.ThreadID] = thread
	}
	for _, id := range ids {
		if _, ok := threads[id]; !ok {
			return fmt.Errorf("addressed thread %q does not belong to this PR", id)
		}
		if !open[id] {
			return fmt.Errorf("addressed thread %q was not open when this run was prepared", id)
		}
	}
	return nil
}
