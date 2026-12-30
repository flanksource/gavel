package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/text"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/serve"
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

// JobResolver resolves the runners a job may run on, and tells an https
// runner, which has no runnerapi.Runner, from the others.
type JobResolver interface {
	runnerapi.Resolver
	// Config is the named runner's configuration.
	Config(name string) (verify.RemoteRunner, error)
	// JobRunner resolves the named runner, provisioned, to run jobs on.
	JobRunner(ctx context.Context, name string) (JobRunner, error)
}

// JobRunner is a runner a Session runs jobs on (Remote.Job).
type JobRunner interface {
	// Syncer names how Job moves the workspace: "rsync" or "git".
	Syncer() string
	// Load is how much room it has for jobs, before anything is synced.
	Load(ctx context.Context) (serve.RunnerStatus, error)
	// Job syncs source into a workspace for jobs; release frees it and must
	// be called once they end, whatever their outcome.
	Job(ctx context.Context, source JobSource) (r runnerapi.Runner, release func(context.Context) error, err error)
	// Close ends its connection, once no job runs on it.
	Close() error
}

// JobSource is the local workspace jobs run on.
type JobSource struct {
	// Root is its git root, or an rsync runner's directory.
	Root string
	// Snapshot is Root's snapshot commit, taken once for several runners; nil
	// takes it. An rsync runner mirrors Root itself.
	Snapshot *remote.WorkingTreeSnapshot
}

func (s JobSource) snapshot(ctx context.Context) (remote.WorkingTreeSnapshot, error) {
	if s.Snapshot != nil {
		return *s.Snapshot, nil
	}
	return remote.SnapshotCommit(ctx, s.Root)
}

// RunJobOptions are the local side of one job.
type RunJobOptions struct {
	// GitRoot is the local workspace RunJob syncs to an exec runner, or whose
	// snapshot commit (job.Job.SHA) it pushes to an https one. Session.Run
	// ignores it.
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

// RunJob runs j on the named runner and returns its result and exit code. An
// https runner takes the job as a push; any other runs it in a Session of its
// own, whose errors it returns.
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
	if j, err = checkedJob(name, j); err != nil {
		return nil, 0, err
	}
	session, err := OpenSession(ctx, resolver, name, SessionOptions{Source: JobSource{Root: opts.GitRoot}, OnPhase: opts.OnPhase})
	if err != nil {
		return nil, 0, err
	}
	snapshot, code, err := session.Run(ctx, j, opts)
	closeErr := session.Close(ctx)
	if err != nil {
		return nil, code, errors.Join(err, closeErr)
	}
	if closeErr != nil {
		// The job finished and its result is in: a workspace left behind is
		// the runner's to collect, not a reason to discard the result.
		logger.Warnf("%v", closeErr)
		fmt.Fprintf(opts.Stderr, "warning: %v\n", closeErr)
	}
	return snapshot, code, nil
}

// checkedJob is j as an exec runner takes it, or why no runner may run it.
func checkedJob(name string, j job.Job) (job.Job, error) {
	j.Protocol = job.ProtocolVersion
	if err := j.Validate(); err != nil {
		return j, fmt.Errorf("runner %s: %w", name, err)
	}
	return j, nil
}

// errNoResult is a job that ended without a result, an error event or a
// transport error.
var errNoResult = errors.New("without a result")

type execExit struct {
	code int
	err  error
}

