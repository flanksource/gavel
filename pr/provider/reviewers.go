// Reviewer recommendations for a git connection's pull request from its local checkout: the
// reviewers its required reviewers policies name and its Git history, without its author.
package provider

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/gavel/pr/blame"
)

// RecommendReviewers ranks reviewers for input's pull request (the open one of the checkout's
// branch when it names none) from input.Dir: whom its required reviewers policies name, and whose
// lines it changes. It refuses a checkout of another repository, and a pull request whose branches
// outran its last trial merge, whose policies don't describe its commits yet.
func (c connectionClient) RecommendReviewers(input blame.Request) (*blame.Recommendations, error) {
	if input.Limit <= 0 || input.HistoryLimit <= 0 {
		return nil, fmt.Errorf("reviewer limit and history limit must be positive")
	}
	if input.Number < 0 {
		return nil, fmt.Errorf("pull request number must be positive")
	}
	ctx := input.Context
	if ctx == nil {
		ctx = context.Background()
	}
	if err := c.Preflight(ctx); err != nil {
		return nil, err
	}
	remote, err := c.checkoutRemote(ctx, input.Dir)
	if err != nil {
		return nil, err
	}
	pull, err := c.blamePullRequest(ctx, input)
	if err != nil {
		return nil, err
	}
	metadata := pull.Metadata
	if metadata == nil || metadata.BaseSHA == "" || pull.HeadSHA == "" || metadata.AuthorID == "" || metadata.AuthorLogin == "" {
		return nil, fmt.Errorf("pull request #%d requires base and head commits and an author identity", pull.Number)
	}
	if reader, ok := c.remote.Provider.(git.PullRequestMergeSnapshotReader); ok && pull.State == git.PullRequestOpen {
		snapshot, err := reader.PullRequestMergeSnapshot(ctx, c.remote.URL, pull.Number)
		if err != nil {
			return nil, fmt.Errorf("read pull request #%d's branch tips: %w", pull.Number, err)
		}
		if snapshot.SourceMoved || snapshot.TargetMoved {
			return nil, fmt.Errorf("pull request #%d advanced beyond its merge snapshot; wait for merge and policy evaluation to catch up", pull.Number)
		}
	}
	if err := c.fetchPullCommits(ctx, input.Dir, remote, pull); err != nil {
		return nil, err
	}
	policies, err := c.policyReviewers(ctx, pull.Number)
	if err != nil {
		return nil, err
	}
	result, err := blame.Analyze(ctx, blame.Options{Dir: input.Dir, Base: metadata.BaseSHA, Head: pull.HeadSHA, HistoryLimit: input.HistoryLimit,
		Exclude: append(append([]string{}, input.Exclude...), metadata.AuthorLogin, metadata.AuthorID), PolicyReviewers: policies, Since: input.Since})
	if err != nil {
		return nil, err
	}
	total := len(result.Reviewers)
	if total > input.Limit {
		result.Reviewers = result.Reviewers[:input.Limit]
	}
	return &blame.Recommendations{Result: result, Provider: c.Kind(), Number: pull.Number, URL: pull.URL, Title: pull.Title,
		Author: metadata.AuthorLogin, TotalReviewers: total}, nil
}

// blamePullRequest is input's pull request, or, when it names none, the one open pull request of
// the branch input.Dir has checked out.
func (c connectionClient) blamePullRequest(ctx context.Context, input blame.Request) (git.PullRequest, error) {
	number := input.Number
	if number == 0 {
		branch, err := checkoutGit(ctx, input.Dir, "symbolic-ref", "--quiet", "--short", "HEAD")
		if err != nil {
			return git.PullRequest{}, fmt.Errorf("specify a PR number when HEAD is detached: %w", err)
		}
		open, err := c.remote.Provider.ListPullRequests(ctx, c.remote.URL, git.ListPullRequestsOptions{State: git.PullRequestOpen, Head: branch})
		if err != nil {
			return git.PullRequest{}, err
		}
		if len(open) != 1 {
			return git.PullRequest{}, fmt.Errorf("expected one open pull request for %s, found %d; specify a PR number", branch, len(open))
		}
		number = open[0].Number
	}
	pull, err := c.remote.Provider.GetPullRequest(ctx, c.remote.URL, number)
	if err != nil {
		return git.PullRequest{}, fmt.Errorf("read pull request #%d: %w", number, err)
	}
	return pull, nil
}

