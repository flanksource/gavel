package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/gavel/git/checkoutswitch"
)

// checkoutPromotePrompt resolves the conflicts of a promote with an agent:
// prompts/library/checkout-promote.prompt, whose verified result gavel lands
// with `gavel git promote`.
const checkoutPromotePrompt = "checkout-promote"

// launchPrompt starts a captain prompt run; specs replace it to avoid starting
// an agent.
var launchPrompt = captaincli.LaunchPrompt

type projectCheckoutPromoteResolveRequest struct {
	Branch       string `json:"branch"`
	ExpectedHead string `json:"expectedHead"`
}

// projectCheckoutPromoteRun is the 202 body: the run to follow at
// /api/captain/prompt/runs/{runId} and, once captain knows it, its session.
type projectCheckoutPromoteRun struct {
	RunID     string `json:"runId"`
	SessionID string `json:"sessionId"`
}

// handleProjectCheckoutPromoteResolve plans a promote of the project's
// checked-out branch to ?branch, fetches the branch's upstream, then starts
// the checkout-promote agent to rebase and resolve the conflicts; the prompt's
// after step lands the result once it verifies.
func (s *Server) handleProjectCheckoutPromoteResolve(w http.ResponseWriter, r *http.Request) {
	var request projectCheckoutPromoteResolveRequest
	if err := decodeStrict(r, &request); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	project, err := s.visibleProject(r.Context(), r.PathValue("name"))
	if err != nil {
		respondError(w, statusForProjectErr(err), err.Error())
		return
	}
	dir := project.ResolvedDir()
	plan, err := checkoutswitch.PreparePromote(r.Context(), checkoutswitch.Options{
		Repo: dir, Branch: strings.TrimSpace(request.Branch), ExpectedHead: strings.TrimSpace(request.ExpectedHead), Sync: checkoutswitch.SyncPromote,
	})
	s.touchGit(dir)
	if err != nil {
		respondCheckoutSwitchError(w, err)
		return
	}
	run, err := launchCheckoutPromote(r.Context(), plan)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusAccepted, run)
}

// launchCheckoutPromote starts the checkout-promote prompt on plan. The run
// outlives the request, so it keeps the request's values (prompt sources)
// but not its cancellation.
func launchCheckoutPromote(ctx context.Context, plan checkoutswitch.Plan) (projectCheckoutPromoteRun, error) {
	gavel, err := os.Executable()
	if err != nil {
		return projectCheckoutPromoteRun{}, fmt.Errorf("locate the gavel executable that lands the promote: %w", err)
	}
	vars, err := json.Marshal(map[string]any{
		"repo": plan.Repo, "branch": plan.Branch, "current": plan.Current, "head": plan.Head, "branchHead": plan.BranchHead,
		"upstream": plan.Upstream, "upstreamSha": plan.UpstreamHead, "branchOnly": len(plan.BranchOnly) > 0, "gavelExecutable": gavel,
	})
	if err != nil {
		return projectCheckoutPromoteRun{}, fmt.Errorf("encode the %s variables: %w", checkoutPromotePrompt, err)
	}
	runCtx, err := captaincli.PromptContext(context.WithoutCancel(ctx), plan.Repo)
	if err != nil {
		return projectCheckoutPromoteRun{}, fmt.Errorf("resolve prompts in %s: %w", plan.Repo, err)
	}
	started, err := launchPrompt(runCtx, captaincli.PromptInvocation{
		Reference: checkoutPromotePrompt, Options: captaincli.AIPromptOptions{Vars: string(vars)}, Stdin: strings.NewReader(""),
	})
	if err != nil {
		return projectCheckoutPromoteRun{}, fmt.Errorf("start the %s agent for %s: %w", checkoutPromotePrompt, plan.Repo, err)
	}
	if started.RunID == "" {
		return projectCheckoutPromoteRun{}, fmt.Errorf("the %s prompt started no single run (status %q)", checkoutPromotePrompt, started.Status)
	}
	return projectCheckoutPromoteRun{RunID: started.RunID, SessionID: started.SessionID}, nil
}
