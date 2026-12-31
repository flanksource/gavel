package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runnerapi"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// JobWorkspace is a synced workspace that jobs run in: a runnerapi.Runner,
// whose exec runs them, or a builder's, which starts them itself (jobStarter).
type JobWorkspace interface {
	Name() string
	// SourceDir is the source on the runner.
	SourceDir() string
}

// jobStarter is a JobWorkspace that starts its jobs itself.
type jobStarter interface {
	startJob(ctx context.Context, j job.Job, stderr io.Writer) (*startedJob, error)
}

// leasedWorkspace is a JobWorkspace that can end before it is released.
type leasedWorkspace interface {
	heldBy() *workspaceLease
}

// startedJob is a `gavel __run-job --stdio` running on some kind of runner.
// Its errors that mean the runner went away are marked gone.
type startedJob struct {
	runner string
	// ref names a builder's job, for following it again; zero on other runners.
	ref testui.BuilderJob
	// events are its job.Events. They end when it does, and may be closed first.
	events io.ReadCloser
	// shutdown tells it that its result is in.
	shutdown func() error
	// finish is called once the events are no longer read. It stops a job that
	// was not shut down and still runs, and returns what went wrong sending it.
	finish func() error
	// openUI makes its live UI on port, which wants token, reachable from this
	// machine.
	openUI func(port int, token string) (jobUI, error)
	exited <-chan execExit
}

// jobUI is a way to a job's live UI: a local address for a browser and a
// client for this process, until it is closed.
type jobUI interface {
	URL() string
	Client() *http.Client
	Close() error
}

type execExit struct {
	code int
	err  error
	// final is an err that is the runner's own word on how the job ended, which
	// counts more than what the job itself said when it was stopped.
	final bool
	// moot is an err that takes nothing back from a result that was delivered, and
	// acknowledged, before it.
	moot bool
}

// startJob starts j in w.
func startJob(ctx context.Context, w JobWorkspace, j job.Job, stderr io.Writer) (*startedJob, error) {
	switch w := w.(type) {
	case jobStarter:
		return w.startJob(ctx, j, stderr)
	case runnerapi.Runner:
		return startExecJob(ctx, w, j, stderr)
	}
	return nil, fmt.Errorf("runner %s: a %T cannot run jobs", w.Name(), w)
}

// startExecJob runs `gavel __run-job --stdio` through r's exec and sends it j.
// Stdin stays open after the job: the shutdown command goes there once the
// result is in, and closing it stops the job.
func startExecJob(ctx context.Context, r runnerapi.Runner, j job.Job, stderr io.Writer) (*startedJob, error) {
	// Not an io.Pipe: exec.Cmd copies from one, and would wait for its end
	// after a job that failed has already exited.
	stdin, stdinW, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("%s stdin: %w", RunJobCommand, err)
	}
	eventsR, eventsW := io.Pipe()
	exited := make(chan execExit, 1)
	go func() {
		code, err := r.Exec(ctx, runnerapi.ExecRequest{Argv: []string{r.GavelPath(), RunJobCommand, "--stdio"},
			Stdin: stdin, Stdout: eventsW, Stderr: stderr})
		_, _ = stdin.Close(), eventsW.Close()
		exited <- execExit{code: code, err: gone(err)}
	}()
	commands := json.NewEncoder(stdinW)
	sendErr := commands.Encode(j)
	return &startedJob{
		runner: r.Name(), events: eventsR, exited: exited, finish: func() error { return errors.Join(sendErr, stdinW.Close()) },
		shutdown: func() error { return gone(commands.Encode(job.Command{Cmd: job.CmdShutdown})) },
		openUI:   func(port int, _ string) (jobUI, error) { return startUIRelay(ctx, r, port) },
	}, nil
}
