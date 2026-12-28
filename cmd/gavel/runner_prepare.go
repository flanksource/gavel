// `gavel runner prepare`, run as the gavel-prepare init container the workspace webhook adds:
// prepares a mounted checkout as `gavel test` and `gavel lint` would, before the pod's own
// containers start.
package main

import (
	"context"
	"fmt"

	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/spf13/cobra"
)

func runnerPrepareCommand() *cobra.Command {
	var opts runnerPrepareOptions
	cmd := &cobra.Command{
		Use:    "prepare",
		Short:  "Prepare a checkout's toolchains, installs and generated code for its tests and linters",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.Session = preparationSession()
			return runnerPrepare(cmd.Context(), opts)
		},
	}
	cmd.Flags().StringVar(&opts.Dir, "dir", "/workspace/src", "The checkout to prepare, the top of a git work tree")
	cmd.Flags().StringSliceVar(&opts.Frameworks, "frameworks", nil, "Test frameworks and linters to prepare (comma-separated or repeated); empty prepares every detected one")
	return cmd
}

type runnerPrepareOptions struct {
	Dir string
	// Frameworks are test framework names (go, ginkgo, jest, vitest, playwright) and linter names.
	Frameworks []string
	Session    *prepare.Session
}

// runnerPrepare prepares opts.Dir's selected test and lint projects through one session.
func runnerPrepare(ctx context.Context, opts runnerPrepareOptions) error {
	top, err := gitTop(ctx, opts.Dir)
	if err != nil {
		return err
	}
	targets, err := runnerPreparationTargets(ctx, top, opts.Frameworks)
	if err != nil {
		return err
	}
	for _, target := range targets {
		if _, err := opts.Session.Ensure(ctx, target); err != nil {
			return fmt.Errorf("prepare %s: %w", target.WorkDir, err)
		}
	}
	return nil
}

// runnerPreparationTargets are the targets `gavel test` and `gavel lint` prepare in dir. Names
// that parse as test frameworks select frameworks and the rest linters; with no names every
// detected framework and linter is prepared, and with names of one kind only, none of the other.
func runnerPreparationTargets(ctx context.Context, dir string, names []string) ([]prepare.Target, error) {
	var frameworks, linters []string
	for _, name := range names {
		if _, err := parsers.ParseFramework(name); err == nil {
			frameworks = append(frameworks, name)
		} else {
			linters = append(linters, name)
		}
	}
	var targets []prepare.Target
	if len(names) == 0 || len(frameworks) > 0 {
		tests, err := testrunner.PreparationTargets(testrunner.RunOptions{WorkDir: dir, Frameworks: frameworks})
		if err != nil {
			return nil, fmt.Errorf("find the test projects to prepare in %s: %w", dir, err)
		}
		targets = append(targets, tests...)
	}
	if len(names) == 0 || len(linters) > 0 {
		lints, err := lint.PreparationTargets(lint.Options{WorkDir: dir, Linters: linters, Context: ctx})
		if err != nil {
			return nil, fmt.Errorf("find the lint projects to prepare in %s: %w", dir, err)
		}
		targets = append(targets, lints...)
	}
	return targets, nil
}
