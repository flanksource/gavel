package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/github/checks"
	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
)

type testCommandRun struct {
	check       *checks.Run
	opts        testrunner.RunOptions
	started     time.Time
	stop        context.Context
	trace       *runTrace
	offload     *remoteOffload
	resultPipe  *resultPipe
	detach      bool
	succeeded   bool
	performance *fixtures.BenchmarkPerformance
	// events are the fixtures that events start; nil without any.
	events *eventRuns
}

type testCommandResult struct {
	value    any
	err      error
	summary  parsers.TestSummary
	lint     []*linters.LinterResult
	finished time.Time
}

func runTests(opts testrunner.RunOptions, detach bool) (value any, runErr error) {
	if opts.Dev && !opts.UI {
		return nil, fmt.Errorf("--dev serves the --ui dashboard from Vite; it needs --ui")
	}
	if err := checkRunnerFlags(opts.UI, opts.UIListenerFD, opts.ResultFD); err != nil {
		return nil, err
	}
	if err := pushRunDirs(&opts.Dirs, opts.UIListenerFD, opts.ResultFD); err != nil {
		return nil, err
	}
	meter := &aiuse.Meter{}
	results, err := openResultPipe(opts.ResultFD, opts.UsageFD, meter)
	if err != nil {
		return nil, err
	}
	if err := validateUIRTestFlags(opts); err != nil {
		return nil, err
	}
	diagnostics := newRunDiagnosticsReporter(runDiagnosticsOptions{Output: logger.GetOutput()})
	stop, stopSignals := notifyStopSignals(opts.Context)
	defer stopSignals()
	const diagnosticsInterval = 10 * time.Minute
	runStarted := time.Now()
	runCtx, cancelRun := newMonitoredStopContext(stop, monitoredStopOptions{
		Timeout:  opts.Timeout,
		Interval: diagnosticsInterval,
		Report:   diagnostics.Capture,
		Stalled: func(now time.Time) bool {
			return runStalled(stallCheck{Now: now, Started: runStarted, Window: diagnosticsInterval})
		},
	})
	defer cancelRun()
	opts.Context = aiuse.With(runCtx, meter)

	installTimeoutDiagnosticsHook(diagnostics)

	clicky.StartCapturingOutput()
	defer clicky.StopCapturingOutput()
	clicky.ClearGlobalTasks()

	if err := resolveTestRunSelection(&opts); err != nil {
		return nil, err
	}
	run := testCommandRun{opts: opts, started: time.Now().UTC(), stop: stop, resultPipe: results, detach: detach}
	gitInfo := snapshots.GitInfo(opts.WorkDir)
	if err := run.startTrace(diagnostics); err != nil {
		return nil, err
	}
	if run.trace != nil {
		defer func() {
			if err := run.trace.close(opts.Dirs.StateRoot); err != nil {
				logger.Warnf("close run traces: %v", err)
			}
		}()
	}

	recorder := snapshots.NewRecorder(opts.Dirs.StateRoot)
	recorder.Start()
	defer func() { runErr = errors.Join(runErr, recorder.Stop(run.succeeded)) }()
	reporter, err := startRunStatus(opts.Dirs)
	if err != nil {
		return nil, err
	}
	defer func() { runErr = errors.Join(runErr, reporter.Stop()) }()
	// In a GitHub Actions job with GAVEL_CI_SERVER, the same in-flight
	// snapshots, and every diagnostics capture, are uploaded while the run is
	// in progress.
	stream := startCIStream(os.Getenv)
	defer stream.Stop()
	diagnostics.streamTo(stream)

	cfg, err := verify.LoadGavelConfig(opts.WorkDir)
	if err != nil {
		return nil, fmt.Errorf("load .gavel.yaml: %w", err)
	}
	run.opts.Selection = run.opts.ChangeSelection()
	if opts.DryRun {
		err := dryRunTests(run.opts, cfg)
		run.succeeded = err == nil
		return nil, err
	}
	run.check, err = startCommandCheck(opts.Context, opts.WorkDir, opts.Cell, opts.Shard, opts.Baseline, opts.ResultFD)
	if err != nil {
		return nil, err
	}
	defer func() {
		if runErr != nil {
			runErr = errors.Join(runErr, run.check.Finish(stop, nil, runErr))
		}
	}()
	run.offload, err = planTestOffload(run.opts, cfg.Remote)
	if err != nil {
		return nil, err
	}
	run.offload.publishRoutes(reporter)

	tee := recorderTee{Recorder: recorder, Reporter: reporter, Stream: stream, Started: run.started}
	if len(opts.FixtureEvents) > 0 {
		if err := run.openEvents(); err != nil {
			return nil, err
		}
		defer func() { runErr = errors.Join(runErr, run.events.close()) }()
	}
	if opts.UI {
		if err := run.startUI(cancelRun, gitInfo); err != nil {
			return nil, err
		}
		defer func() { runErr = errors.Join(runErr, uiServer.ClosePageRuntime()) }()
		uiServer.CountAIUse(meter)
	}
	run.attachUpdates(tee)
	if len(opts.FixtureEditRoots) > 0 {
		return run.serveFixtureEditor()
	}
	if run.events != nil {
		return run.serveEvents(func() (any, error) { return run.execute(cfg, tee) })
	}
	return run.execute(cfg, tee)
}

