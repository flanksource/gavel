package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/baseline"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/runstatus"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
	"github.com/spf13/cobra"
)

// remoteOffload runs the frameworks and linters that .gavel.yaml remote rules
// (or --remote) assign to `gavel ssh serve` runners, beside the local run. A
// nil *remoteOffload means nothing was assigned: every method is then a no-op
// and the run is local exactly as without remote rules.
type remoteOffload struct {
	gitRoot         string
	stateRoot       string // where downloaded remote results are saved
	jobs            []*remoteJob
	frameworks      []string // offloaded frameworks
	linters         []string // offloaded linters
	localFrameworks []string // detected frameworks left to run locally
	localLinters    []string // detected linters left to run locally
	ctx             context.Context
	ui              *testui.Server
	// runners resolves the jobs' runners (runner.RunJob).
	runners  runner.JobResolver
	pokes    chan struct{}
	finished chan struct{}
	// router places the work with more than one place to run; nil when there is none.
	router *offloadRouter
	// takeSnapshot is the working tree's snapshot commit, taken when first needed.
	takeSnapshot sharedCall[remote.WorkingTreeSnapshot]
	builderMu    sync.Mutex
	builderJobs  []testui.BuilderJob // of the whole run, finished or not
	workMu       sync.Mutex
	work         []testui.RemoteWork // in the order it was given out
	longestWait  slotWait
	traces       map[string]string // by RemoteWork.ID, needs workMu
	// usage reads what the run's jobs on builders use, nil when no runner has jobs.
	usage   jobReader
	watchMu sync.Mutex
	watches map[string]*builderWatch // by runner
	// connect opens a runner's session (runner.Connect).
	connect func(ctx context.Context, name string) (runnerSession, error)
}

// remoteJob is one job a runner runs (runner.RunJob): its frameworks or its
// linters, with the runner's environment in job.Env.
type remoteJob struct {
	runner string
	job    job.Job
	task   clickytask.TypedTask[remoteJobResult]
	view   testui.RemoteRunRef
	// builderJobs are what it started on a gavel-proxy builder.
	builderJobs []testui.BuilderJob
	// The rest is set for a routed shard: the session it runs in, its task's
	// name, what it is, its key among the runner's live tests, and the ID of its
	// route.
	session          runnerSession
	name, what, part string
	route            int
}

type remoteJobResult struct {
	snapshot *testui.Snapshot
	exitCode int
}

// offloadRequest is one run's input to planOffload: what it would run
// locally, and the selectors its test and lint jobs carry (TestJob and
// LintJob; planOffload sets their kind, frameworks, linters and changed files).
type offloadRequest struct {
	Config     verify.RemoteConfig
	Force      string
	GitRoot    string
	StateRoot  string
	Frameworks []string
	Linters    []string
	Changed    []string
	TestJob    job.Job
	LintJob    job.Job
	// Failed is the --failed tests by framework, nil without --failed.
	Failed map[parsers.Framework][]parsers.Test
	// The rest is for the router. LocalTests and LocalLint are why it must
	// leave tests or linters on this machine, "" when it need not.
	WorkDir, Cache        string
	LocalTests, LocalLint string
}

// allowBareRemote lets --remote go without a value, which picks the only
// configured runner; a named runner then needs --remote=<runner>.
func allowBareRemote(cmd *cobra.Command) {
	if f := cmd.Flags().Lookup("remote"); f != nil {
		f.NoOptDefVal = remote.AnyRunner
		f.Usage = "Offload every selected framework/linter to a remote runner: --remote=<runner> names one from remote.runners, a bare --remote uses the only one configured"
	}
}

func offloadConfigured(noRemote bool, force string, cfg verify.RemoteConfig) bool {
	return !noRemote && (force != "" || len(cfg.Rules) > 0 || cfg.Router != nil)
}

