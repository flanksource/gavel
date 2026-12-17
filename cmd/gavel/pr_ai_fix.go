package main

import (
	"cmp"
	"context"
	"fmt"
	"strings"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/prwatch"
	"github.com/spf13/cobra"
)

// PRFixOptions are `gavel pr ai-fix`'s options: the PR, the loop's bounds and isolation, and the AI
// runtime. It runs an agent in the foreground, so it is a plain command, never an API operation or
// an agent's tool.
type PRFixOptions struct {
	Repo          string   `flag:"repo" short:"R" help:"GitHub owner/repo a bare PR number belongs to"`
	MaxIterations int      `flag:"max-iterations" help:"Max fix→push→re-poll rounds; 0 uses the pr.fix prompt's workflow.verify.maxIterations"`
	Follow        bool     `flag:"follow" help:"Wait until the selected checks and comments settle before fixing"`
	FailFast      bool     `flag:"fail-fast" help:"With --follow, start as soon as any check fails definitively"`
	Interval      string   `flag:"interval" help:"Poll interval (e.g. 30s, 1m)" default:"30s"`
	Logs          bool     `flag:"logs" help:"Give the agent the logs of failed, timed out and cancelled jobs"`
	TailLogs      int      `flag:"tail-logs" help:"Last N lines per job log (0 for all, with --logs)" default:"100"`
	Comments      []string `flag:"comments" help:"Only these review comments, by ID or @author patterns"`
	Actions       []string `flag:"actions" help:"Only these workflow actions, by MatchItem patterns"`
	HeadSHA       string   `flag:"head-sha" help:"Require this PR head SHA"`
	WholePR       bool     `flag:"whole-pr" help:"Require all checks and actionable review threads to be green"`
	Worktree      bool     `flag:"worktree" help:"Work in a fresh git worktree checked out at the PR head instead of the current checkout"`
	Args          []string `args:"true"`

	// Embedded: contributes --model, --backend, --api-key, --no-cache, --budget, --debug,
	// --max-tokens, --temperature, --permission-mode, --edit, --allowed-tools,
	// --disallowed-tools, --mcp, --hooks, --skills, --skill-dir, --user, --project, --memory,
	// --bare. Defaults overlay from ~/.captain.yaml via captain configure.
	captaincli.AIRuntimeOptions
}

func (o PRFixOptions) Help() api.Textable {
	return clicky.Text(`Fix a GitHub PR's failing checks and unresolved review comments with AI.

The PR's status is shown first, then handed to an agent through the pr.fix prompt.
The agent edits files, gavel commits and pushes each turn to the PR's head branch,
and the prompt's workflow.verify.commands re-poll gavel pr status until the PR is
green or --max-iterations runs out. Configure it under pr.fix in .gavel.yaml.
A conflicting PR has its base rebased in first, and the agent resolves the
conflict markers before fixing CI.

With no argument it fixes the current branch's PR. Accepts a PR number,
owner/repo#number or a PR URL. GitHub only, outside a sandbox job.

Examples:
  gavel pr ai-fix                     # fix the current branch's PR in this checkout
  gavel pr ai-fix 42 --worktree       # fix PR #42 in an isolated worktree at its head
  gavel pr ai-fix 42 --max-iterations 3`)
}

func runPRFix(ctx context.Context, opts PRFixOptions) (any, error) {
	if len(opts.Args) > 1 {
		return nil, fmt.Errorf("pr ai-fix takes one PR reference, got %d arguments", len(opts.Args))
	}
	target, err := provider.ParseTarget(strings.Join(opts.Args, ""))
	if err != nil {
		return nil, err
	}
	if target.RunID != 0 {
		return nil, fmt.Errorf("pr ai-fix needs a PR, not an Actions run or job")
	}
	workDir, err := getWorkingDir(ctx)
	if err != nil {
		return nil, err
	}
	repo := cmp.Or(target.Repo, opts.Repo)
	client, err := provider.Resolve(provider.Options{Repo: repo, WorkDir: workDir, Context: ctx})
	if err != nil {
		return nil, err
	}
	if client.Kind() != "github" || provider.InJob() {
		return nil, fmt.Errorf("pr ai-fix is only supported for GitHub PRs outside a sandbox job, not %s", provider.Name(client))
	}
	if target.PR == 0 {
		if target.PR, err = provider.BranchPR(ctx, client, provider.BranchPROptions{Dir: workDir, FallbackToRecent: true}); err != nil {
			return nil, err
		}
	}
	interval, err := time.ParseDuration(opts.Interval)
	if err != nil || interval <= 0 {
		return nil, fmt.Errorf("invalid --interval %q: expected a positive duration", opts.Interval)
	}
	ghOpts := github.Options{WorkDir: workDir, Repo: repo}
	result, _, err := prwatch.Run(prwatch.WatchOptions{Context: ctx, Options: ghOpts, PRNumber: target.PR, Interval: interval,
		Follow: opts.Follow, FailFast: opts.FailFast, Logs: opts.Logs, TailLogs: opts.TailLogs, Comments: opts.Comments,
		Actions: opts.Actions, ExpectedHead: opts.HeadSHA, WholePR: opts.WholePR})
	if err != nil {
		return nil, fmt.Errorf("read PR #%d's status: %w", target.PR, err)
	}
	// The status block first, so the input the agent acts on is on screen before its events stream.
	clicky.MustPrint(result, clicky.FormatOptions{})
	if err := runPRStatusAIFix(commonsContext.NewContext(ctx), opts, ghOpts, result); err != nil {
		return nil, fmt.Errorf("ai-fix: %w", err)
	}
	return nil, nil
}

func init() {
	clicky.RegisterSubCommandFn("pr", func(pr *cobra.Command) {
		clicky.AddNamedCommandWithContext("ai-fix", pr, PRFixOptions{}, runPRFix).Short = "Fix failing checks and review comments with AI until the PR is green"
	}, clicky.SubCommandOptions{Plain: true})
}
