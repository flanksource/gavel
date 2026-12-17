package entity

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/clicky/entity"
	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/git/gitstate"
)

// Branch is a local branch of a registered project's repository, addressed by
// its name within the project `repo` names.
type Branch struct {
	Name string `json:"name"`
	Head string `json:"head"`
	// Worktree is the checkout the branch is checked out in; empty when none.
	Worktree     string    `json:"worktree,omitempty"`
	Upstream     string    `json:"upstream,omitempty"`
	LastCommitAt time.Time `json:"lastCommitAt"`
}

func (b Branch) GetID() string { return b.Name }

func (b Branch) GetName() string {
	if b.Worktree == "" {
		return b.Name
	}
	return b.Name + " (checked out in " + b.Worktree + ")"
}

// BranchListOptions scope `branch list` to one registered project.
type BranchListOptions struct {
	Repo string `flag:"repo" required:"true" help:"The project's main checkout, or any of its worktrees"`
	Name string `flag:"name" help:"Only the branch with this name"`
}

// RepoOptions name the project a branch operation reads.
type RepoOptions struct {
	Repo string `flag:"repo" required:"true" help:"The project's main checkout, or any of its worktrees"`
}

func (RepoOptions) ClickyActionFlags() {}

// BranchStatus is a branch measured against the project's base branch.
type BranchStatus struct {
	Branch
	Base   string `json:"base"`
	Ahead  int    `json:"ahead"`
	Behind int    `json:"behind"`
}

func registerBranch() {
	readOnly, destructive := true, false
	builder := clicky.NewEntity[Branch, BranchListOptions, BranchStatus]("branch").
		Parent("git").
		Aliases("branches").
		ListWithContext(listBranches).
		GetWithFlagsAndContext(RepoOptions{}, func(ctx context.Context, id string, flags map[string]string) (BranchStatus, error) {
			return getBranch(ctx, flags["repo"], id)
		}).
		Filters(branchNameFilter{}).
		ToolHints(entity.MCPToolHints{Icon: "git-branch", Group: "Git", ReadOnlyHint: &readOnly, DestructiveHint: &destructive})
	for _, action := range branchActions() {
		builder.WithAction(action)
	}
	builder.Register()
}

func listBranches(ctx context.Context, opts BranchListOptions) ([]Branch, error) {
	checkout, err := resolveCheckout(ctx, opts.Repo)
	if err != nil {
		return nil, err
	}
	refs, err := gavelgit.ListBranches(checkout.Dir)
	if err != nil {
		return nil, err
	}
	branches := make([]Branch, 0, len(refs))
	for _, ref := range refs {
		if opts.Name == "" || ref.Name == opts.Name {
			branches = append(branches, Branch{Name: ref.Name, Head: ref.Head, Worktree: ref.Worktree, Upstream: ref.Upstream, LastCommitAt: ref.LastCommitAt})
		}
	}
	return branches, nil
}

// branchOf resolves name to the local branch of the project repo names, and
// that project's checkout.
func branchOf(ctx context.Context, repo, name string) (Branch, string, error) {
	if err := gavelgit.ValidateBranchName(name); err != nil {
		return Branch{}, "", entity.NewStatusError(http.StatusBadRequest, "invalid_branch", err.Error())
	}
	branches, err := listBranches(ctx, BranchListOptions{Repo: repo, Name: name})
	if err != nil {
		return Branch{}, "", err
	}
	if len(branches) == 0 {
		return Branch{}, "", entity.NewStatusError(http.StatusNotFound, "not_found", fmt.Sprintf("%s has no local branch %q", repo, name))
	}
	checkout, err := resolveCheckout(ctx, repo)
	return branches[0], checkout.Dir, err
}

func getBranch(ctx context.Context, repo, name string) (BranchStatus, error) {
	branch, dir, err := branchOf(ctx, repo, name)
	if err != nil {
		return BranchStatus{}, err
	}
	status := BranchStatus{Branch: branch}
	if status.Base, err = gitstate.Base(dir); err != nil {
		return BranchStatus{}, fmt.Errorf("resolve the base branch of %s: %w", dir, err)
	}
	base, err := gavelgit.RevParse(dir, "refs/heads/"+status.Base)
	if err != nil {
		return BranchStatus{}, err
	}
	compare, err := gavelgit.CompareRange(dir, base, branch.Head)
	if err != nil {
		return BranchStatus{}, err
	}
	status.Ahead, status.Behind = compare.Ahead, compare.Behind
	return status, nil
}

// branchNameFilter is the `name` lookup: the project's local branches. Like
// the worktree path lookup it needs `repo` and fails without one.
type branchNameFilter struct{}

func (branchNameFilter) Key() string   { return "name" }
func (branchNameFilter) Label() string { return "Branch" }

func (branchNameFilter) Lookup(opts *BranchListOptions) (map[string]api.Textable, error) {
	if opts.Name == "" {
		return nil, nil
	}
	return map[string]api.Textable{opts.Name: clicky.Text(opts.Name)}, nil
}

func (branchNameFilter) LookupOptions(ctx context.Context, opts BranchListOptions) (map[string]api.Textable, error) {
	opts.Name = ""
	branches, err := listBranches(ctx, opts)
	if err != nil {
		return nil, err
	}
	options := make(map[string]api.Textable, len(branches))
	for _, branch := range branches {
		options[branch.Name] = clicky.Text(branch.GetName())
	}
	return options, nil
}

// Options serves shell completion, which has no error channel: a repo that
// cannot be listed completes nothing.
func (f branchNameFilter) Options(opts BranchListOptions) map[string]api.Textable {
	options, _ := f.LookupOptions(context.Background(), opts)
	return options
}