func validateUIRTestFlags(opts testrunner.RunOptions) error {
	if opts.UIRTestCoverage && opts.UIRExport == "" {
		return fmt.Errorf("--uir-test-coverage adds per-test coverage to the --uir-export file; it needs --uir-export")
	}
	if opts.UIRSkip {
		framework, parseErr := parsers.ParseFramework(strings.Join(opts.Frameworks, ""))
		if len(opts.Frameworks) != 1 || parseErr != nil || framework != parsers.GoTest {
			return fmt.Errorf("--uir-skip currently requires exactly --framework go")
		}
		if opts.UIRExport == "" {
			return fmt.Errorf("--uir-skip requires --uir-export so the partial or full run can be imported")
		}
		if opts.DryRun {
			return fmt.Errorf("--uir-skip cannot be combined with --dry-run because skipping requires an imported execution result")
		}
		if len(opts.StartingPaths) > 0 || len(opts.Ignore) > 0 || opts.Cache || opts.Changed || opts.Since != "" || len(opts.ChangedFiles) > 0 || opts.Failed != "" || opts.PR != "" || opts.Bench != "" || len(opts.ExtraArgs) > 0 || len(opts.PassThroughArgs) > 0 {
			return fmt.Errorf("--uir-skip cannot be combined with other test selectors, paths, ignore rules, benchmarks or extra arguments")
		}
	}
	return nil
}

func resolveTestRunSelection(opts *testrunner.RunOptions) error {
	if opts.Dirs.StateRoot == "" {
		return errors.New("runTests: the run's workspace directories were not resolved")
	}
	if opts.Failed == failedAutoSentinel {
		resolved, err := snapshots.ResolveLast(opts.Dirs.StateRoot)
		if err != nil {
			return fmt.Errorf("--failed: %w", err)
		}
		opts.Failed = resolved
	}
	if opts.PR != "" {
		resolved, err := resolvePRFailed(opts.PR, opts.Dirs, opts.Failed, opts.Baseline, prNarrowTests)
		if err != nil {
			return err
		}
		opts.Failed = resolved
		opts.PR = ""
	}
	return nil
}

func (r *testCommandRun) startTrace(diagnostics *runDiagnosticsReporter) error {
	if !wantsRunTrace(r.opts) || r.opts.DryRun {
		return nil
	}
	traceOpts := runTraceOptions{Context: r.opts.Context, StateRoot: r.opts.Dirs.StateRoot, UI: r.opts.UI, Diagnostics: r.opts.Diagnostics, ProcessFacets: r.opts.ProcessFacets}
	trace, err := startRunTrace(traceOpts, r.started)
	if err != nil {
		return err
	}
	r.trace = trace
	r.opts.TraceHost = trace.host
	if trace.process != nil {
		r.opts.ProcessTrace, r.opts.SigquitDumper = trace.process, trace.sigquit
		diagnostics.recordOn(trace.process)
	}
	return nil
}

func dryRunTests(opts testrunner.RunOptions, gavelCfg verify.GavelConfig) error {
	if !opts.SkipHooks {
		printDryRunHooks(opts.WorkDir, gavelCfg.Pre, "pre-hook")
	}
	var offload *remoteOffload
	if gavelCfg.Remote.Router != nil {
		var err error
		if offload, err = planTestOffload(opts, gavelCfg.Remote); err != nil {
			return err
		}
		defer offload.close()
		opts.Dispatcher = offload.preview(opts.Context)
	}
	if _, err := testrunner.Run(opts); err != nil {
		return err
	}
	if opts.Lint {
		for _, workDir := range lintWorkDirs(opts.WorkDir, opts.StartingPaths) {
			if err := lint.DryRun(LintOptions{WorkDir: workDir, Selection: opts.Selection, Tags: opts.Tags, Runtime: opts.Runtime, ConfigDir: opts.WorkDir, Timeout: configuredLintTimeout(opts),
				Context: opts.Context, Dirs: opts.Dirs, Dispatcher: offload.dispatcher()}); err != nil {
				return err
			}
		}
	}
	if !opts.SkipHooks {
		printDryRunHooks(opts.WorkDir, gavelCfg.Post, "post-hook")
	}
	return nil
}

