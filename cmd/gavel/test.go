package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/baseline"
	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/kinds/all"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/testrunner/ui/queryapp"
	"github.com/flanksource/gavel/testrunner/uirexport"
	"github.com/flanksource/gavel/testrunner/uirplan"
	"github.com/flanksource/gavel/verify"
	"github.com/spf13/cobra"
)

var (
	uiServer   *testui.Server
	uiListener net.Listener

	// hookTestsMu protects hookTests, which is the slice of pseudo-tests
	// rendered from pre/post hook state. The stream-forward goroutine
	// prepends it to every testrunner update so hooks stay visible once
	// real tests start streaming.
	hookTestsMu sync.Mutex
	hookTests   []parsers.Test
)

func runTests(opts testrunner.RunOptions, detach bool) (value any, runErr error) {
	if opts.Dev && !opts.UI {
		return nil, fmt.Errorf("--dev serves the --ui dashboard from Vite; it needs --ui")
	}
	if opts.UIRTestCoverage && opts.UIRExport == "" {
		return nil, fmt.Errorf("--uir-test-coverage adds per-test coverage to the --uir-export file; it needs --uir-export")
	}
	if opts.UIRSkip {
		framework, parseErr := parsers.ParseFramework(strings.Join(opts.Frameworks, ""))
		if len(opts.Frameworks) != 1 || parseErr != nil || framework != parsers.GoTest {
			return nil, fmt.Errorf("--uir-skip currently requires exactly --framework go")
		}
		if opts.UIRExport == "" {
			return nil, fmt.Errorf("--uir-skip requires --uir-export so the partial or full run can be imported")
		}
		if opts.DryRun {
			return nil, fmt.Errorf("--uir-skip cannot be combined with --dry-run because skipping requires an imported execution result")
		}
		if len(opts.StartingPaths) > 0 || len(opts.Ignore) > 0 || opts.Cache || opts.Changed || opts.Since != "" || len(opts.ChangedFiles) > 0 || opts.Failed != "" || opts.PR != "" || opts.Bench != "" || len(opts.ExtraArgs) > 0 || len(opts.PassThroughArgs) > 0 {
			return nil, fmt.Errorf("--uir-skip cannot be combined with other test selectors, paths, ignore rules, benchmarks or extra arguments")
		}
	}
	diagnostics := newRunDiagnosticsReporter(runDiagnosticsOptions{Output: logger.GetOutput()})
	runCtx, cancelRun := newMonitoredStopContext(opts.Context, monitoredStopOptions{
		Timeout:  opts.Timeout,
		Interval: 10 * time.Minute,
		Report:   diagnostics.Capture,
	})
	defer cancelRun()
	opts.Context = runCtx

	installTimeoutDiagnosticsHook(diagnostics)

	// Route bare fmt.Print / os.Stderr writes through an in-memory buffer
	// while the task renderer is live, then flush everything in order at
	// the end of the command. Keeps the task progress display clean while
	// still surfacing every byte the run produced. Defer-driven so even
	// panics / early returns release the capture before Go's panic
	// printer tries to write to the now-redirected os.Stderr.
	clicky.StartCapturingOutput()
	defer clicky.StopCapturingOutput()

	clicky.ClearGlobalTasks()

	if opts.Dirs.StateRoot == "" {
		return nil, errors.New("runTests: the run's workspace directories were not resolved")
	}
	if opts.Failed == failedAutoSentinel {
		resolved, err := snapshots.ResolveLast(opts.Dirs.StateRoot)
		if err != nil {
			return nil, fmt.Errorf("--failed: %w", err)
		}
		opts.Failed = resolved
	}
	if opts.PR != "" {
		resolved, err := resolvePRFailed(opts.PR, opts.Dirs, opts.Failed, opts.Baseline, prNarrowTests)
		if err != nil {
			return nil, err
		}
		opts.Failed = resolved
		opts.PR = ""
	}
	runStarted := time.Now().UTC()
	gitInfo := snapshots.GitInfo(opts.WorkDir)

	var trace *runTrace
	if wantsRunTrace(opts) && !opts.DryRun {
		var err error
		if trace, err = startRunTrace(opts, runStarted); err != nil {
			return nil, err
		}
		opts.TraceHost = trace.host
		if trace.process != nil {
			opts.ProcessTrace, opts.SigquitDumper = trace.process, trace.sigquit
			diagnostics.recordOn(trace.process)
		}
		defer func() {
			if err := trace.close(opts.Dirs.StateRoot); err != nil {
				logger.Warnf("close run traces: %v", err)
			}
		}()
	}

	// Periodic snapshots: every 3s the recorder writes the in-flight tree to
	// .gavel/running.json. Removed on clean termination, retained on
	// interrupt / timeout / non-zero exit so callers can inspect what was
	// in-flight when the run died. Per-run timestamped snapshots are written
	// at end-of-run alongside the existing sha-keyed snapshot.
	recorder := snapshots.NewRecorder(opts.Dirs.StateRoot)
	recorder.Start()
	runSucceeded := false
	defer func() {
		runErr = errors.Join(runErr, recorder.Stop(runSucceeded))
	}()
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

	// Load .gavel.yaml once at the top — previously the lint path loaded it
	// lazily, but the push-hook support needs Pre/Post from the same config
	// before tests run.
	gavelCfg, cfgErr := verify.LoadGavelConfig(opts.WorkDir)
	if cfgErr != nil {
		return nil, fmt.Errorf("load .gavel.yaml: %w", cfgErr)
	}

	// Dry-run: print hooks and delegate to testrunner (which has its own
	// dry-run early-return), then exit without starting the UI, lint, or
	// push-hook execution.
	opts.Selection = opts.ChangeSelection()
	if opts.DryRun {
		if !opts.SkipHooks {
			printDryRunHooks(opts.WorkDir, gavelCfg.Pre, "pre-hook")
		}
		if _, err := testrunner.Run(opts); err != nil {
			return nil, err
		}
		if opts.Lint {
			for _, workDir := range lintWorkDirs(opts.WorkDir, opts.StartingPaths) {
				if err := lint.DryRun(LintOptions{WorkDir: workDir, Selection: opts.Selection, Tags: opts.Tags, Runtime: opts.Runtime, ConfigDir: opts.WorkDir, Timeout: configuredLintTimeout(opts)}); err != nil {
					return nil, err
				}
			}
		}
		if !opts.SkipHooks {
			printDryRunHooks(opts.WorkDir, gavelCfg.Post, "post-hook")
		}
		runSucceeded = true
		return nil, nil
	}

	// Start the UI BEFORE running pre-hooks so their status/output renders
	// live instead of streaming past a pusher who only sees the UI URL at
	// the end. The stream adapter (below) forwards testrunner updates to
	// the UI while keeping hook pseudo-tests pinned at the top.
	var (
		attachUIUpdates          func() chan []parsers.Test
		attachSafetyRerunUpdates func(testrunner.RunOptions) chan<- []parsers.Test
	)
	if opts.UI {
		var err error
		if uiServer, uiListener, err = startTestUI(testUIOptions{Addr: opts.Addr, Dev: opts.Dev}); err != nil {
			return nil, err
		}
		uiServer.SetVersion(version)
		uiServer.SetRunArgs(snapshotArgs(opts))
		if opts.FixtureCommand == nil {
			opts.FixtureCommand = &fixtures.RerunBase{Cwd: opts.Dirs.Invocation, Argv: []string{os.Args[0], "fixtures", "--ui=true", "--cwd=" + opts.WorkDir}}
		}
		uiServer.SetRerunBase(opts.FixtureCommand)
		uiServer.SetGitInfo(gitInfo)
		if err := trace.serveOn(uiServer); err != nil {
			return nil, err
		}
		uiServer.SetStopFunc(standaloneUIStop(cancelRun))
		uiServer.SetRunProcess(os.Getpid(), strings.Join(os.Args, " "))
		if len(opts.Frameworks) > 0 {
			uiServer.SetRunFrameworks(opts.Frameworks)
		}
		attachUIUpdates = func() chan []parsers.Test {
			testrunnerUpdates := make(chan []parsers.Test, 16)
			uiUpdates := make(chan []parsers.Test, 16)
			uiServer.StreamFrom(uiUpdates)
			go func() {
				for batch := range testrunnerUpdates {
					uiUpdates <- mergeHooksWithTests(batch)
				}
				close(uiUpdates)
			}()
			return testrunnerUpdates
		}
		attachUIRerunUpdates := func() chan []parsers.Test {
			testrunnerUpdates := make(chan []parsers.Test, 16)
			uiUpdates := make(chan []parsers.Test, 16)
			uiServer.StreamRerunFrom(uiUpdates)
			go func() {
				for batch := range testrunnerUpdates {
					uiUpdates <- mergeHooksWithTests(batch)
				}
				close(uiUpdates)
			}()
			return testrunnerUpdates
		}
		attachSafetyRerunUpdates = func(rerunOpts testrunner.RunOptions) chan<- []parsers.Test {
			uiServer.BeginRun("rerun")
			return attachRecorderTee(recorderTee{Recorder: recorder, Reporter: reporter, Stream: stream, Options: rerunOpts, Started: runStarted, Downstream: attachUIRerunUpdates()})
		}
		uiServer.BeginRun("initial")
		opts.FixturePrompter, opts.FixtureRunID = uiServer.Prompter(), uiServer.PromptOwner()
		uiServer.SetConnectionCatalog(opts.WorkDir)
		pageRuntime, err := pageRuntimeOptions(opts.WorkDir)
		if err != nil {
			return nil, err
		}
		uiServer.SetPageRuntime(pageRuntime)
		defer func() { runErr = errors.Join(runErr, uiServer.ClosePageRuntime()) }()
		if mode := fixtureBenchmarkMode(opts); mode != "" {
			uiServer.SetFixtureBenchmarkMode(mode)
			opts.FixtureBenchmarkProgress = uiServer.SetFixtureBenchmarkProgress
			opts.FixtureBenchmarkResult = func(report *fixtures.BenchmarkReport) {
				if report != nil {
					uiServer.SetFixtureBenchmarkReport(report, report.Path)
				}
			}
		}
		opts.Updates = attachRecorderTee(recorderTee{Recorder: recorder, Reporter: reporter, Stream: stream, Options: opts, Started: runStarted, Downstream: attachUIUpdates()})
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
			rerunOpts := prepareRerunOptions(opts, req, fixture, attachUIRerunUpdates())
			rerunOpts.FixtureRunID = uiServer.PromptOwner()
			rerunOpts.Context = rerunCtx
			rerunOpts.OutputTee = output.StdoutWriter()
			result, err := testrunner.Run(rerunOpts)
			tests, _ := result.([]parsers.Test)
			uiServer.SetSavedRun(saveFixtureRerun(before.Tests, finishedRun{Opts: rerunOpts, Tests: tests, Started: rerunStarted, Trace: trace, Err: err}))
			return err
		})
	}
	var fixturePerformance *fixtures.BenchmarkPerformance
	if fixtureBenchmarkMode(opts) != "" {
		upstream := opts.FixtureBenchmarkResult
		opts.FixtureBenchmarkResult = func(report *fixtures.BenchmarkReport) {
			if upstream != nil {
				upstream(report)
			}
			if report != nil {
				fixturePerformance = fixtures.BenchmarkPerformanceFromReport(report, report.Path)
			}
		}
	}

	// In non-UI mode the recorder still needs a feed of test updates; attach
	// a tee with no downstream so each batch reaches the recorder.
	if opts.Updates == nil {
		opts.Updates = attachRecorderTee(recorderTee{Recorder: recorder, Reporter: reporter, Stream: stream, Options: opts, Started: runStarted})
	}
	freshSafetyRerunUpdates := func(rerunOpts testrunner.RunOptions) chan<- []parsers.Test {
		if attachSafetyRerunUpdates != nil {
			return attachSafetyRerunUpdates(rerunOpts)
		}
		return attachRecorderTee(recorderTee{Recorder: recorder, Reporter: reporter, Stream: stream, Options: rerunOpts, Started: runStarted})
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

	// When --lint is set, run linters in parallel with tests
	var lintResults []*linters.LinterResult
	var lintErr error
	var wg sync.WaitGroup
	if opts.Lint {
		wg.Add(1)
		go func() {
			defer wg.Done()
			workDir := opts.WorkDir
			if workDir == "" {
				workDir, _ = os.Getwd()
			}
			lintTimeout := opts.LintTimeout
			lintTimeoutValue := ""
			if lintTimeout > 0 {
				lintTimeoutValue = lintTimeout.String()
			}
			for _, dir := range lintWorkDirs(workDir, opts.StartingPaths) {
				results, err := lint.Execute(LintOptions{
					WorkDir: dir, Selection: opts.Selection, Tags: opts.Tags,
					Timeout: lintTimeoutValue, Runtime: opts.Runtime, ConfigDir: opts.WorkDir,
					Context: opts.Context,
				})
				if err != nil {
					lintErr = err
					break
				}
				lintResults = append(lintResults, results...)
			}
			if uiServer != nil {
				uiServer.SetLintResults(lintResults)
			}
		}()
	}

	// fullSummary receives the unfiltered aggregate from the runner. The
	// returned `tests` slice is filtered down to failures-only for display,
	// so we can't derive real pass/skip counts from it.
	var fullSummary parsers.TestSummary
	opts.SummaryOut = &fullSummary

	// The export's coverage and flat results go only to this run, not to UI reruns.
	runOpts := opts
	var uirTests []parsers.Test
	var uirInputs string
	var uirProvenance uirexport.Provenance
	var uirEnvironment map[string]string
	var uirInventory uirplan.InventoryResult
	var uirPlan uirplan.Response
	var uirPlanValid bool
	var uirExportReady = opts.UIRExport != ""
	if opts.UIRExport != "" {
		// Record the code and digest the inputs before the tests run, so files they write do not change them.
		var err error
		if uirProvenance, err = uirexport.CaptureProvenance(opts.WorkDir, opts.UIRExport); err != nil {
			if !opts.UIRSkip {
				return nil, fmt.Errorf("--uir-export: %w", err)
			}
			logger.Warnf("--uir-skip identity capture failed open; running the ordinary full test command without export: %v", err)
			uirExportReady = false
			runOpts.UIRRunAll = true
		}
		if uirExportReady {
			if uirInputs, err = uirexport.InputsDigest(opts.WorkDir, opts.Tags, opts.UIRExport); err != nil {
				if !opts.UIRSkip {
					return nil, fmt.Errorf("--uir-export: %w", err)
				}
				logger.Warnf("--uir-skip input inventory failed open; running the ordinary full test command without export: %v", err)
				uirExportReady = false
				runOpts.UIRRunAll = true
			}
		}
		if opts.UIRSkip && uirExportReady {
			planErr := error(nil)
			if uirEnvironment, planErr = uirexport.Environment(opts.WorkDir, "-tags="+strings.Join(opts.Tags, ",")); planErr == nil {
				uirEnvironment["gavel.timeout"] = opts.Timeout.String()
				uirEnvironment["gavel.test_timeout"] = opts.TestTimeout.String()
				uirInventory, planErr = uirplan.Inventory(opts.WorkDir, opts.Tags)
			}
			uirInputs = uirplan.InputsDigest(uirInputs, opts.UIRInputContext)
			if planErr == nil {
				request := uirplan.Request{Version: uirplan.ContractVersion, Environment: uirEnvironment, InputsDigest: uirInputs,
					InputContext: opts.UIRInputContext, Inventory: uirInventory.Tests}
				uirplan.Provenance(&request, uirProvenance)
				uirPlan, planErr = uirplan.Execute(opts.Context, opts.UIRBinary, opts.WorkDir, request)
			}
			current, captureErr := uirexport.CaptureProvenance(opts.WorkDir, opts.UIRExport)
			filesDigest, digestErr := uirexport.InputsDigest(opts.WorkDir, opts.Tags, opts.UIRExport)
			if planErr == nil && (captureErr != nil || digestErr != nil || current != uirProvenance || uirplan.InputsDigest(filesDigest, opts.UIRInputContext) != uirInputs) {
				planErr = errors.Join(captureErr, digestErr, fmt.Errorf("indexed inputs changed between planning and execution"))
			}
			if planErr != nil {
				logger.Warnf("--uir-skip planning failed open; running the ordinary full test command: %v", planErr)
				runOpts.UIRRunAll = true
				if captureErr == nil && digestErr == nil {
					uirProvenance = current
					uirInputs = uirplan.InputsDigest(filesDigest, opts.UIRInputContext)
				}
			} else {
				uirPlanValid = true
				if len(uirPlan.Skippable) > 0 {
					runOpts.UIRSkippable = map[string][]string{}
					for _, target := range uirInventory.Targets {
						runOpts.UIRSkippable[target] = nil
					}
					skippable := map[string]bool{}
					for _, id := range uirPlan.Skippable {
						skippable[id] = true
					}
					for _, test := range uirInventory.Tests {
						if skippable[test.ID] {
							runOpts.UIRSkippable[test.Target] = append(runOpts.UIRSkippable[test.Target], test.Name)
						}
					}
					runOpts.UIRAllowEmpty = true
				} else {
					runOpts.UIRRunAll = true
				}
				logger.Infof("UIR plan %s: %d of %d ordinary Go tests skippable", uirPlan.Mode, len(uirPlan.Skippable), len(uirInventory.Tests))
			}
		}
		coverDir, err := os.MkdirTemp("", "gavel-uir-cover-")
		if err != nil {
			return nil, err
		}
		defer func() {
			if err := safefs.SafeRemove(coverDir, safefs.RemoveContext{AllowedRoot: os.TempDir()}); err != nil {
				logger.Warnf("remove %s: %v", coverDir, err)
			}
		}()
		runOpts.CoverDir, runOpts.ResultsOut = coverDir, &uirTests
	}
	result, err := testrunner.Run(runOpts)
	testsFinished := time.Now().UTC()
	if opts.UIRSkip && uirPlanValid && uirExportReady {
		current, identityErr := uirexport.CaptureProvenance(opts.WorkDir, opts.UIRExport)
		filesDigest, inputsErr := uirexport.InputsDigest(opts.WorkDir, opts.Tags, opts.UIRExport)
		verified := identityErr == nil && inputsErr == nil && current == uirProvenance && uirplan.InputsDigest(filesDigest, opts.UIRInputContext) == uirInputs
		if !verified {
			verificationErr := errors.Join(identityErr, inputsErr, fmt.Errorf("indexed or declared file inputs changed during execution"))
			logger.Warnf("--uir-skip evidence invalidated; no affected-test baseline was imported: %v", verificationErr)
			uirExportReady = false
			if len(uirPlan.Skippable) > 0 && err == nil && fullSummary.Failed == 0 {
				logger.Warnf("--uir-skip rerunning the ordinary full test command because the successful partial result is no longer safe to accept")
				fullSummary = parsers.TestSummary{}
				uirTests = nil
				fallbackOpts := opts
				fallbackOpts.UIRRunAll = true
				fallbackOpts.UIRSkippable = nil
				fallbackOpts.UIRAllowEmpty = false
				fallbackOpts.CoverDir = ""
				fallbackOpts.ResultsOut = nil
				fallbackOpts.SummaryOut = &fullSummary
				fallbackOpts.Updates = freshSafetyRerunUpdates(fallbackOpts)
				result, err = testrunner.Run(fallbackOpts)
				testsFinished = time.Now().UTC()
			}
		} else {
			selection := "full"
			if len(uirPlan.Skippable) > 0 {
				selection = "partial"
			}
			metadata := uirRunMetadata{Environment: uirEnvironment, SelectionMode: selection, InventoryDigest: uirPlan.InventoryDigest,
				Complete:         completedUIRSelection(opts.WorkDir, uirInventory.Tests, uirPlan.Skippable, uirTests),
				IdentityVerified: true, PlanID: uirPlan.PlanID}
			metadata.Inventory = uirInventory.Tests
			if exportErr := writeUIRExport(runOpts, uirTests, uirInputs, uirProvenance, runStarted, testsFinished, metadata); exportErr != nil {
				logger.Warnf("--uir-skip could not write verified execution evidence; test status is unchanged and no baseline was imported: %v", exportErr)
			} else if importErr := importUIRRun(opts.Context, opts.UIRBinary, opts.WorkDir, opts.UIRExport); importErr != nil {
				logger.Warnf("--uir-skip could not import verified execution evidence; test status is unchanged and no baseline was imported: %v", importErr)
			}
		}
	}
	// Post-hooks run after tests, regardless of pass/fail. A failing post
	// hook does NOT mask the main exit code — it's logged as a warning.
	if !opts.SkipHooks && len(gavelCfg.Post) > 0 {
		if postErr := runPushHooksReportingUI(opts.WorkDir, gavelCfg.Post, "post"); postErr != nil {
			logger.Warnf("%v", postErr)
		}
	}

	// Wait for lint to finish
	wg.Wait()

	if opts.UIRExport != "" && !uirExportReady {
		logger.Warnf("--uir-export: safe input identity was unavailable; %s not written", opts.UIRExport)
	} else if opts.UIRExport != "" && (!opts.UIRSkip || !uirPlanValid) && len(uirTests) == 0 {
		logger.Warnf("--uir-export: no tests ran; %s not written", opts.UIRExport)
	} else if opts.UIRExport != "" && (!opts.UIRSkip || !uirPlanValid) {
		if exportErr := writeUIRExport(runOpts, uirTests, uirInputs, uirProvenance, runStarted, testsFinished, uirRunMetadata{}); exportErr != nil {
			if err == nil {
				return nil, fmt.Errorf("--uir-export: %w", exportErr)
			}
			logger.Warnf("--uir-export: %v", exportErr)
		}
	}
	if lintErr != nil {
		err = errors.Join(err, fmt.Errorf("lint: %w", lintErr))
	}

	// Apply baseline filtering to lint results when --baseline is set.
	if opts.Baseline != "" && len(lintResults) > 0 {
		baselineSnap, baselineErr := baseline.LoadSnapshot(opts.Baseline)
		if baselineErr != nil {
			return nil, fmt.Errorf("--baseline: %w", baselineErr)
		}
		baseline.FilterNewViolations(lintResults, baseline.ExtractViolationKeys(baselineSnap.Lint))
	}

	if linters.HasFailures(lintResults) {
		exitCode = 1
	}

	if err != nil {
		// Even on a runner-level failure (subprocess non-zero, timeout, …)
		// we want the details + summary visible so the user sees what did
		// complete. SummaryOut is populated by the runner before it returns
		// the error. Drain the clicky task pane first so its final ✓/✗/⚠
		// lines land before our details block and summary. When result
		// contains the partial tree we also dump failure / timeout / skip
		// sections; otherwise just the summary.
		clicky.StopCapturingOutput()
		clicky.WaitForGlobalCompletion()
		tests, _ := result.([]parsers.Test)
		if tests != nil {
			printTestRunResults(tests, opts, fullSummary, lintResults)
		} else if isPrettyFormat() {
			printTestRunSummary(fullSummary, lintResults)
		}
		// Serialized formats get the partial tree plus the failure reason as
		// a crash envelope, so `--format json=FILE` always produces a file.
		// Persisted on every runner failure so `gavel ui serve` still lists
		// the tests that completed and why the run failed.
		failedSnapshot := saveFinishedRun(finishedRun{
			Opts: opts, Tests: tests, Lint: lintResults, Started: runStarted, Trace: trace, Performance: fixturePerformance, Err: err,
		})
		if uiServer != nil {
			uiServer.SetSavedRun(failedSnapshot.Metadata.SavedRun, failedSnapshot.Metadata.SavedRunPath)
		}
		holdFailedRunUI(uiServer, err, func() {
			if detach {
				if handoffErr := handoffDetachedUI(uiListener, failedSnapshot, detachedUIOptions{AutoStop: opts.AutoStop, IdleTimeout: opts.IdleTimeout, Dev: opts.Dev}); handoffErr != nil {
					logger.Warnf("Detached UI handoff failed: %v", handoffErr)
				}
				return
			}
			waitForStopSignal()
		})
		failure := testRunFailureValue(opts, tests, lintResults, runStarted, err)
		if envelope, ok := failure.(testRunFailure); ok {
			envelope.Performance = fixturePerformance
			failure = envelope
		}
		return nil, failure
	}
	if tests, ok := result.([]parsers.Test); ok {
		if opts.Baseline != "" {
			baselineSnap, baselineErr := baseline.LoadSnapshot(opts.Baseline)
			if baselineErr != nil {
				return nil, fmt.Errorf("--baseline: %w", baselineErr)
			}
			tests = baseline.FilterNewTestFailures(tests, baseline.ExtractFailedTestKeys(baselineSnap.Tests))
		}
		summary := parsers.Tests(tests).Sum()
		if summary.Failed > 0 {
			exitCode = 1
		}
		if uiServer != nil {
			if detach {
				snapshot := buildTestSnapshot(opts, tests, lintResults, runStarted, time.Now().UTC(), trace)
				snapshot.Performance = fixturePerformance
				persistRunSnapshot(opts.Dirs.StateRoot, &snapshot, runStarted)
				runSucceeded = true
				clicky.CancelAllGlobalTasks()
				// WaitForGlobalCompletion (not -Silent) so the final task
				// pane prints before our details + summary below.
				clicky.WaitForGlobalCompletion()
				if err := handoffDetachedUI(uiListener, snapshot, detachedUIOptions{AutoStop: opts.AutoStop, IdleTimeout: opts.IdleTimeout, Dev: opts.Dev}); err != nil {
					logger.Warnf("Detached UI handoff failed: %v", err)
				}
				clicky.StopCapturingOutput()
				printTestRunResults(tests, opts, fullSummary, lintResults)
				return nil, nil
			}
			// Release the stdout/stderr capture before we block on SIGINT:
			// failure details + any further logger output should print to
			// the real terminal immediately, not sit buffered until the
			// user Ctrl+Cs out of the UI minutes later. The deferred
			// StopCapturingOutput at the top is still safe because the
			// underlying Stop is a no-op when capture wasn't started.
			clicky.StopCapturingOutput()
			// Before blocking on SIGINT, mirror the non-UI CLI contract by
			// printing failure details to the terminal. The UI keeps the full
			// stdout/stderr for live inspection; the terminal render is
			// gated by --show-stdout / --show-stderr so CI logs don't get
			// flooded unless the user opts in.
			printTestRunResults(tests, opts, fullSummary, lintResults)
			snapshot := buildTestSnapshot(opts, tests, lintResults, runStarted, time.Now().UTC(), trace)
			snapshot.Performance = fixturePerformance
			persistRunSnapshot(opts.Dirs.StateRoot, &snapshot, runStarted)
			uiServer.SetSavedRun(snapshot.Metadata.SavedRun, snapshot.Metadata.SavedRunPath)
			runSucceeded = true
			waitForStopSignal()
			return nil, nil
		}
		snapshot := buildTestSnapshot(opts, tests, lintResults, runStarted, time.Now().UTC(), trace)
		snapshot.Performance = fixturePerformance
		persistRunSnapshot(opts.Dirs.StateRoot, &snapshot, runStarted)
		runSucceeded = true
		// Release the stdout/stderr capture started at the top of runTests
		// before printing so the details + summary show up on the terminal
		// instead of sitting in clicky's capture buffer until after we
		// return. The deferred StopCapturingOutput is still safe because
		// the underlying Stop is a no-op when capture was already released.
		// Drain the clicky task pane first so its final ✓/✗/⚠ lines land
		// above the details block — the user wants task state before test
		// details + summary, not after.
		clicky.StopCapturingOutput()
		clicky.WaitForGlobalCompletion()
		printTestRunResults(tests, opts, fullSummary, lintResults)
		// For pretty (terminal) output, return nil so clicky doesn't also
		// render Snapshot.Pretty() — a one-line duplicate of the summary
		// already printed above. For a serialized format (--format json=...,
		// yaml, etc.) return the snapshot so clicky writes the real
		// {"tests":..,"lint":..} document instead of a bare `null`.
		return testRunReturnValue(snapshot), nil
	}
	return result, nil
}

