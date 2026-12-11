package main

import (
	"context"
	"os"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/doctor"
	"github.com/flanksource/repomap"
)

type DoctorOptions struct {
	WorkDir    string   `json:"workDir,omitempty" flag:"work-dir" help:"Checkout to check; default the git root of the cwd"`
	Fix        bool     `json:"fix,omitempty" flag:"fix" help:"Run the --prepare steps (deps use, node installs, playwright browsers, go generate) and install on-demand linters, then check again"`
	Frameworks []string `json:"frameworks,omitempty" flag:"framework" help:"Only check these frameworks; default every one detected"`
	Linters    []string `json:"linters,omitempty" flag:"linters" help:"Only check these linters; default every one detected"`
}

const doctorExample = `  gavel doctor                 check this checkout's toolchains and linters
  gavel doctor --fix           provision them, then check again
  gavel doctor --linters=eslint,golangci-lint
  gavel remote doctor builder  run the same check on a remote runner`

func init() {
	cmd := clicky.AddNamedCommandWithContext("doctor", rootCmd, DoctorOptions{}, runDoctor)
	cmd.Short = "Check that this host can run the checkout's test frameworks and linters"
	cmd.Long = "Detects the checkout's test frameworks and linters, then checks git, the toolchains they need (go; node and the lockfiles' package managers; uv and python) and each linter's executable. --fix runs the steps `gavel test|lint --prepare` runs, installs linters that install on demand, and checks again. Exits non-zero while any check is missing or failed."
	cmd.Example = doctorExample
}

func runDoctor(ctx context.Context, opts DoctorOptions) (any, error) {
	workDir := opts.WorkDir
	if workDir == "" {
		wd, err := processWorkingDir()
		if err != nil {
			return nil, err
		}
		if workDir = repomap.FindGitRoot(wd); workDir == "" {
			workDir = wd
		}
	}
	report, err := doctor.Run(ctx, doctor.Options{
		WorkDir: workDir, Frameworks: opts.Frameworks, Linters: opts.Linters, Fix: opts.Fix, Output: os.Stderr,
	})
	if err != nil {
		return nil, err
	}
	return report, report.Err()
}
