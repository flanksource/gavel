package commit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/flanksource/captain/pkg/aiflags"
	captainapi "github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/captainconfig"
	"github.com/flanksource/commons/logger"
	clickyai "github.com/flanksource/gavel/ai"
	"github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/verify"
)

var (
	ErrNothingStaged            = errors.New("nothing staged to commit")
	ErrSessionNoFiles           = errors.New("session edited no stageable files")
	ErrNothingToPush            = errors.New("nothing to commit and no local commits ahead of upstream")
	ErrLLMUnavailable           = errors.New("LLM agent unavailable")
	ErrCommitAllWithMessage     = errors.New("--commit-all does not support --message")
	ErrInteractiveWithCommitAll = errors.New("--interactive cannot be combined with --commit-all")
	ErrInteractiveWithMessage   = errors.New("--interactive cannot be combined with --message")
	ErrInteractiveNonTTY        = errors.New("--interactive requires an interactive terminal")
	ErrInteractiveCancelled     = errors.New("commit cancelled: interactive selection aborted")
	ErrInteractiveEmpty         = errors.New("commit cancelled: no files selected in interactive prompt")
	ErrFilesWithInteractive     = errors.New("file arguments cannot be combined with --interactive")
	ErrFilesWithSince           = errors.New("file arguments cannot be combined with --since")
	ErrFilesWithFixup           = errors.New("file arguments cannot be combined with --fixup")
	ErrFilesOutsideRepo         = errors.New("file argument is outside the repository")

	newAgentFunc                             = func(cfg clickyai.AgentConfig) (clickyai.Agent, error) { return clickyai.NewAgent(cfg) }
	analyzeCommitMessageWithAIFunc           = git.AnalyzeWithAI
	dryRunOutput                   io.Writer = os.Stdout
)

const defaultMaxCommits = 7

const (
	StageStaged   = "staged"
	StageUnstaged = "unstaged"
	StageAll      = "all"
	// StageSession resolves the agent session id from the environment
	// (GAVEL_SESSION_ID, otherwise Captain's provider markers) and stages only
	// the files that session edited; with no session id in the environment it
	// falls back to committing the already-staged set (StageStaged).
	StageSession = "session"

	testEnvVar  = "GAVEL_COMMIT_TEST"
	stubMessage = "chore: fixture stub"
)

