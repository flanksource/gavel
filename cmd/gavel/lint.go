package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github/checks"
	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/runconfig"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
	"github.com/flanksource/repomap"
	"github.com/spf13/cobra"
)

// LintOptions is the CLI-facing alias for the reusable lint.Options struct.
type LintOptions = lint.Options

func init() {
	var lintCmd *cobra.Command
	lintCmd = clicky.AddNamedCommandWithContext("lint", rootCmd, LintOptions{}, func(ctx context.Context, opts LintOptions) (any, error) {
		opts, err := splitLintPassThroughArgs(lintCmd, opts)
		if err != nil {
			return nil, err
		}
		return runLintCommand(ctx, lintCmd, opts)
	})
	isolateMCP(lintCmd)
	lintCmd.Use = "lint [flags] [path...] [-- linter args...]"
	lintCmd.Short = "Discover and run project linters"
	bindLintSourceFlags(lintCmd)
	bindCheckFlags(lintCmd)
	registerLintLinterSubcommands(lintCmd)
	registerLintShimCommands(lintCmd)
	registerLintPromptCommand(lintCmd)
	if f := lintCmd.Flags().Lookup("failed"); f != nil {
		f.NoOptDefVal = failedAutoSentinel
		f.Usage = "Path to previous results JSON; re-run only linters/files that had violations. Pass without a value to use .gavel/last.json."
	}
	allowBareRemote(lintCmd)
}

// runLintCommand lints the working tree, or --ref.
func runLintCommand(ctx context.Context, cmd *cobra.Command, opts LintOptions) (any, error) {
	ctx = context.WithValue(ctx, checkCommandKey{}, cmd)
	if opts.Ref == "" {
		return runLint(ctx, opts)
	}
	paths, through, err := splitAtDash(cmd, opts.Files)
	if err != nil {
		return nil, err
	}
	return runOnRef(ctx, refRun{
		Command: "lint", Ref: opts.Ref, WorkDir: opts.WorkDir, Paths: paths,
		Conflicts: conflictsWithRef(map[string]bool{
			"changed": opts.Changed, "since": opts.Since != "", "changed-files": len(opts.ChangedFiles) > 0, "failed": opts.Failed != "",
			"pr": opts.PR != "", "ui": opts.UI, "fix": opts.Fix, "ai-fix": resolveAIFix(opts), "triage": opts.Triage, "remote": opts.Remote != "",
		}),
		Run: func(ctx context.Context, dir string, paths []string) (any, error) {
			opts.WorkDir, opts.Files = dir, append(paths, through...)
			if !cmd.Flags().Changed("prepare") {
				opts.Prepare = true
			}
			opts.OptionFields = withoutRefConflicts(opts.OptionFields)
			return runLint(ctx, opts)
		},
	})
}

// splitLintPassThroughArgs moves the arguments after -- from Files to the
// selected linter's native command line.
func splitLintPassThroughArgs(cmd *cobra.Command, opts LintOptions) (LintOptions, error) {
	opts.OptionFields = configuredFlagFields(cmd)
	if cmd.Flags().Changed("generated") {
		generated, err := cmd.Flags().GetBool("generated")
		if err != nil {
			return opts, err
		}
		opts.Generated = &generated
	}
	files, through, err := splitAtDash(cmd, opts.Files)
	if err != nil {
		return opts, err
	}
	opts.Files, opts.PassThroughArgs = files, through
	return opts, nil
}

// resolveAIFix reports whether the AI fix loop should run: either --ai-fix was
// passed explicitly, or -y/--yes opted into auto-fixing lint violations.
func resolveAIFix(o LintOptions) bool { return o.AIFix || o.Yes }

