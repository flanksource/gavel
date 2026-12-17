package entity

import (
	"context"
	"fmt"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/clicky/entity"
	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/git/gitstate"
	"github.com/flanksource/gavel/status"
)

// Worktree is one checkout of a registered project's repository, its main
// checkout included, addressed by its absolute path.
type Worktree struct {
	gavelgit.Worktree
}

func (w Worktree) GetID() string { return w.Path }

func (w Worktree) GetName() string {
	if w.Detached {
		return w.Path + " (detached at " + w.Head + ")"
	}
	return w.Path + " (" + w.Branch + ")"
}

// WorktreeListOptions scope `worktree list` to one registered project.
type WorktreeListOptions struct {
	Repo string `flag:"repo" help:"The project's main checkout, or any of its worktrees" required:"true"`
	Path string `flag:"path" help:"Only the worktree at this absolute path"`
}

// WorktreeStatus is a worktree's live git state: its branch relative to the
// project's base branch and its uncommitted changes.
type WorktreeStatus struct {
	gitstate.Worktree
	// Base is the branch the worktree's work merges into.
	Base  string              `json:"base"`
	Files []status.FileStatus `json:"files"`
}

func registerWorktree() {
	readOnly, destructive := true, false
	builder := clicky.NewEntity[Worktree, WorktreeListOptions, WorktreeStatus]("worktree").
		Parent("git").
		Aliases("worktrees").
		ListWithContext(listWorktrees).
		GetWithContext(getWorktree).
		Filters(worktreePathFilter{}).
		ToolHints(entity.MCPToolHints{Icon: "git-branch", Group: "Git", ReadOnlyHint: &readOnly, DestructiveHint: &destructive})
	for _, action := range worktreeActions() {
		builder.WithAction(action)
	}
	builder.Register()
}

func listWorktrees(ctx context.Context, opts WorktreeListOptions) ([]Worktree, error) {
	checkout, err := resolveCheckout(ctx, opts.Repo)
	if err != nil {
		return nil, err
	}
	all, err := gavelgit.ListWorktrees(checkout.Dir)
	if err != nil {
		return nil, err
	}
	worktrees := make([]Worktree, 0, len(all))
	for _, wt := range all {
		if wt.Prunable || (opts.Path != "" && wt.Path != opts.Path) {
			continue
		}
		worktrees = append(worktrees, Worktree{wt})
	}
	return worktrees, nil
}

// worktreeOf resolves id to the live (not prunable) worktree it names.
func worktreeOf(ctx context.Context, id string) (gavelgit.Worktree, error) {
	checkout, err := resolveCheckout(ctx, id)
	if err != nil {
		return gavelgit.Worktree{}, err
	}
	if checkout.Worktree.Prunable {
		return gavelgit.Worktree{}, fmt.Errorf("worktree %s is prunable: its directory is gone", id)
	}
	return checkout.Worktree, nil
}

func getWorktree(ctx context.Context, id string) (WorktreeStatus, error) {
	wt, err := worktreeOf(ctx, id)
	if err != nil {
		return WorktreeStatus{}, err
	}
	changes, touched, files, err := gitstate.WorktreeChanges(ctx, wt.Path)
	if err != nil {
		return WorktreeStatus{}, err
	}
	result := WorktreeStatus{Worktree: gitstate.Worktree{Worktree: wt, Changes: changes, TouchedAt: touched}, Files: files}
	if result.LastCommitAt, err = gavelgit.CommitTime(wt.Path, "HEAD"); err != nil {
		return WorktreeStatus{}, err
	}
	if result.Base, err = gitstate.Base(wt.Path); err != nil {
		return WorktreeStatus{}, fmt.Errorf("resolve the base branch of %s: %w", wt.Path, err)
	}
	if wt.Detached || wt.Branch == result.Base {
		return result, nil
	}
	result.Ahead, err = aheadOf(wt.Path, result.Base)
	return result, err
}

// aheadOf counts HEAD's commits in dir that the local base branch lacks.
func aheadOf(dir, base string) (int, error) {
	baseSHA, err := gavelgit.RevParse(dir, "refs/heads/"+base)
	if err != nil {
		return 0, err
	}
	head, err := gavelgit.RevParse(dir, "HEAD")
	if err != nil {
		return 0, err
	}
	compare, err := gavelgit.CompareRange(dir, baseSHA, head)
	return compare.Ahead, err
}

// worktreePathFilter is the `path` lookup: the project's live worktrees, keyed
// by absolute path. It needs `repo` to know the project, and fails the lookup
// (rather than offering nothing) when repo is missing or not registered.
type worktreePathFilter struct{}

func (worktreePathFilter) Key() string   { return "path" }
func (worktreePathFilter) Label() string { return "Worktree" }

func (worktreePathFilter) Lookup(opts *WorktreeListOptions) (map[string]api.Textable, error) {
	if opts.Path == "" {
		return nil, nil
	}
	return map[string]api.Textable{opts.Path: clicky.Text(opts.Path)}, nil
}

func (f worktreePathFilter) LookupOptions(ctx context.Context, opts WorktreeListOptions) (map[string]api.Textable, error) {
	opts.Path = ""
	worktrees, err := listWorktrees(ctx, opts)
	if err != nil {
		return nil, err
	}
	options := make(map[string]api.Textable, len(worktrees))
	for _, wt := range worktrees {
		options[wt.Path] = clicky.Text(wt.GetName())
	}
	return options, nil
}

// Options serves shell completion, which has no error channel: a repo that
// cannot be listed completes nothing.
func (f worktreePathFilter) Options(opts WorktreeListOptions) map[string]api.Textable {
	options, _ := f.LookupOptions(context.Background(), opts)
	return options
}
