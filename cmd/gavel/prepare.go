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

func prepareTestRun(opts testrunner.RunOptions, cfg verify.GavelConfig, offload *remoteOffload) error {
	prepared, err := prepareTestOptions(opts, cfg, offload)
	if err != nil {
		return err
	}
	return runPrepare(opts.Context, prepared, true)
}

// prepareTestOptions scopes `gavel test --prepare` to every framework, and with
// --lint every linter, discovered in the work dir, whatever --framework and
// the starting paths select: a selected framework's tests can need another's
// setup (go tests that drive a vitest package need its node_modules). Nothing
// is prepared when every selected framework and linter runs remotely; their
// runner prepares its own checkout.
func prepareTestOptions(opts testrunner.RunOptions, cfg verify.GavelConfig, offload *remoteOffload) (prepare.Options, error) {
	prepared := prepare.Options{WorkDir: opts.WorkDir, Config: cfg}
	if offload.skipsLocalTests() && (!opts.Lint || offload.skipsLocalLint()) {
		return prepared, nil
	}
	all := opts
	all.Frameworks, all.StartingPaths = nil, nil
	detected, err := testrunner.DetectFrameworks(all)
	if err != nil {
		return prepared, fmt.Errorf("prepare: %w", err)
	}
	prepared.Frameworks = frameworkNames(detected)
	if opts.Lint {
		all.Selection = nil
		if prepared.Linters, err = lint.DetectLinters(testLintOptions(all, opts.WorkDir)); err != nil {
			return prepared, fmt.Errorf("prepare: %w", err)
		}
	}
	return prepared, nil
}

func prepareLintRun(opts LintOptions, offload *remoteOffload) error {
	cfg, err := verify.LoadGavelConfig(opts.WorkDir)
	if err != nil {
		return fmt.Errorf("load .gavel.yaml: %w", err)
	}
	prepared, err := prepareLintOptions(opts, cfg, offload)
	if err != nil {
		return err
	}
	return runPrepare(opts.Context, prepared, false)
}

// prepareLintOptions scopes `gavel lint --prepare` to every linter discovered
// in the work dir, whatever --linters, the files and the change selection
// select. Nothing is prepared when every selected linter runs remotely.
func prepareLintOptions(opts LintOptions, cfg verify.GavelConfig, offload *remoteOffload) (prepare.Options, error) {
	prepared := prepare.Options{WorkDir: opts.WorkDir, Config: cfg}
	if offload.skipsLocalLint() {
		return prepared, nil
	}
	detected, err := lint.DetectLinters(LintOptions{
		WorkDir: opts.WorkDir, ConfigDir: opts.ConfigDir, Dirs: opts.Dirs, Runtime: opts.Runtime,
		Tags: opts.Tags, Ignore: opts.Ignore, Context: opts.Context,
	})
	if err != nil {
		return prepared, fmt.Errorf("prepare: %w", err)
	}
	prepared.Linters = detected
	return prepared, nil
}

// runPrepare provisions toolchains and runs the pre-build steps of the
// discovered frameworks and linters (--prepare). Any failing step fails the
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
