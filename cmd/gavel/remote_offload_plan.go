package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/git/changeset"
	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/runconfig"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// planTestOffload plans a `gavel test` run's remote share: its detected
// frameworks, and its linters under --lint. Detection only runs when remote
// rules or --remote are configured.
func planTestOffload(opts testrunner.RunOptions, cfg verify.RemoteConfig) (*remoteOffload, error) {
	if !offloadConfigured(opts.NoRemote, opts.Remote, cfg) {
		return nil, nil
	}
	detected, err := testrunner.DetectFrameworks(opts)
	if err != nil {
		return nil, fmt.Errorf("remote offload: %w", err)
	}
	linterNames, err := detectTestLinters(opts)
	if err != nil {
		return nil, err
	}
	changed, noWork, err := offloadChangedFiles(opts.Context, opts.Selection, opts.WorkDir)
	if err != nil || noWork {
		return nil, err
	}
	testJob, lintJob, err := testOffloadJobs(opts)
	outside, err := outsideRepository(err)
	if err != nil {
		return nil, err
	}
	var failed map[parsers.Framework][]parsers.Test
	if opts.Failed != "" {
		if failed, err = testrunner.FailedTestsByFramework(opts.Dirs.StateRoot, opts.Failed); err != nil {
			return nil, err
		}
	}
	o, err := planOffload(offloadRequest{Config: cfg, Force: opts.Remote, GitRoot: opts.Dirs.GitRoot, StateRoot: opts.Dirs.StateRoot,
		Frameworks: frameworkNames(detected), Linters: linterNames, Changed: changed, TestJob: testJob, LintJob: lintJob, Failed: failed,
		WorkDir: opts.WorkDir, Cache: opts.Dirs.User.Cache, LocalTests: cmp.Or(outside.reason(), unroutedTests(opts)), LocalLint: outside.reason()})
	if err != nil || o == nil {
		return nil, err
	}
	return o.prepare(opts.WorkDir, outside, unsupportedTestSelectors(opts))
}

// outsideError is a path no runner's checkout has.
type outsideError struct{ path, root string }

func (e *outsideError) Error() string {
	return fmt.Sprintf("remote offload: path %s is outside %s; pass --no-remote to run it locally", e.path, e.root)
}

func (e *outsideError) reason() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("path %s is outside %s", e.path, e.root)
}

// outsideRepository sets an *outsideError apart from the errors that fail a run
// wherever its work goes.
func outsideRepository(err error) (*outsideError, error) {
	var outside *outsideError
	if errors.As(err, &outside) {
		return outside, nil
	}
	return nil, err
}

// prepare finds o's runners. Paths and options a runner cannot take refuse only
// work assigned to one: the router keeps such work here.
func (o *remoteOffload) prepare(workDir string, outside *outsideError, unsupported []string) (*remoteOffload, error) {
	resolver, err := newRunnerResolver(workDir)
	if err != nil {
		return nil, fmt.Errorf("remote offload: %w", err)
	}
	o.runners, o.usage = resolver, runner.NewStatusSource(resolver)
	if len(o.frameworks)+len(o.linters) == 0 {
		return o, nil
	}
	if outside != nil {
		return nil, outside
	}
	return o, rejectUnsupported(unsupported)
}

// unroutedTests is why the router must keep a run's tests on this machine, ""
// when it need not: a shard carries whole packages and only their results.
func unroutedTests(opts testrunner.RunOptions) string {
	switch {
	case opts.UIRExport != "":
		return "--uir-export needs their coverage"
	case opts.CoverDir != "":
		return "their coverage is collected here"
	case opts.Failed != "":
		return "--failed runs single tests"
	case opts.TestTimeout > 0:
		return "a runner does not get --test-timeout"
	}
	for _, path := range opts.StartingPaths {
		path = strings.TrimSuffix(filepath.ToSlash(path), "/...")
		if !filepath.IsAbs(path) {
			path = filepath.Join(opts.WorkDir, path)
		}
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			return "the run is limited to test files"
		}
	}
	return ""
}

