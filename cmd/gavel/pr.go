// The gavel pr command group, and pr status: a PR's checks and pipeline jobs from GitHub, Azure DevOps
// or GitLab, for a PR, an Actions run or job, or the current branch's PR.
package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/commons-db/models"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/azuredevops"
	"github.com/flanksource/gavel/forge"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/prwatch"
	"github.com/spf13/cobra"
)

var prCmd = &cobra.Command{
	Use:   "pr",
	Short: "Pull request commands — the gavel replacement for gh pr / gh run",
	Long: `Inspect and drive GitHub pull requests and their Actions checks.

Prefer these over raw gh for PR/CI work — gavel renders workflow steps,
conclusions, timing, and failing-step logs in one view, and can feed failures
into the AI. Reserve raw gh for actions gavel does not cover.

Subcommands:
  status   Show PR checks and pipeline jobs for GitHub, Azure DevOps or GitLab
  blame    Recommend reviewers from CODEOWNERS, changed-line blame and file history
  create   Cherry-pick a commit into a fresh worktree and open a PR (AI title/body/branch)
  list     List PRs, optionally with CI status or a live browser dashboard (--ui)
  close    Close a PR without merging it (replaces gh pr close)
  reopen   Reopen a closed PR (replaces gh pr reopen)
  merge    Merge a PR now, or enable auto-merge with --auto (replaces gh pr merge)
  logs     Save failed, timed out and cancelled job logs to files and print their tails
  comment  Post Markdown with uploaded images to a GitHub or Azure DevOps PR
  resolve  Resolve an addressed review thread on an explicit PR
  search   Search the PR index the dashboard poller persisted (read-only, offline)

Examples:
  gavel pr status                 # current branch's PR + checks
  gavel pr blame 123              # recommended reviewers with supporting evidence
  gavel pr status 123 --logs      # PR #123 with failed and cancelled job logs
  gavel pr status --follow        # block until what you filtered on settles
  gavel pr status <actions job URL>   # that job, including runs without a PR
  gavel pr create <SHA>           # open a PR from one commit
  gavel pr list --ui              # live PR dashboard
  gavel pr close 123              # close PR #123 without merging
  gavel pr reopen 123             # reopen closed PR #123
  gavel pr merge 123 --head-sha HEAD          # rebase-merge PR #123 if its head is the local HEAD
  gavel pr merge 123 --auto --method squash   # squash-merge PR #123 once checks pass
  gavel pr logs 123               # write failed job logs to .gavel/pr-logs/123/
  gavel pr comment 123 --body-file release-notes.md --dry-run
  gavel pr resolve 123 --thread PRRT_example # resolve an addressed review thread
  gavel pr search parser panic    # find indexed PRs by title words`,
}

type PRStatusOptions struct {
	Rules    bool            `flag:"rules" help:"Include effective GitHub branch rulesets in PR JSON output"`
	HeadSHA  string          `flag:"head-sha" help:"Require this PR or workflow head SHA (HEAD resolves the local checkout revision)"`
	WholePR  bool            `flag:"whole-pr" help:"Require all checks and actionable review threads to be green"`
	Repo     string          `flag:"repo" short:"R" help:"GitHub owner/repo or hosted Azure DevOps repository URL"`
	Follow   bool            `flag:"follow" help:"Keep watching until the checks and comments you filtered on are settled"`
	FailFast bool            `flag:"fail-fast" help:"With --follow, stop as soon as any check or job fails definitively instead of waiting for the rest"`
	Interval string          `flag:"interval" help:"Poll interval (e.g. 30s, 1m)" default:"30s"`
	Logs     bool            `flag:"logs" help:"Fetch and include the logs of failed, timed out and cancelled jobs (uses extra API quota)"`
	TailLogs int             `flag:"tail-logs" help:"Last N output lines per job log or step excerpt (0 for all, with --logs)" default:"100"`
	Comments []string        `flag:"comments" help:"Filter review comments by MatchItem patterns over comment ID and @author/@bot tokens, e.g. '1,2,!3,*,!@coderabbit'"`
	Actions  []string        `flag:"actions" help:"Filter workflow actions by MatchItem patterns over run ID, workflow ID, workflow YAML path, workflow name, job ID, and job/check name"`
	Args     []string        `args:"true"`
	Context  context.Context `json:"-"`

	AIFix         bool `flag:"ai-fix" help:"Fix failing checks/comments with AI: each turn is committed and pushed, then the PR status is re-polled until it is green"`
	AIFixMaxIters int  `flag:"ai-fix-max-iterations" help:"Max fix→push→re-poll rounds; 0 uses the pr.fix prompt's workflow.verify.maxIterations"`
	Worktree      bool `flag:"worktree" help:"With --ai-fix, work in a fresh git worktree checked out at the PR head instead of the current checkout"`

	// Embedded: contributes --model, --backend, --api-key, --no-cache,
	// --budget, --debug, --max-tokens, --temperature, --permission-mode,
	// --edit, --allowed-tools, --disallowed-tools, --mcp, --hooks,
	// --skills, --skill-dir, --user, --project, --memory, --bare.
	// Defaults overlay from ~/.captain.yaml via captain configure.
	captaincli.AIRuntimeOptions
}

