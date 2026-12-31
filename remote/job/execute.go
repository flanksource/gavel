package job

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/slots"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// Options is where and how Execute runs a job.
type Options struct {
	// SourceDir is the synced source the child runs in.
	SourceDir string
	// GavelPath is the gavel binary the child runs.
	GavelPath string
	// Host is the address the child's UI listener binds.
	Host string
	// Events receives the job's NDJSON events.
	Events io.Writer
	// Stdin carries the client's NDJSON commands after the job.
	Stdin io.Reader
	// Stderr receives the child's output.
	Stderr io.Writer
	// RunCommand runs the child; nil runs it with RunCommand.
	RunCommand func(ctx context.Context, spec CommandSpec) (exitCode int, err error)
	// SlotLimits are the runner's configured limits, required by a job with
	// Slots set that is not Prepared; a missing global limit is the CPU count.
	SlotLimits func() (slots.Limits, error)
	// AcquireSlots takes such a job's slots without waiting; nil uses slots.TryAcquire.
	AcquireSlots func(context.Context, slots.Request) (*slots.Lease, error)
}

func (o Options) validate() error {
	if o.SourceDir == "" || o.GavelPath == "" || o.Host == "" || o.Events == nil || o.Stdin == nil || o.Stderr == nil {
		return errors.New("job options: SourceDir, GavelPath, Host, Events, Stdin and Stderr are required")
	}
	return nil
}

// Serve reads one Job line from in, then runs it with Execute, reading the
// client's commands from the rest of in. It returns the job's exit code.
func Serve(ctx context.Context, in io.Reader, opts Options) int {
	if opts.Events == nil {
		logger.Errorf("gavel job: no events writer to report on")
		return 1
	}
	reader := bufio.NewReader(in)
	line, err := reader.ReadBytes('\n')
	if err != nil {
		return failed(newEventWriter(opts.Events), fmt.Errorf("read job: %w", err))
	}
	var j Job
	if err := json.Unmarshal(line, &j); err != nil {
		return failed(newEventWriter(opts.Events), fmt.Errorf("decode job: %w", err))
	}
	opts.Stdin = reader
	return Execute(ctx, j, opts)
}

// Execute runs j in opts.SourceDir: it binds the child's UI listener,
// announces it as the ui event and runs `gavel test|lint`. Once the child has
// written its result, the result event is sent and the child keeps its UI up
// until the client sends shutdown or closes Stdin; then the child is stopped
// and its exit code is the job's. Either stops the child before the result
// too, as a container's exec tells a client that went away in no other way.
// A job that fails ends with an error event, and one with Slots set that finds
// none free with a busy event and exit code 0, having started nothing.
func Execute(ctx context.Context, j Job, opts Options) int {
	if opts.Events == nil {
		logger.Errorf("gavel job: no events writer to report on")
		return 1
	}
	events := newEventWriter(opts.Events)
	if err := opts.validate(); err != nil {
		return failed(events, err)
	}
	if err := checkJob(j); err != nil {
		return failed(events, err)
	}
	if opts.RunCommand == nil {
		opts.RunCommand = RunCommand
	}
	prepared, err := preparedDir(opts.SourceDir, j.Prepared)
	if err != nil {
		return failed(events, err)
	}
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	go func() { stop(awaitClient(json.NewDecoder(opts.Stdin))) }()
	run := execution{ctx: ctx, stop: stop, job: j, opts: opts, events: events, prepared: prepared}
	if j.Slots > 0 {
		lease, err := acquireSlots(ctx, j, opts)
		if errors.Is(err, slots.ErrNoFreeSlot) {
			return busy(events, err)
		} else if err != nil {
			return failed(events, err)
		}
		defer releaseSlots(lease)
		run.lease = lease
	}
	if len(j.Failed) > 0 {
		dir, err := os.MkdirTemp("", "gavel-job-*")
		if err != nil {
			return failed(events, fmt.Errorf("create job directory: %w", err))
		}
		defer removeJobDir(dir)
		run.failed = filepath.Join(dir, "failed.json")
		if err := os.WriteFile(run.failed, j.Failed, 0o600); err != nil {
			return failed(events, fmt.Errorf("write failed snapshot: %w", err))
		}
	}
	return run.execute()
}

// checkJob refuses a job of another protocol, an invalid one, and one whose
// environment travels in a push option this transport has none of.
func checkJob(j Job) error {
	if j.Protocol != ProtocolVersion {
		return fmt.Errorf("the job speaks protocol %d but this runner's gavel speaks protocol %d — run: gavel remote update <runner>", j.Protocol, ProtocolVersion)
	}
	if len(j.EnvNames) > 0 {
		return fmt.Errorf("job lists envNames %v, which only an https push carries: send the values as env", j.EnvNames)
	}
	return j.Validate()
}

