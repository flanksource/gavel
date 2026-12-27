package fixtures

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	cexec "github.com/flanksource/clicky/exec"

	"github.com/flanksource/gavel/fixtures/internal/prmutation"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/slots"
)

// workerWire carries the request and the descriptor for worker events.
type workerWire struct {
	input  []byte
	events *os.File
}

// workerTransport starts a fixture worker and carries the protocol to it: a
// local process (processWorker) or a gavel on a remote runner (runnerWorker).
// runWorker owns the event loop over either.
type workerTransport interface {
	// openAnswers gives the host the write end. The transport owns the reader.
	openAnswers() (io.WriteCloser, error)
	// run starts the worker over wire and returns once it exited.
	run(ctx context.Context, wire workerWire) error
	// kill stops a worker whose event stream can no longer be trusted.
	kill() error
}

// processWorker runs the worker as a child of this executable: the request on
// stdin, events on fd 3, answers on fd 4 (WorkerProcessIO).
type processWorker struct {
	options RunnerOptions
	slots   slots.Limits
	mu      sync.Mutex
	process *cexec.Process
	answers *os.File
}

func (w *processWorker) openAnswers() (io.WriteCloser, error) {
	reader, writer, err := os.Pipe()
	w.answers = reader
	return writer, err
}

// workerReportGrace is how long past the run's deadline a worker, which ends
// its own work then, has to report before it is interrupted. It outlasts the
// 5s a command gets to stop and the 2s its output gets to close.
const workerReportGrace = 10 * time.Second

// reportingContext is ctx for a worker sent the run's deadline: it ends with
// ctx when the run is stopped, and workerReportGrace later at the deadline.
func reportingContext(ctx context.Context) (context.Context, func()) {
	worker, cancel := context.WithCancel(context.WithoutCancel(ctx))
	stop := context.AfterFunc(ctx, func() {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			time.AfterFunc(workerReportGrace, cancel)
			return
		}
		cancel()
	})
	return worker, func() { stop(); cancel() }
}

func (w *processWorker) run(ctx context.Context, wire workerWire) (err error) {
	defer func() { err = errors.Join(err, w.answers.Close()) }()
	workerCtx, release := reportingContext(ctx)
	defer release()
	args := []string{WorkerCommand}
	if prmutation.Allowed(ctx) {
		args = append(args, WorkerMutationsFlag)
	}
	p := cexec.NewExec(w.options.ExecutablePath, args...).WithCwd(w.options.WorkDir).WithContext(workerCtx).WithProcessGroup().
		WithStdin(bytes.NewReader(wire.input)).WithExtraFiles([]*os.File{wire.events, w.answers})
	if err := w.options.ProcessRuntime.Apply(p); err != nil {
		return err
	}
	if w.slots.Enabled() {
		p.WithTimeout(0)
	}
	limits := p.ResourceLimits()
	limits.StopGrace = 5 * time.Second
	p.WithResourceLimits(limits)
	w.mu.Lock()
	w.process = p
	w.mu.Unlock()
	if err := p.Run().Result().Error; err != nil {
		return err
	}
	return ctx.Err()
}

func (w *processWorker) kill() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.process == nil {
		return nil
	}
	return w.process.KillTree()
}

// runnerWorker runs `gavel __fixture-worker --stdio` on a remote runner: only
// stdin and stdout cross a container or pod exec, so the request and then the
// answers go on stdin and the events come back on stdout (WorkerStdIO).
type runnerWorker struct {
	runner  runnerapi.Runner
	mu      sync.Mutex
	cancel  context.CancelFunc
	answers *io.PipeReader
}

func (w *runnerWorker) openAnswers() (io.WriteCloser, error) {
	// Kubernetes may still be copying stdin after Exec returns. Closing only
	// the writer delivers EOF to pending and late reads without holding an FD.
	reader, writer := io.Pipe()
	w.answers = reader
	return writer, nil
}

// runnerWorkerStderrLimit bounds the worker's stderr a failure quotes.
const runnerWorkerStderrLimit = 16 << 10

func (w *runnerWorker) run(ctx context.Context, wire workerWire) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	w.mu.Lock()
	w.cancel = cancel
	w.mu.Unlock()
	stderr := &tailBuffer{limit: runnerWorkerStderrLimit}
	code, err := w.runner.Exec(ctx, runnerapi.ExecRequest{
		Argv:   []string{w.runner.GavelPath(), WorkerCommand, WorkerStdioFlag},
		Dir:    w.runner.SourceDir(),
		Stdin:  io.MultiReader(bytes.NewReader(wire.input), w.answers),
		Stdout: wire.events,
		Stderr: stderr,
	})
	if err != nil {
		return fmt.Errorf("run fixture worker on runner %s: %w", w.runner.Name(), err)
	}
	if code != 0 {
		return fmt.Errorf("fixture worker on runner %s exited %d: %s", w.runner.Name(), code, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func (w *runnerWorker) kill() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cancel != nil {
		w.cancel()
	}
	return nil
}

// tailBuffer keeps the last limit bytes written to it.
type tailBuffer struct {
	mu    sync.Mutex
	limit int
	buf   []byte
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = append(b.buf, p...)
	if over := len(b.buf) - b.limit; over > 0 {
		b.buf = b.buf[over:]
	}
	return len(p), nil
}

func (b *tailBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.buf)
}
