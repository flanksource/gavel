package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/flanksource/captain/pkg/aiflags"
	captainapi "github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/commons/logger"
	commitpkg "github.com/flanksource/gavel/commit"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/verify"
	"github.com/flanksource/repomap"
)

type CommitOptions struct {
	groupModelFields captainapi.FieldPresence
	Args             []string `json:"-" args:"true"`
	Stage            string   `flag:"stage" help:"Which changes to commit: session (default; resolves GAVEL_SESSION_ID/CLAUDE_CODE_SESSION_ID/CLAUDE_SESSION_ID/CODEX_SESSION_ID and commits only that session's edited files, falling back to staged when none is set), staged|unstaged|all, or an explicit Claude/Codex session id or prefix" default:"session"`
	CommitAll        bool     `flag:"commit-all" short:"A" help:"Split the change set into logical commits via the LLM (a separate chore commit collects lock/generated files). Implied by --max-commits."`
	Interactive      bool     `flag:"interactive" short:"i" help:"Open an interactive tree picker over all changed files (staged, unstaged, untracked); selecting confirms which files to commit"`
	Batch            bool     `flag:"batch" short:"b" help:"With -i, queue multiple selected file batches before generating messages and committing them"`
	Tree             bool     `flag:"tree" short:"t" help:"Alias for --interactive"`
	Summary          bool     `flag:"summary" short:"s" help:"With -i, stream a one-line AI summary into each candidate file row in the picker"`
	MaxCommits       int      `flag:"max-commits" help:"Max number of logical commits to produce (excluding the chore commit for lock/generated files). Setting this implies -A. Defaults to 7 when grouping." default:"0"`
	Message          string   `flag:"message" short:"m" help:"Explicit commit message (skips only the message-generation LLM call)"`
	// Embedded: contributes --model, --mode, --backend, --effort,
	// --fallback, --temperature and --no-cache, parsed by captain so a compact
	// selector ("agent:opus:high") keeps its backend and effort all the way to the
	// provider. It replaces a bare --model string, which could not.
	aiflags.ModelFlags

	GroupModel         string `flag:"group-model" help:"Override LLM model for AI commit grouping (-A) from .gavel.yaml commit.grouping.model; falls back to --model" category:"Model selection"`
	DryRun             bool   `flag:"dry-run" help:"Print the generated message without committing"`
	Force              bool   `flag:"force" help:"Skip pre-commit hooks"`
	Push               string `flag:"push" short:"p" help:"Push to a matching open PR or open a new PR: true (bare -p) pushes commits ahead of the branch's upstream; branch pushes the whole branch and seeds the PR from every commit ahead of the default branch, so an already-pushed branch can get its PR. Skips the commit step when nothing is staged so existing local commits can be pushed."`
	Target             string `flag:"target" help:"With --push, select [remote/]base[:topic] for the PR and push. Remote defaults to origin; topic defaults to the current branch (generated on protected branches). Example: zim/main:feat/new-topic."`
	AutoMerge          bool   `flag:"auto-merge" help:"With -p, enable automatic completion of the GitHub or Azure DevOps PR that -p opens or pushes to once required checks and approvals pass."`
	ForceWithLease     bool   `flag:"force-with-lease" help:"With -p, retry a non-fast-forward push rejection with --force-with-lease against the remote tip recorded before the push, without prompting."`
	MergeType          string `flag:"merge-type" help:"Merge method for --auto-merge: rebase|squash|merge" default:"rebase"`
	Fixup              string `flag:"fixup" help:"Squash staged files into existing commits. Pass a hash to target one commit, or use bare --fixup to auto-route each file by last-touched commit on origin/main..HEAD."`
	NoAutosquash       bool   `flag:"no-autosquash" help:"With --fixup, skip the automatic 'git rebase -i --autosquash' that folds fixup commits into their targets."`
	Since              string `flag:"since" help:"Review <since>..HEAD and merge commits sharing a Gavel-Issue-Id trailer into one commit (history only; ignores staged files). Accepts a ref (origin/main), sha, or ~N / HEAD~N. Prompts before rewriting; -y to skip. Refuses to rewrite commits already on a remote."`
	Precommit          string `flag:"precommit" help:"Behavior for pre-commit gitignore and linked dependency checks: prompt|fail|skip|false"`
	Lint               string `flag:"lint" help:"Run all detected linters over staged files before committing: true|false (default: false; overrides .gavel.yaml commit.lint.enabled)"`
	LintSecrets        string `flag:"lint-secrets" help:"Run the betterleaks/secrets linter over staged files before committing: true|false (default: true; overrides .gavel.yaml commit.lint.secrets)"`
	AIFix              string `flag:"ai-fix" help:"Automatically repair commit lint findings: true|false; overrides commit.lint.aiFix"`
	AIFixMaxIterations int    `flag:"ai-fix-max-iterations" help:"Maximum commit AI repair iterations; overrides commit.lint.aiFixMaxIterations"`
	Tidy               string `flag:"tidy" help:"Run 'go mod tidy' in every Go module whose go.mod is staged before committing and stage any go.mod/go.sum updates: true|false (default: false, or true with -p; overrides .gavel.yaml commit.tidy.enabled). May stage previously-unstaged go.mod/go.sum edits."`
	WorkDir            string `flag:"work-dir" help:"Working directory"`
	IndexPatch         string `flag:"index-patch" help:"Commit exactly this staged snapshot (an absolute patch path written by the dashboard commit queue) from a private index, leaving the rest of the index untouched; deletes the patch once committed. Not valid with file arguments, -i, --fixup or --since."`
	Yes                bool   `flag:"yes" short:"y" help:"Assume yes: auto-unstage linked-dep replacements and auto-AI-fix lint findings instead of prompting."`
	AddMetadata        bool   `flag:"add-metadata" default:"true" help:"Append Gavel-Issue-Id / Claude-Session-Id trailers to commit messages, sourced from GAVEL_ISSUE_ID / GAVEL_SESSION_ID (set by 'gavel todos run')."`

	// push and pushMode are Push parsed by runCommit.
	push     bool
	pushMode commitpkg.PushMode
}

