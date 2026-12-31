package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/pr/model"
)

// ClosePR abandons (Azure DevOps) or closes the PR through its provider, commenting first.
func (c connectionClient) ClosePR(ctx context.Context, number int, comment string) error {
	if strings.TrimSpace(comment) != "" {
		if _, err := c.remote.Provider.CommentPullRequest(ctx, c.remote.URL, number, comment); err != nil {
			return fmt.Errorf("comment on pull request %d: %w", number, err)
		}
	}
	if err := c.remote.Provider.ClosePullRequest(ctx, c.remote.URL, number); err != nil {
		return fmt.Errorf("close pull request %d: %w", number, err)
	}
	return nil
}

func (c connectionClient) ReopenPR(context.Context, int, string) error {
	return c.unsupported("reopening a pull request")
}

func (c connectionClient) ApprovePR(ctx context.Context, number int, body string) error {
	approver, ok := c.remote.Provider.(git.PullRequestApprover)
	if !ok {
		return c.unsupported("approving a pull request")
	}
	if err := approver.ApprovePullRequest(ctx, c.remote.URL, number, body); err != nil {
		return fmt.Errorf("approve pull request %d: %w", number, err)
	}
	return nil
}

func (c connectionClient) SetDraft(context.Context, int, bool) error {
	return c.unsupported("changing a pull request's draft state")
}

func (c connectionClient) DisableAutoMerge(context.Context, int) error {
	return c.unsupported("disabling a pull request's auto-merge")
}

func (c connectionClient) UpdateBranch(context.Context, int, string) error {
	return c.unsupported("updating a pull request's branch")
}

func (c connectionClient) RerunJobs(context.Context, model.RerunInput) error {
	return c.unsupported("rerunning CI jobs")
}

// unsupported is the error for an operation the client's provider offers gavel no API for.
func (c connectionClient) unsupported(what string) error {
	return fmt.Errorf("%s is not supported by %s through gavel", what, Name(c))
}
