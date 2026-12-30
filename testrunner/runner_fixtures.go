package testrunner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// resolveFixtureGlobs decides whether fixtures should run and with which globs.
// Returns nil when fixtures are disabled (neither the --fixtures flag nor
// .gavel.yaml fixtures.enabled is set) or the run is a pushed job of packages,
// whose sender runs them. Flag-supplied globs take precedence
// over config; config takes precedence over the default glob.
func resolveFixtureGlobs(opts RunOptions) []string {
	if opts.ExactPackages || opts.OptionFields["fixtures"] && !opts.Fixtures {
		return nil
	}
	cfg, err := verify.LoadGavelConfig(opts.runtimeWorkDir())
	if err != nil {
		logger.Warnf("failed to load .gavel.yaml for fixture config: %v", err)
	}
	if !opts.Fixtures && !cfg.Fixtures.Enabled {
		return nil
	}
	if configured := cfg.TestOptionsFor("").Fixtures; configured != nil && !*configured && !opts.OptionFields["fixtures"] {
		return nil
	}
	if len(opts.FixtureFiles) > 0 {
		return opts.FixtureFiles
	}
	return cfg.Fixtures.ResolvedFiles()
}

// discoverFixtures resolves globs against workDir, then limits matches to the
// supplied starting paths. Discovery is gitignore-aware and stops at nested
// checkouts, so a scratch worktree holding a full copy of the repo doesn't
// double-run every fixture.
func discoverFixtures(workDir string, startingPaths []string, globs []string) ([]string, error) {
	if len(globs) == 0 {
		return nil, nil
	}
	matches, err := utils.GlobFilesBounded(workDir, globs)
	if err != nil || len(startingPaths) == 0 {
		return matches, err
	}

	roots := make([]string, 0, len(startingPaths))
	for _, startingPath := range startingPaths {
		root := startingPath
		if !filepath.IsAbs(root) {
			root = filepath.Join(workDir, root)
		}
		root, err := filepath.Abs(root)
		if err != nil {
			return nil, fmt.Errorf("resolve fixture starting path %q: %w", startingPath, err)
		}
		roots = append(roots, root)
	}

	filtered := make([]string, 0, len(matches))
	for _, match := range matches {
		for _, root := range roots {
			if utils.IsWithin(match, root) {
				filtered = append(filtered, match)
				break
			}
		}
	}
	return filtered, nil
}

func (t *TestOrchestrator) runDiscoveredFixtures(globs []string) ([]parsers.Test, error) {
	opts := t.RunOptions
	fixtureFiles, err := discoverFixtures(opts.WorkDir, opts.StartingPaths, globs)
	if err != nil {
		return nil, err
	}
	declares := func(file string) bool {
		runner, err := fixtures.NewRunner(opts.withFixtureForms(fixtures.RunnerOptions{Paths: []string{file}, WorkDir: opts.WorkDir, Logger: logger.StandardLogger()}))
		if err == nil {
			_, err = runner.Parse()
		}
		// A file that doesn't parse fails the shard that runs it.
		return !errors.Is(err, fixtures.ErrNoFixtures)
	}
	if fixtureFiles, err = t.ownFixtures(fixtureFiles, declares); err != nil {
		return nil, err
	}
	if len(fixtureFiles) == 0 {
		return nil, nil
	}

	execPath, err := os.Executable()
	if err != nil {
		return nil, err
	}
	// A run sharing its caller's trace host leaves archiving the store to that caller.
	var archive blob.Store
	if opts.TraceHost == nil {
		ctx := opts.Context
		if ctx == nil {
			ctx = context.Background()
		}
		if archive, err = verify.OpenWorkspaceStorage(ctx, opts.WorkDir); err != nil {
			return nil, err
		}
	}
	var tests []parsers.Test
	for _, file := range fixtureFiles {
		fixtureTests, err := t.runFixtureRunner(opts.withFixtureForms(fixtures.RunnerOptions{Context: opts.Context, ProcessRuntime: opts.fixtureRuntime(), Paths: []string{file}, WorkDir: opts.WorkDir, Logger: logger.StandardLogger(), ExecutablePath: execPath, TraceHost: opts.TraceHost, ProcessTrace: opts.ProcessTrace, TraceArchive: archive}), filepath.Dir(file))
		// A broad discovery glob also matches markdown that only supports
		// fixtures (shared templates, notes); such a file is not a fixture file.
		if errors.Is(err, fixtures.ErrNoFixtures) {
			logger.Debugf("fixture discovery: %s declares no fixtures, skipping", file)
			continue
		}
		if errors.Is(err, fixtures.ErrNeedsEvents) {
			tests = append(tests, parsers.Test{Name: filepath.Base(file), Framework: parsers.Fixture, File: file, Skipped: true,
				Message: "started by events (on:), so gavel test does not run it: use gavel fixtures --ui or --event"})
			continue
		}
		tests = append(tests, fixtureTests...)
		if err != nil {
			return tests, err
		}
	}
	return tests, nil

}