func (o CommitOptions) Help() api.Textable {
	return clicky.Text(`Generate a conventional commit message via LLM and run pre-commit hooks.

Reads pre-commit hooks from .gavel.yaml under commit.hooks. Hooks run with
sh -c in the git root and abort the commit on non-zero exit. Pass --force
to skip hooks.

Before hooks run, staged files are checked against commit.gitignore patterns
(typically set in ~/.gavel.yaml). Matches trigger a per-file prompt to
(1) append the matched pattern to the repo .gitignore, (2) append the file's
folder, (3) append the exact file, (4) allow it via commit.allow in the repo's
.gavel.yaml, (5) continue this commit once without persisting any change, or
(6) cancel. --precommit=fail|skip|false overrides the prompt; non-TTY runs
auto-escalate prompt -> fail.

Staged go.mod / go.work / package.json files are also scanned for local
references that escape the git root (go.mod replace, go.work use,
package.json file:/link:/portal: or ../ paths). Newly introduced or changed
violations relative to HEAD prompt to (1) unstage the manifest so the bad edit
is dropped from the commit, (2) ignore and keep it in this commit, or
(3) cancel. --precommit controls this check too, and skip|false disables both
the gitignore and linked-deps checks entirely.

Positional file arguments (gavel commit <files>) commit exactly those paths:
gavel resets the index and stages only the named files or directories, so
--stage is ignored. Combine with -A to group just those paths into logical
commits. Not valid with -i, --fixup, or --since.

--index-patch <file> commits a staged snapshot instead of the index: the
dashboard commit queue snapshots each queued commit's staged changes (line
selections included) and removes them from the index, so later staging cannot
leak into the queued commit. The commit runs from a private index of HEAD plus
the patch, then the real index's entries for the committed paths move to the
new HEAD and the patch is deleted; a failed run keeps the patch for a retry.

Explicitly named ignored paths offer Force-add and continue or Cancel commit
before the index changes. Approval applies only to those paths; ignore rules
stay unchanged and normal checks still run. Without an interactive terminal
or dashboard prompt handler, use git add -f -- <paths>, then
gavel commit --stage staged. --yes alone does not force-add ignored paths.

The -i / -t flags open an interactive tree picker over every changed file
(staged, unstaged, and untracked) — no need to git add first. Move the
cursor or hover over a file to see its colored unified patch. Scroll
with the mouse wheel or Page Up and Page Down. Hold Shift with the
left or right arrow to pan long lines. Click a checkbox to toggle its
selection. Each row shows the file's language and repomap scope
(e.g. Go · architecture, TypeScript · test) plus its line delta. Toggle individual files with
space, whole folders with 'a' (selecting a folder selects all its
descendants), every Go file with 'g', or every test-scoped file with
't'. Press '/' to filter the file tree by path, status, language, or
scope; enter keeps the current filter and esc clears it. Press 'i' to
add the highlighted file ('f'), its containing folder
('d'), or every file with its extension ('e') to .gitignore — already-
tracked matches are unstaged with 'git rm --cached' so the new ignore
takes effect immediately. Press enter to confirm; gavel resets the
index and stages exactly the chosen paths before running the normal
commit pipeline. After each commit, the picker reopens over the
remaining changed files so you can build several focused commits in
one session — exit any time with esc or ctrl+c. -i is mutually
exclusive with -A and -m. Pair with -s to stream a one-line AI summary
into each candidate file row while the picker remains interactive.
Combine with --dry-run to preview a single commit without looping.

Add -b / --batch to queue every interactive selection before any commit-message
AI or commit runs. Each confirmed selection is one commit boundary. After
queuing at least one batch, esc or ctrl+c finishes selection and processes the
queued batches in order; cancelling the first picker aborts. Batch mode cannot
be combined with -s because summaries invoke AI while the picker is open.

The -A flag stages all changes and asks the LLM to split them into logical
commits — one feature/fix/refactor each — capped at --max-commits (default 7,
excluding the chore commit that collects lock/generated files). Passing
--max-commits implies -A. An LLM writes the conventional commit message for
each group.

With --push (-p), if nothing is staged the commit step is skipped and the
existing local commits ahead of upstream are pushed instead. A new PR is
opened (or pushed to a matching open PR). When neither staged changes nor
ahead-of-upstream commits exist, gavel exits non-zero with "nothing to
commit and no local commits ahead of upstream".

A non-fast-forward push rejection offers a retry with --force-with-lease
when the destination has a local tracking ref. The retry requires explicit
confirmation, even with --yes, and checks that the remote tip still matches
the commit shown in the prompt. Pass --force-with-lease to retry without the
prompt: the lease still pins the tracking ref recorded before the push, so a
commit someone else pushed in the meantime is never overwritten. Without a
tracking ref, gavel asks you to fetch and review the branch instead.

--push=branch publishes the whole branch instead: commits are counted from
the default branch rather than the branch's upstream, and every commit on the
branch seeds the PR title/body. Use it to open a PR for a branch that is
already pushed but has no PR yet.

Use --target [remote/]base[:topic] with --push to choose the merge base, remote (default origin), and optionally the remote topic branch name. For example, --target zim/main:feat/new-topic pushes HEAD to feat/new-topic on zim and opens a PR against main in that remote's repository. Without a topic override, the current branch is used (generated on protected branches or the selected base). An explicit target seeds the PR from every commit ahead of the selected base. Only existing PRs matching the selected base and explicit topic are reused.

Add --auto-merge to enable GitHub auto-merge or Azure DevOps auto-complete on a
PR that -p opens or pushes to. Gavel runs pr.verification fixtures and fixtures
from the PR, linked issues and TODOs before requesting auto-merge. Review remote
fixture digests before setting GAVEL_TRUSTED_FIXTURES. The provider merges it once required checks and
approvals pass. --merge-type sets the method (rebase|squash|merge, default
rebase). If the provider rejects the request, gavel exits non-zero with the PR
number.

Examples:
  gavel commit                          # session-scoped: commits only the running agent's edits, else staged changes
  gavel commit foo.go bar.go            # commit exactly these files (index is reset to just them, --stage ignored)
  gavel commit -A pkg/ internal/        # LLM-grouped logical commits over just the named paths
  gavel commit -i                       # tree picker over all changed files; no git add needed
  gavel commit -t                       # alias for the tree picker
  gavel commit -i -s                    # stream one-line AI summaries into the picker rows
  gavel commit -i -b                    # queue several picker selections, then commit them in order
  gavel commit -i --dry-run             # preview message for the picked subset
  gavel commit -A                       # LLM-grouped logical commits (up to 7)
  gavel commit -A --max-commits=3       # cap at 3 logical commits (chore commit excluded)
  gavel commit --max-commits=3          # same as above; --max-commits implies -A
  gavel commit -m "chore: bump dep"     # explicit message, skip message-generation LLM call
  gavel commit --stage staged           # commit only what is already git-added (the pre-session default)
  gavel commit --stage all --dry-run    # stage everything, print message
  gavel commit --stage <session-id>     # commit only files edited by a Claude/Codex session (prefix accepted)
  gavel commit --force                  # skip hooks
  gavel commit -y                       # auto-unstage linked-dep replacements, auto-AI-fix lint findings
  gavel commit --precommit=fail         # error on gitignore or linked-deps issues
  gavel commit --lint=true              # also run every detected linter on staged files
  gavel commit --lint-secrets=false     # skip the betterleaks secrets scan (default: on)
  gavel commit -p                       # commit (if anything staged) then push / open PR
  gavel commit -p                       # with nothing staged: skip commit, push HEAD, open PR
  gavel commit -p --auto-merge          # open PR and enable auto-merge (rebase) once checks pass
  gavel commit --push=branch --auto-merge  # open an auto-merge PR for an already-pushed branch
  gavel commit -p --target main          # use origin and merge into main
  gavel commit -p --target zim/main:feat/new-topic  # select remote, base and topic
  gavel commit -p --auto-merge --merge-type=squash  # auto-merge with a squash merge
  gavel commit -p --force-with-lease    # push rewritten history without the retry prompt
  gavel commit --fixup=<hash>           # squash all staged files into <hash>, then autosquash
  gavel commit --fixup                  # auto-route each file by last-touching commit; leftovers fall through to a normal commit
  gavel commit --fixup --no-autosquash  # leave fixup! commits in place; user runs rebase later
  gavel commit --since=origin/main      # merge commits sharing a Gavel-Issue-Id in origin/main..HEAD into one each
  gavel commit --since=~20 --dry-run    # preview which Gavel-Issue-Id groups in the last 20 commits would merge`)
}

