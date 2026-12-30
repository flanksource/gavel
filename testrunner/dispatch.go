package testrunner

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/clicky/task"
	commonsCtx "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/testrunner/runners"
	"github.com/flanksource/gavel/utils"
)

// packageOutcome is what one package's run adds to its shard's report.
type packageOutcome struct {
	elapsed        time.Duration
	cached, failed bool
}

// untestedUnit names the unit of an execution root's Go packages without tests,
// which go test only compiles.
const untestedUnit = "go build"

// UnitFrameworks are the frameworks a test unit's package runs under: both go
// test and ginkgo for one that has tests of each, which run in one process.
func UnitFrameworks(unit router.Unit) []Framework {
	if unit.Name == untestedUnit {
		return []Framework{parsers.GoTest}
	}
	var frameworks []Framework
	for _, name := range strings.Split(unit.Name, "+") {
		frameworks = append(frameworks, Framework(name))
	}
	return frameworks
}

// dispatches reports whether Dispatcher places this execution root's packages.
func (o *TestOrchestrator) dispatches() (bool, error) {
	if o.Dispatcher == nil {
		return false, nil
	}
	if o.Dirs.GitRoot == "" {
		return false, errors.New("dispatch tests: Dirs.GitRoot, which unit paths are relative to, is not set")
	}
	var reason string
	switch {
	case o.scope.cell != "":
		reason = "a unit does not name its test cell " + o.scope.cell
	case utils.FindGitRoot(o.WorkDir) != filepath.Clean(o.Dirs.GitRoot):
		reason = "it is not in the repository at " + o.Dirs.GitRoot
	default:
		return true, nil
	}
	logger.Infof("Running every package of %s on this machine: %s", o.WorkDir, reason)
	return false, nil
}

// localShards runs the shards the dispatcher keeps on this machine.
type localShards struct {
	o        *TestOrchestrator
	group    task.TypedGroup[packageResult]
	options  map[Framework]runners.TestOptions
	packages map[string][]string // discovery's names of each unit's packages, by Unit.Key

	mu      sync.Mutex
	results parsers.TestSuiteResults
	ran     map[string]bool // by Unit.Key
}

func (o *TestOrchestrator) dispatchContext() context.Context {
	if o.Context != nil {
		return o.Context
	}
	return context.Background()
}

func (o *TestOrchestrator) previewPackages(packages map[Framework][]string, options map[Framework]runners.TestOptions) error {
	units, _, err := o.dispatchUnits(o.dispatchContext(), packages, options)
	if err != nil || len(units) == 0 {
		return err
	}
	return o.Dispatcher.Preview(o.dispatchContext(), units)
}

// dispatchPackages has Dispatcher place the packages, and returns the results
// of those that ran here, even with an error.
func (o *TestOrchestrator) dispatchPackages(packages map[Framework][]string, options map[Framework]runners.TestOptions) (parsers.TestSuiteResults, error) {
	ctx := o.dispatchContext()
	o.startPreparation()
	units, names, err := o.dispatchUnits(ctx, packages, options)
	if err != nil || len(units) == 0 {
		return nil, err
	}
	if _, ok := options[parsers.GoTest]; !ok && len(o.untested) > 0 {
		options = maps.Clone(options)
		options[parsers.GoTest] = options[parsers.Ginkgo]
	}
	local := &localShards{
		o: o, options: options, packages: names, ran: map[string]bool{},
		// The dispatcher hands out this machine's slots, so only --concurrency limits its shards further.
		group: task.StartGroup[packageResult](packageGroupName, task.WithConcurrency(o.Concurrency)),
	}
	defer func() {
		// A group that never got a task stays pending, so the UI would show it running forever.
		if len(local.group.GetTasks()) == 0 {
			local.group.Cancel()
		}
	}()
	err = o.Dispatcher.Dispatch(ctx, units, local.run)
	local.leaveOut(units)
	if err != nil {
		err = fmt.Errorf("test execution failed: %w", err)
	}
	return local.results, err
}

// repositoryPath is a package's path as units spell it.
func (o *TestOrchestrator) repositoryPath(pkg string) (string, error) {
	path, err := filepath.Rel(o.Dirs.GitRoot, o.absolute(pkg))
	if err != nil {
		return "", fmt.Errorf("dispatch %s: %w", pkg, err)
	}
	return filepath.ToSlash(path), nil
}

