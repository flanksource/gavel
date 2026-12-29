package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// Start the UI before running hooks so their status and output can stream live.
func (r *testCommandRun) startUI(cancelRun context.CancelFunc, gitInfo *testui.SnapshotGit) error {
	opts := &r.opts
	var err error
	if uiServer, uiListener, err = startTestUI(testUIOptions{Context: r.stop, Addr: opts.Addr, Dev: opts.Dev, ListenerFD: opts.UIListenerFD, Token: uiToken(opts.UIToken)}); err != nil {
		return err
	}
	uiServer.SetVersion(version)
	uiServer.SetRunArgs(snapshotArgs(*opts))
	if opts.FixtureCommand == nil {
		opts.FixtureCommand = &fixtures.RerunBase{Cwd: opts.Dirs.Invocation, Argv: []string{os.Args[0], "fixtures", "--ui=true", "--cwd=" + opts.WorkDir}}
	}
	uiServer.SetRerunBase(opts.FixtureCommand)
	uiServer.SetGitInfo(gitInfo)
	if err := r.trace.serveOn(uiServer); err != nil {
		return err
	}
	uiServer.SetStopFunc(standaloneUIStop(cancelRun))
	uiServer.SetRunProcess(os.Getpid(), strings.Join(os.Args, " "))
	if len(opts.Frameworks) > 0 {
		uiServer.SetRunFrameworks(opts.Frameworks)
	}
	uiServer.BeginRun("initial")
	opts.FixturePrompter, opts.FixtureRunID = uiServer.Prompter(), uiServer.PromptOwner()
	uiServer.SetConnectionCatalog(opts.WorkDir)
	uiServer.SetFormHistory(fixtureFormHistory(opts.Dirs.StateRoot))
	pageRuntime, err := pageRuntimeOptions(opts.WorkDir, opts.Dev)
	if err != nil {
		return err
	}
	uiServer.SetPageRuntime(pageRuntime)
	if mode := fixtureBenchmarkMode(*opts); mode != "" {
		uiServer.SetFixtureBenchmarkMode(mode)
		opts.FixtureBenchmarkProgress = uiServer.SetFixtureBenchmarkProgress
		opts.FixtureBenchmarkResult = func(report *fixtures.BenchmarkReport) {
			if report != nil {
				uiServer.SetFixtureBenchmarkReport(report, report.Path)
			}
		}
	}
	return nil
}

// serveFixtureEditor serves the fixture editor (`gavel fixtures --ui --edit`)
// until the run is stopped. Nothing runs until the editor asks for a file.
func (r *testCommandRun) serveFixtureEditor() (any, error) {
	if !r.opts.UI {
		return nil, fmt.Errorf("the fixture editor is served by the --ui dashboard; it needs --ui")
	}
	err := uiServer.SetFixtureEdit(testui.FixtureEditOptions{
		Roots: r.opts.FixtureEditRoots, Schema: fixtureEditorSchema(r.opts.WorkDir), Prompts: fixtureEditorPrompts, Runtimes: fixtureEditorRuntimes, Options: fixtureEditorOptions,
	})
	if err != nil {
		return nil, err
	}
	uiServer.MarkDone()
	r.succeeded = true
	<-r.stop.Done()
	return nil, nil
}

// fixtureEditRerun scopes an editor rerun to the one file it names, under
// the editor's roots; the editor never reruns its whole selection.
func fixtureEditRerun(req testui.RerunRequest) (testui.RerunRequest, error) {
	if req.Fixture == "" {
		return req, testui.BadRerunRequest{Reason: "the fixture editor runs one fixture file at a time: name it in fixture"}
	}
	file, err := uiServer.ResolveFixtureEditPath(req.Fixture)
	if err != nil {
		return req, testui.BadRerunRequest{Reason: err.Error()}
	}
	req.Fixture = file
	return req, nil
}

func testUIRerunUpdates() (chan []parsers.Test, <-chan struct{}) {
	uiUpdates := make(chan []parsers.Test, 16)
	return uiUpdates, uiServer.StreamRerunFrom(uiUpdates)
}

func rerunMergeOptions(req testui.RerunRequest, opts testrunner.RunOptions, originalWorkDir string, err error) testui.RerunMergeOptions {
	return testui.RerunMergeOptions{
		WholePackages: err == nil && req.TestName == "" && len(req.Suite) == 0 && req.Fixture == "" && req.FromStep == "" &&
			opts.Focus == "" && opts.Failed == "" && len(opts.ExtraArgs) == 0 && len(opts.PassThroughArgs) == 0 &&
			!opts.FixturesOnly && !opts.DryRun && opts.Bench == "" && opts.UIRSkippable == nil,
		WorkDir: originalWorkDir,
	}
}

