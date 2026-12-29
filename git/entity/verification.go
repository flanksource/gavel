package entity

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/projects"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/tenant"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/runtime"
)

type Verification struct {
	Started, Finished                 *time.Time
	Truncated                         bool
	ID, State, Outcome, Match, Reason string
	Iteration                         int
	Passed, Ran                       bool
	Summary                           api.VerifySummary
	Steps                             []string
}

func (page *History) verificationHistory(ctx context.Context, dir string, o HistoryOptions, tree string) error {
	db, err := database.Require(ctx, "verification history")
	if err != nil {
		return err
	}
	scope, err := tenant.FromContext(ctx)
	if err != nil {
		return err
	}
	provider, err := runtime.NewGlobalForOrg(db, scope.OrgID)
	if err != nil {
		return err
	}
	repo := provider.Repository()
	todo, err := repo.GetIssueByGlobalRef(ctx, o.Todo)
	if err != nil {
		return err
	}
	owner, err := repo.GetWorkspace(ctx, todo.WorkspaceID)
	if err != nil {
		return err
	}
	checkout, err := projects.ResolveCheckout(ctx, dir)
	if err != nil {
		return err
	}
	if owner.RootPath != checkout.Dir && owner.RootPath != dir {
		return fmt.Errorf("TODO belongs to another checkout")
	}
	runs, err := repo.ListIssueRunHistory(ctx, todo.ID, lifecycle.EventLifecycleOutcome)
	if err != nil {
		return err
	}
	page.Before = o.Before
	for i := len(runs) - 1; i >= 0; i-- {
		run := runs[i]
		if run.Phase != "verify" || o.Run != "" && run.PromptRunID.String() != o.Run {
			continue
		}
		if page.Before != "" && !strings.HasPrefix(page.Before, run.PromptRunID.String()+":") {
			continue
		}
		iterations, err := provider.Captain().ListPromptRunIterations(ctx, run.PromptRunID)
		if err != nil {
			return err
		}
		for j := len(iterations) - 1; j >= 0; j-- {
			attempt := iterations[j]
			if !page.includeIteration(run.PromptRunID.String(), attempt.Iteration) {
				if page.Truncated {
					return nil
				}
				continue
			}
			v := Verification{Started: attempt.StartedAt, Finished: attempt.FinishedAt, ID: run.PromptRunID.String(), Iteration: attempt.Iteration, State: string(attempt.State), Outcome: run.Outcome, Match: "unknown", Reason: attempt.Error}
			if r := attempt.VerificationResult; r != nil {
				v.Passed, v.Ran, v.Summary, v.Reason = r.Passed, r.Ran, r.Summary, r.Reason
				if rev := r.Revision; rev != nil {
					v.Match = snapshots.Attribution(&testui.Revision{SHA: rev.StartSHA, Tree: rev.StartTree, HeadTree: rev.HeadTree}, &testui.Revision{SHA: rev.EndSHA, Tree: rev.EndTree, HeadTree: rev.HeadTree}, o.Head, tree)
				}
				if err := v.collect(r.Tests); err != nil {
					return err
				}
			}
			page.Verifications = append(page.Verifications, v)
		}
	}
	if page.Before != "" {
		return fmt.Errorf("unknown verification history cursor %q", page.Before)
	}
	return nil
}

// Before is exclusive. Only advertise another page after seeing an extra iteration.
func (page *History) includeIteration(id string, iteration int) bool {
	if page.Before != "" {
		if page.Before == fmt.Sprintf("%s:%d", id, iteration) {
			page.Before = ""
		}
		return false
	}
	if len(page.Verifications) < 30 {
		return true
	}
	last := page.Verifications[len(page.Verifications)-1]
	page.Truncated = true
	page.Before = fmt.Sprintf("%s:%d", last.ID, last.Iteration)
	return false
}

func (v *Verification) collect(nodes []api.VerifyNode) error {
	for _, n := range nodes {
		if len(v.Steps) >= 100 {
			v.Truncated = true
			return nil
		}
		var d struct {
			Run struct {
				ID string `json:"run_id"`
			} `json:"run"`
		}
		if len(n.Detail) > 0 && n.Detail[0] == '{' {
			if err := json.Unmarshal(n.Detail, &d); err != nil {
				return err
			}
		}
		step := fmt.Sprintf("%s passed=%t failed=%t skipped=%t run=%s", n.Name, n.Passed, n.Failed, n.Skipped, d.Run.ID)
		if n.Context != nil && n.Context.CELExpression != "" {
			step += " CEL " + n.Context.CELExpression
		}
		v.Steps = append(v.Steps, step)
		if err := v.collect(n.Children); err != nil {
			return err
		}
	}
	return nil
}
