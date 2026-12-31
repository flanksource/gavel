package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/properties"
	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/cmd/gavel/fixtureargs"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/pullrequest"
	"github.com/flanksource/gavel/internal/yamldiag"
	"github.com/flanksource/gavel/pageruntime/pageexport"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/verify"
	"github.com/flanksource/gavel/workspace"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

func runFixtures(cmd *cobra.Command, args []string) (runError error) {
	defer func() {
		var diagnostic *yamldiag.Error
		if errors.As(runError, &diagnostic) {
			cmd.SilenceErrors = true
		}
	}()
	if fixturesSchema {
		return writeFixturesSchema(os.Stdout)
	}
	if err := fixturesUI.validate(); err != nil {
		return err
	}
	if len(fixturesEvents) > 0 && (fixturesUI.UI || fixturesRemote.active()) {
		return fmt.Errorf("--event runs a fixture once, here in the terminal; it cannot be combined with --ui or --remote")
	}
	if fixturesRemote.active() {
		return runFixturesRemote(cmd, args)
	}

	wd, err := getWorkingDir(cmd.Context())
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}
	runnerOpts, err := localFixtureOptions(cmd, wd, args)
	if err != nil {
		return err
	}
	dirs, err := workspace.From(cmd.Context())
	if err != nil {
		return err
	}
	resumed, err := fixtureResumeFlags{FromStep: fixturesFromStep, FromRun: fixturesFromRun, Files: args, Dirs: dirs}.resume()
	if err != nil {
		return err
	}
	runnerOpts.Params = resumed.withParams(runnerOpts.Params)
	command, err := fixtureCommand(cmd)
	if err != nil {
		return err
	}
	pageRuntime, err := pageRuntimeOptions(wd, false)
	if err != nil {
		return err
	}
	// Chrome and the runtime hosts start on the first runtime-mode export only.
	exporter := pageexport.New(pageRuntime)
	defer func() { runError = errors.Join(runError, exporter.Close()) }()
	runnerOpts.PageExporter = exporter
	runOpts, detach := fixtureUIRunOptions(fixtureUIRunRequest{Runner: runnerOpts, UI: fixturesUI, Resume: resumed.Resume, Command: command})
	runOpts.Dirs = dirs
	if fixturesUI.UI {
		if !fixturesUI.Edit {
			if err := splitEventFixtures(&runOpts, detach); err != nil {
				return err
			}
		}
		_, err = runTests(runOpts, detach)
		return err
	}
	if runnerOpts.Prompter, err = fixtureTerminalPrompter(cmd.Context(), wd); err != nil {
		return err
	}
	runnerOpts.Resume = resumed.Resume
	return runTerminalFixtures(runOpts)
}

func fixtureBenchmarkLimits(cmd *cobra.Command) (fixtures.BenchmarkLimits, error) {
	limits := fixtures.BenchmarkLimits{MaxDurationMS: float64(fixturesMaxTime) / 1e6,
		MaxSQLDurationMS: float64(fixturesMaxSQLTime) / 1e6, MaxSQLQueryMS: float64(fixturesMaxSQLQuery) / 1e6}
	for _, item := range []struct {
		name  string
		value float64
	}{{"max-time", limits.MaxDurationMS}, {"max-sql-time", limits.MaxSQLDurationMS}, {"max-sql-query", limits.MaxSQLQueryMS}} {
		if cmd.Flags().Changed(item.name) && item.value <= 0 {
			return fixtures.BenchmarkLimits{}, fmt.Errorf("--%s requires a positive duration", item.name)
		}
	}
	if cmd.Flags().Changed("max-deviation-pct") {
		limits.MaxDeviationPct = &fixturesMaxDeviationPct
	}
	if cmd.Flags().Changed("max-sql-queries") {
		limits.MaxSQLQueries = &fixturesMaxSQLQueries
	}
	if cmd.Flags().Changed("max-slow-sql") {
		limits.MaxSlowSQL = &fixturesMaxSlowSQL
	}
	for _, item := range []struct {
		flag  string
		value string
		dest  *uint64
	}{{"max-memory", fixturesMaxMemory, &limits.MaxRSSBytes}, {"max-io-read", fixturesMaxIORead, &limits.MaxDiskReadBytes}, {"max-io-write", fixturesMaxIOWrite, &limits.MaxDiskWriteBytes}} {
		if item.value == "" {
			continue
		}
		bytes, err := properties.ParseBytes(item.value)
		if err != nil || bytes <= 0 {
			return fixtures.BenchmarkLimits{}, fmt.Errorf("--%s requires a positive byte size: %q", item.flag, item.value)
		}
		*item.dest = uint64(bytes)
	}
	return limits, nil
}