// holdFailedRunUI keeps a failed run's --ui dashboard up, like a passing
// run's: it publishes the run error, marks the run done and holds (serves
// until stopped, or detaches) so the run can be inspected and rerun. Without
// a UI it returns at once; the run's non-zero exit is the caller's.
func holdFailedRunUI(server *testui.Server, runErr error, hold func()) {
	if server == nil {
		return
	}
	server.SetRunError(runErr)
	server.MarkDone()
	hold()
}

// waitForStopSignal blocks until SIGINT or SIGTERM.
func waitForStopSignal() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}

// writeUIRExport writes the run's flat results, with the coverage its go test batches profiled into
// opts.CoverDir, as the `uir tests import` file --uir-export names.
type uirRunMetadata struct {
	Environment      map[string]string
	SelectionMode    string
	InventoryDigest  string
	Complete         bool
	IdentityVerified bool
	PlanID           string
	Inventory        []uirplan.Test
}

func completedUIRSelection(root string, inventory []uirplan.Test, skippable []string, results []parsers.Test) bool {
	skipped := map[string]bool{}
	for _, id := range skippable {
		skipped[id] = true
	}
	terminal := map[string]bool{}
	for _, result := range results {
		rootResult := result.WorkDir == "" || filepath.Clean(result.WorkDir) == filepath.Clean(root)
		if rootResult && (result.Failed || result.Aborted) {
			return false
		}
		if rootResult && (result.Passed || result.Skipped) && !result.Failed && !result.Aborted && !strings.Contains(result.Name, "/") {
			terminal[result.Package+"\x00"+result.Name] = true
		}
	}
	for _, test := range inventory {
		if !skipped[test.ID] && !terminal[test.Package+"\x00"+test.Name] {
			return false
		}
	}
	return true
}

