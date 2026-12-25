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
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/commons/logger"
	_ "github.com/flanksource/gavel/fixtures/kinds/all"
	"github.com/flanksource/gavel/internal/webassets"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/testrunner/ui/queryapp"
	"github.com/flanksource/gavel/verify"
	"github.com/spf13/cobra"
)

var (
	uiServer   *testui.Server
	uiListener net.Listener
)

// holdFailedRunUI keeps a failed run's --ui dashboard up, like a passing
// run's: it publishes the run error, marks the run done and holds (serves
// until stopped, or detaches) so the run can be inspected and rerun. Without
// a UI, or when stop already ended (the run failed because it was stopped),
// it returns at once; the run's non-zero exit is the caller's.
func holdFailedRunUI(server *testui.Server, stop context.Context, runErr error, hold func()) {
	if server == nil {
		return
	}
	server.SetRunError(runErr)
	server.MarkDone()
	if stop.Err() != nil {
		logger.Infof("Run stopped; not holding its UI")
		return
	}
	hold()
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
// The pseudo-tests live in the package-level extraTests slot and are merged
// into every testrunner stream update by the recorder tee, so they stay
// visible once real tests start appearing.
func runPushHooksReportingUI(workDir string, hooks []verify.HookStep, phase string) error {
	for _, step := range hooks {
		if step.Run == "" {
			continue
		}
		name := step.Name
		if name == "" {
			name = phase
		}
		err := reportStep(phase, name, step.Run, func(out io.Writer) error {
			cmd := exec.Command("sh", "-c", step.Run)
			cmd.Dir, cmd.Stdout, cmd.Stderr = workDir, out, out
			return cmd.Run()
		})
		if err != nil {
			return fmt.Errorf("%s hook %q failed: %w", phase, name, err)
		}
	}
	return nil
}

// reportStep runs one hook or prepare step, streaming its output to stderr so
// a non-UI observer (ssh push output, a remote client) sees it live. With the
// test UI up, the step also shows as a pseudo-test that keeps its output in
// the live and in-flight snapshots.
func reportStep(phase, name, command string, run func(out io.Writer) error) error {
	logger.Infof("===== %s: %s =====", phase, name)
	if uiServer == nil {
		return run(os.Stderr)
	}
	idx := extraTests.appendRunningHook(phase, name, command)
	publishHookSnapshotToUI()
	start := time.Now()
	var buf bytes.Buffer
	runErr := run(io.MultiWriter(&buf, os.Stderr))
	extraTests.finishHook(idx, time.Since(start), buf.String(), runErr)
	publishHookSnapshotToUI()
	return runErr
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
		cell := ""
		for _, t := range items {
			if t.Cell != cell {
				cell = t.Cell
				fmt.Println(clicky.MustFormat(clicky.Text("in "+cell, "text-muted")))
			}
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
// suite-level rollups. A leaf of a test cell names it.
func collectLeaves(tests []parsers.Test, pred func(parsers.Test) bool) []parsers.Test {
	var out []parsers.Test
	var walk func(t parsers.Test, cell string)
	walk = func(t parsers.Test, cell string) {
		if t.Cell == "" {
			t.Cell = cell
		}
		if len(t.Children) == 0 {
			if pred(t) {
				out = append(out, t)
			}
			return
		}
		for _, c := range t.Children {
			walk(c, t.Cell)
		}
	}
	for _, t := range tests {
		walk(t, "")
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

// detachedUIOptions are what the detached `ui serve` child is started with:
// its wall-clock and idle deadlines, and whether it serves the dev UI.
type detachedUIOptions struct {
	AutoStop    time.Duration
	IdleTimeout time.Duration
	Dev         bool
}

// testUIOptions configures startTestUI: Addr is the interface to bind, and
// Dev serves the page from the testrunner/ui Vite dev server. ListenerFD,
// when set, serves the inherited socket instead of binding Addr (and leaves
// the browser closed: the parent that bound it announces the URL); Token is
// required on every request when set.
type testUIOptions struct {
	Context    context.Context
	Addr       string
	Dev        bool
	Writer     io.Writer
	ListenerFD int
	Token      string
}

// startTestUI serves the test UI (testui.Listen) and opens it, returning the
// listener so handoffDetachedUI can pass it to a detached child process.
func startTestUI(opts testUIOptions) (*testui.Server, net.Listener, error) {
	listen := testui.ListenOptions{Addr: opts.Addr, Title: "Test UI", Writer: opts.Writer, Open: opts.ListenerFD == 0, Token: opts.Token}
	if opts.Dev {
		proxy, err := devProxy(opts.Context, testRunnerDev, "")
		if err != nil {
			return nil, nil, err
		}
		listen.DevProxy = proxy
	} else if _, err := webassets.Resolve(); err != nil {
		return nil, nil, err
	}
	if opts.ListenerFD > 0 {
		if base := os.Getenv(remote.PushRunBaseEnv); base != "" {
			listen.BasePath, listen.ReadOnly, listen.Writer = base, true, io.Discard
			listen.Runner = os.Getenv(remote.PushRunRunnerEnv)
		}
		inherited, err := testui.InheritListener(opts.ListenerFD)
		if err != nil {
			return nil, nil, err
		}
		listen.Listener = inherited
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
	rerunOpts.Rerun = testrunner.RerunSource{WorkDir: base.WorkDir, Cell: req.Cell}
	if len(req.PackagePaths) > 0 || fixture.Resume != nil {
		// The test was in the run's shard; dealt out alone, it may land in another.
		rerunOpts.Shard = ""
	}
	rerunOpts.ExtraArgs = buildRerunArgs(req)
	rerunOpts.FixtureResume = nil
	rerunOpts.FixturePrefill = fixture.Prefill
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

func finalizeTestCommandOptions(ctx context.Context, cmd *cobra.Command, opts testrunner.RunOptions, flags testCommandFlags) (testrunner.RunOptions, bool, error) {
	opts.OptionFields = configuredFlagFields(cmd)
	if opts.Ref != "" {
		opts.OptionFields = withoutRefConflicts(opts.OptionFields)
	}
	dirs, err := commandDirs(ctx, opts.WorkDir)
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
	dirs, err = commandDirs(ctx, opts.WorkDir)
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
		dir, err = processWorkingDir()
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
	allowBareRemote(cmd)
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

// runTestCommand runs a command with `gavel test`'s flags on the working tree, or on --ref.
func runTestCommand(ctx context.Context, cmd *cobra.Command, opts testrunner.RunOptions, flags testCommandFlags) (any, error) {
	run := func(ctx context.Context, opts testrunner.RunOptions) (any, error) {
		opts.Context = ctx
		opts, detach, err := finalizeTestCommandOptions(ctx, cmd, opts, flags)
		if err != nil {
			return nil, err
		}
		return runTests(opts, detach)
	}
	if opts.Ref == "" {
		return run(ctx, opts)
	}
	paths, through, err := splitAtDash(cmd, opts.StartingPaths)
	if err != nil {
		return nil, err
	}
	return runOnRef(ctx, refRun{
		Command: cmd.Name(), Ref: opts.Ref, WorkDir: opts.WorkDir, Paths: paths,
		Conflicts: conflictsWithRef(map[string]bool{
			"changed": opts.Changed, "since": opts.Since != "", "changed-files": len(opts.ChangedFiles) > 0, "failed": opts.Failed != "",
			"pr": opts.PR != "", "ui": opts.UI, "detach": flags.Detach, "uir-export": opts.UIRExport != "", "remote": opts.Remote != "",
		}),
		Run: func(ctx context.Context, dir string, paths []string) (any, error) {
			opts.WorkDir, opts.StartingPaths = dir, append(paths, through...)
			if !cmd.Flags().Changed("prepare") {
				opts.Prepare = true
			}
			return run(ctx, opts)
		},
	})
}

func init() {
	var flags testCommandFlags
	testCmd = clicky.AddNamedCommandWithContext("test", rootCmd, testrunner.RunOptions{}, func(ctx context.Context, opts testrunner.RunOptions) (any, error) {
		return isolated(ctx, testCmd, opts.StartingPaths, func() (any, error) { return runTestCommand(ctx, testCmd, opts, flags) })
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
