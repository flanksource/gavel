package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	clickytext "github.com/flanksource/clicky/text"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// runJob runs one job on its runner and settles on the runner's result or
// error event only. The downloaded result is saved as a local run before the
// runner is told to shut down. The remote UI stream is followed for live progress
// alone; it is stopped before the final result is published so a late
// stream snapshot cannot overwrite it. A routed shard runs in its runner's
// session instead, and is saved with the runner's other shards by mergeFinal;
// its error is the session's, which says whether to place it again.
func (o *remoteOffload) runJob(ctx context.Context, progress *jobProgress) (remoteJobResult, error) {
	j, t := progress.job, progress.task
	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	watchCtx, stopWatch := context.WithCancel(runCtx)
	defer stopWatch()
	var watching sync.WaitGroup
	log := newRemoteLog(t, j.runner)
	gitLog := &remote.LineWriter{Emit: func(line string) {
		if !progress.updatePush(line) {
			writeRunnerLog(j.runner, line)
		}
	}}
	onUI := func(ui runner.UI) {
		logRemoteUI(j.runner, ui.URL, ui.Token)
		if strings.HasPrefix(ui.URL, "https://") {
			_, id, _ := strings.Cut(ui.URL, remote.HTTPRunPrefix)
			j.view = testui.RemoteRunRef{ID: id, Runner: j.runner, Kind: j.job.Kind, URL: ui.URL}
			progress.token = ui.Token
			if err := testui.SaveRemoteRunCredential(j.view, ui.Token); err != nil {
				t.Warnf("save remote run credential: %v", err)
			}
		}
		watching.Add(1)
		go func() {
			defer watching.Done()
			o.watch(watchCtx, progress, ui)
		}()
	}
	endWatch := func() {}
	snapshot, code, err := o.execute(runCtx, j, runner.RunJobOptions{
		GitRoot: o.gitRoot, Stderr: log, GitOutput: gitLog, OnUI: onUI,
		OnJob: func(started testui.BuilderJob) {
			j.builderJobs = append(j.builderJobs, started)
			progress.status.startedJob(started.Job)
			o.startedOnBuilder(started)
			endWatch = o.watchUsage(started.Runner, started.Job, progress.status)
		},
		OnBuilderJob: progress.status.uses,
		OnUsage:      progress.status.usedAI,
		OnPushDone: func(err error) {
			gitLog.Flush()
			if err != nil && runCtx.Err() != nil {
				err = errors.Join(err, runCtx.Err())
			}
			progress.finishPush(err)
		},
		OnResult: func(snapshot *testui.Snapshot) error {
			stopWatch()
			watching.Wait()
			if snapshot.Metadata != nil {
				progress.status.usedAI(snapshot.Metadata.AI)
			}
			if j.session != nil {
				return nil
			}
			o.publishRemoteView(progress, snapshot)
			return o.saveRemoteRun(j, snapshot)
		},
		OnPhase: func(phase remote.Phase) { progress.onPhase(phase, cancelRun) },
	})
	endWatch()
	log.Flush()
	stopWatch()
	watching.Wait()
	progress.finishRemoteTasks(err == nil && code == 0)
	if err != nil && j.view.ID != "" && o.ui != nil {
		o.ui.SetRemoteRun(j.view, progress.token, nil)
	}
	result := remoteJobResult{snapshot: snapshot, exitCode: code}
	if err != nil {
		t.SetName(progress.failedName())
		return result, j.failure(err)
	}
	o.publish(progress, snapshot)
	progress.finish(snapshot)
	if err := checkRemoteResult(j.job, result); err != nil {
		return result, j.failure(err)
	}
	return result, nil
}

func (o *remoteOffload) execute(ctx context.Context, j *remoteJob, opts runner.RunJobOptions) (*testui.Snapshot, int, error) {
	if j.session == nil {
		return runner.RunJob(ctx, o.runners, j.runner, j.job, opts)
	}
	snapshot, code, err := j.session.Run(ctx, j.job, opts)
	if errors.Is(err, job.ErrBusy) {
		err = fmt.Errorf("%w: %w", router.ErrBusy, err)
	}
	return snapshot, code, err
}

// Clicky logs errors returned by the job on its task. Failures outside the
// callback (such as worker admission errors) still need the CLI printer. The
// router names a shard and its runner in the error itself.
func (j *remoteJob) failure(err error) error {
	if j.session != nil {
		return err
	}
	err = fmt.Errorf("%s: %w", j.label(), err)
	if clicky.Flags.NoProgress || clickytask.IsNoRender() {
		return err
	}
	return reportedError{err}
}

// jobProgress updates the offloaded job and its Git push step in the same group.
type jobProgress struct {
	job                  *remoteJob
	task                 *clickytask.Task
	status               *remoteStatus
	group                *clickytask.Group
	push                 *clickytask.Step
	stopPushCancellation func() bool
	mu                   sync.Mutex
	phase                remote.Phase
	token                string
	children             map[string]*clickytask.ManagedRun
}

