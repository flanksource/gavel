package testrunner

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/flanksource/clicky/exec"
	commonsCtx "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/slots"
)

// PackageTimeoutReason is the diagnostics reason a package that ran past its
// deadline is captured with, in the log and on the run's process trace.
func PackageTimeoutReason(label string) string { return "package-timeout:" + label }

// packageSupervision is what the supervisor of one package subprocess saw:
// whether it had to kill it, and the Go test binaries it asked for a
// goroutine dump first.
type packageSupervision struct {
	timedOut atomic.Bool
	// settled closes once the supervisor is done with the process: a binary
	// that exits on its SIGQUIT can end go test before the dump wait does.
	settled     chan struct{}
	dumped      []goTestBinary
	interrupted error
}

type testPressureWatch func(context.Context, func() bool) error

func (s *packageSupervision) TimedOut() bool { return s.timedOut.Load() }

// Dumped are the binaries the supervisor of a timed-out package SIGQUIT,
// once it has finished with them; call it only when TimedOut.
func (s *packageSupervision) Dumped() []goTestBinary {
	<-s.settled
	return s.dumped
}

// supervisePackage arms the package's deadline (the per-package timeout and
// the global --timeout) and returns the context to run the process under.
// When a deadline fires while the process runs, the supervisor captures
// diagnostics, asks the Go test binaries under the process for a goroutine
// dump (SIGQUIT) and waits for it, then kills the tree. The process is run
// under a context the supervisor cancels only after that, and with no timer of
// its own, so nothing kills it before its dump is taken.
func (o *TestOrchestrator) supervisePackage(parent commonsCtx.Context, process *exec.Process, label string, watch testPressureWatch) (commonsCtx.Context, context.CancelFunc, *packageSupervision) {
	return o.superviseProcess(parent, process, label, o.packageTimeout(process), watch)
}

// packageTimeout is the deadline one test package gets: --test-timeout, else
// the timeout its runtime set on the process.
func (o *TestOrchestrator) packageTimeout(process *exec.Process) time.Duration {
	if o.TestTimeout > 0 {
		return o.TestTimeout
	}
	return process.Timeout
}

// superviseProcess is supervisePackage with an explicit deadline; 0 leaves
// only the run's --timeout. A go test batch passes 0 and holds each of its
// packages to its own deadline instead (goPackageDeadlines).
func (o *TestOrchestrator) superviseProcess(parent commonsCtx.Context, process *exec.Process, label string, timeout time.Duration, watch testPressureWatch) (commonsCtx.Context, context.CancelFunc, *packageSupervision) {
	supervision := &packageSupervision{settled: make(chan struct{})}
	process.WithTimeout(0)

	base := context.Context(parent)
	if o.Context != nil {
		merged, cancelMerge := mergeParentContext(base, o.Context)
		base = merged
		go func() {
			<-merged.Done()
			cancelMerge()
		}()
	}
	var (
		pkgCtx    context.Context
		cancelPkg context.CancelFunc
	)
	if timeout > 0 {
		pkgCtx, cancelPkg = context.WithTimeout(base, timeout)
	} else {
		pkgCtx, cancelPkg = context.WithCancel(base)
	}
	runCtx, cancelRun := context.WithCancel(context.Background())

	pressure := startPressureWatch(pkgCtx, process, watch)
	go func() {
		defer close(supervision.settled)
		defer cancelRun()
		select {
		case <-pkgCtx.Done():
		case stopErr := <-pressure:
			if pkgCtx.Err() == nil && process.IsRunning() {
				supervision.interrupted = stopErr
				logger.Warnf("Stopping test package %s: %v", label, stopErr)
				if err := process.KillTree(); err != nil {
					supervision.interrupted = errors.Join(stopErr, fmt.Errorf("stop test tree: %w", err))
				}
				return
			}
		}
		o.stopPackage(pkgCtx, process, label, supervision)
	}()

	return commonsCtx.NewContext(runCtx), func() { cancelPkg(); <-supervision.settled }, supervision
}

