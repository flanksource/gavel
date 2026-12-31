package runner

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/serve"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// The stages a runner is lost in (router.LostError.Stage).
const (
	StageConnect = "connect" // reaching it, or reading its load
	StageSync    = "sync"    // pushing the snapshot or leasing the worktree
	StageRun     = "run"     // with a job on it
)

// leaseEndGrace is how long a lease has to end after a job of it vanished
// without a word: a container that dies takes both, in either order.
const leaseEndGrace = 2 * time.Second

// goneError marks an error that means the runner, or the connection to it,
// went away.
type goneError struct{ error }

func (e goneError) Unwrap() error { return e.error }

func gone(err error) error {
	if err == nil {
		return nil
	}
	return goneError{err}
}

func isGone(err error) bool {
	var marked goneError
	return errors.As(err, &marked)
}

// SessionOptions are the workspace a Session's jobs run on.
type SessionOptions struct {
	Source JobSource
	// OnPhase is called as OpenSession connects and syncs.
	OnPhase func(remote.Phase)
}

// Session is one runner for the length of a run: one connection, one synced
// worktree and any number of jobs in it. Connect opens it, Load may be asked
// for from then on, Sync makes it ready for Run, and Close ends it.
//
// A runner that goes away fails with a *router.LostError carrying the stage.
// Its session takes no more jobs: nothing is dialed or leased again. Problems
// on this machine, a cancelled ctx and what a runner itself reports of a job
// are other errors.
type Session struct {
	name   string
	runner JobRunner

	mu      sync.Mutex
	syncing *syncCall       // the Sync in flight
	closing context.Context // Close's, from its call on

	// Set once, under mu, by the Sync that succeeds before Close is called.
	workspace JobWorkspace
	release   func(context.Context) error // nil when there is nothing to release
	lease     *workspaceLease             // nil when nothing can end the hold on workspace

	running int               // jobs
	loss    *router.LostError // the first of a job

	giveBackOnce sync.Once
	givenBack    error

	closeOnce sync.Once
	closed    error
}

// errSessionClosed is what a session's calls fail with once it is closed.
var errSessionClosed = errors.New("the session is closed")

// syncCall is a Sync in flight, which stop cancels.
type syncCall struct {
	stop     context.CancelCauseFunc
	done     chan struct{}
	released error // of the workspace it took too late, valid once done is closed
}

// OpenSession connects to the named runner and syncs opts.Source to it. The
// caller must Close the session.
func OpenSession(ctx context.Context, resolver JobResolver, name string, opts SessionOptions) (*Session, error) {
	phases := RunJobOptions{OnPhase: opts.OnPhase}
	phases.phase(remote.PhaseConnect, name)
	session, err := Connect(ctx, resolver, name)
	if err != nil {
		return nil, err
	}
	phases.phase(PhaseSync, session.runner.Syncer())
	if err := session.Sync(ctx, opts.Source); err != nil {
		return nil, errors.Join(err, session.Close(ctx))
	}
	return session, nil
}

// Connect opens a session on the named runner without syncing anything to it.
// A container runner is started and provisioned first, which can take minutes.
func Connect(ctx context.Context, resolver JobResolver, name string) (*Session, error) {
	cfg, err := resolver.Config(name)
	if err != nil {
		return nil, err
	}
	if cfg.Kind() == verify.RunnerHTTPS {
		return nil, fmt.Errorf("runner %s is https, whose push is the run: it has no sessions, use RunJob", name)
	}
	s := &Session{name: name}
	if s.runner, err = resolver.JobRunner(ctx, name); err != nil {
		return nil, s.failure(ctx, StageConnect, err)
	}
	return s, nil
}

// Load is the runner's room for jobs of the work dir's repository, with Slots
// always set, asked for on the session's connection. A synced runner that may
// still be there, though it does not answer, fails with router.ErrAway.
func (s *Session) Load(ctx context.Context) (serve.RunnerStatus, error) {
	if err := s.leaseEnded(0); err != nil {
		return serve.RunnerStatus{}, s.failure(ctx, StageRun, err)
	}
	status, err := s.runner.Load(ctx)
	return status, s.failure(ctx, StageConnect, err)
}

// Sync pushes source once and leases one worktree for every job to come. Close
// cancels it, and it fails once the session is closed.
func (s *Session) Sync(ctx context.Context, source JobSource) error {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	call := &syncCall{stop: stop, done: make(chan struct{})}
	if err := s.startSync(call); err != nil {
		return fmt.Errorf("runner %s: %w", s.name, err)
	}
	defer close(call.done)
	workspace, release, err := s.runner.Job(ctx, source)
	if err == nil {
		if closing := s.keep(workspace, release); closing != nil {
			call.released = release(closing)
			err = errors.Join(errSessionClosed, call.released)
		}
	}
	s.mu.Lock()
	s.syncing = nil
	s.mu.Unlock()
	if err != nil {
		return s.failure(ctx, StageSync, fmt.Errorf("sync %s: %w", source.Root, err))
	}
	return nil
}

func (s *Session) startSync(call *syncCall) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.closing != nil:
		return errSessionClosed
	case s.workspace != nil || s.syncing != nil:
		return errors.New("the session is synced already")
	}
	s.syncing = call
	return nil
}

// keep makes workspace the session's, unless Close has been called: then it
// returns Close's context, and the workspace is the caller's to release.
func (s *Session) keep(workspace JobWorkspace, release func(context.Context) error) (closing context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closing != nil {
		return s.closing
	}
	s.workspace, s.release = workspace, release
	if leased, ok := workspace.(leasedWorkspace); ok {
		s.lease = leased.heldBy()
	}
	return nil
}