type Options struct {
	WorkDir string
	Stage   string
	// Files are explicit git-root-relative pathspecs from `gavel commit
	// <files>`. When non-empty, Run() resets the index and stages exactly these
	// paths (see stageExplicitFiles), so --stage is ignored. Rejected together
	// with --interactive / --since / --fixup (see validateFilesOptions).
	Files []string
	// IndexPatch is an absolute path to a staged snapshot written by
	// SnapshotWorktreePatch. Run commits exactly that patch from a private index
	// (HEAD plus the patch), as --stage=staged would, then points the real
	// index's entries for the committed paths at the new HEAD and deletes the
	// patch. The real index's other staging is never touched. Rejected
	// together with file arguments, --interactive, --fixup and --since.
	IndexPatch string
	// PushOnly opens a PR for existing commits without consuming the index.
	PushOnly bool
	// CommitAll stages all changes and asks the LLM to split them into logical
	// commit groups (plus a separate chore commit for lock/generated files).
	// Set implicitly when MaxCommits is provided.
	CommitAll   bool
	Interactive bool
	// Batch makes each interactive selection an authoritative commit boundary.
	// AI message generation and commits start only after selection completes.
	Batch   bool
	Summary bool
	// MaxCommits caps how many logical commits grouping produces, excluding the
	// trailing chore commit for lock/generated files. It is rendered into the
	// grouping prompt's output schema as maxItems on the groups array and
	// enforced by captain's schemaStrictness=retry policy (bounded fix-up
	// re-asks, then a hard error). Defaults to defaultMaxCommits.
	MaxCommits int
	DryRun     bool
	Force      bool
	Push       bool
	// PushMode, with Push, selects which commits are published and seed the PR.
	PushMode PushMode
	// Target selects [remote/]base[:topic] for the push/PR flow.
	Target string
	target commitTarget
	// PushBranch, with Push, pushes HEAD to this remote branch instead of
	// searching for the PR to push to: the caller already knows which PR it is
	// working on, and may be committing on a scratch branch no PR is open for.
	PushBranch string
	// AutoMerge, with Push, enables automatic completion on the PR the push
	// opened or pushed to once the provider's requirements are met.
	AutoMerge bool
	// ForceWithLease, with Push, retries a non-fast-forward rejection with
	// --force-with-lease against the tracking ref pinned before the push,
	// without prompting.
	ForceWithLease bool
	// MergeType is the merge method used when AutoMerge is set: rebase|squash|merge.
	MergeType string
	// Flags is captain's model-selection surface (--model/--mode/--backend/
	// --effort/--fallback/--temperature/--no-cache). It replaces a bare Model
	// string: a string cannot carry the backend or effort a compact selector
	// names, so those were dropped on the way to the provider.
	Flags aiflags.ModelFlags
	// GroupModel overrides the LLM for AI grouping alone (CLI --group-model),
	// on top of Flags.
	GroupModel    captainapi.Model
	Message       string
	PrecommitMode string
	// AssumeYes auto-answers precommit triage prompts with their default
	// action: linked-dep violations auto-unstage. Set by `gavel commit -y`.
	AssumeYes bool
	// LintFlag and LintSecretsFlag are the raw string forms of --lint and
	// --lint-secrets. Empty = flag not provided; "true"/"false" override
	// .gavel.yaml commit.lint.{enabled,secrets}. Strings (not *bool) so the
	// clicky flag binding stays a plain string flag the user can set to
	// "true" or "false".
	LintFlag        string
	LintSecretsFlag string
	// TidyFlag is the raw string form of --tidy. Empty = flag not provided;
	// "true"/"false" override .gavel.yaml commit.tidy.enabled. With neither
	// set, tidy follows Push. String (not
	// *bool) so the clicky flag binding stays a plain string flag the user
	// can set to "true" or "false".
	TidyFlag string
	// Fixup, when non-empty, switches Run() to runFixup. The literal
	// FixupAuto value triggers per-file routing by last-touching commit on
	// base..HEAD; any other value is treated as an explicit target hash.
	Fixup string
	// Since, when non-empty, switches Run() to runIssueIdSquash: review
	// <Since>..HEAD and merge commits sharing a Gavel-Issue-Id trailer into a
	// single commit. History-only — staged files are ignored.
	Since string
	// Autosquash controls whether `git rebase -i --autosquash` runs after
	// fixup commits are created. Defaults to true at the CLI; tests / direct
	// callers must opt in explicitly.
	Autosquash bool
	// AddMetadata appends git trailers identifying the gavel todo issue and
	// agent session to each generated commit message. Defaults to true at the
	// CLI; direct callers must opt in. See applyCommitMetadata.
	AddMetadata bool
	// IssueID and SessionID are the gavel todo issue id and agent session id to
	// stamp when AddMetadata is set. Populated in-process by RunAfterAgent; when
	// empty applyCommitMetadata falls back to the GAVEL_ISSUE_ID /
	// GAVEL_SESSION_ID env vars.
	IssueID   string
	SessionID string
	Config    verify.CommitConfig
	// AI is the base specification inherited by every commit AI operation.
	AI captainapi.Spec
	// Saved is the Captain configuration snapshot shared by this invocation.
	Saved *captainconfig.Config
	// DefaultModel is the model selector ("agent:claude-sonnet-5") an AI operation falls back to
	// when no flag, .gavel.yaml or saved Captain default names one: an agent run's own model.
	DefaultModel string
	// PR carries the pr: config (content spec, base branch, draft) for the
	// push/PR-open flow. Populated from GavelConfig.PR.
	PR     verify.PRConfig
	Status verify.StatusConfig

	// lintGates is the resolved on/off state. Populated by Run() before
	// dispatching into runSingleCommit / runCommitAll so the gate runs with
	// stable inputs even when flags are mis-typed. Unexported because
	// callers use LintFlag/LintSecretsFlag.
	lintGates LintGates
}