func runLint(ctx context.Context, opts LintOptions) (value any, runErr error) {
	if opts.OptionFields == nil {
		opts.OptionFields = runconfig.Present(opts)
	}
	dirs, err := commandDirs(ctx, opts.WorkDir)
	if err != nil {
		return nil, err
	}
	opts.WorkDir = dirs.Invocation
	if err := opts.Configure(); err != nil {
		return nil, err
	}
	opts, err = lint.NormalizeRootArg(opts)
	if err != nil {
		return nil, fmt.Errorf("normalize lint root: %w", err)
	}
	if opts.Dirs, err = commandDirs(ctx, opts.WorkDir); err != nil {
		return nil, err
	}
	opts.WorkDir = opts.Dirs.Invocation
	runStarted := time.Now().UTC()
	if err := checkRunnerFlags(opts.UI, opts.UIListenerFD, opts.ResultFD); err != nil {
		return nil, err
	}
	if err := pushRunDirs(&opts.Dirs, opts.UIListenerFD, opts.ResultFD); err != nil {
		return nil, err
	}
	resultPipe, err := openResultFD(opts.ResultFD)
	if err != nil {
		return nil, err
	}
	if opts.Failed == failedAutoSentinel {
		resolved, err := snapshots.ResolveLast(opts.Dirs.StateRoot)
		if err != nil {
			return nil, fmt.Errorf("--failed: %w", err)
		}
		opts.Failed = resolved
	}
	if opts.PR != "" {
		resolved, err := resolvePRFailed(opts.PR, opts.Dirs, opts.Failed, opts.Baseline, prNarrowLint)
		if err != nil {
			return nil, err
		}
		opts.Failed = resolved
		opts.PR = ""
	}
	clicky.ClearGlobalTasks()
	stop, stopSignals := notifyStopSignals(opts.Context)
	defer stopSignals()
	runCtx, cancelRun := newStopContext(stop, 0)
	defer cancelRun()
	opts.Context = runCtx
	opts.Selection = opts.ChangeSelection()

	if opts.DryRun {
		if err := lint.DryRun(opts); err != nil {
			return nil, err
		}
		return nil, nil
	}
	// Resolve --failed to explicit linters and files before planning the offload.
	if opts.Failed != "" {
		opts, err = lint.NarrowToFailed(opts)
		if err != nil {
			return nil, err
		}
	}
	check, err := startCommandCheck(ctx, opts.WorkDir, "", "", opts.Baseline, opts.ResultFD)
	if err != nil {
		return nil, err
	}
	defer func() {
		if runErr != nil {
			runErr = errors.Join(runErr, check.Finish(stop, nil, runErr))
		}
	}()
	return executeLintCommand(lintResultOptions{Check: check, Options: opts, Started: runStarted, ResultPipe: resultPipe, Stop: stop}, cancelRun)
}

func executeLintCommand(finished lintResultOptions, cancelRun context.CancelFunc) (value any, runErr error) {
	opts := finished.Options
	runCtx, runStarted := opts.Context, finished.Started
	offload, err := planLintOffload(opts)
	if err != nil {
		return nil, err
	}
	reporter, err := startRunStatus(opts.Dirs)
	if err != nil {
		return nil, err
	}
	defer func() { runErr = errors.Join(runErr, reporter.Stop()) }()

	// trace captures the linters' processes for the UI's Processes tab; nil without --ui.
	var trace *runTrace
	if opts.UI {
		var err error
		uiServer, err = startLintUI(lintUIOptions{Addr: opts.Addr, Context: opts.Context, Cancel: cancelRun,
			ListenerFD: opts.UIListenerFD, Token: uiToken(opts.UIToken),
			PersistRerun: func(snapshot *testui.Snapshot) error {
				if snapshot.Error != "" {
					_, err := snapshots.SavePerRun(opts.Dirs.StateRoot, snapshot, snapshot.Metadata.Started, "lint")
					return err
				}
				_, err := lint.SaveSnapshot(opts.Dirs.StateRoot, snapshot)
				return err
			},
			Rerun: func(rctx context.Context, req testui.RerunRequest, output *testui.RerunOutputBuffer) ([]*linters.LinterResult, error) {
				rerunOpts := opts
				rerunOpts.Context = rctx
				rerunOpts.OutputTee = output.StdoutWriter()
				return executeLintRerun(rerunOpts, req)
			},
			Fix: func(fctx context.Context, req testui.LintFixRequest, output *testui.RerunOutputBuffer, current []*linters.LinterResult) ([]*linters.LinterResult, *testui.LintFixRecord, error) {
				return runScopedAIFix(fctx, opts, req, output, current)
			}})
		if err != nil {
			return nil, err
		}
		if trace, err = startRunTrace(runTraceOptions{Context: runCtx, StateRoot: opts.Dirs.StateRoot, UI: true}, runStarted); err != nil {
			return nil, err
		}
		defer func() { runErr = errors.Join(runErr, trace.close(opts.Dirs.StateRoot)) }()
		if err := trace.serveOn(uiServer); err != nil {
			return nil, err
		}
	}

	// Run across all roots. Use the first group for logging, triage and snapshots.
	runOpts := opts
	groups := lint.GroupFilesByGitRoot(opts)
	opts.WorkDir = groups[0].GitRoot
	opts.Files = groups[0].Files
	if uiServer != nil {
		uiServer.SetGitRoot(opts.WorkDir)
	}
	logger.Infof("Running linters %s", opts.Pretty().ANSI())

	finished.Server, finished.Options, finished.Files = uiServer, opts, lintScope(groups)
	finished.Trace, finished.Offload = trace, offload
	if len(groups) == 1 {
		finished.Revision = snapshots.CaptureRevision(runCtx, opts.WorkDir)
	}
	return runLintSelection(runOpts, finished)
}

