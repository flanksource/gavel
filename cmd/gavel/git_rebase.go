package main

import (
	"context"
	"fmt"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/git/branchrebase"
	"github.com/spf13/cobra"
)

// GitRebaseOptions are the flags of every `gavel git rebase <action>`
// subcommand; each call parses its own copy, so concurrent in-process calls
// never share them.
type GitRebaseOptions struct {
	Worktree      string `flag:"worktree" help:"Worktree to operate in (default: the call's working directory)"`
	Branch        string `flag:"branch" help:"Expected source branch (start only)"`
	Target        string `flag:"target" help:"Full local ref or refs/remotes/origin/main (start only)"`
	ExpectedHead  string `flag:"expected-head" help:"Expected source commit (start only)"`
	Strategy      string `flag:"strategy" help:"rebase onto the target, or merge it in (start only)" default:"rebase"`
	RebaseMerges  bool   `flag:"rebase-merges" help:"Keep merge commits when rebasing (start only)"`
	NoFastForward bool   `flag:"no-ff" help:"Record a merge commit even when the branch could fast-forward (start only)"`
	Operation     string `flag:"operation" help:"Operation ID returned by a failed start"`
	Resolved      bool   `flag:"resolved" help:"Confirm saved edits were manually restored and all restoration conflicts resolved"`
}

func newGitRebaseCommand() *cobra.Command {
	root := &cobra.Command{Use: "rebase", Short: "Rebase a worktree while preserving local edits"}
	for _, action := range []string{"start", "continue", "check", "finish", "abort"} {
		cmd := clicky.AddNamedCommandWithContext(action, root, GitRebaseOptions{}, func(ctx context.Context, opts GitRebaseOptions) (*branchrebase.Operation, error) {
			return runGitRebase(ctx, action, opts)
		})
		cmd.Short = action + " a recoverable worktree rebase"
	}
	return root
}

// runGitRebase runs one rebase action. A failed action still returns its
// operation, and the error names the operation ID the next action needs.
func runGitRebase(ctx context.Context, action string, opts GitRebaseOptions) (*branchrebase.Operation, error) {
	worktree := opts.Worktree
	if worktree == "" {
		dir, err := getWorkingDir(ctx)
		if err != nil {
			return nil, err
		}
		worktree = dir
	}
	op, err := branchrebase.Run(ctx, branchrebase.Options{
		Action: action, Worktree: worktree, Branch: opts.Branch, Target: opts.Target,
		ExpectedHead: opts.ExpectedHead, Strategy: branchrebase.Strategy(opts.Strategy),
		RebaseMerges: opts.RebaseMerges, NoFastForward: opts.NoFastForward,
		Operation: opts.Operation, Resolved: opts.Resolved,
	})
	if err != nil && op != nil {
		return op, fmt.Errorf("rebase operation %s (phase %s): %w", op.ID, op.Phase, err)
	}
	return op, err
}