func init() {
	registerCommitCommand(rootCmd, runCommit)
}

// parsePushFlag maps --push (a bare -p is "true") to whether to push and
// which commits the push publishes.
func parsePushFlag(value string) (bool, commitpkg.PushMode, error) {
	switch value {
	case "", "false":
		return false, commitpkg.PushModeCommits, nil
	case "true":
		return true, commitpkg.PushModeCommits, nil
	case string(commitpkg.PushModeBranch):
		return true, commitpkg.PushModeBranch, nil
	}
	return false, commitpkg.PushModeCommits, fmt.Errorf("--push must be true, false or branch, got %q", value)
}

func buildCommitOptions(opts CommitOptions, workDir string, cfg verify.GavelConfig, files []string) commitpkg.Options {
	// --max-commits, when unset, falls back to commit.maxCommits from config — but
	// only when grouping (-A) is requested, so a config default never forces
	// grouping onto a plain `gavel commit`. commit.Run applies the hardcoded 7
	// default when both are unset.
	maxCommits := opts.MaxCommits
	if maxCommits == 0 && opts.CommitAll {
		maxCommits = cfg.Commit.MaxCommits
	}
	return commitpkg.Options{
		WorkDir:         workDir,
		Stage:           opts.Stage,
		Files:           files,
		IndexPatch:      opts.IndexPatch,
		CommitAll:       opts.CommitAll,
		Interactive:     opts.Interactive || opts.Tree,
		Batch:           opts.Batch,
		Summary:         opts.Summary,
		MaxCommits:      maxCommits,
		DryRun:          opts.DryRun,
		Force:           opts.Force,
		Flags:           opts.ModelFlags,
		GroupModel:      captainapi.Model{Name: opts.GroupModel, Explicit: opts.groupModelFields.Clone()},
		Message:         opts.Message,
		Push:            opts.push,
		PushMode:        opts.pushMode,
		Target:          opts.Target,
		AutoMerge:       opts.AutoMerge,
		ForceWithLease:  opts.ForceWithLease,
		MergeType:       opts.MergeType,
		Fixup:           opts.Fixup,
		Since:           opts.Since,
		Autosquash:      !opts.NoAutosquash,
		PrecommitMode:   opts.Precommit,
		LintFlag:        opts.Lint,
		LintSecretsFlag: opts.LintSecrets,
		TidyFlag:        opts.Tidy,
		AssumeYes:       opts.Yes,
		AddMetadata:     opts.AddMetadata,
		Config:          cfg.Commit,
		AI:              cfg.AI,
		PR:              cfg.PR,
		Status:          cfg.Status,
	}
}