func runLintSelection(runOpts LintOptions, finished lintResultOptions) (any, error) {
	opts, offload, runCtx := finished.Options, finished.Offload, runOpts.Context
	if runOpts.Prepare {
		runOpts.Preparation = preparationSession()
	}
	if err := offload.start(runCtx, uiServer); err != nil {
		return nil, recordLintError(finished, err)
	}
	allResults, err := offload.runLocalLint(runCtx, runOpts)
	err = errors.Join(err, offload.mergeFinal(offloadMerge{Lint: &allResults, Baseline: opts.Baseline}))
	if err != nil {
		finished.Results = allResults
		err = recordLintError(finished, err)
		// Same contract as a failed test run: serialized formats still get a
		// document, so `--format json=FILE` never silently produces nothing.
		return nil, testRunFailureValue(
			testrunner.RunOptions{WorkDir: opts.WorkDir, Lint: true},
			nil, nil, finished.Started, err,
		)
	}

	if resolveAIFix(opts) {
		fixed, fixErr := runAIFix(aiFixOptions{
			Context:       opts.Context,
			WorkDir:       opts.WorkDir,
			Linters:       opts.Linters,
			Runtime:       opts.AIRuntimeOptions,
			MaxIterations: opts.AIFixMaxIters,
			// lint.Run, not lint.Execute: --baseline must hold across iterations,
			// or the fixer is asked to repair violations that predate the change.
			ReLint: func(rctx context.Context) ([]*linters.LinterResult, error) {
				rerunOpts := runOpts
				rerunOpts.Selection = opts.Selection.Fresh()
				rerunOpts.Context = rctx
				rerunOpts.AIFix = false
				if rerunOpts.Prepare {
					rerunOpts.Preparation = preparationSession()
				}
				return lint.Run(rctx, rerunOpts)
			},
		}, allResults)
		if fixErr != nil {
			fixErr = fmt.Errorf("ai-fix: %w", fixErr)
			finished.Results = allResults
			return nil, recordLintError(finished, fixErr)
		}
		allResults = fixed.FinalResults
	}

	finished.Results = allResults
	if uiServer != nil {
		return serveLintResults(finished)
	}

	if opts.Triage {
		newRules, err := runTriage(allResults, opts.WorkDir)
		if err != nil {
			return nil, fmt.Errorf("triage failed: %w", err)
		}
		if len(newRules) > 0 {
			gitRoot := repomap.FindGitRoot(opts.WorkDir)
			if gitRoot == "" {
				gitRoot = opts.WorkDir
			}
			repoCfg, err := verify.LoadSingleGavelConfig(filepath.Join(gitRoot, ".gavel.yaml"))
			if err != nil && !os.IsNotExist(err) {
				return nil, fmt.Errorf("failed to read repo .gavel.yaml: %w", err)
			}
			repoCfg.Lint.Ignore = append(repoCfg.Lint.Ignore, newRules...)
			if err := verify.SaveGavelConfig(filepath.Join(gitRoot, verify.GavelConfigFileName), repoCfg); err != nil {
				return nil, fmt.Errorf("failed to save .gavel.yaml: %w", err)
			}
			logger.Infof("Saved %d new ignore rules to .gavel.yaml", len(newRules))
			linters.FilterIgnoredViolations(allResults, newRules)
		}
	}

	return finishLint(finished)
}

// lintScope is the absolute files and folders a run was limited to, or nil
// for a run over the whole tree.
func lintScope(groups []lint.Group) []string {
	var files []string
	for _, group := range groups {
		for _, file := range group.Files {
			if !filepath.IsAbs(file) {
				file = filepath.Join(group.GitRoot, file)
			}
			files = append(files, file)
		}
	}
	return files
}

type lintUIOptions struct {
	Addr         string
	ListenerFD   int
	Token        string
	Context      context.Context
	Cancel       context.CancelFunc
	Writer       io.Writer
	PersistRerun func(*testui.Snapshot) error
	// Rerun re-runs the lint for a rerun request from the UI.
	Rerun func(context.Context, testui.RerunRequest, *testui.RerunOutputBuffer) ([]*linters.LinterResult, error)
	// Fix repairs the findings a UI fix request names in current, returning
	// the re-linted results and what the fix did.
	Fix func(ctx context.Context, req testui.LintFixRequest, output *testui.RerunOutputBuffer, current []*linters.LinterResult) ([]*linters.LinterResult, *testui.LintFixRecord, error)
}