// planOffload assigns what a rule or --remote gives one runner alone to it, one
// test job and one lint job at most per runner, and has the router place what
// may run in several places. It returns nil when everything runs here. Under
// --failed a test job whose frameworks have no failures is not started, though
// its frameworks still leave the local share.
func planOffload(req offloadRequest) (*remoteOffload, error) {
	placements, err := remote.Place(req.Config, remote.PlanInput{
		Frameworks: req.Frameworks, Linters: req.Linters, Changed: req.Changed,
		Env: environment(), CI: os.Getenv("CI") != "", Force: req.Force,
	})
	if err != nil {
		return nil, err
	}
	o := &remoteOffload{gitRoot: req.GitRoot, stateRoot: req.StateRoot, pokes: make(chan struct{}, 1), finished: make(chan struct{})}
	o.connect = func(ctx context.Context, name string) (runnerSession, error) {
		return runner.Connect(ctx, o.runners, name)
	}
	assignments := remote.Assignments(req.Config, placements)
	if o.router, err = newOffloadRouter(o, req, req.keptLocal(placements)); err != nil {
		return nil, err
	}
	if len(assignments) == 0 && o.router == nil {
		return nil, nil
	}
	for _, a := range assignments {
		o.frameworks = append(o.frameworks, a.Frameworks...)
		o.linters = append(o.linters, a.Linters...)
		env, err := req.Config.ResolveEnv("remote runner "+a.Runner, a.Config.Env, os.LookupEnv, os.Environ())
		if err != nil {
			return nil, err
		}
		if len(a.Frameworks) > 0 {
			j := &remoteJob{runner: a.Runner, job: req.TestJob}
			j.job.Kind, j.job.Frameworks, j.job.ChangedFiles, j.job.Env = job.KindTest, a.Frameworks, req.Changed, env
			ok, err := withFailedTests(&j.job, req.Failed)
			if err != nil {
				return nil, err
			}
			if !ok {
				logger.Infof("%s: skipped, no failures to re-run", j.label())
			} else {
				o.jobs = append(o.jobs, j)
			}
		}
		if len(a.Linters) > 0 {
			lint := req.LintJob
			lint.Kind, lint.Linters, lint.ChangedFiles, lint.Env = job.KindLint, a.Linters, req.Changed, env
			o.jobs = append(o.jobs, &remoteJob{runner: a.Runner, job: lint})
		}
	}
	o.localFrameworks = subtractNames(req.Frameworks, o.frameworks)
	o.localLinters = subtractNames(req.Linters, o.linters)
	return o, nil
}

// keptLocal leaves the router no choice for work it must keep on this machine.
func (req offloadRequest) keptLocal(placements []remote.Placement) []remote.Placement {
	kept := slices.Clone(placements)
	lintJob := req.LintJob
	lintJob.ChangedFiles = req.Changed
	for kind, reason := range map[string]string{
		job.KindTest: cmp.Or(req.LocalTests, req.unsendable(routedTestJob(req.TestJob))),
		job.KindLint: cmp.Or(req.LocalLint, req.unsendable(lintJob)),
	} {
		ofKind := slices.DeleteFunc(slices.Clone(placements), func(p remote.Placement) bool { return p.Kind != kind })
		if reason == "" || !routes(ofKind) {
			continue
		}
		logger.Infof("remote.router keeps every %s on this machine: %s", kind, reason)
		for i := range kept {
			if kept[i].Kind == kind && len(kept[i].Candidates) > 1 {
				kept[i].Candidates = []string{verify.LocalRunner}
			}
		}
	}
	return kept
}

// unsendable is why no shard of j could be sent, "" when one can.
func (req offloadRequest) unsendable(j job.Job) string {
	if req.GitRoot == "" {
		return "there is no git work tree to snapshot"
	}
	if err := j.ValidateValues(); err != nil {
		return err.Error()
	}
	return ""
}

// dispatcher is the local run's Dispatcher, nil without a router.
func (o *remoteOffload) dispatcher() router.Dispatcher {
	if o == nil || o.router == nil {
		return nil
	}
	return o.router
}

// snapshot commits the working tree once, for every job and session.
func (o *remoteOffload) snapshot(ctx context.Context) (remote.WorkingTreeSnapshot, error) {
	return o.takeSnapshot.get(ctx, func() (remote.WorkingTreeSnapshot, error) { return remote.SnapshotCommit(ctx, o.gitRoot) })
}

// publishRoutes has the run's status show where the router places work.
func (o *remoteOffload) publishRoutes(reporter *runstatus.Reporter) {
	if o != nil && o.router != nil {
		o.router.status = reporter
	}
}

// close frees what the router holds on its runners, once nothing runs.
func (o *remoteOffload) close() {
	if o != nil && o.ctx != nil {
		o.router.close()
		if o.usage != nil {
			if err := o.usage.Close(); err != nil {
				logger.V(1).Infof("close the connections that told what jobs use: %v", err)
			}
		}
	}
}

func environment() map[string]string {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if key, value, ok := strings.Cut(kv, "="); ok {
			env[key] = value
		}
	}
	return env
}

// remoteFrameworks are the frameworks the local test run must drop.
func (o *remoteOffload) remoteFrameworks() []string {
	if o == nil {
		return nil
	}
	return o.frameworks
}

// remoteLinters are the linters the local lint run must drop.
func (o *remoteOffload) remoteLinters() []string {
	if o == nil {
		return nil
	}
	return o.linters
}

// skipsLocalTests reports that every detected framework runs remotely. The
// local run must then not start at all: with nothing left it would only
// report that no tests ran.
func (o *remoteOffload) skipsLocalTests() bool {
	return o != nil && len(o.frameworks) > 0 && len(o.localFrameworks) == 0
}

// skipsLocalLint reports that every detected linter runs remotely.
func (o *remoteOffload) skipsLocalLint() bool {
	return o != nil && len(o.linters) > 0 && len(o.localLinters) == 0
}