// runExecJob runs `gavel __run-job --stdio` on r, sends the job and reads its
// events. Stdin stays open after the job: the shutdown command goes there once
// the result is in, and closing it (on any early return) stops the job. An
// error that means the runner went away is marked gone.
func runExecJob(ctx context.Context, r runnerapi.Runner, j job.Job, opts RunJobOptions) (*testui.Snapshot, int, error) {
	// Not an io.Pipe: exec.Cmd copies from one, and would wait for its end
	// after a job that failed has already exited.
	stdin, stdinW, err := os.Pipe()
	if err != nil {
		return nil, 0, fmt.Errorf("%s stdin: %w", RunJobCommand, err)
	}
	eventsR, eventsW := io.Pipe()
	exited := make(chan execExit, 1)
	go func() {
		code, err := r.Exec(ctx, runnerapi.ExecRequest{Argv: []string{r.GavelPath(), RunJobCommand, "--stdio"},
			Stdin: stdin, Stdout: eventsW, Stderr: opts.Stderr})
		_, _ = stdin.Close(), eventsW.Close()
		exited <- execExit{code: code, err: err}
	}()
	client := jobClient{ctx: ctx, runner: r, opts: opts, commands: json.NewEncoder(stdinW)}
	defer client.closeRelays()
	opts.phase(remote.PhaseRunning, "")
	sendErr := client.commands.Encode(j)
	snapshot, eventsErr := readJobEvents(eventsR, client.onUI, client.onResult)
	_ = eventsR.Close() // the job may still write events, which nobody reads now
	sendErr = errors.Join(sendErr, stdinW.Close())
	exit := <-exited
	switch {
	case exit.err != nil && (eventsErr == nil || isGone(eventsErr)):
		return nil, exit.code, gone(fmt.Errorf("%s: %w", RunJobCommand, exit.err))
	case eventsErr != nil:
		return nil, exit.code, eventsErr
	case snapshot == nil:
		return nil, exit.code, fmt.Errorf("%s exited %d %w (send job: %v)", RunJobCommand, exit.code, errNoResult, sendErr)
	}
	return snapshot, exit.code, nil
}

// jobClient answers a running job's events.
type jobClient struct {
	ctx      context.Context
	runner   runnerapi.Runner
	opts     RunJobOptions
	commands *json.Encoder
	relays   []*uiRelay
}

func (c *jobClient) onUI(event job.Event) error {
	if c.opts.OnUI == nil {
		return nil
	}
	if event.Port <= 0 {
		return gone(errors.New("ui event without a port"))
	}
	relay, err := startUIRelay(c.ctx, c.runner, event.Port)
	if err != nil {
		return fmt.Errorf("relay the job's UI: %w", err)
	}
	c.relays = append(c.relays, relay)
	c.opts.OnUI(UI{URL: relay.URL(), Token: event.Token, Client: &http.Client{}})
	return nil
}

func (c *jobClient) onResult(snapshot *testui.Snapshot, size int) error {
	c.opts.phase(remote.PhaseResult, text.HumanizeBytes(size))
	if c.opts.OnResult != nil {
		if err := c.opts.OnResult(snapshot); err != nil {
			return fmt.Errorf("handle result: %w", err)
		}
	}
	c.opts.phase(remote.PhaseShutdown, "")
	if err := c.commands.Encode(job.Command{Cmd: job.CmdShutdown}); err != nil {
		return gone(fmt.Errorf("send %s: %w", job.CmdShutdown, err))
	}
	return nil
}

func (c *jobClient) closeRelays() {
	for _, relay := range c.relays {
		if err := relay.Close(); err != nil {
			logger.Warnf("runner %s: close the UI relay: %v", c.runner.Name(), err)
		}
	}
}

// readJobEvents decodes the job's events until its stdout closes, returning
// the result, the runner's error event as the error, or job.ErrBusy. A stream
// that breaks off or speaks another protocol is marked gone.
func readJobEvents(events io.Reader, onUI func(job.Event) error, onResult func(*testui.Snapshot, int) error) (*testui.Snapshot, error) {
	decoder := json.NewDecoder(events)
	var snapshot *testui.Snapshot
	var remoteErr error
	for {
		var event job.Event
		if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
			return snapshot, remoteErr
		} else if err != nil {
			return nil, gone(fmt.Errorf("read %s events: %w", RunJobCommand, err))
		}
		switch event.Event {
		case job.EventUI:
			if err := onUI(event); err != nil {
				return nil, err
			}
		case job.EventResult:
			var err error
			if snapshot, err = job.DecodeResult(event); err != nil {
				return nil, gone(err)
			}
			if err := onResult(snapshot, len(event.Data)); err != nil {
				return nil, err
			}
		case job.EventError:
			remoteErr = errors.New(event.Error)
		case job.EventBusy:
			remoteErr = job.ErrBusy
		default:
			return nil, gone(fmt.Errorf("unknown %s event %q", RunJobCommand, event.Event))
		}
	}
}