func (r *testCommandRun) attachUpdates(tee recorderTee) {
	if r.opts.UI {
		uiUpdates := make(chan []parsers.Test, 16)
		uiServer.StreamFrom(uiUpdates)
		tee.Options, tee.Downstream = r.opts, uiUpdates
		r.opts.Updates = attachRecorderTee(tee)
		// A UI rerun uses its own stream and leaves the initial run's summary and performance alone.
		setTestUIRerun(r.opts, r.trace, r.events)
	}
	if fixtureBenchmarkMode(r.opts) != "" {
		upstream := r.opts.FixtureBenchmarkResult
		r.opts.FixtureBenchmarkResult = func(report *fixtures.BenchmarkReport) {
			if upstream != nil {
				upstream(report)
			}
			if report != nil {
				r.performance = fixtures.BenchmarkPerformanceFromReport(report, report.Path)
			}
		}
	}
	if r.opts.Updates == nil {
		tee.Options = r.opts
		r.opts.Updates = attachRecorderTee(tee)
	}
}

func (r *testCommandRun) execute(gavelCfg verify.GavelConfig, tee recorderTee) (any, error) {
	opts, offload := r.opts, r.offload
	if opts.Prepare {
		opts.Preparation = preparationSession()
	}

	if !opts.SkipHooks && len(gavelCfg.Pre) > 0 {
		if err := runPushHooksReportingUI(opts.WorkDir, gavelCfg.Pre, "pre"); err != nil {
			if opts.UI {
				// Flush final hook state to the UI before bailing.
				publishHookSnapshotToUI()
			}
			return nil, err
		}
	}

	if err := offload.start(opts.Context, uiServer); err != nil {
		return nil, err
	}
	defer offload.close()
	opts.Updates = offload.relay(opts.Updates)
	r.opts.Updates = opts.Updates

	var result testCommandResult
	// Keep the unfiltered summary and export outputs local to the initial execution.
	opts.SummaryOut = &result.summary
	runOpts := opts
	export := testUIRExport{started: r.started}
	if err := export.prepare(&runOpts); err != nil {
		return nil, err
	}
	defer export.close()
	waitForLint := startTestRunLint(opts, offload)

	result.value, result.err = offload.runLocalTests(runOpts)
	result.finished = time.Now().UTC()
	export.verify(runOpts, opts, &result, func(rerunOpts testrunner.RunOptions) chan<- []parsers.Test {
		tee.Options = rerunOpts
		if opts.UI {
			uiServer.BeginRun("rerun")
			uiServer.CountAIUse(aiuse.From(opts.Context))
			tee.Downstream, _ = testUIRerunUpdates()
		}
		return attachRecorderTee(tee)
	})

	// Post-hooks run after tests, regardless of pass/fail. A failing post
	// hook does NOT mask the main exit code — it's logged as a warning.
	if !opts.SkipHooks && len(gavelCfg.Post) > 0 {
		if postErr := runPushHooksReportingUI(opts.WorkDir, gavelCfg.Post, "post"); postErr != nil {
			logger.Warnf("%v", postErr)
		}
	}
	var lintErr error
	result.lint, lintErr = waitForLint()
	result.err = errors.Join(result.err, offload.mergeFinal(offloadMerge{Result: &result.value, Summary: &result.summary, Lint: &result.lint, AllowEmpty: opts.Selection.Active()}))
	if uiServer != nil && opts.Lint {
		uiServer.SetLintResults(result.lint)
	}

	if exportErr := export.writeUnplanned(runOpts, result.finished); exportErr != nil {
		if result.err == nil {
			return nil, fmt.Errorf("--uir-export: %w", exportErr)
		}
		logger.Warnf("--uir-export: %v", exportErr)
	}
	if lintErr != nil {
		result.err = errors.Join(result.err, fmt.Errorf("lint: %w", lintErr))
	}
	result.err = runTimeoutError(opts.Context, runLimit{Timeout: opts.Timeout, Waited: offload.waitedFor()}, result.err)
	return r.finish(result)
}

func startTestRunLint(opts testrunner.RunOptions, offload *remoteOffload) func() ([]*linters.LinterResult, error) {
	var lintResults []*linters.LinterResult
	var lintErr error
	var wg sync.WaitGroup
	if opts.Lint && !offload.skipsLocalLint() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			workDir := opts.WorkDir
			if workDir == "" {
				workDir, _ = os.Getwd()
			}
			for _, dir := range lintWorkDirs(workDir, opts.StartingPaths) {
				lintOpts := testLintOptions(opts, dir)
				lintOpts.RemoteLinters, lintOpts.Dispatcher = offload.remoteLinters(), offload.dispatcher()
				results, err := lint.Execute(lintOpts)
				lintResults = append(lintResults, results...)
				if err != nil {
					lintErr = err
					break
				}
			}
			if uiServer != nil {
				uiServer.SetLintResults(lintResults)
			}
		}()
	}
	return func() ([]*linters.LinterResult, error) {
		wg.Wait()
		return lintResults, lintErr
	}
}