func runCommit(opts CommitOptions) (any, error) {
	result, err := executeCommit(context.Background(), opts, os.Stderr)
	for _, handled := range []error{
		commitpkg.ErrNothingStaged, commitpkg.ErrSessionNoFiles, commitpkg.ErrGitIgnoreCancelled,
		commitpkg.ErrLinkedDepsCancelled, commitpkg.ErrNothingToPush, commitpkg.ErrInteractiveWithCommitAll,
		commitpkg.ErrInteractiveWithMessage, commitpkg.ErrBatchRequiresInteractive, commitpkg.ErrBatchWithSummary,
		commitpkg.ErrInteractiveNonTTY, commitpkg.ErrInteractiveCancelled, commitpkg.ErrInteractiveEmpty,
		commitpkg.ErrFilesWithInteractive, commitpkg.ErrFilesWithSince, commitpkg.ErrFilesWithFixup, commitpkg.ErrIndexPatchExclusive,
		commitpkg.ErrFixupWithCommitAll, commitpkg.ErrFixupWithInteractive, commitpkg.ErrFixupWithMessage,
		commitpkg.ErrFixupInvalidTarget, commitpkg.ErrFixupNoBase, commitpkg.ErrSinceInvalidRef,
		commitpkg.ErrSincePushed, commitpkg.ErrSinceNeedsConfirm, commitpkg.ErrSinceWithMessage,
		commitpkg.ErrSinceWithCommitAll, commitpkg.ErrSinceWithInteractive, commitpkg.ErrLintFindings,
	} {
		if errors.Is(err, handled) {
			fmt.Fprintln(os.Stderr, err)
			exitCode = 1
			return nil, nil
		}
	}
	return result, err
}

