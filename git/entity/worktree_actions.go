package entity

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/flanksource/clicky/entity"
	commitpkg "github.com/flanksource/gavel/commit"
	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/git/branchrebase"
	"github.com/flanksource/gavel/git/gitstate"
	"github.com/flanksource/gavel/verify"
)

// CommitOptions are `worktree commit`'s parameters.
type CommitOptions struct {
	Message    string `flag:"message" short:"m" help:"Explicit commit message (skips the message-generation LLM call)"`
	Stage      string `flag:"stage" help:"Override commit.stage (default staged): session, staged, unstaged, all, or a Claude/Codex session id or prefix"`
	CommitAll  bool   `flag:"commit-all" help:"Split the change set into logical commits via the LLM (a separate chore commit collects lock/generated files)"`
	MaxCommits int    `flag:"max-commits" help:"Max logical commits when grouping; implies commit-all"`
	// ExpectedBranch refuses the commit once the worktree has another branch checked out.
	ExpectedBranch string `flag:"expected-branch" help:"Refuse unless the worktree has this branch checked out"`
}

func (CommitOptions) ClickyActionFlags() {}

// PushOptions are `worktree push`'s parameters.
type PushOptions struct {
	Branch         bool   `flag:"branch" help:"Publish the whole branch: seed the PR from every commit ahead of the default branch, so an already-pushed branch still gets its PR"`
	Target         string `flag:"target" help:"[remote/]base[:topic] the PR targets; remote defaults to origin, topic to the current branch"`
	ForceWithLease bool   `flag:"force-with-lease" help:"Retry a non-fast-forward rejection with --force-with-lease against the remote tip recorded before the push"`
	AutoMerge      bool   `flag:"auto-merge" help:"Enable auto-merge on the PR the push opens or updates"`
	MergeType      string `flag:"merge-type" help:"Override commit.mergeType for auto-merge: rebase (default), squash or merge"`
	ExpectedBranch string `flag:"expected-branch" help:"Refuse unless the worktree has this branch checked out"`
}

func (PushOptions) ClickyActionFlags() {}

// RebaseStartOptions are `worktree rebase-start`'s parameters.
type RebaseStartOptions struct {
	Branch        string `flag:"branch" help:"Expected source branch"`
	Target        string `flag:"target" help:"Full local ref or refs/remotes/origin/<branch> to rebase onto, fetched fresh; empty is origin's copy of the worktree's base branch"`
	ExpectedHead  string `flag:"expected-head" help:"Expected source commit"`
	Strategy      string `flag:"strategy" default:"rebase" help:"rebase onto the target, or merge it in"`
	RebaseMerges  bool   `flag:"rebase-merges" help:"Keep merge commits when rebasing"`
	NoFastForward bool   `flag:"no-ff" help:"Record a merge commit even when the branch could fast-forward"`
	Operation     string `flag:"operation" help:"Retry the operation a failed start returned"`
}

func (RebaseStartOptions) ClickyActionFlags() {}

// RebaseOperationOptions are the parameters of every rebase step after start.
type RebaseOperationOptions struct {
	Operation string `flag:"operation" required:"true" help:"Operation ID rebase-start returned"`
	Resolved  bool   `flag:"resolved" help:"Confirm saved edits were manually restored and all restoration conflicts resolved"`
}

func (RebaseOperationOptions) ClickyActionFlags() {}

func worktreeActions() []entity.EntityAction {
	additive, destructive := false, true
	writes := entity.MCPToolHints{Group: "Git", ReadOnlyHint: new(false), DestructiveHint: &additive, CELScript: new(false)}
	publishes := entity.MCPToolHints{Group: "Git", DestructiveHint: &destructive, DefaultPermission: entity.ToolPermissionAsk}
	actions := []entity.EntityAction{
		entity.TypedActionWithContext("commit", CommitOptions{}, commitWorktree).
			WithShort("Commit the worktree's changes").WithMethod("POST").WithToolHints(writes),
		entity.TypedActionWithContext("push", PushOptions{}, pushWorktree).
			WithShort("Commit staged changes, push the branch and open or update its PR").WithMethod("POST").WithToolHints(publishes),
		entity.TypedActionWithContext("rebase-start", RebaseStartOptions{}, startRebase).
			WithShort("Start a recoverable rebase that keeps local edits").WithMethod("POST").WithToolHints(writes),
	}
	for _, step := range []string{"continue", "check", "finish", "abort"} {
		actions = append(actions, entity.TypedActionWithContext("rebase-"+step, RebaseOperationOptions{},
			func(ctx context.Context, id string, opts RebaseOperationOptions) (*branchrebase.Operation, error) {
				return runRebase(ctx, id, branchrebase.Options{Action: step, Operation: opts.Operation, Resolved: opts.Resolved})
			}).WithShort(step+" a recoverable worktree rebase").WithMethod("POST").WithToolHints(writes))
	}
	return append(append(actions, worktreeRunActions()...), evidenceActions()...)
}