func (o PRStatusOptions) Help() api.Textable {
	return clicky.Text(`Show pull request status for GitHub or Azure DevOps, including checks and review comments.

Hosted Azure DevOps repositories are detected from origin or --repo. Accepts modern
and legacy hosted PR URLs. Uses AZURE_DEVOPS_EXT_PAT first, otherwise an Azure CLI
login. Azure status shows reviewer votes and includes blocking policies in merge readiness.
Without a comment filter, --follow waits for pipeline jobs and merge computation, and
returns once human policies are the remaining blocker.
Azure does not support --ai-fix or --worktree. Both providers support --whole-pr
and --head-sha for linked TODO verification, including native review threads.

Use this instead of gh pr view / gh run view / gh run list: one readable view of
every workflow step for the PR. With no argument it resolves the current branch's
PR (falling back to your most recent PR). Accepts a PR number, owner/repo + number,
a full PR URL, or a GitHub Actions run/job URL. Actions URLs inspect that exact
run or job directly, including pushes to main and runs without a pull request.
--follow waits for the selected job or run; --logs includes its failing job logs.
PR-only flags --whole-pr, --comments, --ai-fix and --worktree require a PR target.

When the PR published gavel results, each failing shard shows the failing tests and
lint violations, plus a "Reproduce locally" block with the exact gavel commands that
re-run them here: gavel test --pr <n> / gavel lint --pr <n>.

The GitHub linter includes this PR's CodeQL annotations automatically, with every
file, line, severity and message. --json includes them under each check's lint
field. --actions scopes them with their check; --logs is not required. Annotation
retrieval errors are reported as lintError and return a nonzero exit code. Findings
from a required failing CodeQL check are errors; otherwise they are warnings.
Other PRs, repository alerts and PR health rules are audited by gavel lint github.
PR status exit codes continue to reflect all failed checks, including optional ones.

A PR that conflicts with its base gets a "Merge conflicts" section listing every
conflicting path and how it conflicts, plus the git commands that resolve it.
The exit code is 1 whenever the PR cannot merge — a failing check, a failing job,
a failing gavel shard, or a merge conflict — and 0 only when it is clear on all
four.

Key flags:
  --follow          Poll until done, where done means the dimensions you filtered on have
                    settled: with --actions, the selected checks completed; with --comments,
                    the selected review threads resolved; with both, both; with neither, the
                    whole rollup (--interval sets the cadence, default 30s)
  --fail-fast       With --follow, return at the first definitive failure (FAILURE,
                    TIMED_OUT, STARTUP_FAILURE) instead of waiting for the rest
  --logs            Also fetch failed, timed out and cancelled job logs (--tail-logs limits each job log and step excerpt)
  --comments LIST   Filter comments by MatchItem patterns over IDs and @author/@bot tokens
  --actions LIST    Filter actions by MatchItem patterns over run/workflow IDs, YAML path, workflow name, or job/check name
  --ai-fix          Fix failures/comments with AI, committing and pushing each turn, then
                    re-polling this same status until it is green (--ai-fix-max-iterations
                    caps the rounds). Configure it under pr.fix in .gavel.yaml.
                    A conflicting PR has its base merged in first, and the agent resolves
                    the conflict markers before fixing CI; the merge is pushed for it.
  --worktree        With --ai-fix, work in a fresh git worktree at the PR head, so the
                    current checkout (its branch and uncommitted work) is never touched

Examples:
  gavel pr status                              # current branch's PR
  gavel pr status 123                          # PR #123 in this repo
  gavel pr status owner/repo 123               # PR #123 in another repo
  gavel pr status https://github.com/o/r/pull/1
  gavel pr status https://dev.azure.com/acme/product/_git/service/pullrequest/27 --logs
  gavel pr status https://github.com/o/r/actions/runs/123/job/456 --logs   # that exact job, with or without a PR
  gavel pr status --follow                   # block until every check settles
  gavel pr status --follow --actions 'CI / Test' --fail-fast   # stop the moment Test goes red
  gavel pr status --follow --comments '@coderabbit'            # wait until those threads resolve
  gavel pr status 123 --logs                   # include failed and cancelled job logs
  gavel pr status --comments '1,2,!3,*,!@coderabbit'
  gavel pr status --actions '.github/workflows/ci.yml,!deploy'
  gavel pr status --actions 'lint,Install Tests - windows-amd64'   # by job/check name
  gavel pr status --ai-fix                     # fix, push, and re-poll until checks pass
  gavel pr status 123 --ai-fix --worktree      # same, isolated from the current checkout`)
}