func (t *TestOrchestrator) runFixtureRunner(runnerOpts fixtures.RunnerOptions, configDir string) ([]parsers.Test, error) {
	streamer := t.streamer
	onProgress, onReport := t.FixtureBenchmarkProgress, t.FixtureBenchmarkResult
	config, err := verify.LoadGavelConfig(configDir)
	if err != nil {
		return nil, err
	}
	if framework := config.Test.Frameworks["fixture"]; framework.Enabled != nil && !*framework.Enabled {
		return nil, nil
	}
	var runtimeArgs []string
	configured := *t
	configured.Runtime = runnerOpts.ProcessRuntime
	runnerOpts.ProcessRuntime, runtimeArgs, err = configured.configuredRuntime(config, parsers.Fixture)
	if err != nil {
		return nil, err
	}
	runnerOpts.Args = append(runtimeArgs, runnerOpts.Args...)
	// The runner's display options prune passing results from its tree, but
	// every result is merged into the tests; RunOptions' Show* filter them.
	runnerOpts.Display = nil
	if streamer != nil || onProgress != nil {
		upstream := runnerOpts.ProgressSink
		runnerOpts.ProgressSink = func(ctx context.Context, snapshot fixtures.ExecutionSnapshot) error {
			if upstream != nil {
				if err := upstream(ctx, snapshot); err != nil {
					return err
				}
			}
			if streamer != nil {
				tests, err := executionSnapshotToTests(snapshot)
				if err != nil {
					return err
				}
				streamer.UpdateFixtures(tests)
			}
			if onProgress != nil {
				onProgress(snapshot)
			}
			return nil
		}
	}

	runner, err := fixtures.NewRunner(runnerOpts)
	if err != nil {
		return nil, fmt.Errorf("failed to create fixture runner: %w", err)
	}
	if t.DryRun {
		tree, err := runner.Parse()
		if err != nil {
			return nil, err
		}
		printFixtureDryRun(tree, runnerOpts)
		return nil, nil
	}

	result, err := runner.Run()
	if onReport != nil {
		onReport(runner.BenchmarkReport())
	}

	if result == nil {
		return nil, err
	}
	tests, projectErr := FixtureRunTests(runner, result, runnerOpts.WorkDir)
	if projectErr != nil {
		return tests, errors.Join(err, projectErr)
	}
	if streamer != nil {
		streamer.UpdateFixtures(tests)
	}
	return tests, err
}

func fixtureNodeToTests(node *fixtures.FixtureNode) []parsers.Test {
	return fixtureNodeToTestsWithFile(node, "")
}