// PushedPR is the pull request a push landed on.
type PushedPR struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
	Title  string `json:"title,omitempty"`
	Base   string `json:"base,omitempty"`
	// Branch is the PR's head branch the commits were pushed to.
	Branch string `json:"branch,omitempty"`
	// Created is set when the push opened the PR rather than updating one.
	Created bool `json:"created,omitempty"`
}

type CommitResult struct {
	Label   string   `json:"label,omitempty"`
	Message string   `json:"message"`
	Hash    string   `json:"hash,omitempty"`
	Files   []string `json:"files,omitempty"`
}

type Result struct {
	Message string `json:"message"`
	Hash    string `json:"hash,omitempty"`
	DryRun  bool   `json:"dry_run,omitempty"`
	// PushOnly is set when --push was used with nothing staged — the
	// commits in this Result already exist in HEAD; we're only pushing
	// them. Pretty() uses this to switch the dry-run header from
	// "would create" to "would push existing".
	PushOnly bool           `json:"push_only,omitempty"`
	Staged   []string       `json:"staged,omitempty"`
	Hooks    []HookResult   `json:"hooks,omitempty"`
	Commits  []CommitResult `json:"commits,omitempty"`
	// PR is the pull request a --push opened or pushed to; nil when nothing
	// was pushed to a PR (no --push, a dry run, or a --push-branch push).
	PR *PushedPR `json:"pr,omitempty"`
	// Lint is set when the pre-commit lint gate ran. Non-nil whether it
	// passed (Violations==0) or blocked (Violations>0); the CLI uses it to
	// render findings and run the triage flow.
	Lint *LintGateResult `json:"-"`
}

type commitAIAnalysis struct {
	Message string
}

func Run(ctx context.Context, opts Options) (*Result, error) {
	if opts.Stage == "" {
		opts.Stage = StageSession
	}
	if opts.WorkDir == "" {
		return nil, errors.New("commit.Run: WorkDir is required")
	}
	// Normalize WorkDir to the repository top-level. Everything downstream —
	// `git diff --cached` (repo-root-relative paths), the `git reset`/`git add`
	// pathspecs, and where .gitignore / .gavel.yaml get written — assumes
	// WorkDir IS the git root. Running from a subdirectory otherwise silently
	// misfires (unstage no-ops, stray .gitignore written in the subdir).
	gitRoot, err := resolveGitRoot(opts.WorkDir)
	if err != nil {
		return nil, err
	}
	opts.WorkDir = gitRoot
	if err := opts.resolveTarget(); err != nil {
		return nil, err
	}
	if opts.Push && (opts.PushBranch == "" || opts.AutoMerge) && pushDepsForTest == nil {
		if err := validatePushProvider(ctx, opts); err != nil {
			return nil, err
		}
	}
	if opts.Target != "" && !opts.DryRun {
		if err := runGitFetch(remoteRef{WorkDir: opts.WorkDir, Remote: opts.target.remoteName(), Ref: opts.target.base}); err != nil {
			return nil, fmt.Errorf("fetch --target base: %w", err)
		}
	}
	// --max-commits only has meaning for the grouping flow, so setting it implies
	// -A. Applied before the mutual-exclusion guards so a conflicting combination
	// (e.g. --max-commits with --fixup/--interactive) is rejected, not ignored.
	if opts.MaxCommits != 0 {
		opts.CommitAll = true
	}
	if err := validateFilesOptions(opts); err != nil {
		return nil, err
	}
	if err := validateIndexPatchOptions(opts); err != nil {
		return nil, err
	}
	if err := validateInteractiveOptions(opts); err != nil {
		return nil, err
	}
	if err := validateFixupOptions(opts); err != nil {
		return nil, err
	}
	if err := validateSinceOptions(opts); err != nil {
		return nil, err
	}
	precommitMode, err := resolvePrecommitMode(opts.PrecommitMode, opts.Config)
	if err != nil {
		return nil, err
	}
	opts.PrecommitMode = precommitMode
	ctx = withGitLockPolicy(ctx, gitLockPolicy{Mode: precommitMode, AssumeYes: opts.AssumeYes})

	gates, err := resolveLintGates(opts.LintFlag, opts.LintSecretsFlag, opts.Config.Lint)
	if err != nil {
		return nil, err
	}
	opts.lintGates = gates
	if err := opts.LoadAIConfig(); err != nil {
		return nil, err
	}

	if opts.PushOnly {
		if !opts.Push || len(opts.Files) != 0 || opts.IndexPatch != "" {
			return nil, errors.New("push-only requires a push without commit files or a snapshot")
		}
		result := &Result{DryRun: opts.DryRun, PushOnly: true}
		return result, pushAfterCommit(ctx, opts, result)
	}

	// Explicit file arguments (`gavel commit <files>`) define the commit set:
	// reset the index and stage exactly those paths, then treat the pre-staged
	// set as the source for every downstream flow. stageFiles(StageStaged) and
	// stageCommitAllSource both no-op on a non-empty index, so no per-flow
	// change is needed.
	if len(opts.Files) > 0 {
		if err := stageExplicitFiles(ctx, opts.WorkDir, opts.Files); err != nil {
			return nil, err
		}
		opts.Stage = StageStaged
	}
	if opts.CommitAll && opts.Message != "" {
		return nil, ErrCommitAllWithMessage
	}

	result, err := runCommitFlow(ctx, opts)
	if err != nil {
		// With --push, "nothing staged" is not fatal: fall through and
		// push existing local commits / open a PR for what HEAD already
		// has ahead of upstream.
		if opts.Push && errors.Is(err, ErrNothingStaged) && (result == nil || len(result.Commits) == 0) {
			result = &Result{DryRun: opts.DryRun, PushOnly: true}
		} else {
			return result, err
		}
	}
	if opts.Push {
		if perr := pushAfterCommit(ctx, opts, result); perr != nil {
			return result, perr
		}
	}
	return result, nil
}

