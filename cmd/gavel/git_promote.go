package main

import (
	"encoding/json"

	"github.com/flanksource/gavel/git/checkoutswitch"
	"github.com/spf13/cobra"
)

// newGitPromoteCommand is the landing step of the checkout-promote prompt.
func newGitPromoteCommand() *cobra.Command {
	var options checkoutswitch.LandOptions
	cmd := &cobra.Command{
		Use:    "promote",
		Short:  "Replace a branch with the primary checkout's current branch at a rebased tip",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			result, err := checkoutswitch.Land(cmd.Context(), options)
			if err != nil {
				return err
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
		},
	}
	cmd.Flags().StringVar(&options.Repo, "repo", "", "Primary checkout to promote in")
	cmd.Flags().StringVar(&options.Branch, "branch", "", "Branch the current branch replaces")
	cmd.Flags().StringVar(&options.ExpectedHead, "expected-head", "", "HEAD of the primary checkout the promote was planned on")
	cmd.Flags().StringVar(&options.ExpectedBranchHead, "expected-branch-head", "", "Tip of --branch the promote was planned on")
	cmd.Flags().StringVar(&options.Tip, "tip", "", "Rebased commit the current branch moves to")
	for _, name := range []string{"repo", "branch", "expected-head", "expected-branch-head", "tip"} {
		if err := cmd.MarkFlagRequired(name); err != nil {
			panic(err)
		}
	}
	return cmd
}
