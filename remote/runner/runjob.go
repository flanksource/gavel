package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/text"
	"github.com/flanksource/gavel/linkeddeps"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runnerapi"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// RunJobCommand is the hidden gavel command an exec-capable runner runs a
// job with: `gavel __run-job --stdio` reads the job on stdin and answers with
// job events on stdout (job.Serve).
const RunJobCommand = "__run-job"

// PhaseSync is the phase that syncs the workspace to an exec runner; Detail
// is its syncer.
const PhaseSync = "sync"

// JobResultGrace is how long before the run's deadline a job is told to stop,
// so the runner's own timeout fires first and its partial result still comes
// back before the local deadline closes the session.
const JobResultGrace = 30 * time.Second

// JobResolver resolves the runners a job may run on, and tells an https
// runner, which has no runnerapi.Runner, from the others.
type JobResolver interface {
	runnerapi.Resolver
	// Config is the named runner's configuration.
	Config(name string) (verify.RemoteRunner, error)
	// JobRunner resolves the named runner, provisioned, to run jobs on.
	JobRunner(ctx context.Context, name string) (JobRunner, error)
}

// JobRunner gives each job a workspace of its own (Remote.Job).
type JobRunner interface {
	// Syncer names how Job moves the workspace: "rsync" or "git".
	Syncer() string
	// Job syncs localRoot's snapshot, with its linked checkouts, into a
	// workspace for one job.
	Job(ctx context.Context, localRoot string, selection *job.Selection) (JobWorkspace, error)
}

// JobWorkspace is one job's workspace on a runner. Release frees it and must
// be called once the job ends, whatever its outcome. NodeLinks are the
// node_modules symlinks into linked checkouts the job recreates
// (job.Job.NodeLinks).
type JobWorkspace struct {
	Runner    runnerapi.Runner
	Release   func(context.Context) error
	NodeLinks []linkeddeps.NodeLink
}

// RunJobOptions are the local side of one job.
type RunJobOptions struct {
	// GitRoot is the local workspace: synced to an exec runner, its snapshot
	// commit (job.Job.SHA) pushed to an https one.
	GitRoot string
	// Stderr receives the runner's log of the job.
	Stderr io.Writer
	// GitOutput receives an https push's output; nil sends it to Stderr.
	GitOutput io.Writer
	// HTTPClient reaches an https runner's run API; nil uses http.DefaultClient.
	HTTPClient *http.Client
	// OnPhase is called as each phase starts; a failed job fails in the last one.
	OnPhase func(remote.Phase)
	// OnPushDone is called once an https push's output has been delivered.
	OnPushDone func(error)
	// OnUI is called once the job's live UI is up.
	OnUI func(UI)
	// OnResult is called with the result before the runner is told to shut
	// the job down; its error fails the job.
	OnResult func(*testui.Snapshot) error
}

// UI is a running job's live test UI: its base URL and bearer token, and the
// client that reaches it. An exec runner's URL is a local relay to the UI
// port on the runner (runnerapi.Runner.Dial), up until the job ends.
type UI struct {
	URL    string
	Token  string
	Client *http.Client
}

var _ JobResolver = (*Resolver)(nil)

// Config is the named runner's configuration.
func (r *Resolver) Config(name string) (verify.RemoteRunner, error) {
	cfg, ok := r.config().Runners[name]
	if !ok {
		return verify.RemoteRunner{}, r.unknown(name)
	}
	return cfg, nil
}

func (o RunJobOptions) phase(name, detail string) {
	if o.OnPhase != nil {
		o.OnPhase(remote.Phase{Name: name, Detail: detail})
	}
}

func (o RunJobOptions) gitOutput() io.Writer {
	if o.GitOutput != nil {
		return o.GitOutput
	}
	return o.Stderr
}

func (o RunJobOptions) finishPush(err error) {
	if o.OnPushDone != nil {
		o.OnPushDone(err)
	}
}

func (o RunJobOptions) httpClient() *http.Client {
	if o.HTTPClient != nil {
		return o.HTTPClient
	}
	return http.DefaultClient
}