func (o *remoteOffload) progress(j *remoteJob, t *clickytask.Task, group *clickytask.Group) *jobProgress {
	id, about := j.job.Kind, j.what
	if j.session != nil {
		id = j.part
	} else {
		about = strings.Join(append(slices.Clone(j.job.Frameworks), j.job.Linters...), ", ")
	}
	return &jobProgress{job: j, task: t, group: group, status: &remoteStatus{offload: o, task: t, about: about,
		work: testui.RemoteWork{ID: j.runner + "/" + id, Runner: j.runner, Kind: j.job.Kind, Route: j.route}}}
}

func (p *jobProgress) updatePush(line string) bool {
	if p.push == nil {
		return false
	}
	progress, ok := git.ParseTransferProgress(line)
	if !ok {
		return false
	}
	step := p.push.Task()
	step.SetDescription(progress.Description)
	step.SetProgress(progress.Done, progress.Total)
	return true
}

func (p *jobProgress) finishPush(err error) {
	if p.push == nil {
		return
	}
	p.stopPushCancellation()
	if err == nil {
		p.push.Task().SetDescription("")
		p.push.Task().SetProgress(0, 0)
	}
	p.push.Finish(err)
}

func (p *jobProgress) onPhase(phase remote.Phase, cancelRun context.CancelFunc) {
	switch {
	case phase.Name == remote.PhasePush && !clicky.Flags.NoProgress:
		p.push = p.group.StartStep(fmt.Sprintf("git push · %s (%s)", p.job.runner, p.job.job.Kind))
		p.push.Task().SetDescription("Uploading snapshot")
		p.stopPushCancellation = context.AfterFunc(p.push.Task().Context(), cancelRun)
	case phase.Name == remote.PhaseRunning && p.push != nil && p.push.Task().Status() == clickytask.StatusRunning:
		// HTTPS keeps the push open while the runner executes the job.
		p.push.Task().SetDescription("Waiting for remote job")
		p.push.Task().SetProgress(0, 0)
	}
	p.mu.Lock()
	p.phase = phase
	p.mu.Unlock()
	p.status.phase(phase)
}

// running shows streamed progress.
func (p *jobProgress) running(done, total int) {
	p.task.SetProgress(done, total)
}

// failedName is the task name of a job that failed, e.g. "remote:builder (go test) ✗ push failed".
func (p *jobProgress) failedName() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	phase := p.phase.Name
	if phase == "" {
		phase = "start"
	}
	return p.job.label() + " ✗ " + phase + " failed"
}

// outcomeName is the task name of a finished job: passed/total tests and
// the failures, e.g. "remote:builder (go test) 12/14 ✗2", or the lint violations.
func (p *jobProgress) outcomeName(snapshot *testui.Snapshot) string {
	if p.job.job.Kind == job.KindLint {
		violations := 0
		for _, result := range snapshot.Lint {
			violations += len(result.Violations)
		}
		return fmt.Sprintf("%s %d violations", p.job.label(), violations)
	}
	node := remoteTestTree(p.job.runner, snapshot.Tests)
	sum := parsers.Tests(collectLeaves(node.Children, func(parsers.Test) bool { return true })).Sum()
	name := fmt.Sprintf("%s %d/%d", p.job.label(), sum.Passed, sum.Total)
	if sum.Failed > 0 {
		name += fmt.Sprintf(" ✗%d", sum.Failed)
	}
	return name
}

// finish leaves the outcome as the task's whole line.
func (p *jobProgress) finish(snapshot *testui.Snapshot) {
	p.task.SetName(p.outcomeName(snapshot))
	p.task.SetDescription("")
	p.task.SetProgress(0, 0)
}

// saveRemoteRun saves a runner's downloaded result, its paths rebased onto
// the local checkout, as a local per-run snapshot labelled remote-<runner>,
// so `gavel ui serve` and run history list it.
func (o *remoteOffload) saveRemoteRun(job *remoteJob, snapshot *testui.Snapshot) error {
	rebaseRemotePaths(snapshot, o.gitRoot)
	var started time.Time
	if snapshot.Metadata != nil {
		started = snapshot.Metadata.Started
		snapshot.Metadata.BuilderJobs = job.builderJobs
		if job.view.ID != "" {
			snapshot.Metadata.RunID, snapshot.Metadata.ProcessTrace, snapshot.Metadata.StateRoot = "", nil, o.stateRoot
			snapshot.Metadata.RemoteRuns = []testui.RemoteRunRef{job.view}
			snapshot.Status.Traces = nil
		}
	}
	path, err := snapshots.SavePerRun(o.stateRoot, snapshot, started, "remote-"+job.runner)
	if err != nil {
		return fmt.Errorf("save remote result: %w", err)
	}
	logger.V(1).Infof("saved %s result to %s", remoteNodeName(job.runner), path)
	return nil
}

// watchPause is how long watch waits before it asks for a stream again.
var watchPause = 2 * time.Second

