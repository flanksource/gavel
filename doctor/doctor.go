// Package doctor reports whether a host can run a checkout's test frameworks
// and linters: the toolchains they need (go, node and its package manager,
// uv and python, git) and each linter's executable. With Fix it first runs
// the steps `gavel test|lint --prepare` runs — `deps use`, node installs,
// playwright browsers, go generate — and installs on-demand linters, then
// checks again.
package doctor

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/verify"
)

// Kind is what a Check checks.
type Kind string

const (
	KindToolchain Kind = "toolchain"
	KindLinter    Kind = "linter"
	KindPrepare   Kind = "prepare"
)

// Status is a Check's outcome.
type Status string

const (
	StatusOK      Status = "ok"
	StatusFixed   Status = "fixed" // missing before Fix, present after it
	StatusMissing Status = "missing"
	StatusFailed  Status = "failed"
)

// Check is one toolchain, linter executable or prepare step.
type Check struct {
	Kind    Kind   `json:"kind"`
	Name    string `json:"name"`
	Status  Status `json:"status"`
	Version string `json:"version,omitempty"`
	Path    string `json:"path,omitempty"`
	// For lists the frameworks and linters that need a toolchain.
	For    []string `json:"for,omitempty"`
	Detail string   `json:"detail,omitempty"`
	Hint   string   `json:"hint,omitempty"`
}

func (c Check) ok() bool { return c.Status == StatusOK || c.Status == StatusFixed }

// Report is what `gavel doctor` reports for one checkout on one host.
type Report struct {
	WorkDir    string   `json:"workDir"`
	Platform   string   `json:"platform"`
	Fix        bool     `json:"fix,omitempty"`
	Frameworks []string `json:"frameworks"`
	Linters    []string `json:"linters"`
	Checks     []Check  `json:"checks"`
}

// Problems are the checks that are neither ok nor fixed.
func (r Report) Problems() []Check {
	var problems []Check
	for _, c := range r.Checks {
		if !c.ok() {
			problems = append(problems, c)
		}
	}
	return problems
}

// Err names the problems, or is nil when there are none.
func (r Report) Err() error {
	problems := r.Problems()
	if len(problems) == 0 {
		return nil
	}
	names := make([]string, len(problems))
	for i, c := range problems {
		names[i] = fmt.Sprintf("%s %s %s", c.Kind, c.Name, c.Status)
	}
	return fmt.Errorf("%d problem(s): %s", len(problems), strings.Join(names, ", "))
}

// Options select the checkout and what to check in it.
type Options struct {
	WorkDir string
	// Frameworks and Linters narrow the check; empty checks every one detected.
	Frameworks []string
	Linters    []string
	Fix        bool
	// Output receives the prepare steps' output under Fix.
	Output io.Writer
}

// Run checks the frameworks and linters detected in opts.WorkDir and, with
// Fix, prepares the checkout and checks again.
func Run(ctx context.Context, opts Options) (Report, error) {
	if opts.WorkDir == "" {
		return Report{}, errors.New("doctor: WorkDir is required")
	}
	if opts.Output == nil {
		opts.Output = io.Discard
	}
	workDir, err := filepath.Abs(opts.WorkDir)
	if err != nil {
		return Report{}, fmt.Errorf("doctor: %w", err)
	}
	opts.WorkDir = workDir
	_, err = verify.LoadGavelConfig(opts.WorkDir)
	if err != nil {
		return Report{}, fmt.Errorf("doctor: load .gavel.yaml: %w", err)
	}
	report := Report{WorkDir: opts.WorkDir, Platform: runtime.GOOS + "/" + runtime.GOARCH, Fix: opts.Fix}
	if report.Frameworks, report.Linters, err = detect(ctx, opts); err != nil {
		return Report{}, err
	}
	before, err := check(ctx, opts.WorkDir, report, false)
	if err != nil || !opts.Fix {
		report.Checks = before
		return report, err
	}
	report.Checks, err = prepareProjects(ctx, opts, report)
	if err != nil {
		return Report{}, err
	}
	after, err := check(ctx, opts.WorkDir, report, true)
	if err != nil {
		return Report{}, err
	}
	report.Checks = append(report.Checks, markFixed(before, after)...)
	return report, nil
}

func detect(ctx context.Context, opts Options) (frameworks, linters []string, err error) {
	detected, err := testrunner.DetectFrameworks(testrunner.RunOptions{WorkDir: opts.WorkDir, Frameworks: opts.Frameworks})
	if err != nil {
		return nil, nil, fmt.Errorf("doctor: detect frameworks: %w", err)
	}
	frameworks = make([]string, len(detected))
	for i, framework := range detected {
		frameworks[i] = string(framework)
	}
	if linters, err = lint.DetectLinters(lint.Options{WorkDir: opts.WorkDir, Linters: opts.Linters, Context: ctx}); err != nil {
		return nil, nil, fmt.Errorf("doctor: detect linters: %w", err)
	}
	return frameworks, linters, nil
}

func check(ctx context.Context, workDir string, report Report, install bool) ([]Check, error) {
	toolchains, err := checkToolchains(ctx, workDir, append(append([]string{}, report.Frameworks...), report.Linters...))
	if err != nil {
		return nil, err
	}
	executables, err := lint.ResolveLinterExecutables(lint.Options{WorkDir: workDir, Linters: report.Linters, Context: ctx}, install)
	if err != nil {
		return nil, fmt.Errorf("doctor: resolve linter executables: %w", err)
	}
	return append(toolchains, linterChecks(workDir, executables)...), nil
}

func prepareProjects(ctx context.Context, opts Options, report Report) ([]Check, error) {
	tests, err := testrunner.PreparationTargets(testrunner.RunOptions{WorkDir: opts.WorkDir, Frameworks: report.Frameworks})
	if err != nil {
		return nil, err
	}
	linters, err := lint.PreparationTargets(lint.Options{WorkDir: opts.WorkDir, Linters: report.Linters, Context: ctx})
	if err != nil {
		return nil, err
	}
	var checks []Check
	session := prepare.NewSession(func(step prepare.Step, run func(io.Writer) error) error {
		fmt.Fprintf(opts.Output, "===== prepare: %s =====\n", step.Name)
		c := Check{Kind: KindPrepare, Name: step.Name, Status: StatusOK, Detail: step.Command}
		err := run(opts.Output)
		if err != nil {
			c.Status, c.Detail = StatusFailed, err.Error()
		}
		checks = append(checks, c)
		return err
	})
	var environments []prepare.Environment
	for _, target := range append(tests, linters...) {
		env, err := session.Ensure(ctx, target)
		if err != nil {
			if len(checks) == 0 || checks[len(checks)-1].Status != StatusFailed {
				return checks, err
			}
			break
		}
		environments = append(environments, env)
	}
	for _, env := range environments {
		if err := env.ApplyProcess(); err != nil {
			return checks, err
		}
	}
	return checks, nil
}

// markFixed marks each check that was not ok before Fix and is ok after it.
func markFixed(before, after []Check) []Check {
	wasOK := map[string]bool{}
	for _, c := range before {
		wasOK[string(c.Kind)+"\x00"+c.Name] = c.ok()
	}
	for i, c := range after {
		if c.Status == StatusOK && !wasOK[string(c.Kind)+"\x00"+c.Name] {
			after[i].Status = StatusFixed
		}
	}
	return after
}