// start snapshots the working tree once and runs every job as a clicky task
// in the test or lint task group, so remote work shows beside the local
// tasks. ui, when set, receives remote lint results as they stream.
func (o *remoteOffload) start(ctx context.Context, ui *testui.Server) error {
	if o == nil {
		return nil
	}
	if o.gitRoot == "" {
		return errors.New("remote offload needs a git work tree to snapshot; run inside one or pass --no-remote")
	}
	o.ctx, o.ui = ctx, ui
	// Taken before anything runs here, which could change files that shards sent
	// later would then have. For the router alone a failure only matters if a
	// runner is used: opening one reports it.
	var snapshot remote.WorkingTreeSnapshot
	if len(o.jobs) > 0 || o.router != nil {
		var err error
		if snapshot, err = o.snapshot(ctx); err != nil && len(o.jobs) > 0 {
			return fmt.Errorf("remote offload: %w", err)
		}
	}
	var groupOptions []clickytask.TaskGroupOption
	if clicky.Flags.NoProgress {
		groupOptions = append(groupOptions, clickytask.WithNoRender())
	}
	groups := map[string]clickytask.TypedGroup[remoteJobResult]{}
	for _, j := range o.jobs {
		j.job.SHA, j.job.Base = snapshot.SHA, &snapshot.Base
		group, ok := groups[j.job.Kind]
		if !ok {
			group = clicky.StartGroup[remoteJobResult](remoteTaskGroupName(j.job.Kind), groupOptions...)
			groups[j.job.Kind] = group
		}
		j.task = group.Add(j.label(), func(_ commonsContext.Context, t *clickytask.Task) (remoteJobResult, error) {
			progress := o.progress(j, t, group.Group)
			result, err := o.runJob(o.ctx, progress)
			progress.status.end(err)
			return result, err
		}, clickytask.WithRetryConfig(clickytask.RetryConfig{Retryable: func(error) bool { return false }}))
	}
	go func() {
		for _, j := range o.jobs {
			j.task.WaitFor()
		}
		close(o.finished)
	}()
	return nil
}

func remoteTaskGroupName(kind string) string {
	if kind == job.KindLint {
		return testui.LintTaskGroupName
	}
	return testui.TestTaskGroupName
}

// label names a job's task: remote:<runner> (go test), or a shard's name.
func (j *remoteJob) label() string {
	if j.name != "" {
		return j.name
	}
	return fmt.Sprintf("%s (%s)", remoteNodeName(j.runner), strings.Join(append(append([]string{}, j.job.Frameworks...), j.job.Linters...), ", "))
}

// mergeFinal waits for every job and folds its results into the local run's:
// each test job's tree under a remote:<runner> node before the local tests,
// lint results after the local ones. A runner that failed to run, reported
// an error, or exited non-zero without a failing result fails the run. Failing
// results do so as local ones do, once the baseline has been applied to them.
func (o *remoteOffload) mergeFinal(m offloadMerge) error {
	if o == nil {
		return nil
	}
	var errs []error
	var parts []remoteTests
	var lint []*linters.LinterResult
	for _, j := range o.jobs {
		res, err := j.task.GetResult()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if j.job.Kind == job.KindTest {
			parts = append(parts, remoteTests{runner: j.runner, tests: res.snapshot.Tests})
			continue
		}
		lint = append(lint, res.snapshot.Lint...)
	}
	routed, routedLint, err := o.router.finish()
	errs = append(errs, err)
	parts, lint = append(parts, routed...), append(lint, routedLint...)
	if m.Baseline != "" && len(lint) > 0 {
		errs = append(errs, filterRemoteBaseline(lint, m.Baseline))
	}
	if len(lint) > 0 {
		*m.Lint = append(*m.Lint, lint...)
	}
	if tests := remoteTestTrees(parts); len(tests) > 0 {
		local, _ := (*m.Result).([]parsers.Test)
		*m.Result = append(tests, local...)
		// The runner's summary counts leaves, not the package and remote nodes.
		*m.Summary = m.Summary.Add(parsers.Tests(collectLeaves(tests, func(parsers.Test) bool { return true })).Sum())
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	return o.router.checkTests(m)
}

// offloadMerge is where mergeFinal folds remote results: Result and Summary
// for test jobs, Lint for lint jobs. Baseline, when set, filters remote lint
// the way the local lint run already was.
type offloadMerge struct {
	Result   *any
	Summary  *parsers.TestSummary
	Lint     *[]*linters.LinterResult
	Baseline string
	// AllowEmpty accepts a test run in which nothing ran.
	AllowEmpty bool
}

func filterRemoteBaseline(results []*linters.LinterResult, path string) error {
	snapshot, err := baseline.LoadSnapshot(path)
	if err != nil {
		return fmt.Errorf("--baseline: %w", err)
	}
	baseline.FilterNewViolations(results, baseline.ExtractViolationKeys(snapshot.Lint))
	return nil
}

func logRemoteUI(runner, url, token string) {
	logger.Infof("Remote UI (%s): %s", runner, testui.WithToken(url, token))
}
