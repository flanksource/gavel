package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/testrunner"
)

func init() {
	rootCmd.AddCommand(newPrepareCommand())
}

// newPrepareCommand is `gavel __prepare`, which a builder runs once in the
// workspace its working directory is, before the jobs that run in copies of
// it: they find everything prepared (prepare.HomeLease). A job.Preparation on
// stdin says what for.
func newPrepareCommand() *cobra.Command {
	return &cobra.Command{
		Use: runner.PrepareCommand, Hidden: true, SilenceUsage: true, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
			defer stop()
			p, err := job.ReadPreparation(cmd.InOrStdin())
			if err != nil {
				return err
			}
			return prepareWorkspace(ctx, p, cmd.ErrOrStderr())
		},
	}
}

func prepareWorkspace(ctx context.Context, p job.Preparation, output io.Writer) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	// Before Env, which must not move the home directory the jobs look in.
	leased, err := prepare.NewHomeLease()
	if err != nil {
		return err
	}
	for name, value := range p.Env {
		if err := os.Setenv(name, value); err != nil {
			return fmt.Errorf("set %s: %w", name, err)
		}
	}
	for name, value := range map[string]string{prepare.LeaseEnv: leased, prepare.LeaseSourceEnv: dir} {
		if err := os.Setenv(name, value); err != nil {
			return fmt.Errorf("set %s: %w", name, err)
		}
	}
	targets, err := preparationTargets(ctx, dir, p)
	if err != nil {
		return err
	}
	session := prepare.NewSession(func(step prepare.Step, run func(io.Writer) error) error {
		fmt.Fprintln(output, runner.PrepareStepLine(step.Name))
		return run(output)
	})
	for _, target := range targets {
		if _, err := session.Ensure(ctx, target); err != nil {
			return fmt.Errorf("prepare %s in %s: %w", target.Name, relativeTo(dir, target.WorkDir), err)
		}
	}
	return nil
}

func preparationTargets(ctx context.Context, dir string, p job.Preparation) (targets []prepare.Target, err error) {
	if p.Tests {
		if targets, err = testrunner.PreparationTargets(testrunner.RunOptions{WorkDir: dir, Frameworks: p.Frameworks, StartingPaths: p.Paths}); err != nil {
			return nil, err
		}
	}
	if !p.Lint {
		return targets, nil
	}
	linters, err := lint.PreparationTargets(lint.Options{WorkDir: dir, Linters: p.Linters, Context: ctx})
	return append(targets, linters...), err
}

func relativeTo(dir, path string) string {
	relative, err := filepath.Rel(dir, path)
	if err != nil {
		return path
	}
	return relative
}
