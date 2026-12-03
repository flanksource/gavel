package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/verify"
)

// prepareTestRun prepares the frameworks, and with --lint the linters, that
// `gavel test` runs locally; offloaded ones are prepared on their runner.
func prepareTestRun(opts testrunner.RunOptions, cfg verify.GavelConfig, offload *remoteOffload) error {
	detected, err := testrunner.DetectFrameworks(opts)
	if err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	linterNames, err := detectTestLinters(opts)
	if err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	return runPrepare(opts.Context, prepare.Options{
		WorkDir:    opts.WorkDir,
		Frameworks: subtractNames(frameworkNames(detected), offload.remoteFrameworks()),
		Linters:    subtractNames(linterNames, offload.remoteLinters()),
		Config:     cfg,
	}, true)
}

// prepareLintRun prepares the linters `gavel lint` runs locally.
func prepareLintRun(opts LintOptions, offload *remoteOffload) error {
	cfg, err := verify.LoadGavelConfig(opts.WorkDir)
	if err != nil {
		return fmt.Errorf("load .gavel.yaml: %w", err)
	}
	detected, err := lint.DetectLinters(opts)
	if err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	return runPrepare(opts.Context, prepare.Options{
		WorkDir: opts.WorkDir, Linters: subtractNames(detected, offload.remoteLinters()), Config: cfg,
	}, false)
}

// runPrepare provisions toolchains and runs the pre-build steps of the
// frameworks and linters about to run (--prepare). Any failing step fails the
// run. testUI reports each step as a hook pseudo-test in the test UI; lint
// runs only stream it to stderr.
func runPrepare(ctx context.Context, opts prepare.Options, testUI bool) error {
	steps, err := prepare.Plan(opts)
	if err != nil {
		return err
	}
	for _, step := range steps {
		run := func(out io.Writer) error { return step.Run(ctx, out) }
		if testUI {
			err = reportStep("prepare", step.Name, step.Command, run)
		} else {
			logger.Infof("===== prepare: %s =====", step.Name)
			err = run(os.Stderr)
		}
		if err != nil {
			return fmt.Errorf("prepare step %q: %w", step.Name, err)
		}
	}
	return nil
}
