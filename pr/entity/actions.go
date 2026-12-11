package entity

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
)

// actions is every pr action. Each takes an optional id: without one it acts on the PR of the
// worktree option's branch, or on the CLI of the branch checked out where it runs.
func (d Deps) actions() []clicky.EntityAction {
	readOnly, destructive, additive := true, true, false
	reads := entity.MCPToolHints{Icon: "git-pull-request", Group: "Read", ReadOnlyHint: &readOnly}
	writes := entity.MCPToolHints{Icon: "git-pull-request", Group: "Review", DestructiveHint: &additive}
	lands := entity.MCPToolHints{Icon: "git-merge", Group: "Land", DestructiveHint: &destructive, DefaultPermission: entity.ToolPermissionAsk}
	return []clicky.EntityAction{
		clicky.TypedActionWithContext("status", StatusOptions{}, d.status).
			WithShort("Show a PR's checks, jobs and review threads, or an Actions run's; exits non-zero unless green").
			WithToolHints(reads).WithOptionalID(),
		clicky.TypedActionWithContext("logs", LogsOptions{}, d.logs).
			WithShort("Save a PR's failed, timed out and cancelled job logs to files and return their tails").
			WithToolHints(entity.MCPToolHints{Icon: "file-text", Group: "Read", DestructiveHint: &additive}).WithOptionalID(),
		clicky.TypedActionWithContext("merge", MergeOptions{}, d.merge).
			WithShort("Merge a PR now, or enable auto-merge with --auto").
			WithToolHints(lands).WithOptionalID(),
		clicky.TypedActionWithContext("close", CommentOptions{}, d.close).
			WithShort("Close a PR without merging it, commenting first with --comment").
			WithToolHints(lands).WithOptionalID(),
		clicky.TypedActionWithContext("reopen", CommentOptions{}, d.reopen).
			WithShort("Reopen a closed PR, commenting after with --comment").
			WithToolHints(lands).WithOptionalID(),
		clicky.TypedActionWithContext("resolve-thread", ResolveThreadOptions{}, d.resolveThread).
			WithShort("Resolve an addressed review thread of a PR").
			WithToolHints(writes).WithOptionalID(),
		clicky.TypedActionWithContext("approve", ApproveOptions{}, d.approve).
			WithShort("Approve a PR, with --body as the review comment").
			WithToolHints(writes).WithOptionalID(),
		clicky.TypedActionWithContext("update-branch", UpdateBranchOptions{}, d.updateBranch).
			WithShort("Rebase a PR's branch onto its base on the host").
			WithToolHints(entity.MCPToolHints{Icon: "git-branch", Group: "Review", DestructiveHint: &destructive, DefaultPermission: entity.ToolPermissionAsk}).
			WithOptionalID(),
	}
}

// Change is a PR an action changed, and its state afterwards.
type Change struct {
	Repo    string `json:"repo,omitempty"`
	Number  int    `json:"number"`
	Title   string `json:"title,omitempty"`
	URL     string `json:"url,omitempty"`
	State   string `json:"state,omitempty"`
	Action  string `json:"action"`
	Comment string `json:"comment,omitempty"`
}

func changed(t target, pr *model.PRInfo, action string) *Change {
	return &Change{Repo: t.Repo, Number: pr.Number, Title: pr.Title, URL: pr.URL, State: pr.State, Action: action}
}

// MergeOptions are `pr merge`'s options.
type MergeOptions struct {
	Selector
	Method  string `flag:"method" help:"Merge method: rebase, squash or merge" default:"rebase"`
	Auto    bool   `flag:"auto" help:"Enable auto-merge instead of merging now; on a PR that already has auto-merge it updates the method"`
	HeadSHA string `flag:"head-sha" help:"Refuse to merge unless the PR head is this SHA (HEAD resolves in the worktree, or the CLI's checkout)"`
	Title   string `flag:"title" help:"Squash or merge commit title (ignored by rebase)"`
	Body    string `flag:"body" help:"Squash or merge commit body (ignored by rebase)"`
}

func (MergeOptions) ClickyActionFlags() {}

func (d Deps) merge(ctx context.Context, id string, opts MergeOptions) (*Change, error) {
	if _, err := github.MergeMethodFor(opts.Method); err != nil {
		return nil, rejected(fmt.Errorf("--method: %w", err))
	}
	t, err := d.resolve(ctx, id, opts.Selector)
	if err != nil {
		return nil, err
	}
	head, err := t.revision(ctx, opts.HeadSHA)
	if err != nil {
		return nil, err
	}
	pr, err := t.pr(ctx)
	if err != nil {
		return nil, err
	}
	switch strings.ToUpper(pr.State) {
	case "MERGED":
		return nil, rejected(fmt.Errorf("PR #%d (%s) is already merged", pr.Number, pr.Title))
	case "CLOSED":
		return nil, rejected(fmt.Errorf("PR #%d (%s) is closed; reopen it before merging", pr.Number, pr.Title))
	}
	input := model.MergeInput{Method: opts.Method, Auto: opts.Auto, HeadSHA: head, CommitTitle: opts.Title, CommitBody: opts.Body}
	err = t.client.MergePR(ctx, pr.Number, input)
	if errors.Is(err, github.ErrRebaseNotAllowed) {
		return nil, fmt.Errorf("%w\nretry with --method squash or --method merge", err)
	}
	if err != nil {
		return nil, err
	}
	if opts.Auto {
		return changed(t, pr, "auto-merge enabled ("+strings.ToLower(opts.Method)+")"), nil
	}
	change := changed(t, pr, "merged ("+strings.ToLower(opts.Method)+")")
	change.State = "MERGED"
	return change, nil
}

