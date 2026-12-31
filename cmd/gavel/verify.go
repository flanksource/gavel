package main

import (
	"context"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/testrunner"
	"github.com/spf13/cobra"
)

func init() {
	var flags testCommandFlags
	var verifyCmd *cobra.Command
	verifyCmd = clicky.AddNamedCommandWithContext("verify", rootCmd, testrunner.RunOptions{}, func(ctx context.Context, opts testrunner.RunOptions) (any, error) {
		return isolated(ctx, verifyCmd, opts.StartingPaths, func() (any, error) {
			if opts.Ref == "" {
				opts.Ref = "HEAD"
			}
			// Setting the flag too keeps test.options.lint in .gavel.yaml from turning it off.
			opts.Lint = true
			if err := verifyCmd.Flags().Set("lint", "true"); err != nil {
				return nil, err
			}
			return runTestCommand(ctx, verifyCmd, opts, flags)
		})
	})
	verifyCmd.Use = "verify [flags] [path...] [-- runner args...]"
	verifyCmd.Short = "Test and lint a git ref in a temporary checkout"
	verifyCmd.Long = clicky.MustFormat(clicky.Text(`Test and lint one commit, the way a push to hosted gavel checks it.

--ref names a branch, tag, commit or pull/12/head, and defaults to HEAD, so uncommitted changes are
left out. The commit runs in a temporary checkout beside the repository, with its own .gavel.yaml
and freshly prepared dependencies, and the command fails when a test or a linter does.

This runs the commit's code on this machine. Verify only refs you trust, or let hosted gavel run
them in a sandbox.`), clicky.FormatOptions{NoColor: true})
	verifyCmd.Example = "  gavel verify\n  gavel verify --ref origin/main\n  gavel verify --ref pull/12/head ./pkg/parser"
	bindTestCommandFlags(verifyCmd, &flags)
}
