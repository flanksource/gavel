package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
)

type PRMergeOptions struct {
	Repo    string          `flag:"repo" short:"R" help:"GitHub owner/repo or hosted Azure DevOps repository URL"`
	Method  string          `flag:"method" help:"Merge method: rebase, squash or merge" default:"rebase"`
	Auto    bool            `flag:"auto" help:"Enable auto-merge instead of merging now; on a PR that already has auto-merge it updates the method"`
	HeadSHA string          `flag:"head-sha" help:"Refuse to merge unless the PR head is this SHA (HEAD resolves the local checkout revision)"`
	Title   string          `flag:"title" help:"Squash or merge commit title (ignored by rebase)"`
	Body    string          `flag:"body" help:"Squash or merge commit body (ignored by rebase)"`
	Args    []string        `args:"true"`
	Context context.Context `json:"-"`
}

func (o PRMergeOptions) Help() api.Textable {
	return clicky.Text(`Merge a pull request, or enable auto-merge on it — the gavel alternative to gh pr merge.

With no argument it merges the current branch's PR. Accepts a PR number,
owner/repo + number, owner/repo#number, or a full PR URL, the same references
'gavel pr status' takes. Works for GitHub and hosted Azure DevOps (where
--head-sha is required and --auto is not supported).

The PR is fetched first so a merged or closed PR fails before any mutation is
sent. --head-sha pins the merge to the head you verified: GitHub refuses it if
the branch moved since. Use --head-sha HEAD for the local checkout's revision.

--auto runs verification fixtures from pr.verification, the PR, linked issues
and TODOs before enabling auto-merge. Review remote fixture digests before
setting GAVEL_TRUSTED_FIXTURES. The PR lands once its required checks and reviews
pass. On a PR that already has auto-merge it updates the merge method.

When GitHub cannot rebase the branch (it holds merge commits, or a commit
conflicts), retry with --method squash or --method merge.

Examples:
  gavel pr merge                                  # rebase-merge the current branch's PR
  gavel pr merge 123 --method squash              # squash-merge PR #123
  gavel pr merge 123 --head-sha HEAD              # only if the PR head is the local HEAD
  gavel pr merge 123 --auto --method squash       # auto-merge once checks pass
  gavel pr merge owner/repo#123 --method merge --title "Release 1.2"`)
}

const (
	prMergeStatusMerged    = "merged"
	prMergeStatusAutoMerge = "auto-merge enabled"
)

// PRMergeResult is the merged PR, rendered as the command's output. Status is
// "merged", or "auto-merge enabled" under --auto.
type PRMergeResult struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	URL     string `json:"url,omitempty"`
	Method  string `json:"method"`
	HeadSHA string `json:"headSha,omitempty"`
	Status  string `json:"status"`
}

func runPRMerge(opts PRMergeOptions) (any, error) {
	if _, err := github.MergeMethodFor(opts.Method); err != nil {
		return nil, fmt.Errorf("--method: %w", err)
	}
	ctx := prCommandContext(opts.Context)
	client, number, workDir, err := resolvePRClient(ctx, opts.Args, opts.Repo)
	if err != nil {
		return nil, err
	}
	headSHA := opts.HeadSHA
	if headSHA != "" {
		if headSHA, err = provider.Revision(ctx, workDir, headSHA); err != nil {
			return nil, err
		}
	}
	snapshot, err := client.Status(ctx, number, model.StatusOptions{})
	if err != nil {
		return nil, err
	}
	pr := snapshot.PR
	switch strings.ToUpper(pr.State) {
	case "MERGED":
		return nil, fmt.Errorf("PR #%d (%s) is already merged", pr.Number, pr.Title)
	case "CLOSED":
		return nil, fmt.Errorf("PR #%d (%s) is closed; reopen it with 'gavel pr reopen %d' before merging", pr.Number, pr.Title, pr.Number)
	}

	input := model.MergeInput{Method: opts.Method, Auto: opts.Auto, HeadSHA: headSHA, CommitTitle: opts.Title, CommitBody: opts.Body}
	err = client.MergePR(ctx, pr.Number, input)
	if errors.Is(err, github.ErrRebaseNotAllowed) {
		return nil, fmt.Errorf("%w\nretry with --method squash or --method merge", err)
	}
	if err != nil {
		return nil, err
	}
	status := prMergeStatusMerged
	if opts.Auto {
		status = prMergeStatusAutoMerge
	}
	return &PRMergeResult{Number: pr.Number, Title: pr.Title, URL: pr.URL, Method: strings.ToLower(opts.Method), HeadSHA: headSHA, Status: status}, nil
}

// resolvePRClient resolves the provider client and PR number a pr subcommand
// acts on, and the working directory it resolved them from. Number 0 is the
// current branch's PR: GitHub resolves it on fetch, Azure needs it looked up.
func resolvePRClient(ctx context.Context, args []string, flagRepo string) (provider.Client, int, string, error) {
	repo, number, err := parseStatusArgs(args)
	if err != nil {
		return nil, 0, "", err
	}
	workDir, err := getWorkingDir()
	if err != nil {
		return nil, 0, "", err
	}
	client, err := provider.Resolve(provider.Options{Repo: cmp.Or(repo, flagRepo), WorkDir: workDir, Context: ctx})
	if err != nil {
		return nil, 0, "", err
	}
	if number == 0 && client.Kind() == "azuredevops" {
		if number, err = azureBranchPR(ctx, client, workDir); err != nil {
			return nil, 0, "", err
		}
	}
	return client, number, workDir, nil
}

func prCommandContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func init() {
	clicky.AddNamedCommand("merge", prCmd, PRMergeOptions{}, runPRMerge)
}