func executeCommit(ctx context.Context, opts CommitOptions, output io.Writer) (*commitpkg.Result, error) {
	baseDir := opts.WorkDir
	if baseDir == "" {
		wd, err := getWorkingDir()
		if err != nil {
			return nil, err
		}
		baseDir = wd
	}
	// Resolve positional file args against the invocation dir BEFORE normalizing
	// to the git root, so relative paths (and runs from a subdirectory) map to
	// git-root-relative pathspecs correctly.
	workDir := baseDir
	if root := repomap.FindGitRoot(baseDir); root != "" {
		workDir = root
	}

	files, err := commitpkg.ResolveCommitFiles(workDir, baseDir, opts.Args)
	if err != nil {
		return nil, err
	}

	if opts.push, opts.pushMode, err = parsePushFlag(opts.Push); err != nil {
		return nil, err
	}
	if opts.push && opts.AutoMerge {
		if _, err := github.MergeMethodFor(opts.MergeType); err != nil {
			return nil, err
		}
	}

	cfg, err := verify.LoadGavelConfig(baseDir)
	if err != nil {
		return nil, fmt.Errorf("load commit configuration: %w", err)
	}
	repair, err := commitRepairConfig(opts, cfg.Commit.Lint)
	if err != nil {
		return nil, err
	}
	runOptions := buildCommitOptions(opts, workDir, cfg, files)
	if err := runOptions.LoadAIConfig(); err != nil {
		return nil, err
	}
	result, err := commitpkg.Run(ctx, runOptions)
	if result != nil && result.Lint != nil {
		result.Lint.Repair, result.Lint.ConfigDir = repair, baseDir
	}

	if err != nil {
		if errors.Is(err, commitpkg.ErrSinceNoDuplicates) {
			fmt.Fprintln(output, err.Error())
			return nil, nil
		}
		if errors.Is(err, commitpkg.ErrLintFindings) {
			outcome := handleCommitLintFindings(commitFeedback{Context: ctx, Output: output}, workDir, result, opts.Yes)
			switch outcome {
			case lintFindingsContinueOnce:
				retry := runOptions
				retry.LintFlag = "false"
				retry.LintSecretsFlag = "false"
				logger.Infof("lint: continuing this commit with lint gate disabled (one-time bypass)")
				retryResult, retryErr := commitpkg.Run(ctx, retry)
				if retryErr != nil {
					return retryResult, retryErr
				}
				return retryResult, nil
			case lintFindingsAIFixed:
				retry := runOptions
				logger.Infof("lint: ai-fix applied edits; re-running commit with lint gate enabled")
				retryResult, retryErr := commitpkg.Run(ctx, retry)
				if retryErr != nil {
					return retryResult, retryErr
				}
				return retryResult, nil
			default:
				return result, err
			}
		}
		return result, err
	}
	return result, nil
}