func writeUIRExport(opts testrunner.RunOptions, tests []parsers.Test, inputsDigest string, provenance uirexport.Provenance, started, finished time.Time, metadata uirRunMetadata) error {
	profiles, err := filepath.Glob(filepath.Join(opts.CoverDir, "batch-*.out"))
	if err != nil {
		return err
	}
	options := uirexport.Options{
		WorkDir: opts.WorkDir, InputsDigest: inputsDigest, Provenance: provenance,
		StartedAt: started, FinishedAt: finished, CoverProfiles: profiles, CoverDir: opts.CoverDir,
		Environment: metadata.Environment, SelectionMode: metadata.SelectionMode, InventoryDigest: metadata.InventoryDigest,
		Complete: metadata.Complete, IdentityVerified: metadata.IdentityVerified, PlanID: metadata.PlanID,
	}
	if metadata.SelectionMode != "" {
		options.ContractVersion = uirexport.ContractVersion
		for _, test := range metadata.Inventory {
			options.Inventory = append(options.Inventory, uirexport.InventoryTest{
				ID: test.ID, Framework: test.Framework, Package: test.Package, Suite: test.Suite,
				Name: test.Name, File: test.File, Line: test.Line,
			})
		}
	}
	if opts.UIRTestCoverage {
		options.CoverTest = func(test parsers.Test, profile string) error {
			return testrunner.CoverTest(opts, test, profile)
		}
	}
	imported, err := uirexport.Build(tests, options)
	if err != nil {
		return err
	}
	if err := uirexport.Write(opts.UIRExport, imported); err != nil {
		return err
	}
	logger.Infof("Wrote %d tests for `uir tests import` to %s", len(imported.Runs[0].Tests), opts.UIRExport)
	return nil
}

