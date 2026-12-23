// The gavel pr command group: the pr entity (pr/entity) generates its list, get and actions, and the
// plain commands not yet converted to entity verbs mount beside them.
package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

const prShort = "Pull request commands — the gavel replacement for gh pr / gh run"

const prLong = `Inspect and drive pull requests and their CI on GitHub, Azure DevOps and GitLab.

Prefer these over raw gh for PR/CI work — gavel renders workflow steps,
conclusions, timing, and failing-step logs in one view. Reserve raw gh for
actions gavel does not cover.

A PR is named by its number (with --repo for another repository), owner/repo#n,
or its URL. With no PR, an action acts on the PR of the branch checked out in
--worktree (an absolute path of a registered project's checkout or worktree), or
on the CLI of the branch checked out where it runs. Every action is also an API
operation (/api/v1/pr) and an MCP and chat tool (pr_status, pr_merge, …).

Subcommands:
  status          Show a PR's checks, jobs and review threads; exits non-zero unless green
  logs            Save failed, timed out and cancelled job logs to files and print their tails
  merge           Merge a PR now, or enable auto-merge with --auto (replaces gh pr merge)
  close           Close a PR without merging it (replaces gh pr close)
  reopen          Reopen a closed PR (replaces gh pr reopen)
  rerun           Rerun a PR's failed Actions jobs, or a run or job by URL (replaces gh run rerun)
  comment         Post Markdown with uploaded images to a GitHub or Azure DevOps PR
  resolve-thread  Resolve an addressed review thread
  approve         Approve a PR
  get             A PR's status snapshot as JSON
  ai-fix          Fix failing checks and review comments with AI until the PR is green
  blame           Recommend reviewers from CODEOWNERS, changed-line blame and file history
  create          Cherry-pick a commit into a fresh worktree and open a PR (AI title/body/branch)
  list            List PRs, optionally with CI status or a live browser dashboard (--ui)
  search          Search the PR index the dashboard poller persisted (read-only, offline)`

const prExamples = `  gavel pr                                    # the current repository's open PRs
  gavel pr status                             # current branch's PR + checks
  gavel pr status 123 --logs                  # PR #123 with failed and cancelled job logs
  gavel pr status --follow --fail-fast        # block until checks settle, or the first failure
  gavel pr status <actions job URL>           # that job, including runs without a PR
  gavel pr status --worktree /src/acme-topic  # the PR of that worktree's branch
  gavel pr merge 123 --head-sha HEAD          # rebase-merge PR #123 if its head is the local HEAD
  gavel pr merge 123 --auto --method squash   # squash-merge PR #123 once checks pass
  gavel pr close 123 -c "superseded by #130"  # comment, then close
  gavel pr reopen 123                         # reopen closed PR #123
  gavel pr rerun 123                          # run PR #123's failed jobs again
  gavel pr logs 123                           # write failed job logs to .gavel/pr-logs/123/
  gavel pr comment 123 --body-file release-notes.md --dry-run
  gavel pr resolve-thread 123 --thread PRRT_example
  gavel pr ai-fix 123                         # fix, push and re-poll until checks pass
  gavel pr create <SHA>                       # open a PR from one commit
  gavel pr list --ui                          # live PR dashboard`

const prStatusLong = `Show pull request status for GitHub, Azure DevOps or GitLab: checks, pipeline jobs,
reviews and review threads. The exit code is 1 whenever the PR cannot merge — a
failing check, a failing job, a failing gavel shard, or a merge conflict — and 0
only when it is clear on all four; with --whole-pr or --comments, unresolved
review threads also fail it. Accepts a GitHub Actions run or job URL as the PR, to
inspect that exact run or job, including pushes to main and runs without a PR.

When the PR published gavel results, each failing shard shows the failing tests and
lint violations, plus a "Reproduce locally" block with the exact gavel commands that
re-run them here. A PR that conflicts with its base gets a "Merge conflicts" section
listing every conflicting path and the git commands that resolve it.

--follow polls until done, where done means the dimensions you filtered on have
settled: with --actions, the selected checks completed; with --comments, the
selected review threads resolved; with both, both; with neither, the whole rollup.
--fail-fast returns at the first definitive failure. --whole-pr requires every
check and actionable review thread to be green, and --head-sha pins the head the
checks must be for (HEAD resolves in the worktree).`

const prStatusExamples = `  gavel pr status                              # current branch's PR
  gavel pr status 123                          # PR #123 in this repo
  gavel pr status acme/widgets#123             # PR #123 in another repo
  gavel pr status https://github.com/o/r/pull/1
  gavel pr status https://dev.azure.com/acme/product/_git/service/pullrequest/27 --logs
  gavel pr status https://github.com/o/r/actions/runs/123/job/456 --logs   # that exact job
  gavel pr status --follow --actions 'CI / Test' --fail-fast   # stop the moment Test goes red
  gavel pr status --follow --comments '@coderabbit'            # wait until those threads resolve
  gavel pr status --head-sha HEAD --follow --fail-fast --whole-pr --logs --tail-logs 40
  gavel pr status --worktree /src/acme-topic   # the PR of that worktree's branch`

