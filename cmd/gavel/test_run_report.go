package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/baseline"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

func (r *testCommandRun) finish(result testCommandResult) (any, error) {
	opts, lintResults := r.opts, result.lint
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

	if result.err != nil {
		return nil, r.finishFailure(result)
	}
	tests, ok := result.value.([]parsers.Test)
	if !ok {
		return result.value, nil
	}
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
	return r.finishTests(tests, result)
}

func (r *testCommandRun) finishFailure(result testCommandResult) error {
	opts, fullSummary, lintResults := r.opts, result.summary, result.lint
	err := result.err
	// Even on a runner-level failure (subprocess non-zero, timeout, …)
	// we want the details + summary visible so the user sees what did
	// complete. SummaryOut is populated by the runner before it returns
	// the error. Drain the clicky task pane first so its final ✓/✗/⚠
	// lines land before our details block and summary. When result
	// contains the partial tree we also dump failure / timeout / skip
	// sections; otherwise just the summary.
	clicky.StopCapturingOutput()
	clicky.WaitForGlobalCompletion()
	tests, _ := result.value.([]parsers.Test)
	if tests != nil {
		printTestRunResults(tests, opts, fullSummary, lintResults)
	} else if isPrettyFormat() {
		printTestRunSummary(fullSummary, lintResults)
	}
	// Serialized formats get the partial tree plus the failure reason as
	// a crash envelope, so `--format json=FILE` always produces a file.
	// Persisted on every runner failure so `gavel ui serve` still lists
	// the tests that completed and why the run failed.
	failedSnapshot, saveErr := saveFinishedRun(finishedRun{
		Revision: r.revision, Opts: opts, Tests: tests, Lint: lintResults, Started: r.started, Trace: r.trace, Offload: r.offload, Performance: r.performance, Err: err,
	})
	err = errors.Join(err, saveErr, r.check.Finish(r.stop, &failedSnapshot, err))
	err = emitFailure(r.resultPipe, &failedSnapshot, uiServer, err)
	if uiServer != nil {
		uiServer.SetSavedRun(failedSnapshot.Metadata.SavedRun, failedSnapshot.Metadata.SavedRunPath)
	}
	holdFailedRunUI(uiServer, r.stop, err, func() { r.holdUI(failedSnapshot) })
	failure := testRunFailureValue(opts, tests, lintResults, r.started, err)
	if envelope, ok := failure.(testRunFailure); ok {
		envelope.Performance = r.performance
		failure = envelope
	}
	return failure
}

func (r *testCommandRun) finishTests(tests []parsers.Test, result testCommandResult) (any, error) {
	opts, fullSummary, lintResults := r.opts, result.summary, result.lint
	if uiServer != nil && !r.detach {
		// Show the result before the UI waits for shutdown.
		clicky.StopCapturingOutput()
		printTestRunResults(tests, opts, fullSummary, lintResults)
	}
	snapshot := buildTestSnapshot(opts, tests, lintResults, r.started, time.Now().UTC(), r.trace)
	r.offload.attachRemoteRuns(&snapshot)
	snapshot.Performance = r.performance
	snapshots.RecordRevision(&snapshot, r.revision, exitCode)
	if err := persistRunSnapshot(opts.Dirs.StateRoot, &snapshot, r.started); err != nil {
		snapshot.Error = err.Error()
		snapshot.Metadata.ExitCode = new(1)
		err = errors.Join(err, r.check.Finish(r.stop, &snapshot, err))
		err = emitFailure(r.resultPipe, &snapshot, uiServer, err)
		if isPrettyFormat() {
			if uiServer == nil || r.detach {
				clicky.StopCapturingOutput()
				clicky.WaitForGlobalCompletion()
				printTestRunResults(tests, opts, fullSummary, lintResults)
			}
			return nil, err
		}
		return nil, testRunFailure{Snapshot: snapshot, err: err}
	}
	if err := r.check.Finish(r.stop, &snapshot, nil); err != nil {
		return nil, err
	}
	if err := emitResult(r.resultPipe, &snapshot, uiServer); err != nil {
		return nil, err
	}
	r.succeeded = true
	if uiServer != nil {
		if r.detach {
			clicky.CancelAllGlobalTasks()
			clicky.WaitForGlobalCompletion()
			r.holdUI(snapshot)
			clicky.StopCapturingOutput()
			printTestRunResults(tests, opts, fullSummary, lintResults)
		} else {
			uiServer.SetSavedRun(snapshot.Metadata.SavedRun, snapshot.Metadata.SavedRunPath)
			r.holdUI(snapshot)
		}
		return nil, nil
	}
	clicky.StopCapturingOutput()
	clicky.WaitForGlobalCompletion()
	printTestRunResults(tests, opts, fullSummary, lintResults)
	return testRunReturnValue(snapshot), nil
}

func (r *testCommandRun) holdUI(snapshot testui.Snapshot) {
	if !r.detach {
		<-r.stop.Done()
		return
	}
	if r.stop.Err() != nil {
		logger.Infof("Run stopped; not detaching its UI")
		return
	}
	opts := r.opts
	if err := handoffDetachedUI(uiListener, snapshot, detachedUIOptions{AutoStop: opts.AutoStop, IdleTimeout: opts.IdleTimeout, Dev: opts.Dev}); err != nil {
		logger.Warnf("Detached UI handoff failed: %v", err)
	}
}