// preview readies the router to show where a dry run's work would go.
func (o *remoteOffload) preview(ctx context.Context) router.Dispatcher {
	if o == nil {
		return nil
	}
	if o.ctx = ctx; ctx == nil {
		o.ctx = context.Background()
	}
	return o.dispatcher()
}

// testOffloadJobs are the selectors a `gavel test` run's remote jobs carry:
// the test job's paths, focus and arguments, and the --lint job's lint work
// dirs. planOffload gives each test job its own --failed tests.
func testOffloadJobs(opts testrunner.RunOptions) (testJob, lintJob job.Job, err error) {
	root := opts.Dirs.GitRoot
	testJob = job.Job{Tags: opts.Tags, PassThrough: opts.PassThroughArgs, Focus: opts.Focus, ExtraArgs: opts.ExtraArgs, Bench: opts.Bench}
	testJob.Cell, testJob.Shard, testJob.NoMatrix, testJob.NoRecurse = opts.Cell, opts.Shard, opts.NoMatrix, !opts.Recursive
	testJob.AssignedFrameworks = !opts.OptionFields["framework"] || opts.Cell != ""
	if opts.Timeout > 0 {
		testJob.Timeout = opts.Timeout.String()
	}
	if testJob.Paths, err = offloadRelPaths(root, opts.WorkDir, opts.StartingPaths); err != nil {
		return testJob, lintJob, err
	}
	lintJob = job.Job{Tags: opts.Tags, Timeout: testLintOptions(opts, opts.WorkDir).Timeout}
	if len(opts.StartingPaths) > 0 {
		dirs, err := offloadRelPaths(root, opts.WorkDir, lintWorkDirs(opts.WorkDir, opts.StartingPaths))
		lintJob.Paths = slices.DeleteFunc(dirs, func(dir string) bool { return dir == "." })
		return testJob, lintJob, err
	}
	return testJob, lintJob, nil
}

// planLintOffload plans a `gavel lint` run's remote share. --failed must
// already be narrowed (lint.NarrowToFailed) into explicit linters and files,
// which reach the runner as its linters and paths.
func planLintOffload(opts LintOptions) (*remoteOffload, error) {
	cfg, err := verify.LoadGavelConfig(opts.WorkDir)
	if err != nil {
		return nil, fmt.Errorf("load .gavel.yaml: %w", err)
	}
	if !offloadConfigured(opts.NoRemote, opts.Remote, cfg.Remote) {
		return nil, nil
	}
	if opts.Failed != "" {
		return nil, fmt.Errorf("remote offload: --failed %s was not narrowed to linters and files before planning", opts.Failed)
	}
	detected, err := lint.DetectLinters(opts)
	if err != nil {
		return nil, fmt.Errorf("remote offload: %w", err)
	}
	changed, noWork, err := offloadChangedFiles(opts.Context, opts.Selection, opts.WorkDir)
	if err != nil || noWork {
		return nil, err
	}
	paths, err := offloadRelPaths(opts.Dirs.GitRoot, opts.WorkDir, opts.Files)
	outside, err := outsideRepository(err)
	if err != nil {
		return nil, err
	}
	o, err := planOffload(offloadRequest{Config: cfg.Remote, Force: opts.Remote, GitRoot: opts.Dirs.GitRoot, StateRoot: opts.Dirs.StateRoot,
		Linters: detected, Changed: changed,
		LintJob: job.Job{Tags: opts.Tags, Timeout: opts.Timeout, Paths: paths, PassThrough: opts.PassThroughArgs},
		WorkDir: opts.WorkDir, Cache: opts.Dirs.User.Cache, LocalLint: cmp.Or(outside.reason(), unroutedLint(opts))})
	if err != nil || o == nil {
		return nil, err
	}
	return o.prepare(opts.WorkDir, outside, unsupportedLintSelectors(opts))
}

// unroutedLint is why the router must keep a run's linters on this machine, ""
// when it need not. A runner reads what .gavel.yaml sets from its own checkout,
// but is not told of these flags.
func unroutedLint(opts LintOptions) string {
	kept := unsupportedLintSelectors(opts)
	for _, flag := range []string{"exclude", "ignore", "generated", "schema", "remote-schemas", "no-lint-cache"} {
		if opts.OptionFields[flag] {
			kept = append(kept, "--"+flag)
		}
	}
	if len(kept) == 0 {
		return ""
	}
	return "a runner does not get " + strings.Join(kept, ", ")
}