func localFixtureOptions(cmd *cobra.Command, wd string, args []string) (*fixtures.RunnerOptions, error) {
	executablePath, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("failed to get executable path: %w", err)
	}

	cfg, err := verify.LoadGavelConfig(wd)
	if err != nil {
		return nil, fmt.Errorf("load .gavel.yaml: %w", err)
	}

	defaultTraces, err := fixtures.ParseTraces(fixturesTraces)
	if err != nil {
		return nil, fmt.Errorf("--traces: %w", err)
	}
	limits, err := fixtureBenchmarkLimits(cmd)
	if err != nil {
		return nil, err
	}
	runtime, runtimeArgs, err := cfg.RuntimeFor("test", "fixture", processruntime.Options{})
	if err != nil {
		return nil, err
	}
	archive, err := verify.OpenWorkspaceStorage(cmd.Context(), wd)
	if err != nil {
		return nil, err
	}
	params, err := fixtureRunParams(fixturesParamsFile, append(slices.Clone(fixturesParams), fixtureParamFlagValues(cmd)...))
	if err != nil {
		return nil, err
	}
	events, err := fixtureRunEvents(fixturesEvents, time.Now())
	if err != nil {
		return nil, err
	}
	// Fixture paths on the command line resolve against the process cwd, not
	// --work-dir, so relative --include paths do too.
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("working directory: %w", err)
	}
	runnerOpts := fixtures.RunnerOptions{
		Params:         params,
		Events:         events,
		TraceArchive:   archive,
		ProcessRuntime: runtime,
		Args:           runtimeArgs,
		Context:        aiuse.With(cmd.Context(), &aiuse.Meter{}),
		Paths:          args,
		Includes:       fixtureargs.AbsoluteIncludes(fixturesIncludes, cwd),
		IncludesOrigin: "--" + fixtureargs.IncludeFlag,
		ResolveSpec:    fixtureSpecResolver(wd, cfg),
		Format:         clicky.Flags.ResolveFormat(),
		NoColor:        clicky.Flags.NoColor,
		WorkDir:        wd,
		MaxWorkers:     fixtureMaxWorkers(cmd),
		Logger:         logger.StandardLogger(),
		ExecutablePath: executablePath,
		UpdateGolden:   fixturesUpdateGolden,
		DefaultTraces:  defaultTraces,
		Benchmark:      fixturesBenchmark,
		Baseline:       fixturesBaseline,
		Profile:        fixturesProfile,
		Limits:         limits,
		Records:        fixturesRecords,
		FacetRuntime:   fixturesFacetRuntime,
		Display: lo.ToPtr(fixtures.DisplayOptionsForVerbosity(clicky.Flags.LevelCount, fixtures.DisplayOptions{
			ShowPassed: fixturesShowPassed,
			ShowStdout: fixtures.ParseOutputMode(fixturesShowStdout),
			ShowStderr: fixtures.ParseOutputMode(fixturesShowStderr),
		}, cmd.Flags().Changed("show-stdout"), cmd.Flags().Changed("show-stderr"))),
	}
	if fixturesAllowWrites {
		runnerOpts.Context = pullrequest.WithMutations(runnerOpts.Context)
	}
	runners, err := newRunnerResolver(wd)
	if err != nil {
		return nil, fmt.Errorf("remote runners: %w", err)
	}
	runnerOpts.Runners = runners
	return &runnerOpts, nil
}

func runTerminalFixtures(runOpts testrunner.RunOptions) error {
	runnerOpts := runOpts.FixtureRunner
	runner, err := fixtures.NewRunner(*runnerOpts)
	if err != nil {
		return fmt.Errorf("failed to create fixture runner: %w", err)
	}

	started := time.Now().UTC()
	reporter, err := startRunStatus(runOpts.Dirs)
	if err != nil {
		return err
	}
	clickytask.SetLiveRenderer(fixtureLiveRenderer{})
	defer clickytask.SetLiveRenderer(nil)
	tree, runErr := runner.Run()
	runErr = errors.Join(runErr, reporter.Stop())
	if tree != nil {
		if err := saveFixtureRun(finishedRun{Opts: runOpts, Started: started, Err: runErr}, runner, tree); err != nil {
			runErr = errors.Join(runErr, err)
		}
		if runner.BenchmarkReport() != nil && strings.EqualFold(runnerOpts.Format, "json") {
			data, err := os.ReadFile(runner.BenchmarkReport().Path)
			if err != nil {
				return fmt.Errorf("read fixture benchmark snapshot: %w", err)
			}
			if _, err := os.Stdout.Write(append(data, '\n')); err != nil {
				return fmt.Errorf("write fixture benchmark snapshot: %w", err)
			}
		} else if len(tree.Children) == 1 {
			fmt.Println(clicky.MustFormat(*tree.Children[0]))
		} else {
			fmt.Println(clicky.MustFormat(*tree))
		}
		if runner.BenchmarkReport() != nil && !strings.EqualFold(runnerOpts.Format, "json") {
			fmt.Println(clicky.MustFormat(*runner.BenchmarkReport()))
		}
	}
	return runErr
}

// fixtureMaxWorkers resolves fixture parallelism from --max-concurrent, but only
// when it was actually typed. Inheriting the process-wide task default
// would make `gavel fixtures run` parallel while
// `gavel test` runs the same files serially, which is how a suite pinned to one
// worker ends up racing depending on which entry point invoked it.
func fixtureMaxWorkers(cmd *cobra.Command) int {
	if cmd.Flags().Changed("max-concurrent") {
		return clicky.Flags.MaxConcurrent
	}
	return 0
}