// checkoutRemote is the name of dir's git remote that points at the client's repository.
func (c connectionClient) checkoutRemote(ctx context.Context, dir string) (string, error) {
	remotes, err := checkoutGit(ctx, dir, "remote")
	if err != nil {
		return "", err
	}
	for _, name := range strings.Fields(remotes) {
		raw, err := checkoutGit(ctx, dir, "remote", "get-url", name)
		if err != nil {
			return "", err
		}
		parsed, err := git.ParseRepoURL(raw, c.remote.URL.Provider)
		if err == nil && sameRepository(parsed, c.remote.URL) {
			return name, nil
		}
	}
	return "", fmt.Errorf("no git remote points at %s; run from its local checkout", c.remote.URL.Redacted())
}

// sameRepository is whether a and b are one repository: on the same host, or for Azure DevOps on
// its HTTPS or SSH host, at the same path.
func sameRepository(a, b git.RepoURL) bool {
	if a.SameRepository(b) {
		return true
	}
	return a.Provider == b.Provider && a.Provider == models.ConnectionTypeAzureDevops && a.Owner != "" && strings.EqualFold(a.FullName(), b.FullName())
}

// fetchPullCommits fetches into dir the pull request's base from remote and its head from the
// repository it lives in, when dir lacks them, without moving a ref, FETCH_HEAD or the work tree.
func (c connectionClient) fetchPullCommits(ctx context.Context, dir, remote string, pull git.PullRequest) error {
	source := remote
	if pull.HeadRepository != "" {
		repository, err := c.remote.URL.SourceRepository(pull.HeadRepository)
		if err != nil {
			return fmt.Errorf("pull request #%d's head repository: %w", pull.Number, err)
		}
		source = repository.Redacted()
	}
	for _, revision := range []struct{ remote, branch, sha string }{
		{remote, pull.Base, pull.Metadata.BaseSHA},
		{source, pull.Head, pull.HeadSHA},
	} {
		if _, err := checkoutGit(ctx, dir, "cat-file", "-e", revision.sha+"^{commit}"); err == nil {
			continue
		}
		if _, err := checkoutGit(ctx, dir, "fetch", "--no-tags", "--no-write-fetch-head", "--refmap=", "--quiet", revision.remote, "refs/heads/"+revision.branch); err != nil {
			return err
		}
		if _, err := checkoutGit(ctx, dir, "cat-file", "-e", revision.sha+"^{commit}"); err != nil {
			return fmt.Errorf("pull request #%d's commit %s is missing after fetching; refresh the PR: %w", pull.Number, revision.sha, err)
		}
	}
	return nil
}

// policyReviewers are the reviewers the pull request's required reviewers policies name, as its
// reviewers identify them: a person by sign-in name, a group by ID and name.
func (c connectionClient) policyReviewers(ctx context.Context, number int) ([]blame.PolicyReviewer, error) {
	reader, ok := c.remote.Provider.(git.PullRequestReviewReader)
	if !ok {
		return nil, nil
	}
	review, err := reader.PullRequestReview(ctx, c.remote.URL, number)
	if err != nil {
		return nil, fmt.Errorf("read pull request #%d's review: %w", number, err)
	}
	identities := make(map[string]git.PullRequestReviewer, len(review.Reviewers))
	for _, reviewer := range review.Reviewers {
		identities[strings.ToLower(reviewer.ID)] = reviewer
	}
	var reviewers []blame.PolicyReviewer
	for _, policy := range review.Policies {
		if !policy.RequiredReviewers {
			continue
		}
		switch policy.Status {
		case "approved", "rejected", "queued", "running":
		default:
			return nil, fmt.Errorf("reviewer policy %d has unusable evaluation status %q", policy.ID, policy.Status)
		}
		if len(policy.RequiredReviewerIDs) == 0 {
			return nil, fmt.Errorf("reviewer policy %d names no reviewers in requiredReviewerIds", policy.ID)
		}
		for _, id := range policy.RequiredReviewerIDs {
			reviewer, found := identities[strings.ToLower(id)]
			if !found {
				return nil, fmt.Errorf("reviewer policy %d's reviewer %q is missing from the PR's reviewers; refresh its policy evaluation", policy.ID, id)
			}
			identity := blame.Identity{ID: reviewer.ID, Name: reviewer.Name}
			if !reviewer.Group {
				if reviewer.Login == "" {
					return nil, fmt.Errorf("reviewer %s has no sign-in name", id)
				}
				identity.Email = reviewer.Login
			}
			reviewers = append(reviewers, blame.PolicyReviewer{Identity: identity, Policy: blame.Policy{ID: policy.ID, Name: policy.Name,
				Required: policy.Required, Status: policy.Status, Patterns: policy.FilenamePatterns}})
		}
	}
	return reviewers, nil
}

// checkoutGit runs git with args in dir, its output trimmed, or an error with what git said.
func checkoutGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