func startPressureWatch(ctx context.Context, process *exec.Process, watch testPressureWatch) <-chan error {
	if watch == nil {
		return nil
	}
	stopping := make(chan error, 1)
	go func() {
		if err := watch(ctx, process.IsRunning); err != nil && ctx.Err() == nil {
			stopping <- err
		}
	}()
	return stopping
}

func (o *TestOrchestrator) stopPackage(ctx context.Context, process *exec.Process, label string, supervision *packageSupervision) {
	if process.IsRunning() {
		supervision.timedOut.Store(true)
		logger.Warnf("test package %s exceeded deadline — capturing diagnostics before killing tree", label)
		captureGlobalDiagnostics(PackageTimeoutReason(label))
		if o.deadlineExceeded(ctx) {
			supervision.dumped = quitGoTestBinaries(process.Pid(), goroutineDumpWait)
		}
	} else if process.Pid() == 0 || process.ExitCode() == 0 {
		return
	}
	// A native test timeout can exit before our deadline, leaving helpers in the runner's group.
	if err := process.KillTree(); err != nil {
		logger.Warnf("kill-tree failed for %s: %v", label, err)
	}
}

// deadlineExceeded tells a deadline (the package's or the run's --timeout)
// from a stop, which kills without waiting for goroutine dumps.
func (o *TestOrchestrator) deadlineExceeded(pkgCtx context.Context) bool {
	return errors.Is(pkgCtx.Err(), context.DeadlineExceeded) ||
		o.Context != nil && errors.Is(o.Context.Err(), context.DeadlineExceeded)
}

// mergeParentContext returns a child context that is cancelled when either
// primary or parent is cancelled. Cancelling child never cancels the parents.
func mergeParentContext(primary, parent context.Context) (context.Context, context.CancelFunc) {
	child, cancel := context.WithCancel(primary)
	if parent == nil {
		return child, cancel
	}
	go func() {
		select {
		case <-parent.Done():
			cancel()
		case <-child.Done():
		}
	}()
	return child, cancel
}

// captureGlobalDiagnostics is set by the CLI layer. It is called with the
// reason (PackageTimeoutReason) before each subprocess kill so timeout output
// captures live goroutine, task, and process state.
var captureGlobalDiagnostics = func(string) {}

// admission is how a dispatched shard's command gets its slots. The zero value,
// a command of a run without a Dispatcher, waits for as many as it can use.
type admission struct {
	// slots is the most it may take, and the -p of a go test where slots are not
	// configured.
	slots int
	// now fails with slots.ErrNoFreeSlot rather than waiting for a slot.
	now bool
}

func (a admission) dispatched() bool { return a.slots > 0 }

func (o *TestOrchestrator) acquireSlots(ctx commonsCtx.Context, request slots.Request, admit admission) (*slots.Lease, error) {
	acquire := slots.Acquire
	if admit.now {
		acquire = slots.TryAcquire
	}
	if !request.Limits.Enabled() {
		return acquire(ctx, request)
	}
	parent, cancel := mergeParentContext(ctx, o.Context)
	defer cancel()
	for {
		lease, err := acquire(parent, request)
		if err != nil {
			return nil, err
		}
		ready, err := lease.CanStart()
		if ready {
			return lease, nil
		}
		if err := errors.Join(err, lease.Close()); err != nil {
			return nil, err
		}
		if admit.now {
			return nil, fmt.Errorf("%w: this machine came under pressure", slots.ErrNoFreeSlot)
		}
	}
}

// SetCaptureGlobalDiagnostics installs the diagnostics hook invoked by the
// per-package supervisor before it kills a timed-out subprocess. The caller
// is responsible for ensuring the hook itself is safe to run concurrently.
func SetCaptureGlobalDiagnostics(fn func(reason string)) {
	if fn == nil {
		captureGlobalDiagnostics = func(string) {}
		return
	}
	captureGlobalDiagnostics = fn
}
