package provider

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
)

// BranchPROptions selects the PR BranchPR resolves.
type BranchPROptions struct {
	// Dir is the checkout whose branch the PR is opened from.
	Dir string
	// FallbackToRecent resolves a GitHub branch with no PR to the caller's most recent PR, open
	// ones first: a bare `gavel pr status` in a checkout with no PR shows the work in flight.
	FallbackToRecent bool
}

// BranchPR is the number of the PR opened from the branch checked out in opts.Dir. Inside a sandbox
// job it is 0: the job's run API answers for its own PR.
func BranchPR(ctx context.Context, client Client, opts BranchPROptions) (int, error) {
	if strings.TrimSpace(opts.Dir) == "" {
		return 0, fmt.Errorf("a PR from the checked-out branch needs the checkout's directory")
	}
	switch c := client.(type) {
	case jobClient:
		return 0, nil
	case gitHubClient:
		return c.branchPR(opts)
	}
	branch, err := currentBranch(ctx, opts.Dir)
	if err != nil {
		return 0, err
	}
	number, err := OpenBranchPR(ctx, client, branch)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", opts.Dir, err)
	}
	return number, nil
}

// OpenBranchPR is the number of the one open PR from branch.
func OpenBranchPR(ctx context.Context, client Client, branch string) (int, error) {
	prs, err := client.OpenPRs(ctx)
	if err != nil {
		return 0, err
	}
	var numbers []int
	for _, pr := range prs {
		if pr.HeadRefName == branch {
			numbers = append(numbers, pr.Number)
		}
	}
	if len(numbers) != 1 {
		return 0, fmt.Errorf("expected one open %s PR for branch %q, found %d; name the PR", Name(client), branch, len(numbers))
	}
	return numbers[0], nil
}

func (c gitHubClient) branchPR(opts BranchPROptions) (int, error) {
	ghOpts := c.opts
	ghOpts.WorkDir = opts.Dir
	pr, err := github.FetchPR(ghOpts, 0)
	if err == nil {
		return pr.Number, nil
	}
	if !opts.FallbackToRecent {
		return 0, fmt.Errorf("no PR for the branch checked out in %s: %w", opts.Dir, err)
	}
	logger.Infof("No PR found for current branch, checking most recent PR...")
	// Open PRs first: searching every state picks the most recent PR whatever its age, so a repo
	// with no open work would resolve to one merged months ago and report its stale checks as live.
	for _, state := range []string{"open", "all"} {
		results, _, searchErr := github.SearchPRs(ghOpts, github.PRSearchOptions{Author: "@me", State: state, Limit: 1})
		if searchErr != nil || len(results) == 0 {
			continue
		}
		logger.Infof("Using most recent %s PR #%d: %s", state, results[0].Number, results[0].Title)
		return results[0].Number, nil
	}
	return 0, fmt.Errorf("no PR for the branch checked out in %s, and none of yours to fall back to: %w", opts.Dir, err)
}

func currentBranch(ctx context.Context, dir string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "branch", "--show-current")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("resolve the branch checked out in %s: %w", dir, err)
	}
	branch := strings.TrimSpace(string(out))
	if branch == "" {
		return "", fmt.Errorf("%s has a detached HEAD; name the PR", dir)
	}
	return branch, nil
}

// ListOptions filters ListPRs. An empty State is open PRs.
type ListOptions struct {
	State, Author, Branch string
	Limit                 int
}

// ListPRs is the repository's PRs that opts selects: GitHub searches them, any other provider lists
// its open ones.
func ListPRs(ctx context.Context, client Client, opts ListOptions) ([]model.PRInfo, error) {
	if c, ok := client.(gitHubClient); ok {
		return c.searchPRs(opts)
	}
	if state := strings.ToLower(opts.State); state != "" && state != "open" {
		return nil, fmt.Errorf("listing %s PRs is not supported by %s through gavel; it lists open ones", state, Name(client))
	}
	open, err := client.OpenPRs(ctx)
	if err != nil {
		return nil, err
	}
	var prs []model.PRInfo
	for _, pr := range open {
		if opts.Branch != "" && pr.HeadRefName != opts.Branch || opts.Author != "" && pr.Author.Login != opts.Author && pr.Author.Name != opts.Author {
			continue
		}
		prs = append(prs, pr)
	}
	if opts.Limit > 0 && len(prs) > opts.Limit {
		prs = prs[:opts.Limit]
	}
	return prs, nil
}

func (c gitHubClient) searchPRs(opts ListOptions) ([]model.PRInfo, error) {
	found, _, err := github.SearchPRs(c.opts, github.PRSearchOptions{State: strings.ToLower(opts.State), Author: opts.Author, Limit: opts.Limit})
	if err != nil {
		return nil, err
	}
	prs := make([]model.PRInfo, 0, len(found))
	for _, pr := range found {
		if opts.Branch != "" && pr.Source != opts.Branch {
			continue
		}
		prs = append(prs, model.PRInfo{Provider: "github", Number: pr.Number, Title: pr.Title, URL: pr.URL, State: pr.State, IsDraft: pr.IsDraft,
			HeadRefName: pr.Source, BaseRefName: pr.Target, Author: model.PRAuthor{Login: pr.Author}})
	}
	return prs, nil
}