// runCommitFlow dispatches to the commit mode opts select. An --index-patch
// run commits from its private index and syncs the real index before Run
// pushes, since a push may rebase the worktree.
func runCommitFlow(ctx context.Context, opts Options) (*Result, error) {
	if opts.IndexPatch != "" {
		index, err := openPrivateIndex(ctx, opts.WorkDir, opts.IndexPatch)
		if err != nil {
			return nil, err
		}
		opts.IndexPatch, opts.Stage = "", StageStaged
		result, err := runCommitFlow(ctx, opts)
		return result, index.close(ctx, err)
	}
	switch {
	case opts.Since != "":
		return runIssueIdSquash(ctx, opts)
	case opts.Fixup != "":
		return runFixup(ctx, opts)
	case opts.CommitAll:
		if opts.MaxCommits == 0 {
			opts.MaxCommits = defaultMaxCommits
		}
		return runCommitAll(ctx, opts)
	case opts.Batch:
		return runInteractiveBatch(ctx, opts)
	case opts.Interactive && !opts.DryRun:
		return runInteractiveLoop(ctx, opts)
	default:
		return runSingleCommit(ctx, opts)
	}
}

func runSingleCommit(ctx context.Context, opts Options) (*Result, error) {
	if opts.Interactive {
		if _, err := runInteractiveStaging(ctx, opts); err != nil {
			return nil, err
		}
	} else {
		if err := stageFiles(ctx, opts.WorkDir, opts.Stage, opts.Config); err != nil {
			return nil, fmt.Errorf("stage files (%s): %w", opts.Stage, err)
		}
	}

	source, err := readStagedSource(opts.WorkDir)
	if err != nil {
		return nil, err
	}
	if len(source.Files) == 0 {
		return nil, ErrNothingStaged
	}

	source, err = applyPrecommitChecks(ctx, opts, source)
	if err != nil {
		return nil, err
	}

	result := &Result{Staged: source.Files, DryRun: opts.DryRun}

	if !opts.Force {
		hookResults, hookErr := RunHooks(ctx, opts.WorkDir, opts.Config.Hooks, source.Files)
		result.Hooks = hookResults
		if hookErr != nil {
			return result, hookErr
		}
	} else if len(opts.Config.Hooks) > 0 {
		logger.Infof("Skipping %d commit hook(s) due to --force", len(opts.Config.Hooks))
	}

	source, err = readStagedSource(opts.WorkDir)
	if err != nil {
		return result, err
	}
	if len(source.Files) == 0 {
		return nil, ErrNothingStaged
	}
	result.Staged = source.Files

	lintRes, lintErr := applyLintGate(ctx, opts.WorkDir, source.Files, opts.lintGates)
	result.Lint = lintRes
	if lintErr != nil {
		return result, lintErr
	}

	analysis, err := generateCommitAnalysis(ctx, opts, source.Diff)
	if err != nil {
		if isTokenLimitError(err) && !opts.Batch {
			logger.Infof("staged diff exceeds model context window, splitting into logical commits")
			return commitByGrouping(ctx, opts, source, result)
		}
		return result, fmt.Errorf("generate commit analysis: %w", err)
	}
	analysis.Message = applyCommitMetadata(opts, analysis.Message)
	result.Message = analysis.Message
	result.Commits = []CommitResult{{
		Message: analysis.Message,
		Files:   source.Files,
	}}

	if opts.DryRun {
		printDryRunPreview(result)
		return result, nil
	}

	hash, err := commitWithMessage(ctx, opts.WorkDir, analysis.Message)
	if err != nil {
		return result, fmt.Errorf("create commit: %w", err)
	}
	result.Hash = hash
	result.Commits[0].Hash = hash
	logger.Infof("Committed %s: %s", shortHash(hash), firstLine(result.Message))
	restoreLocalReplaces(opts.WorkDir, source.PendingRestores)
	return result, nil
}