// begin counts a job in and returns the worktree it runs in, or why there is none.
func (s *Session) begin() (JobWorkspace, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.closing != nil:
		return nil, errSessionClosed
	case s.workspace == nil:
		return nil, errors.New("the session is not synced")
	case s.loss != nil:
		return nil, s.loss
	}
	s.running++
	return s.workspace, nil
}

// end counts a job out that failed with err, or did not. A lost runner may still
// run a job whose start it could not confirm, so its worktree is given back once
// the last job that is known has ended, rather than when the run does.
func (s *Session) end(ctx context.Context, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running--
	if s.loss == nil {
		errors.As(err, &s.loss)
	}
	if s.loss != nil && s.running == 0 && s.closing == nil && s.release != nil {
		go func() { _ = s.giveBack(context.WithoutCancel(ctx)) }() // Close returns its error
	}
}

// giveBack releases the worktree, once.
func (s *Session) giveBack(ctx context.Context) error {
	s.giveBackOnce.Do(func() {
		ctx, cancel := releaseContext(ctx)
		defer cancel()
		s.givenBack = s.release(ctx)
	})
	return s.givenBack
}

// Run runs j in the session's worktree and returns its result and exit code.
// Jobs may run at the same time. One the runner has no free slot for fails with
// job.ErrBusy.
func (s *Session) Run(ctx context.Context, j job.Job, opts RunJobOptions) (snapshot *testui.Snapshot, code int, err error) {
	if j, err = checkedJob(s.name, j); err != nil {
		return nil, 0, err
	}
	if opts.Stderr == nil {
		return nil, 0, fmt.Errorf("runner %s: RunJobOptions.Stderr is required", s.name)
	}
	workspace, err := s.begin()
	if err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", s.name, err)
	}
	defer func() { s.end(ctx, err) }()
	if err := s.leaseEnded(0); err != nil {
		return nil, 0, s.failure(ctx, StageRun, err)
	}
	runCtx := ctx
	if s.lease != nil {
		bound, stop := s.lease.bound(ctx)
		defer stop()
		runCtx = bound
	}
	snapshot, code, err = runWorkspaceJob(runCtx, workspace, j, opts)
	if err != nil {
		return nil, code, s.failure(ctx, StageRun, s.jobError(err))
	}
	return snapshot, code, nil
}

// jobError is a failed job's err, or the end of the session's lease when that
// is what ended the job.
func (s *Session) jobError(err error) error {
	if errors.Is(err, job.ErrBusy) {
		return err
	}
	var grace time.Duration
	if errors.Is(err, errNoResult) {
		grace = leaseEndGrace
	}
	return cmp.Or(s.leaseEnded(grace), err)
}

// leaseEnded waits up to grace for the session's lease to end, and returns why
// it did, or nil when it still holds.
func (s *Session) leaseEnded(grace time.Duration) error {
	s.mu.Lock()
	lease := s.lease
	s.mu.Unlock()
	if lease == nil {
		return nil
	}
	select {
	case <-lease.exited:
		return lease.ended()
	default:
	}
	select {
	case <-lease.exited:
		return lease.ended()
	case <-time.After(grace):
		return nil
	}
}

// failure is err as the session reports it: a *router.LostError when the
// runner went away and not merely ctx ended.
func (s *Session) failure(ctx context.Context, stage string, err error) error {
	switch cause := context.Cause(ctx); {
	case err == nil:
		return nil
	case cause != nil && !errors.Is(err, cause):
		return fmt.Errorf("runner %s: %w: %w", s.name, cause, err)
	case cause == nil && isGone(err):
		return &router.LostError{Target: s.name, Stage: stage, Err: err}
	}
	return fmt.Errorf("runner %s: %w", s.name, err)
}

// Close releases the session's worktree and connection, once no job is
// running. It cancels a Sync in flight and waits for it to release what it
// took. All that takes at most releaseContext; a Sync that has not stopped by
// then still releases its worktree when it does. Only the first call does
// anything; later ones return its error.
func (s *Session) Close(ctx context.Context) error {
	s.closeOnce.Do(func() {
		ctx, cancel := releaseContext(ctx)
		defer cancel()
		if err := errors.Join(s.releaseWorkspace(ctx), s.runner.Close()); err != nil {
			s.closed = fmt.Errorf("runner %s: %w", s.name, err)
		}
	})
	return s.closed
}

func (s *Session) releaseWorkspace(ctx context.Context) error {
	s.mu.Lock()
	s.closing = ctx
	call, release := s.syncing, s.release
	if call != nil {
		call.stop(errSessionClosed)
	}
	s.mu.Unlock()
	var err error
	switch {
	case release != nil:
		err = s.giveBack(ctx)
	case call != nil:
		select {
		case <-call.done:
			err = call.released
		case <-ctx.Done():
			return fmt.Errorf("the sync did not stop in time: %w", ctx.Err())
		}
	}
	if err != nil {
		return fmt.Errorf("release the job workspace: %w", err)
	}
	return nil
}

// within is fn's result, or ctx's error as soon as ctx ends, though fn, which
// is given the same ctx, may take longer to stop.
func within[T any](ctx context.Context, fn func() (T, error)) (T, error) {
	type result struct {
		value T
		err   error
	}
	done := make(chan result, 1)
	go func() {
		value, err := fn()
		done <- result{value, err}
	}()
	select {
	case r := <-done:
		return r.value, r.err
	case <-ctx.Done():
		var none T
		return none, context.Cause(ctx)
	}
}