func importUIRRun(ctx context.Context, binary, workDir, path string) error {
	if binary == "" {
		binary = "uir"
	}
	command := exec.CommandContext(ctx, binary, "--format", "json", "tests", "import", path, "--location", workDir)
	command.Dir = workDir
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("uir tests import: %w: %s", err, strings.TrimSpace(string(output)))
	}
	logger.Infof("Imported UIR test run")
	return nil
}

// printDryRunHooks renders each hook as a `sh -c` invocation using the
// shared dry-run format. Empty Run fields are skipped, matching
// runPushHooksReportingUI's behavior.
func printDryRunHooks(workDir string, hooks []verify.HookStep, label string) {
	for _, step := range hooks {
		if step.Run == "" {
			continue
		}
		name := step.Name
		if name == "" {
			name = label
		}
		testrunner.PrintDryRunCommand(label, name, "sh", []string{"-c", step.Run}, workDir)
	}
}

// lintWorkDirs resolves StartingPaths into WorkDir values for the lint
// codepath. Each directory path becomes its own WorkDir so linter config
// discovery happens relative to that directory (not the git root).
// When no paths are given, the fallback WorkDir is returned.
func lintWorkDirs(fallback string, startingPaths []string) []string {
	if len(startingPaths) == 0 {
		return []string{fallback}
	}
	var dirs []string
	for _, p := range startingPaths {
		abs := p
		if !filepath.IsAbs(p) {
			abs = filepath.Join(fallback, p)
		}
		abs, _ = filepath.Abs(abs)
		if info, err := os.Stat(abs); err == nil && info.IsDir() {
			dirs = append(dirs, abs)
		}
	}
	if len(dirs) == 0 {
		return []string{fallback}
	}
	return dirs
}

