package runner

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/builder/client"
	builderapi "github.com/flanksource/gavel/builder/workspace"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// builderWorkspace is a workspace on a builder, renewed until it is released
// or the builder drops it. Every job runs in a copy of it, so that jobs may
// run at the same time.
type builderWorkspace struct {
	*builder
	made  client.Workspace
	lease *workspaceLease
	stop  context.CancelFunc // of the renewals
	// detached is set when another command may have started the jobs, which then
	// go on when they are left.
	detached bool
}

// hold renews made from now on, though ctx ends.
func (b *builder) hold(ctx context.Context, made client.Workspace) *builderWorkspace {
	renewing, stop := context.WithCancel(context.WithoutCancel(ctx))
	w := &builderWorkspace{builder: b, made: made, stop: stop, lease: &workspaceLease{runner: b.name, exited: make(chan struct{})}}
	go w.renew(renewing)
	return w
}

func (w *builderWorkspace) Name() string            { return w.name }
func (w *builderWorkspace) SourceDir() string       { return w.made.Dir }
func (w *builderWorkspace) heldBy() *workspaceLease { return w.lease }

// renew ends the lease once the workspace is gone, or must be because no
// renewal got through for so long.
func (w *builderWorkspace) renew(ctx context.Context) {
	renewed, pause := time.Now(), w.timing.renewal
	for {
		select {
		case <-time.After(pause):
		case <-ctx.Done():
			return
		}
		started := time.Now()
		attempt, cancel := context.WithTimeout(ctx, w.timing.renewal)
		err := w.client.RenewWorkspace(attempt, w.made.Repo, w.made.ID)
		cancel()
		left := w.timing.ttl - time.Since(renewed)
		switch {
		case ctx.Err() != nil:
			return
		case err == nil:
			renewed, pause = started, w.timing.renewal
			continue
		case errors.Is(err, builderapi.ErrGone):
			w.lease.err = err
		case left <= 0:
			w.lease.err = fmt.Errorf("renewing it failed for %s: %w", w.timing.ttl, err)
		}
		if w.lease.err != nil {
			close(w.lease.exited)
			return
		}
		logger.V(1).Infof("remote runner %s: renew workspace %s: %v", w.name, w.made.ID, err)
		pause = min(w.timing.renewal/6, left)
	}
}

func (w *builderWorkspace) release(ctx context.Context) error {
	w.stop()
	ctx, cancel := releaseContext(ctx)
	defer cancel()
	err := w.client.ReleaseWorkspace(ctx, w.made.Repo, w.made.ID)
	if err == nil || errors.Is(err, builderapi.ErrGone) {
		return nil
	}
	return builderError(w.name, fmt.Errorf("release workspace %s: %w", w.made.ID, err))
}

// prepare prepares the workspace itself, before the first copy of it is made.
func (w *builderWorkspace) prepare(ctx context.Context, what *job.Preparation, phases *builderPhases) error {
	request := job.Preparation{Tests: true, Lint: true}
	if what != nil {
		request = *what
	}
	request.Protocol, request.Env = job.ProtocolVersion, w.env
	stdin, err := json.Marshal(request)
	if err != nil {
		return err
	}
	ctx, stop := w.lease.bound(ctx)
	defer stop()
	started, err := w.start(ctx, client.CreateJob{Argv: []string{sshGavel, PrepareCommand}, Stdin: stdin, InWorkspace: true})
	if err != nil {
		return fmt.Errorf("prepare the workspace: %w", err)
	}
	output := &outputTail{prefix: w.name}
	job := w.follow(ctx, started, &jobOutput{stderr: output, phases: phases})
	_, _ = io.Copy(output, job.events)
	exit := <-job.exited
	switch {
	case exit.err != nil:
		return fmt.Errorf("prepare the workspace: %w%s", exit.err, output)
	case exit.code != 0 && strings.Contains(output.String(), `unknown command "`+PrepareCommand+`"`):
		return fmt.Errorf("remote runner %s: the gavel on the builder is too old to prepare a workspace: %s", w.name, updateBuilderHint(w.name))
	case exit.code != 0:
		return fmt.Errorf("remote runner %s: preparing the workspace failed%s with exit code %d%s", w.name, output.inStep(), exit.code, output)
	}
	return nil
}

// start starts a command in the workspace or a copy of it.
func (w *builderWorkspace) start(ctx context.Context, command client.CreateJob) (client.Job, error) {
	command.Repo, command.Workspace = w.made.Repo, w.made.ID
	started, err := w.client.StartJob(ctx, command)
	if err == nil {
		return started, nil
	}
	if ctx.Err() != nil {
		return started, context.Cause(ctx)
	}
	return started, w.notRun(fmt.Errorf("start the job: %w", err), false)
}

// notRun is err, which kept a command from running to its end. Marked gone, it
// costs the run this builder and has the command placed again: for what is the
// builder's own failure, such as a gavel that is missing there, as every builder
// is sent the same command. What the builder refuses, another one would too. A
// failure without a code says nothing of who is to blame, so it is placed again
// only if nothing ran: what stopped a command half way may stop it anywhere.
func (w *builderWorkspace) notRun(err error, started bool) error {
	reported := builderError(w.name, err)
	switch client.CodeOf(err) {
	case builderapi.ReasonBadCommand, client.CodeInternal:
		return gone(reported)
	case client.CodeLimited:
		return fmt.Errorf("remote runner %s: %w: %w", w.name, job.ErrBusy, err)
	case "":
		if !started {
			return gone(reported)
		}
	}
	return reported
}

