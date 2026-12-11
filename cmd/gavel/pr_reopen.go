package main

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/provider"
)

type PRReopenOptions struct {
	Repo    string   `flag:"repo" short:"R" help:"GitHub repository (owner/repo)"`
	Comment string   `flag:"comment" short:"c" help:"Post this comment on the PR after reopening it"`
	Args    []string `args:"true"`
}

func (o PRReopenOptions) Help() api.Textable {
	return clicky.Text(`Reopen a closed pull request — the gavel alternative to gh pr reopen.

With no argument it reopens the current branch's PR. Accepts a PR number,
owner/repo + number, owner/repo#number, or a full PR URL, the same references
'gavel pr status' takes. GitHub only: Azure DevOps repositories are refused.

The PR is fetched first so a merged or already-open PR fails before any
mutation is sent.

--comment posts a comment after reopening, so the note lands on the open PR.
If the comment cannot be posted the command fails and says the PR was
reopened, so nothing is retried blindly.

Examples:
  gavel pr reopen 123                            # PR #123 in this repo
  gavel pr reopen owner/repo#123                 # PR #123 in another repo
  gavel pr reopen 123 -c "picking this back up"  # reopen, then comment`)
}

// PRReopenResult is the reopened PR, rendered as the command's output. Comment
// is set only when --comment posted one.
type PRReopenResult struct {
	Repo    string `json:"repo,omitempty"`
	Number  int    `json:"number"`
	Title   string `json:"title"`
	State   string `json:"state"`
	URL     string `json:"url,omitempty"`
	Comment string `json:"comment,omitempty"`
}

func runPRReopen(ctx context.Context, opts PRReopenOptions) (any, error) {
	if opts.Comment != "" && strings.TrimSpace(opts.Comment) == "" {
		return nil, fmt.Errorf("--comment is blank; pass a non-empty comment or omit the flag")
	}
	repo, prNumber, err := parseStatusArgs(opts.Args)
	if err != nil {
		return nil, err
	}
	if err := requireGitHubRepo(ctx, cmp.Or(repo, opts.Repo), "pr reopen"); err != nil {
		return nil, err
	}
	ghOpts, err := prGitHubOptions(ctx, repo, opts.Repo)
	if err != nil {
		return nil, err
	}

	pr, err := github.FetchPR(ghOpts, prNumber)
	if err != nil {
		return nil, err
	}
	switch strings.ToUpper(pr.State) {
	case "MERGED":
		return nil, fmt.Errorf("PR #%d (%s) is merged and cannot be reopened", pr.Number, pr.Title)
	case "OPEN":
		return nil, fmt.Errorf("PR #%d (%s) is already open", pr.Number, pr.Title)
	}

	if err := github.ReopenPullRequest(ghOpts, pr.NodeID); err != nil {
		return nil, err
	}
	if opts.Comment != "" {
		if err := github.CommentOnPullRequest(ghOpts, pr.NodeID, opts.Comment); err != nil {
			return nil, fmt.Errorf("PR #%d was reopened but the comment could not be posted: %w", pr.Number, err)
		}
	}

	return &PRReopenResult{Repo: ghOpts.Repo, Number: pr.Number, Title: pr.Title, State: "OPEN", URL: pr.URL, Comment: opts.Comment}, nil
}

// requireGitHubRepo refuses a GitHub-only command on an Azure DevOps
// repository: repo when given, else the working directory's origin.
func requireGitHubRepo(ctx context.Context, repo, command string) error {
	if repo == "" {
		workDir, err := getWorkingDir(ctx)
		if err != nil {
			return err
		}
		if repo, err = provider.Origin(workDir); err != nil {
			return err
		}
	}
	if provider.IsAzure(repo) {
		return fmt.Errorf("gavel %s is not supported for Azure DevOps repositories", command)
	}
	return nil
}

func init() {
	clicky.AddNamedCommandWithContext("reopen", prCmd, PRReopenOptions{}, runPRReopen)
}