const prMergeLong = `Merge a pull request, or enable auto-merge on it — the gavel alternative to gh pr merge.

The PR is read first so a merged or closed PR fails before any mutation is sent.
--head-sha pins the merge to the head you verified: the host refuses it if the
branch moved since. --auto enables auto-merge so the PR lands once its required
checks and reviews pass; on a PR that already has auto-merge it updates the
method. When GitHub cannot rebase the branch, retry with --method squash or merge.`

const prMergeExamples = `  gavel pr merge                                  # rebase-merge the current branch's PR
  gavel pr merge 123 --method squash              # squash-merge PR #123
  gavel pr merge 123 --head-sha HEAD              # only if the PR head is the local HEAD
  gavel pr merge 123 --auto --method squash       # auto-merge once checks pass
  gavel pr merge acme/widgets#123 --method merge --title "Release 1.2"`

const prLogsLong = `Save the full logs of a PR's failed, timed out and cancelled jobs to files.

Each job's full log is written to <dir>/<pr>/<job id>-<job name>.log, with --dir
relative to the repository root (default .gavel/pr-logs). The output lists one row
per job: name, conclusion, URL, the absolute log path and the last --tail lines.
Read or search the file for anything beyond the tail. A PR with no failed jobs
returns an explicit "no failed jobs" result.`

const prLogsExamples = `  gavel pr logs                         # current branch's PR
  gavel pr logs 123 --tail 50           # PR #123, 50-line tails
  gavel pr logs 123 --actions 'CI / Test'   # only the matching jobs
  gavel pr logs 123 --dir /tmp/pr-logs --json`

const prCloseExamples = `  gavel pr close                                # current branch's PR
  gavel pr close 123                            # PR #123 in this repo
  gavel pr close https://github.com/o/r/pull/1  # by URL
  gavel pr close 123 -c "superseded by #130"    # comment, then close`

const prReopenExamples = `  gavel pr reopen 123                            # PR #123 in this repo
  gavel pr reopen acme/widgets#123               # PR #123 in another repo
  gavel pr reopen 123 -c "picking this back up"  # reopen, then comment`

const prRerunLong = `Run a PR's failed, timed out and cancelled GitHub Actions jobs again, on the same commit.

Each finished workflow run with failed jobs gets a new attempt of those jobs and the
jobs that depend on them; --all reruns every job. GitHub reruns only finished runs, so
one still in progress is listed and skipped, and the command fails when there is no
other. An Actions run URL reruns that run's failed jobs, and a job URL that one job.
Azure DevOps and GitLab are not supported.`

const prRerunExamples = `  gavel pr rerun                         # current branch's PR
  gavel pr rerun 123                     # PR #123's failed jobs
  gavel pr rerun 123 --all               # every job
  gavel pr rerun https://github.com/o/r/actions/runs/456/job/789   # that job
  gavel pr status 123 --follow           # then wait for the result`

const prResolveThreadExamples = `  gavel pr resolve-thread 123 --thread PRRT_example --repo acme/widgets
  gavel pr status 123 --json   # each review thread's threadId`

// describePRCommands gives the generated pr command and its actions their CLI help.
func describePRCommands(root *cobra.Command) error {
	pr, _, err := root.Find([]string{"pr"})
	if err != nil || pr == root {
		return fmt.Errorf("the pr entity was not generated into %s: %v", root.Name(), err)
	}
	pr.Short, pr.Long, pr.Example = prShort, prLong, prExamples
	help := map[string][2]string{
		"status":         {prStatusLong, prStatusExamples},
		"merge":          {prMergeLong, prMergeExamples},
		"logs":           {prLogsLong, prLogsExamples},
		"close":          {"", prCloseExamples},
		"reopen":         {"", prReopenExamples},
		"rerun":          {prRerunLong, prRerunExamples},
		"resolve-thread": {"", prResolveThreadExamples},
	}
	for name, text := range help {
		action, _, err := pr.Find([]string{name})
		if err != nil || action == pr {
			return fmt.Errorf("the pr entity has no %s command: %v", name, err)
		}
		if text[0] != "" {
			action.Long = text[0]
		}
		action.Example = text[1]
	}
	return nil
}

// replaceEntityList drops the pr entity's generated `list` subcommand, so the plain `pr list` —
// the dashboard, CI status and cross-repository search — keeps its name. The entity's list is
// `gavel pr` itself, as GET /api/v1/pr and the `pr` tool, so nothing is lost.
func replaceEntityList(pr *cobra.Command) {
	for _, child := range pr.Commands() {
		if child.Name() == "list" {
			pr.RemoveCommand(child)
		}
	}
}
