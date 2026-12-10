package fixtures

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	cexec "github.com/flanksource/clicky/exec"

	"github.com/flanksource/gavel/remote/targetapi"
	"github.com/flanksource/gavel/slots"
)

// workerWire is the worker's side of the protocol: the request it reads, the
// descriptor it writes events to, and the one it reads the parent's answers
// from.
type workerWire struct {
	input   []byte
	events  *os.File
	answers *os.File
}

// workerTransport starts a fixture worker and carries the protocol to it: a
// local process (processWorker) or a gavel on a remote target (targetWorker).
// runWorker owns the event loop over either.
type workerTransport interface {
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
}

func (w *processWorker) run(ctx context.Context, wire workerWire) error {
	p := cexec.NewExec(w.options.ExecutablePath, WorkerCommand).WithCwd(w.options.WorkDir).WithContext(ctx).WithProcessGroup().
		WithStdin(bytes.NewReader(wire.input)).WithExtraFiles([]*os.File{wire.events, wire.answers})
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
	return p.Run().Result().Error
}

func (w *processWorker) kill() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.process == nil {
		return nil
	}
	return w.process.KillTree()
}

// targetWorker runs `gavel __fixture-worker --stdio` on a remote target: only
// stdin and stdout cross a container or pod exec, so the request and then the
// answers go on stdin and the events come back on stdout (WorkerStdIO).
type targetWorker struct {
	target targetapi.Target
	mu     sync.Mutex
	cancel context.CancelFunc
}

// targetWorkerStderrLimit bounds the worker's stderr a failure quotes.
const targetWorkerStderrLimit = 16 << 10

func (w *targetWorker) run(ctx context.Context, wire workerWire) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	w.mu.Lock()
	w.cancel = cancel
	w.mu.Unlock()
	stderr := &tailBuffer{limit: targetWorkerStderrLimit}
	code, err := w.target.Exec(ctx, targetapi.ExecRequest{
		Argv:   []string{w.target.GavelPath(), WorkerCommand, WorkerStdioFlag},
		Dir:    w.target.SourceDir(),
		Stdin:  io.MultiReader(bytes.NewReader(wire.input), wire.answers),
		Stdout: wire.events,
		Stderr: stderr,
	})
	if err != nil {
		return fmt.Errorf("run fixture worker on target %s: %w", w.target.Name(), err)
	}
	if code != 0 {
		return fmt.Errorf("fixture worker on target %s exited %d: %s", w.target.Name(), code, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func (w *targetWorker) kill() error {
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
