package main

import (
	"context"
	"fmt"

	"github.com/flanksource/captain/pkg/aiflags"
	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/clicky"
	commitpkg "github.com/flanksource/gavel/commit"
	"github.com/spf13/cobra"
)

func registerCommitCommand(parent *cobra.Command, run func(context.Context, CommitOptions) (any, error)) *cobra.Command {
	var cmd *cobra.Command
	cmd = clicky.AddNamedCommandWithContext("commit", parent, CommitOptions{}, func(ctx context.Context, opts CommitOptions) (any, error) {
		opts.ModelFlags = modelFlagsFromCommand(opts.ModelFlags, cmd)
		opts.addMetadataSet = cmd.Flags().Changed("add-metadata")
		opts.noAutosquashSet = cmd.Flags().Changed("no-autosquash")
		if cmd.Flags().Changed("group-model") {
			opts.groupModelFields = api.FieldPresence{"/model": true}
		}
		if cmd.Flags().Changed("ai-fix-max-iterations") && opts.AIFixMaxIterations < 1 {
			return nil, fmt.Errorf("--ai-fix-max-iterations must be positive")
		}
		return run(ctx, opts)
	})
	cmd.Use = "commit [files...]"
	cmd.Args = cobra.ArbitraryArgs
	cmd.Flags().Lookup("ai-fix").NoOptDefVal = "true"
	cmd.Flags().Lookup("push").NoOptDefVal = "true"
	if f := cmd.Flags().Lookup("fixup"); f != nil {
		f.NoOptDefVal = commitpkg.FixupAuto
	}
	return cmd
}

func modelFlagsFromCommand(flags aiflags.ModelFlags, cmd *cobra.Command) aiflags.ModelFlags {
	return (captaincli.AIRuntimeOptions{AIProviderOptions: captaincli.AIProviderOptions{ModelFlags: flags}}).
		WithChangedFlags(cmd.Flags()).ModelFlags
}