// validate rejects flag combinations that would silently do nothing.
func (o PRStatusOptions) validate() error {
	if o.WholePR && (len(o.Actions) > 0 || len(o.Comments) > 0) {
		return fmt.Errorf("--whole-pr cannot be narrowed with --actions or --comments")
	}
	if o.FailFast && !o.Follow {
		return fmt.Errorf("--fail-fast requires --follow: without it `pr status` already returns after a single poll")
	}
	if o.Worktree && !o.AIFix {
		return fmt.Errorf("--worktree requires --ai-fix: it isolates the fix run, and a plain status poll edits nothing")
	}
	return nil
}

func runPRStatus(opts PRStatusOptions) (any, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}

	target, err := parseStatusTarget(opts.Args)
	if err != nil {
		return nil, err
	}
	if target.RunID != 0 {
		if opts.WholePR || len(opts.Comments) > 0 || opts.AIFix || opts.Worktree || opts.Rules {
			return nil, fmt.Errorf("actions URLs do not support --whole-pr, --comments, --ai-fix, --worktree or --rules; specify a PR target")
		}
		if provider.InJob() {
			return nil, fmt.Errorf("actions URLs are not supported inside a sandbox job; specify its PR target")
		}
	}
	workDir, err := getWorkingDir()
	if err != nil {
		return nil, err
	}
	if opts.HeadSHA != "" {
		opts.HeadSHA, err = provider.Revision(opts.Context, workDir, opts.HeadSHA)
		if err != nil {
			return nil, err
		}
	}
	repo := target.Repo
	if repo == "" {
		repo = opts.Repo
	}
	client, err := provider.Resolve(provider.Options{Repo: repo, WorkDir: workDir})
	if err != nil {
		return nil, err
	}
	if client.Kind() != "github" {
		if opts.Rules {
			return nil, fmt.Errorf("--rules is only supported for GitHub PRs")
		}
		return runClientPRStatus(opts, target, client, workDir, provider.Name(client))
	}
	if provider.InJob() {
		if opts.Rules {
			return nil, fmt.Errorf("--rules is not supported inside a sandbox job")
		}
		return runClientPRStatus(opts, target, client, workDir, "a sandbox job")
	}

	ghOpts, err := prGitHubOptions(target.Repo, opts.Repo)
	if err != nil {
		return nil, err
	}

	prNumber := target.PR
	actions := opts.Actions
	if prNumber == 0 && target.RunID == 0 {
		prNumber = resolveOrFallbackPR(ghOpts)
	}

	interval, err := time.ParseDuration(opts.Interval)
	if err != nil || interval <= 0 {
		return nil, fmt.Errorf("invalid --interval %q: expected a positive duration", opts.Interval)
	}
	if opts.TailLogs < 0 {
		return nil, fmt.Errorf("--tail-logs must not be negative")
	}
	watchOpts := prwatch.WatchOptions{
		Context:      opts.Context,
		Options:      ghOpts,
		PRNumber:     prNumber,
		RunID:        target.RunID,
		JobID:        target.JobID,
		Interval:     interval,
		Follow:       opts.Follow,
		FailFast:     opts.FailFast,
		Logs:         opts.Logs,
		TailLogs:     opts.TailLogs,
		Comments:     opts.Comments,
		Actions:      actions,
		ExpectedHead: opts.HeadSHA,
		WholePR:      opts.WholePR,
	}

	result, code := prwatch.Run(watchOpts)
	exitCode = code
	if result == nil {
		return nil, nil
	}
	if opts.Rules {
		result.PR.MergeRules, err = github.FetchBranchRules(ghOpts, result.PR.BaseRefName)
		if err != nil {
			return nil, err
		}
	}
	if opts.Logs && !result.HasRunNeedingLogs() {
		logger.Infof("--logs had no effect: no failed, timed out or cancelled jobs found")
	}
	if opts.AIFix {
		// Print the status block first so the user sees the input the AI is
		// about to act on before live ai-fix events start streaming to
		// stderr. Returning nil suppresses clicky's trailing print of the
		// same data — the captain history rendered after the run is the
		// meaningful tail in this mode.
		clicky.MustPrint(result, clicky.FormatOptions{})

		ctx := opts.Context
		if ctx == nil {
			ctx = commonsContext.NewContext(context.Background())
		}
		if aiErr := runPRStatusAIFix(ctx, opts, ghOpts, result); aiErr != nil {
			return nil, fmt.Errorf("ai-fix: %w", aiErr)
		}
		// The exit code captured above describes the pre-fix PR, which the fix
		// has just invalidated. --ai-fix's definition of done is its own
		// workflow.verify.commands gate, and reaching here means that gate
		// passed; a failure would have returned an error above.
		exitCode = 0
		return nil, nil
	}

	return result, nil
}