// offloadRelPaths turns paths, relative to dir unless absolute, into the
// slash-separated paths relative to the offload git root a runner's checkout
// resolves them against. A path outside the root fails.
func offloadRelPaths(gitRoot, dir string, paths []string) ([]string, error) {
	var rel []string
	for _, p := range paths {
		abs := p
		if !filepath.IsAbs(p) {
			abs = filepath.Join(dir, p)
		}
		r, err := filepath.Rel(gitRoot, abs)
		if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
			return nil, &outsideError{path: p, root: gitRoot}
		}
		rel = append(rel, filepath.ToSlash(r))
	}
	return rel, nil
}

// withFailedTests gives a test job the --failed tests of its frameworks (failed
// is nil without --failed; the runner has none of this checkout's run
// history). ok is false when none of them failed: the job has nothing to re-run.
func withFailedTests(j *job.Job, failed map[parsers.Framework][]parsers.Test) (ok bool, err error) {
	if failed == nil {
		return true, nil
	}
	var tests []parsers.Test
	for _, name := range j.Frameworks {
		framework, err := parsers.ParseFramework(name)
		if err != nil {
			return false, fmt.Errorf("remote offload: %w", err)
		}
		tests = append(tests, failed[framework]...)
	}
	if len(tests) == 0 {
		return false, nil
	}
	j.Failed, err = json.Marshal(testui.Snapshot{Tests: tests})
	return err == nil, err
}

// detectTestLinters is the linters `gavel test --lint` would run across its
// lint work dirs; none without --lint.
func detectTestLinters(opts testrunner.RunOptions) ([]string, error) {
	var names []string
	if !opts.Lint {
		return nil, nil
	}
	for _, dir := range lintWorkDirs(opts.WorkDir, opts.StartingPaths) {
		detected, err := lint.DetectLinters(testLintOptions(opts, dir))
		if err != nil {
			return nil, fmt.Errorf("remote offload: %w", err)
		}
		names = appendNew(names, detected...)
	}
	return names, nil
}

// testLintOptions are the lint options `gavel test --lint` runs each lint
// work dir with.
func testLintOptions(opts testrunner.RunOptions, dir string) LintOptions {
	timeout := ""
	if opts.LintTimeout > 0 {
		timeout = opts.LintTimeout.String()
	}
	lintOpts := LintOptions{
		WorkDir: dir, Selection: opts.Selection, Tags: opts.Tags,
		Timeout: timeout, Runtime: opts.Runtime, ConfigDir: opts.WorkDir,
		Context: opts.Context, Prepare: opts.Prepare, Preparation: opts.Preparation, Dirs: opts.Dirs,
	}
	if opts.Ref != "" {
		lintOpts.OptionFields = withoutRefConflicts(runconfig.Present(lintOpts))
	}
	return lintOpts
}

// offloadChangedFiles resolves an active change selection to the repo-relative
// files a remote run is limited to. noWork reports a selection with no files:
// the local run then reports there is nothing to do and nothing is offloaded.
func offloadChangedFiles(ctx context.Context, selection *changeset.Selection, dir string) (files []string, noWork bool, err error) {
	if !selection.Active() {
		return nil, false, nil
	}
	selected, err := selection.Resolve(ctx, dir)
	if err != nil {
		return nil, false, fmt.Errorf("remote offload: %w", err)
	}
	files = selected.Paths(selected.Root)
	return files, len(files) == 0, nil
}

// unsupportedTestSelectors are the options a remote job cannot carry because
// they write local files or local outputs.
func unsupportedTestSelectors(opts testrunner.RunOptions) []string {
	if opts.UIRExport != "" {
		return []string{"--uir-export"}
	}
	return nil
}

func unsupportedLintSelectors(opts LintOptions) []string {
	var out []string
	add := func(set bool, name string) {
		if set {
			out = append(out, name)
		}
	}
	add(opts.Fix, "--fix")
	add(resolveAIFix(opts), "--ai-fix/--yes")
	return out
}