// runInteractiveLoop runs runSingleCommit repeatedly so the user can keep
// picking subsets of changed files into separate commits without re-invoking
// `gavel commit -i`. The loop ends when:
//   - no candidate files remain (clean exit, returns the accumulated result),
//   - the picker is cancelled with esc/ctrl+c (clean exit),
//   - the picker is confirmed with no files selected (clean exit),
//   - any other error occurs (returned to the caller).
//
// The first iteration still surfaces ErrNothingStaged so `gavel commit -i`
// with no changed files behaves like the non-loop form. Subsequent
// iterations treat "nothing left" as success.
func runInteractiveLoop(ctx context.Context, opts Options) (*Result, error) {
	aggregate := &Result{}
	iteration := 0
	for {
		iteration++
		single, err := runSingleCommit(ctx, opts)
		if err != nil {
			if isInteractiveLoopExit(err) && iteration > 1 {
				return aggregate, nil
			}
			return mergeResults(aggregate, single), err
		}
		aggregate = mergeResults(aggregate, single)
		fmt.Fprintf(interactiveStdout, "\n— commit %d created; checking for more changes —\n\n", iteration)
	}
}

// isInteractiveLoopExit reports whether err is one of the "user is done"
// sentinels that should end the loop without surfacing as a failure.
func isInteractiveLoopExit(err error) bool {
	return errors.Is(err, ErrNothingStaged) ||
		errors.Is(err, ErrInteractiveCancelled) ||
		errors.Is(err, ErrInteractiveEmpty)
}

// mergeResults folds a per-iteration single-commit Result into the
// loop-wide aggregate. Hooks and Staged are tracked per-iteration only on
// the most recent single result; Commits and Hash carry the latest commit so
// pushAfterCommit can push HEAD as usual.
func mergeResults(agg, single *Result) *Result {
	if single == nil {
		return agg
	}
	if agg == nil {
		agg = &Result{}
	}
	agg.DryRun = single.DryRun
	agg.Message = single.Message
	agg.Hash = single.Hash
	agg.Staged = single.Staged
	agg.Hooks = single.Hooks
	agg.Commits = append(agg.Commits, single.Commits...)
	if single.Lint != nil {
		agg.Lint = single.Lint
	}
	return agg
}
