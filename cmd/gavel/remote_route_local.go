package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"

	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/slots"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// localWaitNotice is how long work waits for this machine before that is said:
// its slots are often taken for a moment.
var localWaitNotice = 3 * time.Second

// localWaitStale is how long after the last Load nothing waits anymore: while
// work does, the router asks far more often.
const localWaitStale = 5 * time.Second

// localTarget is this machine to one Dispatch.
type localTarget struct {
	router *offloadRouter
	kind   string
	run    func(context.Context, router.Shard) (router.Report, error)
	route  func(shard int) int // the ID of its route

	mu      sync.Mutex
	running int       // shards
	since   time.Time // when other programs were first seen to hold every slot
	step    *clickytask.Step
	waiting *remoteStatus // the page's row of step, which the next shard goes on with
	stale   *time.Timer   // ends the wait
}

func (t *localTarget) Name() string               { return verify.LocalRunner }
func (t *localTarget) Open(context.Context) error { return nil }
func (t *localTarget) OpenCost() time.Duration    { return 0 }

func (t *localTarget) Run(ctx context.Context, shard router.Shard) (router.Report, error) {
	waited := t.begin()
	defer t.end()
	if waited == nil {
		return t.run(ctx, shard)
	}
	waited.placed(t.route(shard.ID), shardWork(shard))
	waited.phase(remote.Phase{Name: remote.PhaseRunning})
	report, err := t.run(ctx, shard)
	waited.end(err)
	return report, err
}

// begin counts a shard in and returns the wait it ends, if any.
func (t *localTarget) begin() *remoteStatus {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.running++
	waited := t.waiting
	t.waiting = nil
	t.stopWaiting()
	return waited
}

func (t *localTarget) end() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.running--
}

// Load is asked for only while work is left to place.
func (t *localTarget) Load(ctx context.Context) (router.Load, error) {
	load := router.Load{Slots: 1, Free: 1, OS: runtime.GOOS, Arch: runtime.GOARCH}
	if t.kind == job.KindLint {
		return load, nil // linters here run one at a time
	}
	available, err := slots.Available(ctx, slots.Request{Limits: t.router.limits, WorkDir: t.router.workDir, Command: "gavel test"})
	load.Slots, load.Free = available.Limit, available.Free
	if err == nil {
		t.observe(load.Free == 0)
	}
	return load, err
}

// observe says when work has waited for a while for others to free this
// machine's slots. The wait ends with the next shard here, or once nothing asks
// for a slot here anymore.
func (t *localTarget) observe(full bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	switch {
	case !full || t.running > 0:
		t.since = time.Time{}
	case t.waiting != nil:
		t.stale.Reset(localWaitStale)
	case t.since.IsZero():
		t.since = time.Now()
	case time.Since(t.since) >= localWaitNotice:
		t.step = t.router.group(t.kind).StartStep("this machine")
		t.waiting = &remoteStatus{offload: t.router.offload, task: t.step.Task(),
			work: testui.RemoteWork{ID: fmt.Sprintf("local/shard-%d", t.router.parts.Add(1)), Runner: verify.LocalRunner, Kind: t.kind}}
		t.waiting.phase(remote.Phase{Name: remote.PhaseQueue})
		t.stale = time.AfterFunc(localWaitStale, t.giveUp)
	}
}

// giveUp ends a wait that no shard here came of.
func (t *localTarget) giveUp() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.waiting != nil {
		t.router.offload.dropWork(t.waiting.work.ID)
		t.waiting = nil
	}
	t.stopWaiting()
}

func (t *localTarget) stopWaiting() {
	t.since = time.Time{}
	if t.step != nil {
		t.stale.Stop()
		t.step.Finish(nil)
		t.step = nil
	}
}