// testsOfCell are the tests below the node of the test cell called cell; "" is every test.
func testsOfCell(tests []parsers.Test, cell string) []parsers.Test {
	if cell == "" {
		return tests
	}
	for _, test := range tests {
		if test.Cell == cell {
			return test.Children
		}
	}
	return nil
}

func setTestUIRerun(opts testrunner.RunOptions, trace *runTrace) {
	uiServer.SetRerunFunc(func(req testui.RerunRequest, output *testui.RerunOutputBuffer) error {
		// Refused before anything runs, so the last run stays on screen.
		before := uiServer.Snapshot()
		editing := len(opts.FixtureEditRoots) > 0 && !req.Lint
		if editing {
			var err error
			if req, err = fixtureEditRerun(req); err != nil {
				return err
			}
		}
		if opts.FixtureRunner != nil && req.FromStep != "" {
			file := absoluteFixtureFile(req.Fixture, opts.FixtureCommand.Cwd)
			if !hasFixtureFile(before.Tests, file, opts.FixtureCommand.Cwd) {
				return testui.BadRerunRequest{Reason: "cannot retry a file outside the original fixture selection"}
			}
			req.Fixture = file
		}
		fixture, err := resumeFixtureRerun(testsOfCell(before.Tests, req.Cell), req, opts.FixtureCommand.Cwd)
		if err != nil {
			return err
		}
		rerunStarted := time.Now().UTC()
		clicky.ClearGlobalTasks()
		rerunCtx, cancelRerun := newStopContext(opts.Context, opts.Timeout)
		defer cancelRerun()
		uiServer.SetStopFunc(standaloneUIStop(cancelRerun))
		uiServer.BeginRun("rerun")
		if mode := fixtureBenchmarkMode(opts); mode != "" {
			uiServer.SetFixtureBenchmarkMode(mode)
		}
		if req.Lint {
			if before.Metadata != nil {
				uiServer.SetSavedRun(before.Metadata.SavedRun, before.Metadata.SavedRunPath)
			}
			selection := lintRerunOptions(LintOptions{
				WorkDir: opts.WorkDir, Selection: opts.Selection, Tags: opts.Tags,
				Timeout:   configuredLintTimeout(opts),
				Context:   rerunCtx,
				OutputTee: output.StdoutWriter(),
				Prepare:   opts.Prepare,
			}, req)
			files := lintScope(lint.GroupFilesByGitRoot(selection))
			revision := snapshots.CaptureScope(rerunCtx, selection.WorkDir, files)
			results, err := lint.Execute(selection)
			snap := lintSnapshot(lintResultOptions{Revision: revision, Options: selection, Files: files, Results: results, Started: rerunStarted, Trace: trace})
			if err != nil {
				snap.Error = err.Error()
				snap.Metadata.ExitCode = new(1)
			}
			_, saveErr := snapshots.SavePerRun(opts.Dirs.StateRoot, snap, rerunStarted, "lint")
			err = errors.Join(err, saveErr)
			if err != nil {
				uiServer.SetRunError(err)
			} else if !slices.ContainsFunc(before.Tests, holdsFixture) {
				uiServer.SetSavedRun(snap.Metadata.SavedRun, snap.Metadata.SavedRunPath)
			}
			uiServer.SetLintResults(results)
			uiServer.MarkDone()
			return err
		}
		updates, streamed := testUIRerunUpdates()
		rerunOpts := prepareRerunOptions(opts, req, fixture, updates)
		if editing && fixture.Resume == nil {
			rerunOpts = fixture.scope(rerunOpts, req.Fixture)
		}
		rerunOpts.FixtureRunID = uiServer.PromptOwner()
		rerunOpts.Context = rerunCtx
		rerunOpts.OutputTee = output.StdoutWriter()
		if rerunOpts.Prepare {
			rerunOpts.Preparation = preparationSession()
		}
		revision := snapshots.CaptureRevision(rerunCtx, rerunOpts.WorkDir)
		result, err := testrunner.Run(rerunOpts)
		<-streamed
		tests, _ := result.([]parsers.Test)
		merge := rerunMergeOptions(req, rerunOpts, opts.WorkDir, err)
		if merge.WholePackages && len(tests) > 0 {
			uiServer.ClearCompletedPackageInterruptions(tests, merge.WorkDir)
		}
		meta, saveErr := saveRerun(before.Tests, finishedRun{Revision: revision, Opts: rerunOpts, Tests: tests, Started: rerunStarted, Trace: trace, Err: err}, merge)
		if saveErr != nil {
			return errors.Join(err, saveErr)
		}
		uiServer.SetSavedRun(meta.SavedRun, meta.SavedRunPath)
		return err
	})
}