// startJob runs j in a copy of the workspace. A job the router gave slots
// must find a free one now; any other waits for it.
func (w *builderWorkspace) startJob(ctx context.Context, j job.Job, opts RunJobOptions) (*startedJob, error) {
	j.Prepared = true
	stdin, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	// The builder knows a gavel job by exactly these arguments.
	argv := []string{sshGavel, RunJobCommand, "--stdio"}
	started, err := w.start(ctx, client.CreateJob{Argv: argv, Stdin: stdin, Queue: j.Slots == 0})
	if err != nil {
		return nil, err
	}
	if opts.OnJob != nil {
		opts.OnJob(testui.BuilderJob{Runner: w.name, Job: started.ID, Kind: j.Kind})
	}
	output := w.output(opts)
	if w.attachable {
		output.hint = fmt.Sprintf("to follow it again: gavel remote attach %s --runner %s", started.ID, w.name)
	}
	return w.follow(ctx, started, output), nil
}

// errJobLeft ends following a job that nobody waits for anymore.
var errJobLeft = errors.New("the job was given up")

// output passes on what a job writes and does as opts ask.
func (w *builderWorkspace) output(opts RunJobOptions) *jobOutput {
	report := opts.OnPhase
	if report == nil {
		report = func(remote.Phase) {}
	}
	return &jobOutput{stderr: opts.Stderr, report: opts.OnBuilderJob, phases: &builderPhases{report: report, running: remote.PhaseRunning, patience: w.timing.queued}}
}

// follow reads a job's events from the first one on, until it has ended. The
// builder is told to cancel a job that is given up before.
func (w *builderWorkspace) follow(caller context.Context, started client.Job, output *jobOutput) *startedJob {
	ctx, stop := context.WithCancelCause(caller)
	eventsR, eventsW := io.Pipe()
	exited := make(chan execExit, 1)
	output.stdout = eventsW
	go func() {
		final, err := w.client.Follow(ctx, started.ID, 0, func(event client.Event) error { return output.relay(event) })
		output.phases.end()
		exit := w.jobExit(final)
		if err != nil {
			exit = w.leaveJob(ctx, started.ID, err)
		}
		_ = eventsW.Close()
		stop(nil)
		exited <- exit
	}()
	var told atomic.Bool
	return &startedJob{
		runner: w.name, events: eventsR, exited: exited,
		shutdown: func() error {
			// Not ctx, which is over once the job has ended by itself.
			err := w.shutdownJob(caller, started.ID)
			told.Store(err == nil)
			return err
		},
		finish: func() error {
			if !told.Load() {
				stop(errJobLeft)
			}
			return nil
		},
		openUI: func(port int, token string) (jobUI, error) {
			return startUIProxy(ctx, w.name, token, w.client.UI(started.ID, port))
		},
	}
}

// shutdownJob tells a job that its result is in, for as long as the lease lasts
// when the builder does not answer. One that has ended by itself needs no telling.
func (w *builderWorkspace) shutdownJob(ctx context.Context, id string) error {
	line, err := json.Marshal(job.Command{Cmd: job.CmdShutdown})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, w.timing.ttl, gone(fmt.Errorf("remote runner %s: it did not answer for %s", w.name, w.timing.ttl)))
	defer cancel()
	for pause := w.timing.shutdownPause; ; pause = min(2*pause, maxShutdownPause) {
		err := w.client.Shutdown(ctx, id, line)
		var failure client.Failure
		switch {
		case err == nil || errors.As(err, &failure) && failure.Code == client.CodeConflict:
			return nil
		case ctx.Err() == nil && !errors.Is(err, client.ErrUnreachable):
			return builderError(w.name, err)
		}
		logger.V(1).Infof("remote runner %s: tell job %s that its result is in: %v", w.name, id, err)
		select {
		case <-time.After(pause):
		case <-ctx.Done():
			return context.Cause(ctx)
		}
	}
}

// leaveJob is the end of a job that could not be followed to its own. The
// job is canceled unless it is another command's, or the builder or the
// workspace is gone and the job with it.
func (w *builderWorkspace) leaveJob(ctx context.Context, id string, err error) execExit {
	cause := context.Cause(ctx)
	moot := cause == nil || isGone(cause)
	if cause == nil {
		cause = builderError(w.name, err)
	}
	if !w.detached && !isGone(cause) {
		bounded, cancel := context.WithTimeout(context.WithoutCancel(ctx), w.timing.cancel)
		defer cancel()
		if err := w.client.Cancel(bounded, id); err != nil && !errors.Is(err, builderapi.ErrGone) {
			logger.Warnf("remote runner %s: job %s may still run, canceling it failed: %v", w.name, id, err)
		}
	}
	if errors.Is(cause, errJobLeft) {
		return execExit{code: 1} // whoever gave it up knows why
	}
	return execExit{code: 1, err: cause, moot: moot}
}

func (w *builderWorkspace) jobExit(final client.Job) execExit {
	why := cmp.Or(final.Reason, "no reason given")
	var err error
	moot := final.State == client.StateInterrupted || final.State == client.StateFailed
	switch {
	case final.State == client.StateStopped, final.State == client.StateInterrupted:
		err = gone(fmt.Errorf("remote runner %s: the builder ended the job: %s", w.name, why))
	case final.State == client.StateTimedOut:
		err = fmt.Errorf("remote runner %s: the builder stopped the job at its time limit, which only its administrator can raise", w.name)
	case final.State == client.StateCanceled:
		err = fmt.Errorf("remote runner %s: the job was canceled on the builder: %s", w.name, why)
	case final.ExitCode == nil:
		if final.FailureCode == client.CodeTooLarge {
			why += ", and a job's result is one line"
		}
		err = w.notRun(fmt.Errorf("the job did not finish: %w", client.Failure{Code: final.FailureCode, Message: why}), final.Started != nil)
	default:
		return execExit{code: *final.ExitCode}
	}
	return execExit{code: 1, err: err, final: true, moot: moot}
}