func commitWorktree(ctx context.Context, id string, opts CommitOptions) (*commitpkg.Result, error) {
	return runCommit(ctx, id, opts.ExpectedBranch, commitpkg.Options{
		Stage: opts.Stage, Message: opts.Message, CommitAll: opts.CommitAll || opts.MaxCommits > 0, MaxCommits: opts.MaxCommits,
	})
}

func pushWorktree(ctx context.Context, id string, opts PushOptions) (*commitpkg.Result, error) {
	mode := commitpkg.PushModeCommits
	if opts.Branch {
		mode = commitpkg.PushModeBranch
	}
	return runCommit(ctx, id, opts.ExpectedBranch, commitpkg.Options{
		Stage: "staged", Push: true, PushMode: mode, Target: opts.Target,
		ForceWithLease: opts.ForceWithLease, AutoMerge: opts.AutoMerge, MergeType: opts.MergeType,
	})
}

// runCommit runs the shared commit runtime in the worktree id names, once it
// has expectedBranch (if any) checked out. Every failure is an error, returned
// without the partial result so its message — lint findings carry the
// violations they blocked on — is what the caller gets.
func runCommit(ctx context.Context, id, expectedBranch string, opts commitpkg.Options) (*commitpkg.Result, error) {
	wt, err := worktreeOf(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := gavelgit.RequireBranch(wt.Path, expectedBranch); err != nil {
		return nil, entity.NewStatusError(http.StatusConflict, "branch_changed", err.Error())
	}
	command := "commit"
	if opts.Push {
		command = "commit --push"
	}
	if err := RequireHumanForHostConfig(ctx, wt.Path, command); err != nil {
		return nil, err
	}
	cfg, err := verify.LoadGavelConfig(wt.Path)
	if err != nil {
		return nil, fmt.Errorf("load commit configuration of %s: %w", wt.Path, err)
	}
	opts.WorkDir = wt.Path
	opts = opts.WithGavelConfig(cfg)
	if opts.Stage == "" && !opts.CommitAll {
		opts.Stage = commitpkg.StageStaged
	}
	result, err := commitpkg.Execute(ctx, opts)
	if errors.Is(err, commitpkg.ErrLintFindings) && result != nil && result.Lint != nil {
		return nil, fmt.Errorf("%w:\n%s", err, strings.Join(commitpkg.LintFindings(result.Lint.Results), "\n"))
	}
	if err != nil {
		return nil, err
	}
	return result, nil
}

func startRebase(ctx context.Context, id string, opts RebaseStartOptions) (*branchrebase.Operation, error) {
	if opts.Target == "" {
		wt, err := worktreeOf(ctx, id)
		if err != nil {
			return nil, err
		}
		base, err := gitstate.Base(wt.Path)
		if err != nil {
			return nil, fmt.Errorf("resolve the base branch of %s to rebase onto: %w", wt.Path, err)
		}
		opts.Target = "refs/remotes/origin/" + base
	}
	return runRebase(ctx, id, branchrebase.Options{
		Action: "start", Branch: opts.Branch, Target: opts.Target, ExpectedHead: opts.ExpectedHead,
		Strategy: branchrebase.Strategy(opts.Strategy), RebaseMerges: opts.RebaseMerges,
		NoFastForward: opts.NoFastForward, Operation: opts.Operation,
	})
}

// runRebase runs one rebase step in the worktree id names. A failed step still
// returns its operation, and the error names the operation the next step needs.
func runRebase(ctx context.Context, id string, opts branchrebase.Options) (*branchrebase.Operation, error) {
	wt, err := worktreeOf(ctx, id)
	if err != nil {
		return nil, err
	}
	opts.Worktree = wt.Path
	op, err := branchrebase.Run(ctx, opts)
	if err != nil && op != nil {
		return op, fmt.Errorf("rebase operation %s (phase %s): %w", op.ID, op.Phase, err)
	}
	return op, err
}
