package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/runstatus"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
)

// offloadRouter is a run's router.Dispatcher: it spreads the packages and
// linters that remote.router or a rule leaves a choice for over this machine
// and runners. What a rule gives one runner alone is a remoteJob instead.
type offloadRouter struct {
	offload    *remoteOffload
	placements []remote.Placement
	minGain    time.Duration
	limits     slots.Limits // of a go test on this machine
	workDir    string
	tags       []string
	testJob    job.Job // what every shard's job of its kind carries
	lintJob    job.Job
	testPaths  []string // the paths tests are selected in, all when empty
	history    *router.History
	status     *runstatus.Reporter // nil publishes nothing
	runners    map[string]*routedRunner
	suits      sync.Map // SameFilesOn by unit and platform
	parts      atomic.Int64

	mu     sync.Mutex
	groups map[string]*clickytask.Group // by job kind
	shards []*routedShard               // finished, in the order they did
	routes []router.Route
	tests  bool // some test unit was dispatched
}

// routes reports whether some work has more than one place to run.
func routes(placements []remote.Placement) bool {
	return slices.ContainsFunc(placements, func(p remote.Placement) bool { return len(p.Candidates) > 1 })
}

// newOffloadRouter returns nil when no work has more than one place to run.
func newOffloadRouter(o *remoteOffload, req offloadRequest, placements []remote.Placement) (*offloadRouter, error) {
	if !routes(placements) {
		return nil, nil
	}
	r := &offloadRouter{offload: o, placements: placements, minGain: verify.DefaultRouterMinGain, workDir: req.WorkDir,
		tags: req.TestJob.Tags, testJob: routedTestJob(req.TestJob), lintJob: req.LintJob, testPaths: req.TestJob.Paths, runners: map[string]*routedRunner{}, groups: map[string]*clickytask.Group{}}
	r.testJob.Kind, r.lintJob.Kind, r.lintJob.ChangedFiles = job.KindTest, job.KindLint, req.Changed
	if req.Config.Router != nil {
		var err error
		if r.minGain, err = req.Config.Router.Gain(); err != nil {
			return nil, err
		}
	}
	config, err := verify.LoadGavelConfig(req.WorkDir)
	if err != nil {
		return nil, err
	}
	if r.limits, err = config.SlotLimits(); err != nil {
		return nil, err
	}
	r.limits = r.limits.ForTool("go")
	_, project, err := slots.ProjectDir(context.Background(), req.GitRoot)
	if err != nil {
		return nil, fmt.Errorf("remote.router: %w", err)
	}
	r.history = router.OpenHistory(filepath.Join(req.Cache, "route", project+".json"), func(message string) { logger.Warnf("%s", message) })
	for _, placement := range placements {
		for _, name := range placement.Candidates {
			if name == verify.LocalRunner || r.runners[name] != nil {
				continue
			}
			cfg := req.Config.Runners[name]
			env, err := req.Config.ResolveEnv("remote runner "+name, cfg.Env, os.LookupEnv, os.Environ())
			if err != nil {
				return nil, err
			}
			r.runners[name] = &routedRunner{router: r, name: name, cfg: cfg, env: env, giveUp: make(chan struct{})}
		}
	}
	return r, nil
}

// routedTestJob drops what selected the units: a shard names its packages.
// NoMatrix stays, as the runner reads the same test.matrix.
func routedTestJob(j job.Job) job.Job {
	j.Cell, j.Shard, j.AssignedFrameworks, j.NoRecurse = "", "", false, false
	j.Paths, j.ChangedFiles, j.Failed = nil, nil, nil
	return j
}

// Dispatch implements router.Dispatcher.
func (r *offloadRouter) Dispatch(ctx context.Context, units []router.Unit, local func(context.Context, router.Shard) (router.Report, error)) error {
	opts, err := r.options(units, local)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.tests = r.tests || units[0].Kind == job.KindTest
	r.mu.Unlock()
	seen := map[int]int{} // this call's route IDs to places in r.routes, which other calls add to
	opts.OnRoute = func(route router.Route) { r.record(seen, route) }
	_, err = router.Run(ctx, opts)
	return err
}

func (r *offloadRouter) record(seen map[int]int, route router.Route) {
	r.mu.Lock()
	defer r.mu.Unlock() // published under it too, or an older list could come last
	at, known := seen[route.ID]
	if !known {
		at = len(r.routes)
		seen[route.ID] = at
		r.routes = append(r.routes, router.Route{})
	}
	route.ID = at + 1
	r.routes[at] = route
	r.status.SetRoutes(slices.Clone(r.routes))
}

func (r *offloadRouter) options(units []router.Unit, local func(context.Context, router.Shard) (router.Report, error)) (router.Options, error) {
	opts := router.Options{Local: verify.LocalRunner, MinGain: r.minGain, Estimator: r.history, Suits: r.suitsUnit,
		Warn: func(message string) { logger.Warnf("%s", message) }}
	used := map[string]bool{}
	for _, unit := range units {
		if err := r.place(&unit); err != nil {
			return opts, err
		}
		for _, name := range unit.Candidates {
			used[name] = true
		}
		opts.Units = append(opts.Units, unit)
	}
	if used[verify.LocalRunner] {
		opts.Targets = append(opts.Targets, localTarget{router: r, kind: units[0].Kind, run: local})
	}
	for _, name := range slices.Sorted(maps.Keys(r.runners)) {
		if used[name] {
			opts.Targets = append(opts.Targets, r.runners[name])
		}
	}
	return opts, nil
}