// preparedDir is where the jobs of sourceDir's lease share what they prepare
// (prepare.LeaseEnv), or "" when sourceDir is no leased worktree. The lease of
// a copy of a prepared workspace is in the home directory, and must be there.
func preparedDir(sourceDir string, prepared bool) (string, error) {
	dir := filepath.Join(filepath.Dir(sourceDir), prepare.LeaseDirName)
	if prepared {
		var err error
		if dir, err = prepare.HomeLease(); err != nil {
			return "", err
		}
	}
	info, err := os.Lstat(dir)
	switch {
	case prepared && errors.Is(err, os.ErrNotExist):
		return "", fmt.Errorf("the job says its workspace is prepared, but there is no %s", dir)
	case !prepared && (filepath.Base(sourceDir) != "src" || errors.Is(err, os.ErrNotExist)):
		return "", nil
	case err != nil:
		return "", fmt.Errorf("the lease's preparation: %w", err)
	case !info.IsDir():
		return "", fmt.Errorf("the lease's preparation: %s is not a directory", dir)
	}
	return dir, nil
}

func removeJobDir(dir string) {
	if err := safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: os.TempDir()}); err != nil {
		logger.Infof("gavel job: remove %s: %v", dir, err)
	}
}

// acquireSlots takes up to j.Slots of the runner's slots, failing with
// slots.ErrNoFreeSlot when none is free.
func acquireSlots(ctx context.Context, j Job, opts Options) (*slots.Lease, error) {
	limits, err := slotLimits(j, opts)
	if err != nil {
		return nil, err
	}
	acquire := opts.AcquireSlots
	if acquire == nil {
		acquire = slots.TryAcquire
	}
	lease, err := acquire(ctx, slots.Request{Limits: limits, WorkDir: opts.SourceDir, Count: j.Slots,
		Command: strings.Join(append([]string{"gavel", j.Kind}, j.Paths...), " ")})
	if err != nil {
		return nil, fmt.Errorf("take %d slots: %w", j.Slots, err)
	}
	return lease, nil
}

// slotLimits are what j may take slots under. The builder that prepared j's
// workspace has admitted j with its slots, in a sandbox of its own that shows
// nothing of the machine's limits.
func slotLimits(j Job, opts Options) (slots.Limits, error) {
	if j.Prepared {
		return slots.Limits{Global: j.Slots}, nil
	}
	if opts.SlotLimits == nil {
		return slots.Limits{}, fmt.Errorf("the job asks for %d slots, which this runner has no limits for", j.Slots)
	}
	limits, err := opts.SlotLimits()
	if err == nil {
		limits, err = limits.OrCPUs()
	}
	if err != nil {
		return slots.Limits{}, fmt.Errorf("slot limits: %w", err)
	}
	return limits, nil
}

func releaseSlots(lease *slots.Lease) {
	if err := lease.Close(); err != nil {
		logger.Errorf("gavel job: release slots: %v", err)
	}
}

// busy reports a job that found no free slot, which is not a failure.
func busy(events *eventWriter, reason error) int {
	logger.Infof("gavel job turned away: %v", reason)
	if err := events.Encode(Event{Event: EventBusy}); err != nil {
		logger.Infof("gavel job: send busy event: %v", err)
		return 1
	}
	return 0
}

// execution is one running job.
type execution struct {
	// ctx ends when the runner's does or the client stops the job or goes away.
	ctx    context.Context
	stop   context.CancelCauseFunc
	lease  *slots.Lease // nil when the child takes slots of its own
	job    Job
	opts   Options
	events *eventWriter
	failed string // the --failed snapshot file, when the job carries one
	// prepared is the lease's prepare.LeaseEnv, "" without one.
	prepared string
}

func (e execution) execute() int {
	listener, port, err := ListenUI(e.opts.Host)
	if err != nil {
		return failed(e.events, err)
	}
	token, err := MintToken()
	if err != nil {
		return failed(e.events, errors.Join(err, listener.Close()))
	}
	results, resultWriter, err := os.Pipe()
	if err != nil {
		return failed(e.events, errors.Join(fmt.Errorf("result pipe: %w", err), listener.Close()))
	}
	defer results.Close()
	usage, err := newUsageRelay(e.job)
	if err != nil {
		return failed(e.events, errors.Join(err, listener.Close(), resultWriter.Close()))
	}
	files := append([]*os.File{listener, resultWriter}, usage.files()...)
	if err := e.events.Encode(Event{Event: EventUI, Port: port, Token: token}); err != nil {
		logger.Infof("gavel job: send ui event: %v", errors.Join(err, CloseFiles(files)))
		return 1
	}
	exited := make(chan childExit, 1)
	go func() {
		code, err := e.opts.RunCommand(e.ctx, CommandSpec{
			Dir: e.opts.SourceDir, Args: ChildArgs(e.opts.GavelPath, e.job, e.opts.SourceDir, e.failed),
			Env: childEnv(e.job.Env, e.runnerEnv(token)...), ExtraFiles: files,
			Stdout: e.opts.Stderr, Stderr: e.opts.Stderr,
		})
		exited <- childExit{code: code, err: err}
	}()
	usage.start(e.events)
	payload, readErr := io.ReadAll(results)
	usage.wait()
	delivery := resultDelivery{produced: readErr == nil && len(payload) > 0, stopped: context.Cause(e.ctx)}
	if delivery.produced {
		delivery.sendErr = sendResult(e.events, payload)
		delivery.clientGone = e.ctx.Err() != nil
	}
	if delivery.delivered() {
		<-e.ctx.Done()
		logger.Infof("gavel job: stopping the child: %v", context.Cause(e.ctx))
	}
	e.stop(nil)
	return e.finish(<-exited, delivery, readErr)
}

