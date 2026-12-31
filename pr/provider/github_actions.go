package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
)

// nodeID is PR number's GraphQL node ID, which every GitHub PR mutation takes.
func (c gitHubClient) nodeID(number int) (string, error) {
	pr, err := github.FetchPR(c.opts, number)
	if err != nil {
		return "", err
	}
	if pr.NodeID == "" {
		return "", fmt.Errorf("GitHub returned PR #%d without its node ID", number)
	}
	return pr.NodeID, nil
}

func (c gitHubClient) ClosePR(_ context.Context, number int, comment string) error {
	node, err := c.nodeID(number)
	if err != nil {
		return err
	}
	if strings.TrimSpace(comment) != "" {
		if err := github.CommentOnPullRequest(c.opts, node, comment); err != nil {
			return err
		}
	}
	return github.ClosePullRequest(c.opts, node)
}

func (c gitHubClient) ReopenPR(_ context.Context, number int, comment string) error {
	node, err := c.nodeID(number)
	if err != nil {
		return err
	}
	if err := github.ReopenPullRequest(c.opts, node); err != nil {
		return err
	}
	if strings.TrimSpace(comment) == "" {
		return nil
	}
	if err := github.CommentOnPullRequest(c.opts, node, comment); err != nil {
		return fmt.Errorf("PR #%d was reopened but the comment could not be posted: %w", number, err)
	}
	return nil
}

func (c gitHubClient) ApprovePR(_ context.Context, number int, body string) error {
	node, err := c.nodeID(number)
	if err != nil {
		return err
	}
	return github.ApprovePullRequest(c.opts, node, body)
}

func (c gitHubClient) SetDraft(_ context.Context, number int, draft bool) error {
	node, err := c.nodeID(number)
	if err != nil {
		return err
	}
	return github.SetPullRequestDraft(c.opts, node, draft)
}

func (c gitHubClient) DisableAutoMerge(_ context.Context, number int) error {
	node, err := c.nodeID(number)
	if err != nil {
		return err
	}
	return github.DisableAutoMerge(c.opts, node)
}

func (c gitHubClient) RerunJobs(ctx context.Context, in model.RerunInput) error {
	opts := c.opts
	opts.Context = ctx
	return github.RerunJobs(opts, in)
}

func (c gitHubClient) UpdateBranch(_ context.Context, number int, headSHA string) error {
	node, err := c.nodeID(number)
	if err != nil {
		return err
	}
	return github.UpdatePullRequestBranch(c.opts, github.UpdateBranchOptions{NodeID: node, HeadSHA: headSHA})
}
