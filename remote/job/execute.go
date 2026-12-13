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

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/safefs"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// Options is where and how Execute runs a job.
type Options struct {
	ArtifactURL string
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
	if err != nil && (!errors.Is(err, io.EOF) || len(line) == 0) {
		return failed(json.NewEncoder(opts.Events), fmt.Errorf("read job: %w", err))
	}
	var j Job
	if err := json.Unmarshal(line, &j); err != nil {
		return failed(json.NewEncoder(opts.Events), fmt.Errorf("decode job: %w", err))
	}
	opts.Stdin = reader
	return Execute(ctx, j, opts)
}

// Execute runs j in opts.SourceDir: it binds the child's UI listener,
// announces it as the ui event and runs `gavel test|lint`. Once the child has
// written its result, the result event is sent and the child keeps its UI up
// until the client sends shutdown or closes Stdin; then the child is stopped
// and its exit code is the job's. A job that fails ends with an error event.
func Execute(ctx context.Context, j Job, opts Options) int {
	if opts.Events == nil {
		logger.Errorf("gavel job: no events writer to report on")
		return 1
	}
	events := json.NewEncoder(opts.Events)
	if err := opts.validate(); err != nil {
		return failed(events, err)
	}
	if err := checkJob(j); err != nil {
		return failed(events, err)
	}
	if opts.RunCommand == nil {
		opts.RunCommand = RunCommand
	}
	run := execution{ctx: ctx, job: j, opts: opts, events: events}
	if len(j.Failed) > 0 || opts.ArtifactURL != "" {
		dir, err := os.MkdirTemp("", "gavel-job-*")
		if err != nil {
			return failed(events, fmt.Errorf("create job directory: %w", err))
		}
		defer removeJobDir(dir)
		if opts.ArtifactURL != "" {
			run.outputs, err = newOutputs(opts.ArtifactURL, dir)
			if err != nil {
				return failed(events, err)
			}
		}
		if len(j.Failed) == 0 {
			return run.execute()
		}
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

func removeJobDir(dir string) {
	if err := safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: os.TempDir()}); err != nil {
		logger.Infof("gavel job: remove %s: %v", dir, err)
	}
}

// execution is one running job.
type execution struct {
	ctx     context.Context
	job     Job
	opts    Options
	events  *json.Encoder
	outputs *outputs
	failed  string // the --failed snapshot file, when the job carries one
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
	if err := e.events.Encode(Event{Event: EventUI, Port: port, Token: token}); err != nil {
		logger.Infof("gavel job: send ui event: %v", errors.Join(err, listener.Close(), resultWriter.Close()))
		return 1
	}
	childCtx, stopChild := context.WithCancel(e.ctx)
	defer stopChild()
	exited := make(chan childExit, 1)
	go func() {
		code, err := e.opts.RunCommand(childCtx, CommandSpec{
			Dir: e.opts.SourceDir, Args: ChildArgs(e.opts.GavelPath, e.job, e.opts.SourceDir, e.failed),
			Env: childEnv(e.job.Env, append(e.outputs.env(), testui.TokenEnv+"="+token)...), ExtraFiles: []*os.File{listener, resultWriter},
			Stdout: e.opts.Stderr, Stderr: e.opts.Stderr,
		})
		exited <- childExit{code: code, err: err}
	}()
	payload, readErr := io.ReadAll(results)
	delivery := resultDelivery{produced: readErr == nil && len(payload) > 0}
	var uploadErr error
	if delivery.produced {
		event := Event{Event: EventResult, Encoding: EncodingZstd, Data: payload}
		if e.outputs != nil {
			event.ArtifactRun = e.outputs.run
			uploadErr = e.outputs.upload(e.ctx, e.job.Kind, payload)
		}
		delivery.sendErr = e.events.Encode(event)
		delivery.clientGone = e.ctx.Err() != nil
	}
	if delivery.delivered() {
		awaitShutdown(e.ctx, json.NewDecoder(e.opts.Stdin))
	}
	stopChild()
	exit := <-exited
	if uploadErr != nil {
		return failed(e.events, fmt.Errorf("retain job artifacts: %w", uploadErr))
	}
	return e.finish(exit, delivery, readErr)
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
	clientGone bool // when sending failed
}

func (d resultDelivery) delivered() bool { return d.produced && d.sendErr == nil }

// failure explains a job whose result the client did not get: the child
// wrote none, or it could not be sent.
func (d resultDelivery) failure(kind string, code int) error {
	switch {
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

// awaitShutdown blocks until the client sends shutdown, closes its commands
// or ctx ends. Anything other than shutdown is logged; all of them stop the child.
func awaitShutdown(ctx context.Context, commands *json.Decoder) {
	received := make(chan error, 1)
	go func() {
		var cmd Command
		err := commands.Decode(&cmd)
		if err == nil && cmd.Cmd != CmdShutdown {
			err = fmt.Errorf("unknown command %q", cmd.Cmd)
		}
		received <- err
	}()
	select {
	case err := <-received:
		if err != nil {
			logger.Infof("gavel job: stopping the child: %v", err)
		}
	case <-ctx.Done():
		logger.Infof("gavel job: client gone; stopping the child")
	}
}

// failed reports err as the job's error event and returns exit code 1.
func failed(events *json.Encoder, err error) int {
	logger.Infof("gavel job failed: %v", err)
	if encodeErr := events.Encode(Event{Event: EventError, Error: err.Error()}); encodeErr != nil {
		logger.Infof("gavel job: send error event: %v", encodeErr)
	}
	return 1
}