// startLintUI starts the browser UI for a lint run, marking the initial run in
// progress and wiring the UI's stop and rerun controls.
func startLintUI(opts lintUIOptions) (*testui.Server, error) {
	srv, _, err := startTestUI(testUIOptions{Addr: opts.Addr, Writer: opts.Writer, ListenerFD: opts.ListenerFD, Token: opts.Token})
	if err != nil {
		return nil, err
	}
	srv.SetStopFunc(standaloneUIStop(opts.Cancel))
	srv.BeginRun("lint")
	srv.SetRerunFunc(func(req testui.RerunRequest, output *testui.RerunOutputBuffer) error {
		clicky.ClearGlobalTasks()
		rerunCtx, cancelRerun := newStopContext(opts.Context, 0)
		defer cancelRerun()
		srv.SetStopFunc(standaloneUIStop(cancelRerun))
		srv.BeginRun("lint")
		srv.SetLintResults(nil)
		srv.SetLintFix(nil)
		root := req.WorkDir
		if root == "" {
			root = srv.GitRoot()
		}
		start := snapshots.CaptureRevision(rerunCtx, root)
		results, err := opts.Rerun(rerunCtx, req, output)
		return finishLintUIRun(srv, opts.PersistRerun, lintAttempt{Root: root, Start: start, Results: results, Err: err})
	})
	if opts.Fix != nil {
		srv.SetLintFixFunc(func(req testui.LintFixRequest, output *testui.RerunOutputBuffer) error {
			clicky.ClearGlobalTasks()
			fixCtx, cancelFix := newStopContext(opts.Context, 0)
			defer cancelFix()
			srv.SetStopFunc(standaloneUIStop(cancelFix))
			current := srv.Snapshot().Lint
			srv.BeginRun("lint")
			start := snapshots.CaptureRevision(fixCtx, srv.GitRoot())
			results, record, err := opts.Fix(fixCtx, req, output, current)
			if err != nil {
				srv.SetLintResults(current)
			} else {
				srv.SetLintFix(record)
			}
			return finishLintUIRun(srv, opts.PersistRerun, lintAttempt{Root: srv.GitRoot(), Start: start, Results: results, Err: err})
		})
	}
	return srv, nil
}

type lintAttempt struct {
	Root    string
	Start   *testui.Revision
	Results []*linters.LinterResult
	Err     error
}

// finishLintUIRun publishes a UI-started lint run's results and saves it as a
// run of its own, so history keeps every rerun and fix.
func finishLintUIRun(srv *testui.Server, persist func(*testui.Snapshot) error, run lintAttempt) error {
	if run.Err != nil {
		srv.SetRunError(run.Err)
	} else {
		srv.SetLintResults(run.Results)
	}
	snapshot := srv.Snapshot()
	snapshot.Tests = nil
	snapshot.Status.Running = false
	snapshot.Metadata.Kind = "lint"
	snapshot.Metadata.Ended = time.Now().UTC()
	snapshot.Git = snapshots.GitInfo(run.Root)
	snapshot.Lint = run.Results
	code := 0
	if run.Err != nil {
		snapshot.Error = run.Err.Error()
	}
	if run.Err != nil || linters.HasFailures(run.Results) {
		code = 1
	}
	snapshots.RecordRevision(&snapshot, run.Start, code)
	if persist != nil {
		if err := persist(&snapshot); err != nil {
			err = errors.Join(run.Err, err)
			srv.SetRunError(err)
			srv.MarkDone()
			return err
		}
	}
	srv.MarkDone()
	return run.Err
}

// lintResultOptions is a finished `gavel lint` run: Files are the absolute
// files and folders it was limited to (nil for the whole tree). ResultPipe is
// the --result-fd pipe the finished run is also written to (nil when unset).
type lintResultOptions struct {
	Check      *checks.Run
	Revision   *testui.Revision
	Server     *testui.Server
	Options    LintOptions
	Files      []string
	Results    []*linters.LinterResult
	Started    time.Time
	ResultPipe *os.File
	// Stop is the run's stop context (notifyStopSignals): the UI is held until it ends.
	Stop context.Context
	// Trace is the run's trace store and process capture, nil without --ui.
	Trace   *runTrace
	Offload *remoteOffload
}