// runPushHooksReportingUI runs verify's hook list while also publishing
// each step to the testui (when active) as a pseudo-test: pending while
// running, passed or failed on completion. When the UI is not active,
// it falls back to the plain verify.RunPushHooks path so non-UI push
// output is unchanged.
//
// The pseudo-tests live in the package-level `hookTests` slice and are
// merged into every testrunner stream update by the adapter goroutine in
// runTests, so they stay visible once real tests start appearing.
func runPushHooksReportingUI(workDir string, hooks []verify.HookStep, phase string) error {
	if uiServer == nil {
		// Non-UI path: keep the old streaming-to-stderr behavior unchanged.
		return verify.RunPushHooks(workDir, hooks, phase)
	}

	for _, step := range hooks {
		if step.Run == "" {
			continue
		}
		name := step.Name
		if name == "" {
			name = phase
		}
		logger.Infof("===== %s: %s =====", phase, name)

		idx := appendRunningHookTest(phase, name, step.Run)
		publishHookSnapshotToUI()

		start := time.Now()
		// Capture stdout/stderr into a buffer for the UI AND tee to the
		// user's stderr so a non-UI observer (e.g. ssh push output) still
		// sees it streaming in real time.
		var buf bytes.Buffer
		cmd := exec.Command("sh", "-c", step.Run)
		cmd.Dir = workDir
		cmd.Stdout = io.MultiWriter(&buf, os.Stderr)
		cmd.Stderr = io.MultiWriter(&buf, os.Stderr)
		runErr := cmd.Run()
		finishHookTest(idx, time.Since(start), buf.String(), runErr)
		publishHookSnapshotToUI()

		if runErr != nil {
			return fmt.Errorf("%s hook %q failed: %w", phase, name, runErr)
		}
	}
	return nil
}