// runnerEnv is what the runner sets for the child: its UI token, the lease it
// prepares for, empty without one so that the client cannot name one, and the
// slots the job holds, so that the child runs on those rather than taking its own.
func (e execution) runnerEnv(token string) []string {
	source := ""
	if e.prepared != "" {
		source = e.opts.SourceDir
	}
	env := []string{testui.TokenEnv + "=" + token, prepare.LeaseEnv + "=" + e.prepared, prepare.LeaseSourceEnv + "=" + source}
	for name, value := range e.lease.Env() {
		env = append(env, name+"="+value)
	}
	return env
}

// childEnv is a child's environment: the runner's own, then the job's, which
// overrides it, then the runner-owned extra variables, which nothing overrides.
func childEnv(job map[string]string, runner ...string) []string {
	env := os.Environ()
	for _, name := range slices.Sorted(maps.Keys(job)) {
		env = append(env, name+"="+job[name])
	}
	return append(env, runner...)
}

type childExit struct {
	code int
	err  error
}

// resultDelivery is whether the child produced a result and the client got it.
type resultDelivery struct {
	produced   bool
	sendErr    error
	clientGone bool  // when sending failed
	stopped    error // why the job was stopped before the child finished, if it was
}

func (d resultDelivery) delivered() bool { return d.produced && d.sendErr == nil }

// failure explains a job whose result the client did not get: the child
// wrote none, or it could not be sent.
func (d resultDelivery) failure(kind string, code int) error {
	switch {
	case !d.produced && d.stopped != nil:
		return fmt.Errorf("gavel %s exited %d without a result: %w", kind, code, d.stopped)
	case !d.produced:
		return fmt.Errorf("gavel %s exited %d without a result", kind, code)
	case d.clientGone:
		return fmt.Errorf("gavel %s exited %d; result not delivered: client gone", kind, code)
	}
	return fmt.Errorf("gavel %s exited %d; result not delivered: %w", kind, code, d.sendErr)
}

// finish reports a child that ended without a delivered result as the error
// event, and returns the job's exit code.
func (e execution) finish(exit childExit, delivery resultDelivery, readErr error) int {
	switch {
	case exit.err != nil:
		return failed(e.events, exit.err)
	case readErr != nil:
		return failed(e.events, fmt.Errorf("read gavel %s result: %w", e.job.Kind, readErr))
	case delivery.produced && delivery.sendErr != nil:
		// The client cannot get an error event it could not get the result on.
		logger.Infof("gavel job: %v", delivery.failure(e.job.Kind, exit.code))
		return max(exit.code, 1)
	case !delivery.produced:
		failed(e.events, delivery.failure(e.job.Kind, exit.code))
		return max(exit.code, 1)
	}
	logger.Infof("gavel job: gavel %s stopped after shutdown with exit code %d", e.job.Kind, exit.code)
	return exit.code
}

// sendResult sends the child's compressed snapshot as the result event.
func sendResult(events *eventWriter, payload []byte) error {
	if err := events.Encode(Event{Event: EventResult, Encoding: EncodingZstd, Data: payload}); err != nil {
		return fmt.Errorf("send result event: %w", err)
	}
	return nil
}

// awaitClient blocks until the client sends a command or goes away, and
// returns why the child must stop: every command does, though only shutdown is known.
func awaitClient(commands *json.Decoder) error {
	var cmd Command
	switch err := commands.Decode(&cmd); {
	case errors.Is(err, io.EOF):
		return errors.New("client gone")
	case err != nil:
		return fmt.Errorf("read the client's commands: %w", err)
	case cmd.Cmd != CmdShutdown:
		return fmt.Errorf("unknown command %q", cmd.Cmd)
	}
	return errors.New("the client sent shutdown")
}

// failed reports err as the job's error event and returns exit code 1.
func failed(events *eventWriter, err error) int {
	logger.Infof("gavel job failed: %v", err)
	if encodeErr := events.Encode(Event{Event: EventError, Error: err.Error()}); encodeErr != nil {
		logger.Infof("gavel job: send error event: %v", encodeErr)
	}
	return 1
}