// dispatchUnits is a unit for each package, and each unit's packages by key. Go
// packages have equal groups when they are in the same go test commands. A run
// that ./... would cover also has a unit of the packages without tests.
func (o *TestOrchestrator) dispatchUnits(ctx context.Context, packages map[Framework][]string, options map[Framework]runners.TestOptions) ([]router.Unit, map[string][]string, error) {
	groups, err := o.goBatchGroups(packages, options)
	if err != nil {
		return nil, nil, err
	}
	var units []router.Unit
	names := map[string][]string{}
	add := func(name, group, pkg string) error {
		path, err := o.repositoryPath(pkg)
		if err != nil {
			return err
		}
		unit := router.Unit{Kind: job.KindTest, Name: name, Path: path, Group: group, WholeSuites: o.wholeSuites[pkg]}
		if group == "" {
			unit.Group = unit.Key()
		}
		units, names[unit.Key()] = append(units, unit), []string{pkg}
		return nil
	}
	goPackages, _ := sortedGoPackages(packages)
	for _, pkg := range goPackages {
		var under []string
		for _, framework := range []Framework{parsers.GoTest, parsers.Ginkgo} {
			if slices.Contains(packages[framework], pkg) {
				under = append(under, string(framework))
			}
		}
		if err := add(strings.Join(under, "+"), groups[pkg], pkg); err != nil {
			return nil, nil, err
		}
	}
	for _, framework := range parsers.AllFrameworks {
		if _, ok := o.registry.Get(framework); !ok || goFamily(framework) {
			continue
		}
		for _, pkg := range packages[framework] {
			if err := add(string(framework), "", pkg); err != nil {
				return nil, nil, err
			}
		}
	}
	untested, err := o.untestedPackages(ctx, packages, options)
	if err != nil || len(untested) == 0 {
		return units, names, err
	}
	o.untested = untested
	unit := router.Unit{Kind: job.KindTest, Name: untestedUnit}
	if unit.Path, err = o.repositoryPath("."); err != nil {
		return nil, nil, err
	}
	for _, pkg := range untested {
		path, err := o.repositoryPath(pkg)
		if err != nil {
			return nil, nil, err
		}
		unit.Packages = append(unit.Packages, path)
	}
	unit.Group = unit.Key()
	names[unit.Key()] = untested
	return append(units, unit), names, nil
}

// goBatchGroups names the go test batches each package is in when all run here,
// and notes in wholeSuites what a shard's own batches could not tell.
func (o *TestOrchestrator) goBatchGroups(packages map[Framework][]string, options map[Framework]runners.TestOptions) (map[string]string, error) {
	o.wholeSuites = map[string]bool{}
	if o.wholeGoRun() {
		for _, pkg := range packages[parsers.Ginkgo] {
			o.wholeSuites[pkg] = !slices.Contains(packages[parsers.GoTest], pkg)
		}
	}
	plans, err := o.planGoBatches(packages, options, false)
	if err != nil {
		return nil, err
	}
	groups := map[string]string{}
	for i, plan := range plans {
		for _, pkg := range plan.packages {
			if groups[pkg] == "" {
				groups[pkg] = "go " + o.absolute(".")
			}
			groups[pkg] += fmt.Sprintf(" #%d", i)
		}
		if !plan.opts.GinkgoOnly {
			for _, pkg := range plan.ginkgo {
				o.wholeSuites[pkg] = true
			}
		}
	}
	return groups, nil
}

// localTask is one command of a shard.
type localTask struct {
	name string
	run  func(ctx commonsCtx.Context, t *task.Task, admit admission) (packageResult, error)
}

// run is the router's view of this machine: see router.Dispatcher.
func (l *localShards) run(ctx context.Context, shard router.Shard) (router.Report, error) {
	if shard.Slots < 1 {
		return router.Report{}, fmt.Errorf("shard %d: got %d slots", shard.ID, shard.Slots)
	}
	packages, keys := map[Framework][]string{}, map[string]string{}
	for _, unit := range shard.Units {
		names, ok := l.packages[unit.Key()]
		if !ok {
			return router.Report{}, fmt.Errorf("shard %d: unknown unit %s", shard.ID, unit.Key())
		}
		for _, pkg := range names {
			keys[pkg] = unit.Key()
		}
		for _, framework := range UnitFrameworks(unit) {
			packages[framework] = append(packages[framework], names...)
		}
	}
	if err := l.o.preparePackages(ctx, parsers.AllFrameworks, packages); err != nil {
		return router.Report{}, err
	}
	tasks, err := l.tasks(packages)
	if err != nil {
		return router.Report{}, err
	}
	outcomes, started := map[string]packageOutcome{}, time.Now()
	for i, work := range tasks {
		// Only the first may turn the shard away: after it, some of it has run.
		result, err := l.runTask(ctx, work, admission{slots: shard.Slots, now: i == 0})
		if err != nil {
			return router.Report{}, err
		}
		l.finished(slices.Collect(maps.Values(keys)), result)
		for pkg, outcome := range result.outcomes {
			earlier, again := outcomes[pkg]
			outcomes[pkg] = packageOutcome{elapsed: earlier.elapsed + outcome.elapsed, failed: earlier.failed || outcome.failed, cached: outcome.cached && (!again || earlier.cached)}
		}
	}
	report := shardReport(keys, outcomes)
	if unit := shard.Units[0]; unit.Name == untestedUnit {
		// go test gives no time for a package it only compiled. The unit has a shard of its own.
		report.Durations[unit.Key()] = time.Since(started)
	}
	return report, ctx.Err()
}