// appendRunningHookTest adds a hook pseudo-test to the hookTests slice in
// the "running" (Pending) state and returns its index so the caller can
// flip it to passed/failed when the command completes.
func appendRunningHookTest(phase, name, run string) int {
	hookTestsMu.Lock()
	defer hookTestsMu.Unlock()
	hookTests = append(hookTests, parsers.Test{
		Name:      name,
		Package:   "hook:" + phase,
		Framework: parsers.Framework("hook"),
		Command:   run,
		Pending:   true,
	})
	return len(hookTests) - 1
}

// finishHookTest flips the hook at idx from Pending to Passed or Failed,
// records its duration and captured output.
func finishHookTest(idx int, dur time.Duration, output string, runErr error) {
	hookTestsMu.Lock()
	defer hookTestsMu.Unlock()
	if idx < 0 || idx >= len(hookTests) {
		return
	}
	t := &hookTests[idx]
	t.Pending = false
	t.Duration = dur
	t.Stdout = output
	if runErr != nil {
		t.Failed = true
		t.Message = runErr.Error()
	} else {
		t.Passed = true
	}
}

// printTestRunDetails writes a three-section breakdown of everything the
// user needs to see at the end of a run: failures, timeouts, and skips.
// Each section is elided when empty so passing runs stay quiet. Called from
// every non-UI exit path so the user sees what went wrong without having
// to scroll back through the streaming task pane.
func printTestRunDetails(tests []parsers.Test, showStdout, showStderr testrunner.OutputMode, showPassed bool) {
	failed := collectLeaves(tests, func(t parsers.Test) bool {
		return t.Failed && !t.TimedOut
	})
	timedOut := collectLeaves(tests, func(t parsers.Test) bool { return t.TimedOut })
	skipped := collectLeaves(tests, func(t parsers.Test) bool { return t.Skipped })

	printSection := func(title, style string, items []parsers.Test, applyOutputMask bool) {
		if len(items) == 0 {
			return
		}
		fmt.Println(clicky.MustFormat(clicky.Text(fmt.Sprintf("%s (%d)", title, len(items)), "bold "+style)))
		for _, t := range items {
			if applyOutputMask {
				if !showStdout.ShouldShow(true) {
					t.Stdout = ""
				}
				if !showStderr.ShouldShow(true) {
					t.Stderr = ""
				}
			}
			fmt.Println(clicky.MustFormat(t.Pretty()))
		}
	}

	// --show-passed surfaces passing leaves in the terminal. The runner now
	// always returns them; without the flag they stay elided so passing runs
	// remain quiet. stdout/stderr for passes follow the same --show-stdout /
	// --show-stderr gates (failed=false), matching the failure sections.
	if showPassed {
		printSection("Passed tests", "text-green-600", passingLeavesForDisplay(tests, showStdout, showStderr), false)
	}

	printSection("Test failures", "text-red-600", failed, true)
	printSection("Test timeouts", "text-amber-600", timedOut, true)
	printSection("Skipped tests", "text-yellow-500", skipped, false)
	if showStderr.ShouldShow(true) {
		printPackageStderr(failedPackageStderr(tests, packageStderrTailLines))
	}
}

// packageStderrTailLines bounds the package stderr printed per failed package;
// the JSON report keeps all of it.
const packageStderrTailLines = 40

type packageStderr struct {
	Package string
	Tail    string
	Omitted int
}

// failedPackageStderr returns the last maxLines lines of the process stderr
// the runner kept on each failed package's node — the explanation a failed test
// reporting stderr of its own (an import failure) does not carry.
func failedPackageStderr(tests []parsers.Test, maxLines int) []packageStderr {
	var out []packageStderr
	var walk func(nodes []parsers.Test)
	walk = func(nodes []parsers.Test) {
		for _, node := range nodes {
			if len(node.Children) == 0 {
				continue
			}
			if node.Failed && node.Stderr != "" {
				lines := strings.Split(node.Stderr, "\n")
				omitted := max(len(lines)-maxLines, 0)
				out = append(out, packageStderr{Package: node.PackagePath, Tail: strings.Join(lines[omitted:], "\n"), Omitted: omitted})
			}
			walk(node.Children)
		}
	}
	walk(tests)
	return out
}

func printPackageStderr(packages []packageStderr) {
	if len(packages) == 0 {
		return
	}
	fmt.Println(clicky.MustFormat(clicky.Text(fmt.Sprintf("Package stderr (%d)", len(packages)), "bold text-red-600")))
	for _, pkg := range packages {
		header := clicky.Text(pkg.Package, "bold")
		if pkg.Omitted > 0 {
			header = header.Append(fmt.Sprintf(" (last %d lines; %d earlier lines in the JSON report)", packageStderrTailLines, pkg.Omitted), "text-muted")
		}
		fmt.Println(clicky.MustFormat(header))
		fmt.Println(pkg.Tail)
	}
}

// passingLeavesForDisplay returns the passing leaf tests to render under
// --show-passed, with stdout/stderr masked per --show-stdout / --show-stderr
// (evaluated as failed=false). Split out so the gating is unit-testable without
// capturing printTestRunDetails' stdout.
func passingLeavesForDisplay(tests []parsers.Test, showStdout, showStderr testrunner.OutputMode) []parsers.Test {
	passed := collectLeaves(tests, func(t parsers.Test) bool {
		return t.Passed && !t.Failed && !t.TimedOut && !t.Skipped && !t.Pending
	})
	for i := range passed {
		if !showStdout.ShouldShow(false) {
			passed[i].Stdout = ""
		}
		if !showStderr.ShouldShow(false) {
			passed[i].Stderr = ""
		}
	}
	return passed
}

// printTestRunSummary writes the end-of-run summary block that mirrors
// `gavel lint`'s behavior: a "Test summary" header + pass/fail/skip/duration
// line, plus the lintSummaryView tree when --lint ran. Called from every exit
// path of runTests so the terminal always shows a visible roll-up after the
// streaming output. No-op when the summary is zero and no lint results ran.
func printTestRunSummary(summary parsers.TestSummary, lintResults []*linters.LinterResult) {
	if out := formatTestRunSummary(summary, lintResults); out != "" {
		fmt.Print(out)
	}
}

