package main

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// Start the UI before running hooks so their status and output can stream live.
func (r *testCommandRun) startUI(cancelRun context.CancelFunc, gitInfo *testui.SnapshotGit) error {
	opts := &r.opts
	var err error
	if uiServer, uiListener, err = startTestUI(testUIOptions{Addr: opts.Addr, Dev: opts.Dev}); err != nil {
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
	pageRuntime, err := pageRuntimeOptions(opts.WorkDir)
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

func testUIUpdates(stream func(<-chan []parsers.Test)) chan []parsers.Test {
	testUpdates := make(chan []parsers.Test, 16)
	uiUpdates := make(chan []parsers.Test, 16)
	stream(uiUpdates)
	go func() {
		defer close(uiUpdates)
		for batch := range testUpdates {
			uiUpdates <- mergeHooksWithTests(batch)
		}
	}()
	return testUpdates
}

func setTestUIRerun(opts testrunner.RunOptions, trace *runTrace) {
	uiServer.SetRerunFunc(func(req testui.RerunRequest, output *testui.RerunOutputBuffer) error {
		// Refused before anything runs, so the last run stays on screen.
		before := uiServer.Snapshot()
		fixture, err := resumeFixtureRerun(before.Tests, req, opts.FixtureCommand.Cwd)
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
			results, err := executeLintRerun(LintOptions{
				WorkDir: opts.WorkDir, Selection: opts.Selection, Tags: opts.Tags,
				Timeout: configuredLintTimeout(opts),
				Runtime: opts.Runtime, ConfigDir: opts.WorkDir,
				Context:   rerunCtx,
				OutputTee: output.StdoutWriter(),
			}, req)
			if err != nil {
				return err
			}
			uiServer.SetLintResults(results)
			uiServer.MarkDone()
			return nil
		}
		rerunOpts := prepareRerunOptions(opts, req, fixture, testUIUpdates(uiServer.StreamRerunFrom))
		rerunOpts.FixtureRunID = uiServer.PromptOwner()
		rerunOpts.Context = rerunCtx
		rerunOpts.OutputTee = output.StdoutWriter()
		result, err := testrunner.Run(rerunOpts)
		tests, _ := result.([]parsers.Test)
		uiServer.SetSavedRun(saveFixtureRerun(before.Tests, finishedRun{Opts: rerunOpts, Tests: tests, Started: rerunStarted, Trace: trace, Err: err}))
		return err
	})
}
