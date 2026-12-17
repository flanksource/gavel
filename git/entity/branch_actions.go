package entity

import (
	"context"
	"fmt"

	"github.com/flanksource/clicky/entity"
	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/git/branchdelete"
	"github.com/flanksource/gavel/git/branchmerge"
	"github.com/flanksource/gavel/git/gitstate"
	"github.com/flanksource/gavel/pr/provider"
)

// DeletePlanOptions are `branch delete-plan`'s parameters.
type DeletePlanOptions struct {
	Repo string `flag:"repo" required:"true" help:"The project's main checkout, or any of its worktrees"`
	Base string `flag:"base" help:"Branch whose commits are kept; empty uses the project's base branch"`
}

func (DeletePlanOptions) ClickyActionFlags() {}

// DeleteOptions are `branch delete`'s parameters: the plan's head and an
// acknowledgement for each kind of work the plan said would be lost.
type DeleteOptions struct {
	Repo               string `flag:"repo" required:"true" help:"The project's main checkout, or any of its worktrees"`
	Base               string `flag:"base" help:"Branch whose commits are kept; empty uses the project's base branch"`
	ExpectedHead       string `flag:"expected-head" required:"true" help:"The head delete-plan reported; refuses a branch that moved since"`
	DiscardUncommitted bool   `flag:"discard-uncommitted" help:"Remove the branch's worktree even with uncommitted files"`
	DeleteUnmerged     bool   `flag:"delete-unmerged" help:"Delete the branch even with commits not in the base"`
}

func (DeleteOptions) ClickyActionFlags() {}

// MergeOptions are `branch merge`'s parameters.
type MergeOptions struct {
	Repo            string   `flag:"repo" required:"true" help:"The checkout (main or a worktree) whose checked-out branch receives the work"`
	Base            string   `flag:"base" help:"Refuse unless repo has this branch checked out"`
	Mode            string   `flag:"mode" default:"squash" help:"squash, incremental (cherry-pick commits) or merge"`
	Message         string   `flag:"message" help:"Commit message of a squash or merge commit"`
	Commits         []string `flag:"commits" help:"Commits to cherry-pick, in order (incremental only)"`
	Strategy        string   `flag:"strategy" help:"Resolve conflicting hunks toward ours or theirs"`
	Autostash       bool     `flag:"autostash" help:"Temporarily save the target checkout's local changes"`
	FastForwardOnly bool     `flag:"ff-only" help:"Land an already-rebased branch without rewriting its commits (incremental only)"`
}

func (MergeOptions) ClickyActionFlags() {}

func branchActions() []entity.EntityAction {
	readOnly, destructive := true, true
	return []entity.EntityAction{
		entity.TypedActionWithContext("delete-plan", DeletePlanOptions{}, planBranchDelete).
			WithShort("Show what deleting the branch and its worktree would lose").WithMethod("GET").
			WithToolHints(entity.MCPToolHints{Group: "Git", ReadOnlyHint: &readOnly}),
		entity.TypedActionWithContext("delete", DeleteOptions{}, deleteBranch).
			WithShort("Delete the branch and its linked worktree").WithMethod("DELETE").
			WithToolHints(entity.MCPToolHints{Group: "Git", DestructiveHint: &destructive, DefaultPermission: entity.ToolPermissionAsk}),
		entity.TypedActionWithContext("merge", MergeOptions{}, mergeBranch).
			WithShort("Land the branch onto the branch checked out in repo").WithMethod("POST").
			WithToolHints(entity.MCPToolHints{Group: "Git", DestructiveHint: &destructive, DefaultPermission: entity.ToolPermissionAsk}),
		entity.TypedActionWithContext("rebase", RebaseOptions{}, rebaseBranch).
			WithShort("Rebase the branch's open PR onto its base on the host").WithMethod("POST").
			WithToolHints(entity.MCPToolHints{Group: "Git", DestructiveHint: &destructive, DefaultPermission: entity.ToolPermissionAsk}),
	}
}