// place gives a unit its candidates: those of its linter, or those all its
// frameworks share, a rule's before the pool's. A runner lost earlier in the
// run is left out unless a rule pins the unit to it.
func (r *offloadRouter) place(unit *router.Unit) error {
	names := []string{unit.Name}
	if unit.Kind == job.KindTest {
		names = frameworkNames(testrunner.UnitFrameworks(*unit))
	}
	var ruled, free [][]string
	for _, placement := range r.placements {
		if placement.Kind != unit.Kind || !slices.Contains(names, placement.Name) {
			continue
		}
		if placement.Ruled {
			ruled = append(ruled, placement.Candidates)
		} else {
			free = append(free, placement.Candidates)
		}
	}
	unit.Pinned = len(ruled) > 0
	choices := free
	if unit.Pinned {
		choices = ruled
	}
	if len(choices) == 0 {
		// Detection did not see it, so no policy covers it.
		unit.Candidates = []string{verify.LocalRunner}
		return nil
	}
	unit.Candidates = slices.DeleteFunc(slices.Clone(choices[0]), func(name string) bool {
		return slices.ContainsFunc(choices[1:], func(others []string) bool { return !slices.Contains(others, name) })
	})
	if len(unit.Candidates) == 0 {
		return fmt.Errorf("remote rules leave %s %s nowhere to run: its frameworks %s are placed apart", unit.Name, unit.Path, strings.Join(names, " and "))
	}
	if !unit.Pinned {
		unit.Candidates = slices.DeleteFunc(unit.Candidates, func(name string) bool { return name != verify.LocalRunner && r.runners[name].lost() })
	}
	return nil
}

// suitsUnit keeps a Go package whose files differ on the runner's platform
// from going there, where it would test something else.
func (r *offloadRouter) suitsUnit(unit router.Unit, load router.Load) bool {
	if unit.Kind != job.KindTest || load.OS == runtime.GOOS && load.Arch == runtime.GOARCH {
		return true
	}
	frameworks := testrunner.UnitFrameworks(unit)
	if !slices.Contains(frameworks, parsers.GoTest) && !slices.Contains(frameworks, parsers.Ginkgo) {
		return true
	}
	key := unit.Key() + "|" + load.OS + "/" + load.Arch
	if known, ok := r.suits.Load(key); ok {
		return known.(bool)
	}
	suits := true
	for _, path := range unitPaths(unit) {
		same, err := testrunner.SameFilesOn(filepath.Join(r.offload.gitRoot, path), load.OS, load.Arch, r.tags)
		if err != nil {
			logger.Warnf("Keeping %s on this machine: %v", path, err)
		}
		if err != nil || !same {
			suits = false
			break
		}
	}
	r.suits.Store(key, suits)
	return suits
}

func unitPaths(unit router.Unit) []string {
	if len(unit.Packages) > 0 {
		return unit.Packages
	}
	return []string{unit.Path}
}

// Preview implements router.Dispatcher: it prints where each unit would go.
func (r *offloadRouter) Preview(ctx context.Context, units []router.Unit) error {
	opts, err := r.options(units, nil)
	if err != nil {
		return err
	}
	placements, losses, err := router.Preview(ctx, opts)
	logger.Infof("%s", "Placement with the slots free now:")
	for _, p := range placements {
		logger.Infof("  %s  %s %s  ~%s  %s", p.Target, p.Unit.Name, p.Unit.Path, p.Estimate.Round(100*time.Millisecond), p.Reason)
	}
	for _, loss := range losses {
		logger.Infof("  %s left out: %v", loss.Target, loss.Err)
	}
	return err
}

// close ends the runners' sessions, which frees their worktrees, and keeps
// what the run learned. Nothing may be running.
func (r *offloadRouter) close() {
	if r == nil {
		return
	}
	// The worktrees must be released though the run was cancelled.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.offload.ctx), 10*time.Second)
	defer cancel()
	for _, runner := range r.runners {
		if err := runner.close(ctx); err != nil {
			logger.Warnf("%v", err)
		}
	}
	if err := r.history.Save(); err != nil {
		logger.Warnf("%v", err)
	}
}

// localTarget is this machine to the router.
type localTarget struct {
	router *offloadRouter
	kind   string
	run    func(context.Context, router.Shard) (router.Report, error)
}

func (t localTarget) Name() string               { return verify.LocalRunner }
func (t localTarget) Open(context.Context) error { return nil }
func (t localTarget) OpenCost() time.Duration    { return 0 }

func (t localTarget) Run(ctx context.Context, shard router.Shard) (router.Report, error) {
	return t.run(ctx, shard)
}

func (t localTarget) Load(ctx context.Context) (router.Load, error) {
	load := router.Load{Slots: 1, Free: 1, OS: runtime.GOOS, Arch: runtime.GOARCH}
	if t.kind == job.KindLint {
		return load, nil // linters here run one at a time
	}
	available, err := slots.Available(ctx, slots.Request{Limits: t.router.limits, WorkDir: t.router.workDir, Command: "gavel test"})
	load.Slots, load.Free = available.Limit, available.Free
	return load, err
}