func fixtureNodeToTestsWithFile(node *fixtures.FixtureNode, inheritedFile string) []parsers.Test {
	fixtureFile := fixtureNodeFile(node, inheritedFile)
	if node.Results != nil {
		r := node.Results
		t := parsers.Test{
			Name:      node.Name,
			Framework: parsers.Fixture,
			File:      fixtureFile,
			Line:      fixtureNodeLine(node),
			EndLine:   fixtureNodeEndLine(node),
			Duration:  r.Duration,
			Stdout:    r.Stdout,
			Stderr:    r.Stderr,
			Log:       r.Log,
			Failed:    r.Status == task.StatusFAIL || r.Status == task.StatusFailed || r.Status == task.StatusERR,
			Passed:    r.Status == task.StatusPASS || r.Status == task.StatusSuccess,
			Warned:    r.Status == task.StatusWarning,
			Message:   r.Error,
			Context: parsers.FixtureContext{
				Command:       r.Command,
				ExitCode:      r.ExitCode,
				CWD:           r.CWD,
				CELExpression: r.CELExpression,
				CELTrace:      r.CELTrace,
				CELVars:       r.CELVars,
				Expected:      r.Expected,
				Actual:        r.Actual,
				Traces:        r.Traces,
			},
		}
		if detail := fixtures.ResultDetail(r); detail != nil {
			t.Detail = fixtureDetail(detail)
		}
		// A step's own result children — a query step's findings — are part of
		// what it reports, so they become the test's children. The Runner moves
		// them onto the node (attachResult); RunNodes leaves them on the result.
		for _, child := range append(append([]*fixtures.FixtureNode{}, node.Children...), r.Children...) {
			t.Children = append(t.Children, fixtureNodeToTestsWithFile(child, fixtureFile)...)
		}
		if r.Profile != nil {
			t.FixtureProfile = &parsers.FixtureProfile{
				Scope: r.Profile.Scope, PID: r.Profile.PID, SampleCount: r.Profile.SampleCount,
				PeakCPUPercent: r.Profile.PeakCPUPercent, PeakMemoryPercent: r.Profile.PeakMemoryPercent,
				PeakRSSBytes: r.Profile.PeakRSSBytes,
			}
			if r.Profile.DiskIO != nil {
				t.FixtureProfile.DiskIO = &parsers.ProfileDiskIO{
					DiskReadBytes: r.Profile.DiskIO.DiskReadBytes, DiskWriteBytes: r.Profile.DiskIO.DiskWriteBytes,
					SampleCount: r.Profile.DiskIO.SampleCount, MissingProcesses: r.Profile.DiskIO.MissingProcesses,
				}
			}
		}
		if r.SQLProfile != nil {
			t.SQLProfile = &parsers.SQLProfile{
				Path: r.SQLProfile.Path, QueryCount: r.SQLProfile.QueryCount,
				SlowQueryCount:  r.SQLProfile.SlowQueryCount,
				TotalDurationMS: r.SQLProfile.TotalDurationMS, MaxQueryMS: r.SQLProfile.MaxQueryMS,
			}
			for _, statement := range r.SQLProfile.Statements {
				t.SQLProfile.Statements = append(t.SQLProfile.Statements, parsers.SQLProfileStatement{
					SQL: statement.SQL, Params: statement.Params, DurationMS: statement.DurationMS,
					Rows: statement.Rows, Slow: statement.Slow, Error: statement.Error,
				})
			}
		}
		return []parsers.Test{t}
	}

	var children parsers.Tests
	for _, child := range node.Children {
		children = append(children, fixtureNodeToTestsWithFile(child, fixtureFile)...)
	}

	if node.Type == fixtures.FileNode || node.Type == fixtures.SectionNode {
		failed := false
		for _, child := range children {
			if child.Failed || child.Sum().Failed > 0 {
				failed = true
				break
			}
		}
		return []parsers.Test{{
			Name:      node.Name,
			Framework: parsers.Fixture,
			File:      fixtureFile,
			Line:      fixtureNodeLine(node),
			Children:  children,
			Failed:    failed,
		}}
	}
	return children
}

func fixtureNodeFile(node *fixtures.FixtureNode, inherited string) string {
	if node == nil || node.Origin == nil || node.Origin.File == "" {
		return inherited
	}
	if inherited != "" && !filepath.IsAbs(node.Origin.File) {
		return inherited
	}
	return node.Origin.File
}

func fixtureNodeLine(node *fixtures.FixtureNode) int {
	if node == nil || node.Origin == nil {
		return 0
	}
	return node.Origin.Line
}

func fixtureNodeEndLine(node *fixtures.FixtureNode) int {
	if node == nil || node.Origin == nil {
		return 0
	}
	return node.Origin.EndLine
}