// CommentOptions are `pr close`'s and `pr reopen`'s options.
type CommentOptions struct {
	Selector
	Comment string `flag:"comment" short:"c" help:"Leave this comment on the PR: before closing it, or after reopening it"`
}

func (CommentOptions) ClickyActionFlags() {}

func (o CommentOptions) validate() error {
	if o.Comment != "" && strings.TrimSpace(o.Comment) == "" {
		return rejected(errors.New("--comment is blank; pass a non-empty comment or omit it"))
	}
	return nil
}

func (d Deps) close(ctx context.Context, id string, opts CommentOptions) (*Change, error) {
	t, pr, err := d.commented(ctx, id, opts)
	if err != nil {
		return nil, err
	}
	switch strings.ToUpper(pr.State) {
	case "MERGED":
		return nil, rejected(fmt.Errorf("PR #%d (%s) is already merged and cannot be closed", pr.Number, pr.Title))
	case "CLOSED":
		return nil, rejected(fmt.Errorf("PR #%d (%s) is already closed", pr.Number, pr.Title))
	}
	if err := t.client.ClosePR(ctx, pr.Number, opts.Comment); err != nil {
		return nil, err
	}
	change := changed(t, pr, "closed")
	change.State, change.Comment = "CLOSED", opts.Comment
	return change, nil
}

func (d Deps) reopen(ctx context.Context, id string, opts CommentOptions) (*Change, error) {
	t, pr, err := d.commented(ctx, id, opts)
	if err != nil {
		return nil, err
	}
	switch strings.ToUpper(pr.State) {
	case "MERGED":
		return nil, rejected(fmt.Errorf("PR #%d (%s) is merged and cannot be reopened", pr.Number, pr.Title))
	case "OPEN":
		return nil, rejected(fmt.Errorf("PR #%d (%s) is already open", pr.Number, pr.Title))
	}
	if err := t.client.ReopenPR(ctx, pr.Number, opts.Comment); err != nil {
		return nil, err
	}
	change := changed(t, pr, "reopened")
	change.State, change.Comment = "OPEN", opts.Comment
	return change, nil
}

// commented validates a close or reopen and reads the PR its state guards decide on.
func (d Deps) commented(ctx context.Context, id string, opts CommentOptions) (target, *model.PRInfo, error) {
	if err := opts.validate(); err != nil {
		return target{}, nil, err
	}
	t, err := d.resolve(ctx, id, opts.Selector)
	if err != nil {
		return target{}, nil, err
	}
	pr, err := t.pr(ctx)
	return t, pr, err
}

// ResolveThreadOptions are `pr resolve-thread`'s options.
type ResolveThreadOptions struct {
	Selector
	Thread string `flag:"thread" help:"Native review thread ID, as pr status --json reports it (threadId)"`
}

func (ResolveThreadOptions) ClickyActionFlags() {}

func (d Deps) resolveThread(ctx context.Context, id string, opts ResolveThreadOptions) (*Change, error) {
	if strings.TrimSpace(opts.Thread) == "" {
		return nil, rejected(errors.New("--thread is required"))
	}
	t, err := d.resolve(ctx, id, opts.Selector)
	if err != nil {
		return nil, err
	}
	if t.RunID != 0 {
		return nil, rejected(errors.New("an Actions run or job URL names no PR; name the PR"))
	}
	if err := t.client.ResolveThread(ctx, t.PR, opts.Thread); err != nil {
		return nil, err
	}
	return &Change{Repo: t.Repo, Number: t.PR, Action: "resolved review thread " + opts.Thread}, nil
}

// ApproveOptions are `pr approve`'s options.
type ApproveOptions struct {
	Selector
	Body string `flag:"body" help:"Review comment to approve with"`
}

func (ApproveOptions) ClickyActionFlags() {}

func (d Deps) approve(ctx context.Context, id string, opts ApproveOptions) (*Change, error) {
	t, err := d.resolve(ctx, id, opts.Selector)
	if err != nil {
		return nil, err
	}
	pr, err := t.pr(ctx)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(pr.State, "OPEN") {
		return nil, rejected(fmt.Errorf("PR #%d (%s) is %s, not open", pr.Number, pr.Title, strings.ToLower(pr.State)))
	}
	if err := t.client.ApprovePR(ctx, pr.Number, opts.Body); err != nil {
		return nil, err
	}
	change := changed(t, pr, "approved")
	change.Comment = opts.Body
	return change, nil
}

// UpdateBranchOptions are `pr update-branch`'s options.
type UpdateBranchOptions struct {
	Selector
	HeadSHA string `flag:"head-sha" help:"Refuse the update unless the PR head is this SHA (HEAD resolves in the worktree, or the CLI's checkout)"`
}

func (UpdateBranchOptions) ClickyActionFlags() {}

func (d Deps) updateBranch(ctx context.Context, id string, opts UpdateBranchOptions) (*Change, error) {
	t, err := d.resolve(ctx, id, opts.Selector)
	if err != nil {
		return nil, err
	}
	if t.RunID != 0 {
		return nil, rejected(errors.New("an Actions run or job URL names no PR; name the PR"))
	}
	head, err := t.revision(ctx, opts.HeadSHA)
	if err != nil {
		return nil, err
	}
	if err := t.client.UpdateBranch(ctx, t.PR, head); err != nil {
		return nil, err
	}
	return &Change{Repo: t.Repo, Number: t.PR, Action: "branch rebased onto its base"}, nil
}