// selectionOf is what j runs, or nil when j leaves that to the runner.
func selectionOf(j job.Job) *job.Selection {
	targets := slices.Concat(j.Frameworks, j.Linters)
	if len(targets) == 0 {
		return nil
	}
	s := &job.Selection{Targets: targets}
	for _, name := range targets {
		if toolchain := prepare.Toolchain(name); toolchain != "" && !slices.Contains(s.Toolchains, toolchain) {
			s.Toolchains = append(s.Toolchains, toolchain)
		}
	}
	return s
}

// RunJob runs j on the named runner and returns its result and exit code. An
// https runner takes the job as a push; on any other GitRoot's snapshot is
// synced into a workspace for the job (JobRunner.Job), `gavel __run-job
// --stdio` runs in it, and it is released when the job ends.
func RunJob(ctx context.Context, resolver JobResolver, name string, j job.Job, opts RunJobOptions) (*testui.Snapshot, int, error) {
	if opts.Stderr == nil || opts.GitRoot == "" {
		return nil, 0, fmt.Errorf("runner %s: RunJobOptions.Stderr and GitRoot are required", name)
	}
	cfg, err := resolver.Config(name)
	if err != nil {
		return nil, 0, err
	}
	if cfg.Kind() == verify.RunnerHTTPS {
		return runHTTPS(ctx, name, cfg, j, opts)
	}
	j.Protocol = job.ProtocolVersion
	if err := j.Validate(); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", name, err)
	}
	timeout := j.Timeout
	j.Timeout = jobTimeout(ctx, j.Timeout)
	opts.phase(remote.PhaseConnect, name)
	jobRunner, err := resolver.JobRunner(ctx, name)
	if err != nil {
		return nil, 0, err
	}
	opts.phase(PhaseSync, jobRunner.Syncer())
	ws, err := jobRunner.Job(ctx, opts.GitRoot, selectionOf(j))
	if err != nil {
		return nil, 0, fmt.Errorf("runner %s: sync %s: %w", name, opts.GitRoot, err)
	}
	release := ws.Release
	j.NodeLinks = ws.NodeLinks
	if err := j.Validate(); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", name, errors.Join(err, release(ctx)))
	}
	snapshot, code, err := runExecJob(ctx, ws.Runner, j, opts)
	if err != nil && ctx.Err() != nil {
		logger.Debugf("runner %s: the job's session ended with the run: %v", name, err)
		err = stoppedBeforeResult(ctx.Err(), timeout)
	}
	releaseErr := release(ctx)
	if err != nil {
		return nil, code, fmt.Errorf("runner %s: %w", name, errors.Join(err, releaseErr))
	}
	if releaseErr != nil {
		// The job finished and its result is in: a workspace left behind is
		// the runner's to collect, not a reason to discard the result.
		warning := fmt.Sprintf("runner %s: release the job workspace: %v", name, releaseErr)
		logger.Warnf("%s", warning)
		fmt.Fprintf(opts.Stderr, "warning: %s\n", warning)
	}
	return snapshot, code, nil
}

// jobTimeout caps the job's timeout at the time ctx leaves less
// JobResultGrace, so the runner stops the job and sends what it has before
// the local deadline cuts the session. A run with no deadline, or too little
// of one left to spare the grace, keeps the job's own timeout.
func jobTimeout(ctx context.Context, timeout string) string {
	deadline, ok := ctx.Deadline()
	if !ok {
		return timeout
	}
	left := (time.Until(deadline) - JobResultGrace).Truncate(time.Second)
	if left <= 0 {
		return timeout
	}
	if current, _ := time.ParseDuration(timeout); current > 0 && current <= left {
		return timeout
	}
	return left.String()
}

// stoppedBeforeResult names a run whose context ended before the job's result
// came back, in place of the error the cut session reported.
func stoppedBeforeResult(cause error, timeout string) error {
	switch {
	case !errors.Is(cause, context.DeadlineExceeded):
		return fmt.Errorf("stopped before the job sent its result: %w", cause)
	case timeout == "":
		return fmt.Errorf("timed out waiting for the job's result: %w", cause)
	default:
		return fmt.Errorf("timed out waiting for the job's result (job timeout %s): %w", timeout, cause)
	}
}

