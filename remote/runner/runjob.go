package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/text"
	"github.com/flanksource/gavel/builder/client"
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

// PrepareCommand is the hidden gavel command a builder prepares a workspace
// with, once, before the jobs that run in copies of it: a job.Preparation on
// stdin.
const PrepareCommand = "__prepare"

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
	Job(ctx context.Context, source JobSource) (w JobWorkspace, release func(context.Context) error, err error)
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
	// Prepare is what the jobs need, for a runner that prepares the workspace
	// once for all of them; nil prepares it for every test and linter.
	Prepare *job.Preparation
	// OnPhase, when set, is called as it is synced and prepared.
	OnPhase func(remote.Phase)
}

func (s JobSource) phase(phase remote.Phase) {
	if s.OnPhase != nil {
		s.OnPhase(phase)
	}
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
	// OnPhase is called as each phase starts, and whenever the place in line
	// changes; a failed job fails in the last one. Calls do not overlap.
	OnPhase func(remote.Phase)
	// OnPushDone is called once an https push's output has been delivered.
	OnPushDone func(error)
	// OnJob is called with the job a builder started, which another command can
	// follow (Resolver.AttachJob).
	OnJob func(testui.BuilderJob)
	// OnBuilderJob is called with each state of the job a builder started, the last of which says what it used in all.
	OnBuilderJob func(client.Job)
	// OnUsage is called with what the calls to models of the job used in all so far, if the runner's gavel tells.
	OnUsage func([]client.AIUsage)
	// OnUI is called once the job's live UI is up.
	OnUI func(UI)
	// OnResult is called with the result before the runner is told to shut
	// the job down; its error fails the job.
	OnResult func(*testui.Snapshot) error
}

// UI is a running job's live test UI: its base URL and bearer token, and the
// client that reaches it. The URL is a local relay to the UI on the
// runner, up until the job ends.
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
	prepare := job.PreparationFor(j)
	session, err := OpenSession(ctx, resolver, name, JobSource{Root: opts.GitRoot, Prepare: &prepare, OnPhase: opts.OnPhase})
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
	j.Protocol, j.ReportUsage = job.ProtocolVersion, true
	if err := j.Validate(); err != nil {
		return j, fmt.Errorf("runner %s: %w", name, err)
	}
	return j, nil
}

// errNoResult is a job that ended without a result, an error event or a
// transport error.
var errNoResult = errors.New("without a result")

// runWorkspaceJob runs j in w and returns its result and exit code.
func runWorkspaceJob(ctx context.Context, w JobWorkspace, j job.Job, opts RunJobOptions) (*testui.Snapshot, int, error) {
	started, err := startJob(ctx, w, j, opts)
	if err != nil {
		return nil, 0, err
	}
	return finishJob(started, opts)
}

// finishJob follows a started job to its end. An error that means the runner
// went away is marked gone.
func finishJob(started *startedJob, opts RunJobOptions) (*testui.Snapshot, int, error) {
	reader := jobClient{job: started, opts: opts}
	defer reader.closeRelays()
	snapshot, eventsErr := readJobEvents(started.events, &reader)
	_ = started.events.Close() // the job may still write events, which nobody reads now
	sendErr := started.finish()
	exit := <-started.exited
	switch {
	case exit.err != nil && exit.moot && eventsErr == nil && snapshot != nil:
		logger.Warnf("%v", exit.err)
		fmt.Fprintf(opts.Stderr, "warning: the job's result is in, but %v\n", exit.err)
		return snapshot, 0, nil // only the result says whether it failed
	case exit.err != nil && (exit.final || eventsErr == nil || isGone(eventsErr)):
		return nil, exit.code, fmt.Errorf("%s: %w", RunJobCommand, exit.err)
	case eventsErr != nil:
		return nil, exit.code, eventsErr
	case snapshot == nil:
		return nil, exit.code, fmt.Errorf("%s exited %d %w (send job: %v)", RunJobCommand, exit.code, errNoResult, sendErr)
	}
	return snapshot, exit.code, nil
}

// jobClient answers a running job's events.
type jobClient struct {
	job  *startedJob
	opts RunJobOptions
	uis  []jobUI
}

func (c *jobClient) onUI(event job.Event) error {
	if c.opts.OnUI == nil {
		return nil
	}
	if event.Port <= 0 {
		return gone(errors.New("ui event without a port"))
	}
	ui, err := c.job.openUI(event.Port, event.Token)
	if err != nil {
		return fmt.Errorf("relay the job's UI: %w", err)
	}
	c.uis = append(c.uis, ui)
	c.opts.OnUI(UI{URL: ui.URL(), Token: event.Token, Client: ui.Client()})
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
	if err := c.job.shutdown(); err != nil {
		return fmt.Errorf("send %s: %w", job.CmdShutdown, err)
	}
	return nil
}

func (c *jobClient) closeRelays() {
	for _, ui := range c.uis {
		if err := ui.Close(); err != nil {
			logger.Warnf("runner %s: close the UI relay: %v", c.job.runner, err)
		}
	}
}

// readJobEvents decodes the job's events until its stdout closes, returning
// the result, the runner's error event as the error, or job.ErrBusy. A stream
// that breaks off or speaks another protocol is marked gone.
func readJobEvents(events io.Reader, c *jobClient) (*testui.Snapshot, error) {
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
			if err := c.onUI(event); err != nil {
				return nil, err
			}
		case job.EventResult:
			var err error
			if snapshot, err = job.DecodeResult(event); err != nil {
				return nil, gone(err)
			}
			if err := c.onResult(snapshot, len(event.Data)); err != nil {
				return nil, err
			}
		case job.EventUsage:
			if c.opts.OnUsage != nil {
				c.opts.OnUsage(event.AI)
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
