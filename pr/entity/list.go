package entity

import (
	"cmp"
	"context"
	"fmt"
	"strconv"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
)

// ListOptions are `pr`'s list filters: a repository's PRs by state, author and source branch.
type ListOptions struct {
	Selector
	State  string `flag:"state" help:"PR state: open, closed, merged or all (providers other than GitHub list open PRs only)" default:"open"`
	Author string `flag:"author" help:"Only PRs by this author login (@me for yours)"`
	Branch string `flag:"branch" help:"Only PRs opened from this source branch"`
	Limit  int    `flag:"limit" help:"Most PRs to return" default:"30"`
	Offset int    `flag:"offset" help:"PRs to skip"`
}

// Summary is one listed PR. Its ID is the PR's URL, which every pr operation takes as its id.
type Summary struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Draft  bool   `json:"draft,omitempty"`
	Author string `json:"author,omitempty"`
	Branch string `json:"branch"`
	Base   string `json:"base,omitempty"`
	URL    string `json:"url,omitempty"`
}

func (s Summary) GetID() string   { return s.ID }
func (s Summary) GetName() string { return s.Title }

// list is the repository's PRs the options select: the repo option's, else the worktree's or, on
// the CLI, the working directory's origin.
func (d Deps) list(ctx context.Context, opts ListOptions) (clicky.PagedResult[Summary], error) {
	if opts.Limit < 0 || opts.Offset < 0 {
		return clicky.PagedResult[Summary]{}, rejected(fmt.Errorf("limit and offset must not be negative, got %d and %d", opts.Limit, opts.Offset))
	}
	dir, _, err := d.checkoutDir(ctx, opts.Selector)
	if err != nil {
		return clicky.PagedResult[Summary]{}, err
	}
	if dir == "" && opts.Repo == "" {
		return clicky.PagedResult[Summary]{}, rejected(fmt.Errorf("name the repository or a worktree to list PRs of"))
	}
	client, err := d.Resolve(provider.Options{Repo: opts.Repo, WorkDir: dir, Context: ctx})
	if err != nil {
		return clicky.PagedResult[Summary]{}, err
	}
	prs, err := provider.ListPRs(ctx, client, provider.ListOptions{State: opts.State, Author: opts.Author, Branch: opts.Branch, Limit: opts.Offset + opts.Limit})
	if err != nil {
		return clicky.PagedResult[Summary]{}, err
	}
	page := prs[min(opts.Offset, len(prs)):]
	summaries := make([]Summary, 0, len(page))
	for _, pr := range page {
		summaries = append(summaries, summarize(pr))
	}
	return clicky.NewPagedResult(summaries, opts.Limit, opts.Offset, int64(len(prs))), nil
}

func summarize(pr model.PRInfo) Summary {
	return Summary{
		ID: cmp.Or(pr.URL, strconv.Itoa(pr.Number)), Number: pr.Number, Title: pr.Title, State: pr.State, Draft: pr.IsDraft,
		Author: cmp.Or(pr.Author.Login, pr.Author.Name), Branch: pr.HeadRefName, Base: pr.BaseRefName, URL: pr.URL,
	}
}