func rejectUnsupported(selectors []string) error {
	if len(selectors) == 0 {
		return nil
	}
	return fmt.Errorf("remote offload cannot carry %s to a runner; pass --no-remote to run locally", strings.Join(selectors, ", "))
}

func frameworkNames(frameworks []parsers.Framework) []string {
	names := make([]string, len(frameworks))
	for i, framework := range frameworks {
		names[i] = string(framework)
	}
	return names
}

// subtractNames returns the names in detected that remote does not hold.
func subtractNames(detected, remote []string) []string {
	return slices.DeleteFunc(slices.Clone(detected), func(name string) bool { return slices.Contains(remote, name) })
}

func appendNew(into []string, names ...string) []string {
	for _, name := range names {
		if !slices.Contains(into, name) {
			into = append(into, name)
		}
	}
	return into
}

func remoteNodeName(runner string) string { return "remote:" + runner }

// remoteTestTree puts a runner's tests under one remote:<runner> node whose
// status rolls up its children, dropping the remote UI's live task
// pseudo-tests.
func remoteTestTree(runner string, tests []parsers.Test) parsers.Test {
	node := parsers.Test{Name: remoteNodeName(runner), Package: remoteNodeName(runner)}
	for _, test := range tests {
		if test.Framework != parsers.Framework("task") {
			node.Children = append(node.Children, test)
		}
	}
	return rolledUp(node)
}

// rolledUp gives a node the status of its children.
func rolledUp(node parsers.Test) parsers.Test {
	sum := node.Sum()
	node.Pending, node.Failed, node.Passed, node.Skipped = false, false, false, false
	switch {
	case sum.Pending+sum.Running > 0:
		node.Pending = true
	case sum.Failed > 0:
		node.Failed = true
	case sum.Passed > 0:
		node.Passed = true
	case sum.Skipped > 0:
		node.Skipped = true
	}
	return node
}

// checkRemoteResult fails a job whose runner reported an error, ran no tests
// for a test job that selected none by change, or exited non-zero without a
// failing result to show for it.
func checkRemoteResult(j job.Job, result remoteJobResult) error {
	snapshot := result.snapshot
	if snapshot.Error != "" {
		return errors.New(snapshot.Error)
	}
	failed := parsers.Tests(snapshot.Tests).Sum().Failed > 0 || linters.HasFailures(snapshot.Lint)
	if j.Kind == job.KindTest && len(j.ChangedFiles) == 0 && !j.Packages && len(remoteTestTree("", snapshot.Tests).Children) == 0 {
		return errors.New("ran no tests")
	}
	if result.exitCode > 0 && !failed {
		return fmt.Errorf("exited %d without a failing result", result.exitCode)
	}
	return nil
}

func lintProgress(results []*linters.LinterResult) (done, total int) {
	for _, result := range results {
		if !result.InFlight() {
			done++
		}
	}
	return done, len(results)
}

// rebaseRemotePaths rewrites the runner's checkout paths in a snapshot's tests
// and lint results to the local git root, so failures point at local files.
func rebaseRemotePaths(snapshot *testui.Snapshot, localRoot string) {
	if snapshot.Git == nil || snapshot.Git.Root == "" || localRoot == "" || snapshot.Git.Root == localRoot {
		return
	}
	from := snapshot.Git.Root
	rebaseTestPaths(snapshot.Tests, from, localRoot)
	for _, result := range snapshot.Lint {
		if result == nil {
			continue
		}
		result.WorkDir = runnerapi.RebasePath(result.WorkDir, from, localRoot)
		for i := range result.Violations {
			result.Violations[i].File = runnerapi.RebasePath(result.Violations[i].File, from, localRoot)
		}
	}
	snapshot.Git.Root = localRoot
}

func rebaseTestPaths(tests []parsers.Test, from, to string) {
	for i := range tests {
		tests[i].WorkDir = runnerapi.RebasePath(tests[i].WorkDir, from, to)
		tests[i].File = runnerapi.RebasePath(tests[i].File, from, to)
		rebaseTestPaths(tests[i].Children, from, to)
	}
}