// formatTestRunSummary produces the multi-line string printTestRunSummary
// emits. Split from the print wrapper so tests can assert on the exact bytes
// without needing to reassign os.Stdout. Returns an empty string when the
// summary is zero and no lint results ran.
func formatTestRunSummary(summary parsers.TestSummary, lintResults []*linters.LinterResult) string {
	if summary.Total == 0 && len(lintResults) == 0 {
		return ""
	}
	var b strings.Builder
	if summary.Total > 0 {
		header := clicky.Text("Test summary:", "bold text-blue-500")
		b.WriteString(clicky.MustFormat(header.Add(clicky.Text(" ")).Add(summary.Pretty())))
		b.WriteByte('\n')
	}
	if len(lintResults) > 0 {
		b.WriteString(clicky.MustFormat(linters.NewSummaryView(lintResults, 0), clicky.FormatOptions{Pretty: true}))
		b.WriteByte('\n')
	}
	return b.String()
}

// collectLeaves returns every leaf node (no children) that satisfies pred,
// walking the tree depth-first. Container nodes are skipped; state surfaces
// via their descendants so callers see individual test identities, not
// suite-level rollups.
func collectLeaves(tests []parsers.Test, pred func(parsers.Test) bool) []parsers.Test {
	var out []parsers.Test
	var walk func(t parsers.Test)
	walk = func(t parsers.Test) {
		if len(t.Children) == 0 {
			if pred(t) {
				out = append(out, t)
			}
			return
		}
		for _, c := range t.Children {
			walk(c)
		}
	}
	for _, t := range tests {
		walk(t)
	}
	return out
}

// testRunReturnValue decides what runTests hands back to clicky on a clean
// run. Pretty (terminal) output already got the details + summary printed
// explicitly, so returning nil avoids a duplicate Snapshot.Pretty() line. A
// serialized format (--format json=file, yaml, …) instead needs the snapshot
// itself so clicky writes the real {"tests":..,"lint":..} document that
// `gavel summary` and the GitHub Action consume — returning nil there yields a
// bare `null` file.
func testRunReturnValue(snapshot testui.Snapshot) any {
	if isPrettyFormat() {
		return nil
	}
	return snapshot
}

// isPrettyFormat reports whether the run targets terminal (pretty) output. The
// eager printTestRunDetails / printTestRunSummary calls only belong on the
// pretty path; for a serialized format (markdown, html, json, yaml, …) the
// returned Snapshot tree is the sole output, so printing the section breakdown
// would emit free-floating, unattached lines above the document clicky renders.
func isPrettyFormat() bool {
	return clicky.Flags.ResolveFormat() == "pretty"
}

// printTestRunResults emits the terminal breakdown + summary, but only for
// pretty output. Serialized formats get the structured Snapshot tree instead,
// so this is a no-op there to keep the rendered document clean.
func printTestRunResults(tests []parsers.Test, opts testrunner.RunOptions, summary parsers.TestSummary, lintResults []*linters.LinterResult) {
	if !isPrettyFormat() {
		return
	}
	printTestRunDetails(tests, opts.ShowStdout, opts.ShowStderr, opts.ShowPassed)
	printTestRunSummary(summary, lintResults)
}

// publishHookSnapshotToUI flushes the current hookTests slice to the UI
// directly via SetResults. This is used before testrunner.Run starts
// streaming (when no real tests have arrived yet) and as a last-ditch
// flush on hook failure.
func publishHookSnapshotToUI() {
	if uiServer == nil {
		return
	}
	hookTestsMu.Lock()
	snapshot := make([]parsers.Test, len(hookTests))
	copy(snapshot, hookTests)
	hookTestsMu.Unlock()
	uiServer.SetResults(snapshot)
}

// mergeHooksWithTests returns a new slice that puts the current hook
// snapshot before the given testrunner batch. Called by the adapter
// goroutine for every testrunner update so hooks stay visible after real
// tests start streaming.
func mergeHooksWithTests(batch []parsers.Test) []parsers.Test {
	hookTestsMu.Lock()
	defer hookTestsMu.Unlock()
	if len(hookTests) == 0 {
		return batch
	}
	merged := make([]parsers.Test, 0, len(hookTests)+len(batch))
	merged = append(merged, hookTests...)
	merged = append(merged, batch...)
	return merged
}

// detachedUIOptions are what the detached `ui serve` child is started with:
// its wall-clock and idle deadlines, and whether it serves the dev UI.
type detachedUIOptions struct {
	AutoStop    time.Duration
	IdleTimeout time.Duration
	Dev         bool
}

// testUIOptions configures startTestUI: Addr is the interface to bind, and
// Dev serves the page from the testrunner/ui Vite dev server.
type testUIOptions struct {
	Addr   string
	Dev    bool
	Writer io.Writer
}

// startTestUI serves the test UI (testui.Listen) and opens it, returning the
// listener so handoffDetachedUI can pass it to a detached child process.
func startTestUI(opts testUIOptions) (*testui.Server, net.Listener, error) {
	listen := testui.ListenOptions{Addr: opts.Addr, Title: "Test UI", Writer: opts.Writer, Open: true}
	if opts.Dev {
		proxy, err := devProxy(testRunnerDev, "")
		if err != nil {
			return nil, nil, err
		}
		listen.DevProxy = proxy
	}
	srv, listener, _, err := testui.Listen(listen)
	if err != nil {
		return nil, nil, err
	}
	if err := queryapp.Serve(srv); err != nil {
		return nil, nil, errors.Join(err, listener.Close())
	}
	return srv, listener, nil
}

// buildRerunArgs translates a UI rerun request into framework-specific flags.
// Empty TestName means rerun the whole package(s).
func buildRerunArgs(req testui.RerunRequest) []string {
	if req.TestName == "" {
		return nil
	}
	switch parsers.Framework(req.Framework) {
	case parsers.GoTest:
		return []string{"-run", "^" + req.TestName + "$"}
	case parsers.Ginkgo:
		focus := req.TestName
		if len(req.Suite) > 0 {
			focus = strings.Join(req.Suite, " ") + " " + req.TestName
		}
		return []string{"--focus", focus}
	}
	return nil
}

func prepareRerunOptions(base testrunner.RunOptions, req testui.RerunRequest, fixture fixtureRerun, updates chan []parsers.Test) testrunner.RunOptions {
	rerunOpts := base
	rerunOpts.Selection = base.Selection.Fresh()
	rerunOpts.Lint = false
	rerunOpts.Updates = updates
	rerunOpts.RunKind = "rerun"
	rerunOpts.PassThroughArgs = nil
	if req.WorkDir != "" {
		rerunOpts.WorkDir = req.WorkDir
	}
	rerunOpts.StartingPaths = req.PackagePaths
	rerunOpts.ExtraArgs = buildRerunArgs(req)
	rerunOpts.FixtureResume = nil
	if fixture.Resume != nil {
		rerunOpts = fixture.scope(rerunOpts, req.Fixture)
	}
	if req.Params != nil {
		rerunOpts.FixtureParams = req.Params
	}
	if len(req.PackagePaths) > 0 {
		rerunOpts.Recursive = false
	}
	return rerunOpts
}

