// The hidden gavel subcommands an ssh runner's gavel-exec session runs to
// manage and move its workspaces: __workspace and __tar.
package main

import (
	"os"

	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/serve"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(newRemoteWorkspaceCommand(), newRemoteTarCommand())
}

// newRemoteWorkspaceCommand manages a runner's stable workspaces and the
// worktrees it leases to jobs, which stay for the next job (serve.WorkspaceCommand).
func newRemoteWorkspaceCommand() *cobra.Command {
	return &cobra.Command{
		Use: serve.WorkspaceCommand + " open|sync|job|release|list|rm ...", Hidden: true, DisableFlagParsing: true, SilenceUsage: true, Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return serve.RunWorkspaceCommand(cmd.Context(), args, os.Stdout)
		},
	}
}

// newRemoteTarCommand moves workspace files as a tar stream on stdin/stdout.
func newRemoteTarCommand() *cobra.Command {
	return &cobra.Command{
		Use: runner.TarCommand + " create|extract|remove <dir> ...", Hidden: true, DisableFlagParsing: true, SilenceUsage: true, Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runner.RunTarCommand(args, os.Stdin, os.Stdout)
		},
	}
}