type lintFindingsOutcome int

const (
	// lintFindingsBlocked is returned when the user triages or cancels.
	// Caller should exit non-zero. Triage rules (if any) have already been
	// written to .gavel.yaml.
	lintFindingsBlocked lintFindingsOutcome = iota
	// lintFindingsContinueOnce is returned when the user opts to bypass the
	// lint gate for this commit only. Caller should re-run commit with lint
	// flags forced off.
	lintFindingsContinueOnce
	// lintFindingsAIFixed is returned when Claude was invoked, edits were
	// applied, and the post-fix lint pass came back clean. Caller should
	// re-run commit with the lint gate STILL ON (no bypass).
	lintFindingsAIFixed
)

// handleCommitLintFindings prints the per-violation report and asks the user
// whether to triage (persist ignore rules), continue this commit anyway
// (one-time bypass, no .gavel.yaml change), or cancel. Returns
// lintFindingsContinueOnce when the caller should retry the commit with the
// lint gate disabled; otherwise returns lintFindingsBlocked.
func handleCommitLintFindings(feedback commitFeedback, workDir string, result *commitpkg.Result, assumeYes bool) lintFindingsOutcome {
	if result == nil || result.Lint == nil {
		fmt.Fprintln(feedback.Output, "commit blocked: lint reported violations")
		return lintFindingsBlocked
	}
	for _, lr := range result.Lint.Results {
		if lr == nil || lr.Skipped {
			continue
		}
		for _, v := range lr.Violations {
			fmt.Fprintln(feedback.Output, formatCommitLintViolation(lr.Linter, v))
		}
	}
	fmt.Fprintf(feedback.Output, "\ncommit blocked: %d lint violation(s)\n", result.Lint.Violations)

	if result.Lint.Repair.AIFix != nil && !*result.Lint.Repair.AIFix && assumeYes {
		return lintFindingsBlocked
	}
	if assumeYes || result.Lint.Repair.AIFix != nil && *result.Lint.Repair.AIFix {
		return runCommitAIFix(feedback, workDir, result)
	}

	switch feedback.lintAction() {
	case lintActionAIFix:
		if result.Lint.Repair.AIFix != nil && !*result.Lint.Repair.AIFix {
			return lintFindingsBlocked
		}
		return runCommitAIFix(feedback, workDir, result)
	case lintActionContinueOnce:
		return lintFindingsContinueOnce
	case lintActionCancel:
		return lintFindingsBlocked
	}

	newRules, triageErr := runTriage(result.Lint.Results, workDir)
	if triageErr != nil {
		fmt.Fprintf(feedback.Output, "triage failed: %v\n", triageErr)
		return lintFindingsBlocked
	}
	if len(newRules) == 0 {
		return lintFindingsBlocked
	}
	cfgPath := filepath.Join(workDir, ".gavel.yaml")
	repoCfg, err := verify.LoadSingleGavelConfig(cfgPath)
	if err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(feedback.Output, "failed to read %s: %v\n", cfgPath, err)
		return lintFindingsBlocked
	}
	repoCfg.Lint.Ignore = append(repoCfg.Lint.Ignore, newRules...)
	if err := verify.SaveGavelConfig(filepath.Join(workDir, verify.GavelConfigFileName), repoCfg); err != nil {
		fmt.Fprintf(feedback.Output, "failed to save %s: %v\n", cfgPath, err)
		return lintFindingsBlocked
	}
	fmt.Fprintf(feedback.Output, "Saved %d new ignore rule(s) to %s. Re-run `gavel commit` to retry.\n", len(newRules), cfgPath)
	return lintFindingsBlocked
}

func formatCommitLintViolation(linter string, v models.Violation) string {
	rule := ""
	if v.Rule != nil {
		rule = v.Rule.Method
	}
	msg := ""
	if v.Message != nil {
		msg = *v.Message
	}
	loc := v.File
	if v.Line > 0 {
		loc = fmt.Sprintf("%s:%d", loc, v.Line)
	}
	if rule != "" {
		return fmt.Sprintf("  %s [%s/%s] %s", loc, linter, rule, msg)
	}
	return fmt.Sprintf("  %s [%s] %s", loc, linter, msg)
}
