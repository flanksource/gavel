package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/form"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// fixtureRerun is what a rerun carries over from the run before it: the
// forms that run answered, to ask again prefilled, and when it resumes from a
// step, the fixture run's Resume and the earlier params form's answered values.
type fixtureRerun struct {
	Resume  *fixtures.Resume
	Params  map[string]any
	Prefill map[string]fixtures.FormPrefill
}

// fixtureStepDetail is the part of a fixture step test's Detail
// (fixtures.ResultDetail) a resumed rerun reuses.
type fixtureStepDetail struct {
	Step    fixtures.StepRef                 `json:"step"`
	Outputs map[string]any                   `json:"outputs"`
	Exports map[string]fixtures.ExportRecord `json:"exports"`
	Reused  *fixtures.ReusedStep             `json:"reused"`
	Form    *struct {
		State  string         `json:"state"`
		Values map[string]any `json:"values"`
	} `json:"form"`
}

// fixtureResumeRequest names the fixture file and the step to resume it at.
// WorkDir is what a relative File, here or in the resumed run, is relative to.
type fixtureResumeRequest struct {
	File     string
	FromStep string
	WorkDir  string
}

// resumeFixture builds the resume of req from tests, an earlier run: whatever
// each step of that fixture left behind, passed or not.
func resumeFixture(tests []parsers.Test, req fixtureResumeRequest) (fixtureRerun, error) {
	rerun := fixtureRerun{Resume: &fixtures.Resume{FromStep: req.FromStep, Prior: map[string]fixtures.PriorStep{}}}
	file := absoluteFixtureFile(req.File, req.WorkDir)
	var walk func([]parsers.Test) error
	walk = func(nodes []parsers.Test) error {
		for _, test := range nodes {
			if test.Framework == parsers.Fixture && test.Detail != nil && absoluteFixtureFile(test.File, req.WorkDir) == file {
				step, err := rerun.reuse(test)
				if err != nil {
					return err
				}
				// An authored step's children are evidence, including foreach items
				// from snapshots made before iterations had their own metadata.
				if step {
					continue
				}
			}
			if err := walk(test.Children); err != nil {
				return err
			}
		}
		return nil
	}
	return rerun, walk(tests)
}

func readFixtureStepDetail(test parsers.Test) (fixtureStepDetail, error) {
	var detail fixtureStepDetail
	raw, err := json.Marshal(test.Detail)
	if err == nil {
		err = json.Unmarshal(raw, &detail)
	}
	if err != nil {
		return detail, fmt.Errorf("read fixture step %q of %s: %w", test.Name, test.File, err)
	}
	if detail.Form != nil {
		// A run does not save a password it was answered with: it is asked again.
		maps.DeleteFunc(detail.Form.Values, func(_ string, value any) bool {
			return strings.Contains(fmt.Sprint(value), fixtures.Redacted)
		})
	}
	return detail, nil
}

// answered reports whether the step's form ended with values to carry over:
// answered in the form, or satisfied by supplied params.
func (d fixtureStepDetail) answered() bool {
	return d.Form != nil && (d.Form.State == form.FormAnswered || d.Form.State == form.FormSupplied)
}

// formPrefill is every form tests, the run before a rerun, answered: by
// absolute fixture file, then step id.
func formPrefill(tests []parsers.Test, workDir string) (map[string]fixtures.FormPrefill, error) {
	prefill := map[string]fixtures.FormPrefill{}
	var walk func([]parsers.Test) error
	walk = func(nodes []parsers.Test) error {
		for _, test := range nodes {
			if test.Framework == parsers.Fixture && test.Detail != nil {
				detail, err := readFixtureStepDetail(test)
				if err != nil {
					return err
				}
				if detail.Step.ID != "" && detail.answered() {
					file := absoluteFixtureFile(test.File, workDir)
					if prefill[file] == nil {
						prefill[file] = fixtures.FormPrefill{}
					}
					prefill[file][detail.Step.ID] = detail.Form.Values
				}
			}
			if err := walk(test.Children); err != nil {
				return err
			}
		}
		return nil
	}
	return prefill, walk(tests)
}

// reuse records what test, a step of the resumed fixture, left behind.
func (f *fixtureRerun) reuse(test parsers.Test) (bool, error) {
	detail, err := readFixtureStepDetail(test)
	if err != nil {
		return false, err
	}
	switch detail.Step.ID {
	case "":
		return false, nil
	case fixtures.ParamsStepID:
		if detail.answered() {
			f.Params = detail.Form.Values
		}
	default:
		if len(detail.Exports) == 0 {
			detail.Exports = nil
		}
		f.Resume.Prior[detail.Step.ID] = fixtures.PriorStep{
			Outputs: detail.Outputs, Exports: detail.Exports, Skipped: test.Skipped,
			// A reused step warns only when it failed in the run it came from.
			Failed: !test.Passed && !test.Skipped && (!test.Warned || detail.Reused != nil),
		}
	}
	return true, nil
}

func hasFixtureFile(tests []parsers.Test, file, workDir string) bool {
	for _, test := range tests {
		if test.Framework == parsers.Fixture && test.File != "" && absoluteFixtureFile(test.File, workDir) == file {
			return true
		}
		if hasFixtureFile(test.Children, file, workDir) {
			return true
		}
	}
	return false
}

func absoluteFixtureFile(file, workDir string) string {
	if !filepath.IsAbs(file) {
		file = filepath.Join(workDir, file)
	}
	return filepath.Clean(file)
}

// resumeFixtureRerun builds what a UI rerun request carries over from tests,
// the current run: the forms it answered, and the fixture resume a request
// that resumes from a step asks for. A step the file does not have is refused
// (testui.BadRerunRequest) before anything runs.
func resumeFixtureRerun(tests []parsers.Test, req testui.RerunRequest, workDir string) (fixtureRerun, error) {
	prefill, err := formPrefill(tests, workDir)
	if err != nil {
		return fixtureRerun{}, err
	}
	if req.FromStep == "" {
		return fixtureRerun{Prefill: prefill}, nil
	}
	rerun, err := resumeFixture(tests, fixtureResumeRequest{File: req.Fixture, FromStep: req.FromStep, WorkDir: workDir})
	if err != nil {
		return fixtureRerun{}, err
	}
	rerun.Prefill = prefill
	runner, err := fixtures.NewRunner(fixtures.RunnerOptions{Paths: []string{absoluteFixtureFile(req.Fixture, workDir)}, WorkDir: workDir, Resume: rerun.Resume})
	if err != nil {
		return fixtureRerun{}, err
	}
	if _, err := runner.Parse(); err != nil {
		return fixtureRerun{}, testui.BadRerunRequest{Reason: fmt.Sprintf("cannot retry from step %q: %v", req.FromStep, err)}
	}
	return rerun, nil
}

// scope limits a rerun to the one fixture file it resumes, over a copy of the
// run's fixture runner options so the run's own are left as they were.
func (f fixtureRerun) scope(opts testrunner.RunOptions, file string) testrunner.RunOptions {
	opts.FixtureResume = f.Resume
	if f.Params != nil {
		opts.FixtureParams = f.Params
	}
	opts.Fixtures, opts.FixturesOnly = true, true
	opts.FixtureFiles = []string{file}
	if opts.FixtureRunner != nil {
		runner := *opts.FixtureRunner
		runner.Paths = []string{file}
		opts.FixtureRunner = &runner
	}
	return opts
}
