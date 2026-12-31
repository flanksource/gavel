package router_test

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/flanksource/gavel/remote/router"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var suiteT *testing.T

func TestRouter(t *testing.T) {
	suiteT = t
	RegisterFailHandler(Fail)
	RunSpecs(t, "Router Suite")
}

// bubble runs body on a fake clock. It panics when body leaves a goroutine
// behind, so every spec also checks that router.Run cleans up.
func bubble(body func()) {
	GinkgoHelper()
	synctest.Test(suiteT, func(*testing.T) {
		defer GinkgoRecover()
		body()
	})
}

const here = "local"

// fakeTarget grants slots and takes each unit's real duration on the fake clock.
type fakeTarget struct {
	name     string
	slots    int
	perShard int
	openCost time.Duration
	takes    func(router.Unit) time.Duration
	onLoad   func(context.Context) error
	onOpen   func(context.Context) error
	// onRun runs once a shard holds its slots; an error ends the shard at once.
	onRun func(context.Context, router.Shard) error

	mu     sync.Mutex
	others int // slots other processes hold
	held   int
	loads  int
	opens  int
	pushes int
	shards []router.Shard
	ran    map[string]int
}

func newFake(name string, slots int, openCost time.Duration) *fakeTarget {
	return &fakeTarget{name: name, slots: slots, openCost: openCost, ran: map[string]int{}}
}

func (f *fakeTarget) Name() string            { return f.name }
func (f *fakeTarget) OpenCost() time.Duration { return f.openCost }

func (f *fakeTarget) Load(ctx context.Context) (router.Load, error) {
	f.mu.Lock()
	f.loads++
	load := router.Load{Slots: f.slots, Free: max(0, f.slots-f.others-f.held), PerShard: f.perShard}
	f.mu.Unlock()
	if f.onLoad != nil {
		if err := f.onLoad(ctx); err != nil {
			return router.Load{}, err
		}
	}
	return load, nil
}

func (f *fakeTarget) Open(ctx context.Context) error {
	f.mu.Lock()
	f.opens++
	f.mu.Unlock()
	if f.onOpen != nil {
		return f.onOpen(ctx)
	}
	return sleep(ctx, f.openCost)
}

func (f *fakeTarget) Run(ctx context.Context, shard router.Shard) (router.Report, error) {
	if !f.acquire(shard.Slots) {
		return router.Report{}, router.ErrBusy
	}
	defer f.release(shard.Slots)
	if f.onRun != nil {
		if err := f.onRun(ctx, shard); err != nil {
			return router.Report{}, err
		}
	}
	report := router.Report{Durations: map[string]time.Duration{}}
	var sum, longest time.Duration
	for _, unit := range shard.Units {
		took := 10 * time.Second
		if f.takes != nil {
			took = f.takes(unit)
		}
		report.Durations[unit.Key()] = took
		sum, longest = sum+took, max(longest, took)
	}
	if err := sleep(ctx, max(longest, sum/time.Duration(shard.Slots))); err != nil {
		return router.Report{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.shards = append(f.shards, shard)
	for _, unit := range shard.Units {
		f.ran[unit.Path]++
	}
	return report, nil
}

func (f *fakeTarget) acquire(slots int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pushes++
	if slots < 1 || f.slots-f.others-f.held < slots {
		return false
	}
	f.held += slots
	return true
}

func (f *fakeTarget) release(slots int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.held -= slots
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// fixed estimates by target and unit path, 10s for the rest.
type fixed map[string]map[string]router.Estimate

func (f fixed) Estimate(target string, unit router.Unit) router.Estimate {
	if estimate, ok := f[target][unit.Path]; ok {
		return estimate
	}
	return router.Estimate{Duration: 10 * time.Second}
}

func (fixed) Record(string, []router.Unit, router.Report) {}

// outcome is one router.Run as its caller sees it.
type outcome struct {
	routes   []router.Route
	live     []router.Route
	warnings []string
	err      error
	took     time.Duration
}

func run(ctx context.Context, estimator router.Estimator, units []router.Unit, targets ...*fakeTarget) outcome {
	var out outcome
	opts := router.Options{
		Units: units, Local: here, MinGain: 5 * time.Second, Estimator: estimator,
		OnRoute: func(route router.Route) { out.live = append(out.live, route) },
		Warn:    func(message string) { out.warnings = append(out.warnings, message) },
	}
	for _, target := range targets {
		opts.Targets = append(opts.Targets, target)
	}
	started := time.Now()
	out.routes, out.err = router.Run(ctx, opts)
	out.took = time.Since(started)
	return out
}

func goUnit(path string, candidates ...string) router.Unit {
	return router.Unit{Kind: "test", Name: "go", Path: path, Group: "go", Candidates: candidates}
}
