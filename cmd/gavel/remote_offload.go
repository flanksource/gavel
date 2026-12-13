package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/baseline"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runner"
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
}

// remoteJob is one job a runner runs (runner.RunJob): its frameworks or its
// linters, with the runner's environment in job.Env.
type remoteJob struct {
	runner string
	job    job.Job
	task   clickytask.TypedTask[remoteJobResult]
	view   testui.RemoteRunRef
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
	return !noRemote && (force != "" || len(cfg.Rules) > 0)
}

// planOffload assigns the request's frameworks and linters to runners, one
// test job and one lint job at most per runner. It returns nil when no rule
// assigns anything. Under --failed a test job whose frameworks have no
// failures is not started, though its frameworks still leave the local share.
func planOffload(req offloadRequest) (*remoteOffload, error) {
	assignments, err := remote.Plan(req.Config, remote.PlanInput{
		Frameworks: req.Frameworks, Linters: req.Linters, Changed: req.Changed,
		Env: environment(), CI: os.Getenv("CI") != "", Force: req.Force,
	})
	if err != nil || len(assignments) == 0 {
		return nil, err
	}
	o := &remoteOffload{gitRoot: req.GitRoot, stateRoot: req.StateRoot, pokes: make(chan struct{}, 1), finished: make(chan struct{})}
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
	snapshot, err := remote.SnapshotCommit(ctx, remote.SnapshotOptions{GitRoot: o.gitRoot})
	if err != nil {
		return fmt.Errorf("remote offload: %w", err)
	}
	o.ctx, o.ui = ctx, ui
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
			return o.runJob(&jobProgress{job: j, task: t, group: group.Group})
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

// label names a job's task: remote:<runner> (go test).
func (j *remoteJob) label() string {
	return fmt.Sprintf("%s (%s)", remoteNodeName(j.runner), strings.Join(append(append([]string{}, j.job.Frameworks...), j.job.Linters...), ", "))
}

// mergeFinal waits for every job and folds its results into the local run's:
// each test job's tree under a remote:<runner> node before the local tests,
// lint results after the local ones. A runner that failed to run, reported
// an error, or exited non-zero without a failing result fails the run.
func (o *remoteOffload) mergeFinal(m offloadMerge) error {
	if o == nil {
		return nil
	}
	var errs []error
	var tests []parsers.Test
	for _, j := range o.jobs {
		res, err := j.task.GetResult()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if res.exitCode > 0 {
			exitCode = 1
		}
		if j.job.Kind == job.KindTest {
			tests = append(tests, remoteTestTree(j.runner, res.snapshot.Tests))
			continue
		}
		lint := res.snapshot.Lint
		if m.Baseline != "" {
			if err := filterRemoteBaseline(lint, m.Baseline); err != nil {
				errs = append(errs, err)
			}
		}
		*m.Lint = append(*m.Lint, lint...)
	}
	if len(tests) > 0 {
		local, _ := (*m.Result).([]parsers.Test)
		*m.Result = append(tests, local...)
		// The runner's summary counts leaves, not the package and remote nodes.
		*m.Summary = m.Summary.Add(parsers.Tests(collectLeaves(tests, func(parsers.Test) bool { return true })).Sum())
	}
	return errors.Join(errs...)
}

// offloadMerge is where mergeFinal folds remote results: Result and Summary
// for test jobs, Lint for lint jobs. Baseline, when set, filters remote lint
// the way the local lint run already was.
type offloadMerge struct {
	Result   *any
	Summary  *parsers.TestSummary
	Lint     *[]*linters.LinterResult
	Baseline string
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