// watch follows the remote UI, publishing every snapshot as live progress,
// until the run there is done or ctx, the job, has ended. A stream can end
// before: a builder's API ends it with the token it began with. One that fails
// is worth a warning, once.
func (o *remoteOffload) watch(ctx context.Context, progress *jobProgress, ui runner.UI) {
	for warned := false; ; {
		snapshots, errs := remote.Watch(ctx, ui.Client, ui.URL, ui.Token)
		received := false
		for snapshot := range snapshots {
			received = true
			o.publishRemoteView(progress, &snapshot)
			o.publish(progress, &snapshot)
			if snapshot.Metadata != nil {
				progress.status.usedAI(snapshot.Metadata.AI)
			}
		}
		err := <-errs
		if err == nil {
			return
		}
		logger.V(1).Infof("%s: the live progress ended, asking for it again: %v", progress.job.label(), err)
		if ctx.Err() == nil && !received && !warned {
			progress.task.Warnf("remote UI stream (live progress only): %v", err)
			warned = true
		}
		select {
		case <-time.After(watchPause):
		case <-ctx.Done():
			return
		}
	}
}

// publish shows a remote snapshot as task progress, in the run's extra
// tests (test jobs) or the local UI's lint results (lint jobs).
func (o *remoteOffload) publish(progress *jobProgress, snapshot *testui.Snapshot) {
	rebaseRemotePaths(snapshot, o.gitRoot)
	j := progress.job
	if j.job.Kind == job.KindLint {
		progress.running(lintProgress(snapshot.Lint))
		if o.ui != nil {
			for _, result := range snapshot.Lint {
				o.ui.UpsertLintResult(result)
			}
		}
		return
	}
	node := remoteTestTree(j.runner, snapshot.Tests)
	sum := parsers.Tests(collectLeaves(node.Children, func(parsers.Test) bool { return true })).Sum()
	progress.running(sum.Total-sum.Pending-sum.Running, sum.Total)
	extraTests.setRemote(remoteTests{runner: j.runner, part: j.part, tests: node.Children, settled: !snapshot.Status.Running})
	o.poke()
}

// poke has relay send the remote tests on.
func (o *remoteOffload) poke() {
	select {
	case o.pokes <- struct{}{}:
	default:
	}
}

// relay sits between the local test runner and downstream (the recorder
// tee). It forwards each local batch, re-sends the last one whenever a remote
// snapshot lands so the tee re-merges the remote trees, and closes
// downstream only once the local updates are closed and every remote job
// has finished.
func (o *remoteOffload) relay(downstream chan<- []parsers.Test) chan<- []parsers.Test {
	if o == nil {
		return downstream
	}
	in := make(chan []parsers.Test, 16)
	go func() {
		defer close(downstream)
		var last []parsers.Test
		local, finished := (<-chan []parsers.Test)(in), (<-chan struct{})(o.finished)
		for local != nil || finished != nil {
			select {
			case batch, ok := <-local:
				if !ok {
					local = nil
					continue
				}
				last = batch
			case <-o.pokes:
			case <-finished:
				finished = nil
			}
			downstream <- last
		}
	}()
	return in
}

// runLocalTests runs the local share of a test run. When every detected
// framework runs remotely it runs nothing and closes the update channel the
// runner would have; a local share with no tests is fine when remote
// frameworks carry the run.
func (o *remoteOffload) runLocalTests(opts testrunner.RunOptions) (any, error) {
	if o.skipsLocalTests() {
		logger.Infof("Every detected framework runs remotely (%v); no local tests", o.frameworks)
		if opts.Updates != nil {
			close(opts.Updates)
		}
		return []parsers.Test{}, nil
	}
	opts.RemoteFrameworks, opts.Dispatcher = o.remoteFrameworks(), o.dispatcher()
	result, err := testrunner.Run(opts)
	// Only a bare empty local share is optional. Cell errors can also be joined with other failures.
	if o != nil && len(o.frameworks) > 0 && opts.Cell == "" && opts.Shard == "" && err == testrunner.ErrNoTestsExecuted {
		return result, nil
	}
	return result, err
}

// runLocalLint runs the local share of a `gavel lint` run.
func (o *remoteOffload) runLocalLint(ctx context.Context, opts LintOptions) ([]*linters.LinterResult, error) {
	if o.skipsLocalLint() {
		logger.Infof("Every detected linter runs remotely (%v); no local linters", o.linters)
		return nil, nil
	}
	opts.RemoteLinters, opts.Dispatcher = o.remoteLinters(), o.dispatcher()
	return lint.Run(ctx, opts)
}

// newRemoteLog writes a runner's log line by line to its task, or to the log
// output prefixed [<runner>] when progress display is off.
func newRemoteLog(t *clickytask.Task, runner string) *remote.LineWriter {
	if clicky.Flags.NoProgress {
		return newRunnerLog(runner)
	}
	return &remote.LineWriter{Emit: func(line string) { t.Infof("%s", clickytext.StripANSI(line)) }}
}

func newRunnerLog(runner string) *remote.LineWriter {
	return &remote.LineWriter{Emit: func(line string) {
		writeRunnerLog(runner, line)
	}}
}

func writeRunnerLog(runner, line string) {
	fmt.Fprintf(logger.GetOutput(), "[%s] %s\n", runner, line)
}