// serveLintResults saves the completed run before waiting for shutdown, then
// returns the latest UI results for terminal rendering.
func serveLintResults(opts lintResultOptions) (any, error) {
	if _, err := finishLint(opts); err != nil {
		return nil, err
	}
	// The run's context also ends on the UI's Stop button, which keeps the UI;
	// only a stop signal ends it, at once when one already stopped the run.
	snapshot, err := lint.Serve(opts.Stop, lint.ServeOptions{Server: opts.Server, Results: opts.Results})
	if err != nil {
		return nil, err
	}
	exitCode = 0
	if linters.HasFailures(snapshot.Lint) || snapshot.Error != "" {
		exitCode = 1
	}
	return lintRunReturnValue(&snapshot, opts.Options), nil
}

func finishLint(run lintResultOptions) (any, error) {
	opts := run.Options
	snap := lintSnapshot(run)
	if _, err := lint.SaveSnapshot(opts.Dirs.StateRoot, snap); err != nil {
		return nil, err
	}
	if err := run.Check.Finish(run.Stop, snap, nil); err != nil {
		return nil, err
	}
	if err := emitResult(run.ResultPipe, snap, run.Server); err != nil {
		return nil, err
	}
	if linters.HasFailures(run.Results) {
		exitCode = 1
	}
	return lintRunReturnValue(snap, opts), nil
}

// recordLintError keeps a run that failed before it finished, what completed
// with runErr as its error, as a .gavel run of its own and writes it to the
// --result-fd pipe. last.json, which a bare --failed reads, keeps the last
// finished run. It returns the original failure along with any storage errors.
func recordLintError(run lintResultOptions, runErr error) error {
	snap := lintSnapshot(run)
	snap.Error = runErr.Error()
	failed := 1
	snap.Metadata.ExitCode = &failed
	runErr = errors.Join(runErr, run.Check.Finish(run.Stop, snap, runErr))
	path, err := snapshots.SavePerRun(run.Options.Dirs.StateRoot, snap, run.Started, "")
	if err != nil {
		return errors.Join(emitFailure(run.ResultPipe, snap, run.Server, runErr), fmt.Errorf("persist failed lint run: %w", err))
	}
	logger.Infof("Saved the failed lint run to %s", path)
	return emitFailure(run.ResultPipe, snap, run.Server, runErr)
}

func lintSnapshot(run lintResultOptions) *testui.Snapshot {
	opts := run.Options
	snap := lint.Snapshot(lint.SnapshotOptions{
		WorkDir: opts.WorkDir, Version: version, Started: run.Started, Files: run.Files,
		Changes: opts.Selection.Snapshot(), Results: run.Results,
	})
	if run.Trace != nil {
		snap.Metadata.RunID, snap.Metadata.StateRoot, snap.Metadata.ProcessTrace = run.Trace.runID(), opts.Dirs.StateRoot, run.Trace.processRefs()
	}
	snap.Metadata.Runner = os.Getenv(remote.PushRunRunnerEnv)
	run.Offload.attachRemoteRuns(snap)
	snap.Metadata.Args = map[string]any{"linters": opts.Linters, "baseline": opts.Baseline, "failed": opts.Failed, "runner_args": opts.PassThroughArgs}
	code := 0
	if linters.HasFailures(run.Results) {
		code = 1
	}
	snapshots.RecordRevision(snap, run.Revision, code)
	return snap
}

func lintRunReturnValue(snap *testui.Snapshot, opts LintOptions) any {
	if !isPrettyFormat() {
		return snap
	}
	return lint.ReportView(snap.Lint, lint.ReportOptions{Summary: opts.Summary, SummaryLimit: opts.SummaryLimit})
}

func executeLintRerun(base LintOptions, req testui.RerunRequest) ([]*linters.LinterResult, error) {
	return lint.Execute(lintRerunOptions(base, req))
}

func lintRerunOptions(base LintOptions, req testui.RerunRequest) LintOptions {
	workDir := base.WorkDir
	if req.WorkDir != "" {
		workDir = req.WorkDir
	}

	rerunOpts := LintOptions{
		Changed:      base.Changed,
		Since:        base.Since,
		ChangedFiles: append([]string(nil), base.ChangedFiles...),
		Selection:    base.Selection.Fresh(),
		WorkDir:      workDir,
		Timeout:      base.Timeout,
		Exclude:      append([]string(nil), base.Exclude...),
		Generated:    base.Generated,
		Tags:         append([]string(nil), base.Tags...),
		Files:        append([]string(nil), req.LintFiles...),
		OutputTee:    base.OutputTee,
		Context:      base.Context,
		Prepare:      base.Prepare,
	}
	if rerunOpts.Prepare {
		rerunOpts.Preparation = preparationSession()
	}
	if len(req.LintLinters) > 0 {
		rerunOpts.Linters = append([]string(nil), req.LintLinters...)
	}

	return rerunOpts
}