// prGitHubOptions resolves which repo a pr subcommand targets: a repo parsed
// from the positional ref wins, then --repo, and otherwise the working
// directory's git remote.
func prGitHubOptions(argRepo, flagRepo string) (github.Options, error) {
	switch {
	case argRepo != "":
		return github.Options{Repo: argRepo}, nil
	case flagRepo != "":
		return github.Options{Repo: flagRepo}, nil
	}
	workDir, err := getWorkingDir()
	if err != nil {
		return github.Options{}, fmt.Errorf("failed to get working directory: %w", err)
	}
	return github.Options{WorkDir: workDir}, nil
}

// statusTarget is what `pr status` was pointed at: a PR, or an Actions run/job
// URL identifying an exact workflow run or job.
type statusTarget struct {
	Repo  string
	PR    int
	RunID int64
	JobID int64
}

func parseStatusTarget(args []string) (statusTarget, error) {
	if len(args) == 1 && provider.IsAzure(args[0]) {
		repo, number, err := azuredevops.ParsePRURL(args[0])
		return statusTarget{Repo: repo.URL(), PR: number}, err
	}
	if len(args) == 1 {
		if pr, err := forge.ParsePullRequestURL(args[0]); err == nil && pr.Provider == models.ConnectionTypeGitlab {
			return statusTarget{Repo: pr.Repo, PR: pr.Number}, nil
		}
	}
	if len(args) == 1 && strings.Contains(args[0], "/actions/runs/") {
		repo, runID, jobID, err := github.ParseRunURL(args[0])
		if err != nil {
			return statusTarget{}, err
		}
		return statusTarget{Repo: repo, RunID: runID, JobID: jobID}, nil
	}
	repo, prNumber, err := parseStatusArgs(args)
	return statusTarget{Repo: repo, PR: prNumber}, err
}

func parseStatusArgs(args []string) (repo string, prNumber int, err error) {
	switch len(args) {
	case 0:
		return "", 0, nil
	case 1:
		return parsePRRef(args[0])
	case 2:
		prNumber, err = strconv.Atoi(args[1])
		if err != nil || prNumber <= 0 {
			return "", 0, fmt.Errorf("invalid PR number %q: expected a positive integer", args[1])
		}
		if provider.IsAzure(args[0]) {
			parsed, parseErr := azuredevops.ParseRepository(args[0])
			return parsed.URL(), prNumber, parseErr
		}
		repo, err = resolveRepoArg(args[0])
		if err != nil {
			return "", 0, err
		}
		return repo, prNumber, nil
	}
	return "", 0, fmt.Errorf("too many arguments")
}

func resolveOrFallbackPR(ghOpts github.Options) int {
	_, err := github.FetchPR(ghOpts, 0)
	if err == nil {
		return 0
	}

	logger.Infof("No PR found for current branch, checking most recent PR...")
	// Search open PRs first. Searching every state picks the most recent PR
	// regardless of age, so a repo with no open work resolves to something
	// merged months ago and reports its long-stale checks as if they were live.
	for _, state := range []string{"open", "all"} {
		results, _, searchErr := github.SearchPRs(ghOpts, github.PRSearchOptions{
			Author: "@me",
			State:  state,
			Limit:  1,
		})
		if searchErr != nil || len(results) == 0 {
			continue
		}
		logger.Infof("Using most recent %s PR #%d: %s", state, results[0].Number, results[0].Title)
		return results[0].Number
	}

	return 0
}

func init() {
	rootCmd.AddCommand(prCmd)
	clicky.AddNamedCommand("status", prCmd, PRStatusOptions{}, runPRStatus)
}