// RebaseOptions are `branch rebase`'s parameters.
type RebaseOptions struct {
	Repo    string `flag:"repo" required:"true" help:"The project's main checkout, or any of its worktrees"`
	HeadSHA string `flag:"head-sha" help:"Refuse unless the PR head is this SHA (HEAD is the local branch's head)"`
}

func (RebaseOptions) ClickyActionFlags() {}

// BranchRebase is the PR whose branch the host rebased.
type BranchRebase struct {
	Branch string `json:"branch"`
	PR     int    `json:"pr"`
}

var resolveProvider = provider.Resolve

func rebaseBranch(ctx context.Context, name string, opts RebaseOptions) (BranchRebase, error) {
	branch, dir, err := branchOf(ctx, opts.Repo, name)
	if err != nil {
		return BranchRebase{}, err
	}
	client, err := resolveProvider(provider.Options{WorkDir: dir, Context: ctx})
	if err != nil {
		return BranchRebase{}, err
	}
	number, err := provider.OpenBranchPR(ctx, client, branch.Name)
	if err != nil {
		return BranchRebase{}, err
	}
	head := opts.HeadSHA
	if head == "HEAD" {
		head = branch.Head
	}
	if err := client.UpdateBranch(ctx, number, head); err != nil {
		return BranchRebase{}, err
	}
	return BranchRebase{Branch: branch.Name, PR: number}, nil
}

func planBranchDelete(ctx context.Context, name string, opts DeletePlanOptions) (branchdelete.Plan, error) {
	deleteOpts, err := branchDeleteOptions(ctx, name, opts.Repo, opts.Base)
	if err != nil {
		return branchdelete.Plan{}, err
	}
	return branchdelete.Inspect(ctx, deleteOpts)
}

func deleteBranch(ctx context.Context, name string, opts DeleteOptions) (branchdelete.Result, error) {
	deleteOpts, err := branchDeleteOptions(ctx, name, opts.Repo, opts.Base)
	if err != nil {
		return branchdelete.Result{}, err
	}
	deleteOpts.ExpectedHead, deleteOpts.DiscardUncommitted, deleteOpts.DeleteUnmerged = opts.ExpectedHead, opts.DiscardUncommitted, opts.DeleteUnmerged
	return branchdelete.Delete(ctx, deleteOpts)
}

// branchDeleteOptions resolves the branch, the base its commits are measured
// against and the worktree it is checked out in.
func branchDeleteOptions(ctx context.Context, name, repo, base string) (branchdelete.Options, error) {
	branch, dir, err := branchOf(ctx, repo, name)
	if err != nil {
		return branchdelete.Options{}, err
	}
	if base == "" {
		if base, err = gitstate.Base(dir); err != nil {
			return branchdelete.Options{}, fmt.Errorf("resolve the base branch of %s: %w", dir, err)
		}
	}
	opts := branchdelete.Options{Repo: dir, Branch: branch.Name, Base: base}
	if branch.Worktree == "" {
		return opts, nil
	}
	worktrees, err := gavelgit.ListWorktrees(dir)
	if err != nil {
		return branchdelete.Options{}, err
	}
	for _, wt := range worktrees {
		if wt.Path == branch.Worktree {
			opts.Worktree = wt
		}
	}
	return opts, nil
}

func mergeBranch(ctx context.Context, name string, opts MergeOptions) (branchmerge.Result, error) {
	branch, _, err := branchOf(ctx, opts.Repo, name)
	if err != nil {
		return branchmerge.Result{}, err
	}
	target, err := worktreeOf(ctx, opts.Repo)
	if err != nil {
		return branchmerge.Result{}, err
	}
	return branchmerge.Merge(branchmerge.Options{
		Repo: target.Path, Branch: branch.Name, Base: opts.Base, Commits: opts.Commits,
		Mode: branchmerge.Mode(opts.Mode), Message: opts.Message, Strategy: branchmerge.Strategy(opts.Strategy),
		Autostash: opts.Autostash, FastForwardOnly: opts.FastForwardOnly,
	})
}