func (l *localShards) finished(units []string, result packageResult) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.results = append(l.results, result.testResults...)
	for _, unit := range units {
		l.ran[unit] = true
	}
}

func shardReport(keys map[string]string, outcomes map[string]packageOutcome) router.Report {
	report := router.Report{Durations: map[string]time.Duration{}}
	for pkg, key := range keys {
		outcome, ok := outcomes[pkg]
		if outcome.elapsed > 0 && !outcome.cached {
			report.Durations[key] += outcome.elapsed
		}
		if (!ok || outcome.failed) && !slices.Contains(report.Uncached, key) {
			report.Uncached = append(report.Uncached, key)
		}
	}
	return report
}

// tasks are the commands that run the packages, as executePackages adds them.
func (l *localShards) tasks(packages map[Framework][]string) ([]localTask, error) {
	plans, err := l.o.planGoBatches(packages, l.options, false)
	if err != nil {
		return nil, err
	}
	var tasks []localTask
	for _, plan := range plans {
		tasks = append(tasks, l.goTask(plan))
	}
	for _, framework := range parsers.AllFrameworks {
		runner, ok := l.o.registry.Get(framework)
		if !ok || goFamily(framework) {
			continue
		}
		for _, pkg := range packages[framework] {
			tasks = append(tasks, localTask{name: fmt.Sprintf("%s %s", framework, pkg), run: func(ctx commonsCtx.Context, t *task.Task, admit admission) (packageResult, error) {
				result, err := l.o.runPackageTest(ctx, pkg, framework, runner, t, l.options[framework], admit)
				if l.o.streamer != nil && err == nil {
					l.o.streamer.CompletePackage(pkg, framework, result.testResults)
				}
				return result, err
			}})
		}
	}
	return tasks, nil
}

func (l *localShards) goTask(plan goBatchPlan) localTask {
	return localTask{name: "go test", run: func(ctx commonsCtx.Context, t *task.Task, admit admission) (packageResult, error) {
		plan.admit = admit
		return l.o.runGoBatch(ctx, t, plan)
	}}
}

// runTask runs work as a task of the run's group, and fails with router.ErrBusy
// if it found no free slot.
func (l *localShards) runTask(ctx context.Context, work localTask, admit admission) (packageResult, error) {
	running := l.group.Add(work.name, func(taskCtx commonsCtx.Context, t *task.Task) (packageResult, error) {
		merged, cancel := mergeParentContext(taskCtx, ctx)
		defer cancel()
		result, err := work.run(commonsCtx.NewContext(merged), t, admit)
		if errors.Is(err, slots.ErrNoFreeSlot) {
			t.SetName(work.name + ": no free slot, queued again")
			t.SetStatus(task.StatusSKIP)
			return packageResult{busy: true}, nil
		}
		return result, err
	})
	result, err := running.GetResult()
	switch {
	case err != nil:
		return result, err
	case running.Status() == task.StatusCancelled:
		return result, fmt.Errorf("%s: %w", work.name, context.Canceled)
	case result.busy:
		return result, router.ErrBusy
	}
	return result, result.err
}

// leaveOut takes the units that did not run here out of what this machine's
// run shows as pending and must account for.
func (l *localShards) leaveOut(units []router.Unit) {
	for _, unit := range units {
		if l.ran[unit.Key()] {
			continue
		}
		if unit.Name == untestedUnit {
			if l.o.scope.draw != nil {
				l.o.scope.draw.dispatched = true
			}
			continue
		}
		pkg := l.packages[unit.Key()][0]
		for _, framework := range UnitFrameworks(unit) {
			if l.o.streamer != nil {
				l.o.streamer.CompletePackage(pkg, framework, nil)
			}
			if l.o.scope.draw != nil {
				l.o.scope.draw.dispatched = true
				l.o.scope.draw.delegate(l.o.rerunPackage(framework, l.o.WorkDir, pkg))
			}
		}
	}
}
