package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/serve"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// runnerSession is a *runner.Session.
type runnerSession interface {
	Load(ctx context.Context) (serve.RunnerStatus, error)
	Sync(ctx context.Context, source runner.JobSource) error
	Run(ctx context.Context, j job.Job, opts runner.RunJobOptions) (*testui.Snapshot, int, error)
	Close(ctx context.Context) error
}

// sharedCall does something once for several callers, each of whom may stop
// waiting for it without stopping it.
type sharedCall[T any] struct {
	start             sync.Once
	done              chan struct{}
	started, finished atomic.Bool
	value             T
	err               error
}

func (s *sharedCall[T]) get(ctx context.Context, do func() (T, error)) (T, error) {
	s.start.Do(func() {
		s.done = make(chan struct{})
		s.started.Store(true)
		go func() {
			s.value, s.err = do()
			s.finished.Store(true)
			close(s.done)
		}()
	})
	select {
	case <-s.done:
		return s.value, s.err
	case <-ctx.Done():
		var none T
		return none, context.Cause(ctx)
	}
}

// routedRunner is one runner to the router. The run's tests and linters, each
// scheduled by a router.Run of their own, share its session.
type routedRunner struct {
	router *offloadRouter
	name   string
	cfg    verify.RemoteRunner
	env    map[string]string

	connected sharedCall[runnerSession]
	synced    sharedCall[struct{}]
	closed    atomic.Bool
	giveUp    chan struct{} // closed to stop connecting

	mu   sync.Mutex
	loss *router.LostError
}

func (t *routedRunner) Name() string { return t.name }

func (t *routedRunner) lost() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.loss != nil
}

// noted remembers a loss, so that later units of the run do not try the runner.
func (t *routedRunner) noted(err error) error {
	var loss *router.LostError
	if errors.As(err, &loss) {
		t.mu.Lock()
		t.loss = loss
		t.mu.Unlock()
	}
	return err
}

func (t *routedRunner) session(ctx context.Context) (runnerSession, error) {
	return t.connected.get(ctx, func() (runnerSession, error) {
		ctx, cancel := context.WithCancel(t.router.offload.ctx)
		go func() {
			select {
			case <-t.giveUp:
				cancel()
			case <-ctx.Done():
			}
		}()
		var session runnerSession
		err := t.stage(ctx, "connect", func(ctx context.Context, say func(remote.Phase)) (err error) {
			say(remote.Phase{Name: remote.PhaseConnect})
			session, err = t.router.offload.connect(ctx, t.name)
			return err
		})
		return session, err
	})
}

// Load reads the runner's free slots. A container is started and provisioned
// to connect to it, which its deadline does not allow for: until Open has, it
// counts as one free slot.
func (t *routedRunner) Load(ctx context.Context) (router.Load, error) {
	if t.cfg.SSH == nil && !t.synced.finished.Load() {
		return router.Load{Slots: 1, Free: 1, OS: "linux", Arch: runtime.GOARCH}, nil
	}
	session, err := t.session(ctx)
	if err != nil {
		return router.Load{}, t.noted(err)
	}
	status, err := session.Load(ctx)
	if err != nil {
		return router.Load{}, t.noted(err)
	}
	return router.Load{Slots: status.Slots.Limit, Free: status.Slots.Free, PerShard: status.JobSlots, OS: status.OS, Arch: status.Arch}, nil
}

// Open connects to the runner and syncs the working tree to it.
func (t *routedRunner) Open(ctx context.Context) error {
	_, err := t.synced.get(ctx, func() (struct{}, error) {
		started, runCtx := time.Now(), t.router.offload.ctx
		session, err := t.session(runCtx)
		if err != nil {
			return struct{}{}, err
		}
		snapshot, err := t.router.offload.snapshot(runCtx)
		if err != nil {
			return struct{}{}, err
		}
		if err := t.stage(runCtx, "prepare", func(ctx context.Context, say func(remote.Phase)) error {
			return session.Sync(ctx, runner.JobSource{Root: t.router.offload.gitRoot, Snapshot: &snapshot, Prepare: t.preparation(), OnPhase: say})
		}); err != nil {
			return struct{}{}, err
		}
		unit := t.openUnit()
		t.router.history.Record(t.name, []router.Unit{unit}, router.Report{Durations: map[string]time.Duration{unit.Key(): time.Since(started)}})
		return struct{}{}, nil
	})
	return t.noted(err)
}

// stage does what the runner must do before it can take shards, shown as a step
// of its own while it lasts. Stopping the step ends the ctx of work.
func (t *routedRunner) stage(ctx context.Context, name string, work func(ctx context.Context, say func(remote.Phase)) error) error {
	kind := job.KindLint
	if t.preparation().Tests {
		kind = job.KindTest
	}
	offload := t.router.offload
	step := t.router.group(kind).StartStep(t.name + " · " + name)
	ctx, cancel := context.WithCancel(ctx)
	stopped := context.AfterFunc(step.Task().Context(), cancel)
	status := &remoteStatus{offload: offload, task: step.Task(), work: testui.RemoteWork{ID: t.name, Runner: t.name, Kind: kind}}
	err := work(ctx, status.phase)
	stopped() // the connection outlives the step
	if err != nil && ctx.Err() == nil {
		status.end(err)
		step.Task().SetName(fmt.Sprintf("%s · %s failed", t.name, name))
	} else {
		offload.dropWork(status.work.ID)
	}
	step.Finish(stepError(err))
	return err
}

// preparation is what the work that may come to the runner needs.
func (t *routedRunner) preparation() *job.Preparation {
	var p job.Preparation
	for _, placement := range t.router.placements {
		if !slices.Contains(placement.Candidates, t.name) {
			continue
		}
		if placement.Kind == job.KindTest {
			p.Tests, p.Frameworks, p.Paths = true, appendNew(p.Frameworks, placement.Name), t.router.testPaths
		} else {
			p.Lint, p.Linters = true, appendNew(p.Linters, placement.Name)
		}
	}
	return &p
}

// openUnit is what the history keeps the time Open takes under.
func (t *routedRunner) openUnit() router.Unit { return router.Unit{Kind: "open", Name: t.name} }

func (t *routedRunner) OpenCost() time.Duration {
	return t.router.history.Estimate(t.name, t.openUnit()).Duration
}

func (t *routedRunner) run(ctx context.Context, shard router.Shard, route int) (router.Report, error) {
	session, err := t.session(ctx)
	if err != nil {
		return router.Report{}, t.noted(err)
	}
	report, err := t.router.runShard(ctx, t, session, shard, route)
	return report, t.noted(err)
}

// close ends the runner's session, the first time, or the attempt to open one.
// What a lost runner cannot release was reported with its loss.
func (t *routedRunner) close(ctx context.Context) error {
	if !t.connected.started.Load() || !t.closed.CompareAndSwap(false, true) {
		return nil
	}
	if !t.connected.finished.Load() {
		close(t.giveUp)
	}
	session, err := t.session(ctx)
	if err != nil {
		return nil // no work went to it, and a failure to connect was reported then
	}
	if err := session.Close(ctx); err != nil && !t.lost() {
		return err
	}
	return nil
}