type execExit struct {
	code int
	err  error
}

// runExecJob runs `gavel __run-job --stdio` on r, sends the job and reads its
// events. Stdin stays open after the job: the shutdown command goes there once
// the result is in, and closing it (on any early return) stops the job.
func runExecJob(ctx context.Context, r runnerapi.Runner, j job.Job, opts RunJobOptions) (*testui.Snapshot, int, error) {
	stdinR, stdinW := io.Pipe()
	eventsR, eventsW := io.Pipe()
	exited := make(chan execExit, 1)
	go func() {
		code, err := r.Exec(ctx, runnerapi.ExecRequest{Argv: []string{r.GavelPath(), RunJobCommand, "--stdio"},
			Stdin: stdinR, Stdout: eventsW, Stderr: opts.Stderr})
		stdinR.CloseWithError(errors.New("the job ended"))
		eventsW.Close() //nolint:errcheck // a PipeWriter's Close never fails
		exited <- execExit{code: code, err: err}
	}()
	commands := json.NewEncoder(stdinW)
	opts.phase(remote.PhaseRunning, "")
	sendErr := commands.Encode(j)
	var relays []*uiRelay
	defer func() {
		for _, relay := range relays {
			if err := relay.Close(); err != nil {
				logger.Warnf("runner %s: close the UI relay: %v", r.Name(), err)
			}
		}
	}()
	snapshot, eventsErr := readJobEvents(eventsR, func(event job.Event) error {
		if opts.OnUI == nil {
			return nil
		}
		if event.Port <= 0 {
			return fmt.Errorf("ui event without a port")
		}
		relay, err := startUIRelay(ctx, r, event.Port)
		if err != nil {
			return fmt.Errorf("relay the job's UI: %w", err)
		}
		relays = append(relays, relay)
		opts.OnUI(UI{URL: relay.URL(), Token: event.Token, Client: &http.Client{}})
		return nil
	}, func(snapshot *testui.Snapshot, size int) error {
		opts.phase(remote.PhaseResult, text.HumanizeBytes(size))
		if opts.OnResult != nil {
			if err := opts.OnResult(snapshot); err != nil {
				return err
			}
		}
		opts.phase(remote.PhaseShutdown, "")
		return commands.Encode(job.Command{Cmd: job.CmdShutdown})
	})
	sendErr = errors.Join(sendErr, stdinW.Close())
	exit := <-exited
	switch {
	case eventsErr != nil:
		return nil, exit.code, eventsErr
	case exit.err != nil:
		return nil, exit.code, fmt.Errorf("%s: %w", RunJobCommand, exit.err)
	case snapshot == nil:
		return nil, exit.code, fmt.Errorf("%s exited %d without a result (send job: %v)", RunJobCommand, exit.code, sendErr)
	}
	return snapshot, exit.code, nil
}

// readJobEvents decodes the job's events until its stdout closes, returning
// the result, or the runner's error event as the error.
func readJobEvents(events io.Reader, onUI func(job.Event) error, onResult func(*testui.Snapshot, int) error) (*testui.Snapshot, error) {
	decoder := json.NewDecoder(events)
	var snapshot *testui.Snapshot
	var remoteErr error
	for {
		var event job.Event
		if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
			return snapshot, remoteErr
		} else if err != nil {
			return nil, fmt.Errorf("read %s events: %w", RunJobCommand, err)
		}
		switch event.Event {
		case job.EventUI:
			if err := onUI(event); err != nil {
				return nil, err
			}
		case job.EventResult:
			var err error
			if snapshot, err = job.DecodeResult(event); err != nil {
				return nil, err
			}
			if err := onResult(snapshot, len(event.Data)); err != nil {
				return nil, fmt.Errorf("handle result: %w", err)
			}
		case job.EventError:
			remoteErr = errors.New(event.Error)
		default:
			return nil, fmt.Errorf("unknown %s event %q", RunJobCommand, event.Event)
		}
	}
}