// testCmd is the cobra command for `gavel test`. Framework subcommands are
// registered against it after this file's init function runs.
var testCmd *cobra.Command

type testCommandFlags struct {
	AutoStop    time.Duration
	IdleTimeout time.Duration
	Timeout     time.Duration
	LintTimeout time.Duration
	TestTimeout time.Duration
	Detach      bool
}

func finalizeTestCommandOptions(cmd *cobra.Command, opts testrunner.RunOptions, flags testCommandFlags) (testrunner.RunOptions, bool, error) {
	opts.OptionFields = configuredFlagFields(cmd)
	dirs, err := commandDirs(cmd.Context(), opts.WorkDir)
	if err != nil {
		return opts, false, err
	}
	opts.WorkDir = dirs.Invocation
	if err := splitTestPassThroughArgs(cmd, &opts); err != nil {
		return opts, false, err
	}
	opts.AutoStop = flags.AutoStop
	opts.IdleTimeout = flags.IdleTimeout
	opts.Timeout = flags.Timeout
	opts.LintTimeout = flags.LintTimeout
	opts.TestTimeout = flags.TestTimeout
	if err := applyConfiguredTimeouts(cmd, &opts); err != nil {
		return opts, false, err
	}
	if !cmd.Flags().Changed("test-timeout") {
		opts.TestTimeout = 0
	}
	if !cmd.Flags().Changed("lint-timeout") {
		opts.LintTimeout = 0
	}
	if opts.Failed == failedAutoSentinel && opts.Baseline != "" {
		opts.Failed = opts.Baseline
	}
	if !cmd.Flags().Changed("skip-hooks") {
		opts.SkipHooks = os.Getenv("CI") == ""
	}
	if err := opts.Configure(); err != nil {
		return opts, false, err
	}
	dirs, err = commandDirs(cmd.Context(), opts.WorkDir)
	if err != nil {
		return opts, false, err
	}
	opts.Dirs, opts.WorkDir = dirs, dirs.Invocation
	return opts, flags.Detach, nil
}

// applyConfiguredTimeouts lets `.gavel.yaml` set the run's deadlines, which the
// SSH git-push backend depends on: it invokes `gavel test` with no timeout
// flags, so config is the only channel that reaches it. A flag the caller
// actually typed still wins — cmd.Flags().Changed separates that from the
// default cobra always supplies.
func applyConfiguredTimeouts(cmd *cobra.Command, opts *testrunner.RunOptions) error {
	dir := opts.WorkDir
	if dir == "" {
		var err error
		dir, err = getWorkingDir()
		if err != nil {
			return err
		}
	}
	cfg, err := verify.LoadGavelConfig(dir)
	if err != nil {
		return fmt.Errorf("read test timeouts from .gavel.yaml: %w", err)
	}
	global, test, lint, err := cfg.Test.Timeouts()
	if err != nil {
		return err
	}
	for _, configured := range []struct {
		flag  string
		value time.Duration
		into  *time.Duration
	}{
		{flag: "timeout", value: global, into: &opts.Timeout},
		{flag: "test-timeout", value: test, into: &opts.TestTimeout},
		{flag: "lint-timeout", value: lint, into: &opts.LintTimeout},
	} {
		if configured.value > 0 && !cmd.Flags().Changed(configured.flag) {
			*configured.into = configured.value
		}
	}
	return nil
}

func bindTestCommandFlags(cmd *cobra.Command, flags *testCommandFlags) {
	cmd.Flags().SetInterspersed(true)
	cmd.Flags().BoolVar(&flags.Detach, "detach", false,
		"With --ui, fork a detached UI server and exit. The child serves until --auto-stop (default 30m) or --idle-timeout (default 5m) fires.")
	cmd.Flags().DurationVar(&flags.AutoStop, "auto-stop", 0,
		"With --ui --detach, hard wall-clock deadline for the detached UI server (default 30m when --detach is set).")
	cmd.Flags().DurationVar(&flags.IdleTimeout, "idle-timeout", 0,
		"With --ui --detach, exit the detached UI server after this long with no HTTP requests (default 5m when --detach is set).")
	cmd.Flags().DurationVar(&flags.Timeout, "timeout", 20*time.Minute,
		"Deadline for the entire test and lint run (test.timeout in .gavel.yaml). On timeout, Gavel records diagnostics and kills subprocesses.")
	cmd.Flags().DurationVar(&flags.LintTimeout, "lint-timeout", 0,
		"Per-linter subprocess deadline when --lint is set. Applies to each linter invocation.")
	cmd.Flags().DurationVar(&flags.TestTimeout, "test-timeout", 0,
		"Deadline per test package (test.testTimeout in .gavel.yaml, no deadline by default). Go test gets 3s to dump goroutines before Gavel kills its process tree.")
	if failed := cmd.Flags().Lookup("failed"); failed != nil {
		failed.NoOptDefVal = failedAutoSentinel
		failed.Usage = "Re-run only failed tests: a previous results JSON path, or a duration (1d, 6h) to re-run every test that failed in a run started within it. Pass without a value to use --baseline when set, otherwise .gavel/last.json."
	}
	if pr := cmd.Flags().Lookup("pr"); pr != nil {
		pr.Usage = "PR reference (12, #12, owner/repo#12, or a PR URL); re-run only the tests that failed in that PR's gavel CI artifacts."
	}
}

// splitTestPassThroughArgs separates positional package paths from the raw
// runner arguments supplied after --.
func splitTestPassThroughArgs(cmd *cobra.Command, opts *testrunner.RunOptions) error {
	paths, through, err := splitAtDash(cmd, opts.StartingPaths)
	if err != nil {
		return err
	}
	opts.StartingPaths = paths
	opts.PassThroughArgs = append(opts.PassThroughArgs, through...)
	return nil
}

func init() {
	var flags testCommandFlags
	testCmd = clicky.AddNamedCommand("test", rootCmd, testrunner.RunOptions{}, func(opts testrunner.RunOptions) (any, error) {
		opts, detach, err := finalizeTestCommandOptions(testCmd, opts, flags)
		if err != nil {
			return nil, err
		}
		return runTests(opts, detach)
	})
	testCmd.Use = "test [flags] [path...] [-- runner args...]"
	testCmd.Short = "Discover and run project tests"
	// Allow flags and positional package paths to interleave so callers (e.g. the
	// flanksource/gavel composite action) can append flags after user-supplied
	// paths. Use `--` to terminate flag parsing for framework-aware focus or
	// single-framework raw runner arguments.
	bindTestCommandFlags(testCmd, &flags)
}

// failedAutoSentinel is the value cobra assigns to --failed when the flag is
// supplied with no argument (`gavel test --failed`). Test option finalization
// prefers --baseline; runTests and runLint otherwise resolve .gavel/last.json
// before the runner sees it. Must not start with "@" — clicky's flag binding
// treats a leading "@" as a path or URL and would try to open the sentinel.
const failedAutoSentinel = "auto"
