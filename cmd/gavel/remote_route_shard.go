package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// routedShard is a shard a runner finished.
type routedShard struct {
	runner string
	kind   string
	result remoteJobResult
}

// runShard runs a shard as a job of the runner's session, shown as a step of
// the test or lint tasks: a task would wait for one of clicky's workers, while
// the router counts it as running.
func (r *offloadRouter) runShard(ctx context.Context, t *routedRunner, session runnerSession, shard router.Shard, route int) (router.Report, error) {
	j := &remoteJob{runner: t.name, session: session, job: r.shardJob(shard, t.env), name: t.name + " · " + shardWork(shard), what: shardWork(shard), route: route, part: fmt.Sprintf("shard-%d", r.parts.Add(1))}
	group := r.group(j.job.Kind)
	step := group.StartStep(j.name)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(step.Task().Context(), cancel)()
	started := time.Now()
	progress := r.offload.progress(j, step.Task(), group)
	if j.job.Kind == job.KindTest {
		extraTests.setRemote(remoteTests{runner: j.runner, part: j.part, packages: shardPackages(shard, r.offload.gitRoot), root: r.offload.gitRoot})
		r.offload.poke()
	}
	result, err := r.offload.runJob(ctx, progress)
	var report router.Report
	if err == nil {
		report, err = r.settle(j, shard, &result, time.Since(started))
	}
	var unfit *router.UnfitError
	if err != nil && !errors.As(err, &unfit) {
		extraTests.dropRemote(j.runner, j.part)
		r.offload.poke()
	}
	progress.status.end(err)
	step.Task().SetName(shardOutcome(progress, result, err))
	step.Finish(stepError(err))
	return report, err
}

// settle keeps a finished shard's results and reports what they say of its
// units, with a *router.UnfitError for linters the runner does not have.
func (r *offloadRouter) settle(j *remoteJob, shard router.Shard, result *remoteJobResult, took time.Duration) (router.Report, error) {
	var report router.Report
	var err error
	if shard.Units[0].Kind == job.KindLint {
		result.snapshot.Lint, report, err = lintReport(result.snapshot.Lint, shard.Units, r.offload.gitRoot)
	} else if report = testReport(result.snapshot.Tests, shard.Units, r.offload.gitRoot, took); len(j.job.PassThrough) == 0 && j.job.Focus == "" && j.job.Bench == "" {
		err = missingTests(result.snapshot.Tests, shard.Units, r.offload.gitRoot)
	}
	var unfit *router.UnfitError
	if err == nil || errors.As(err, &unfit) {
		r.mu.Lock()
		r.shards = append(r.shards, &routedShard{runner: j.runner, kind: j.job.Kind, result: *result})
		r.mu.Unlock()
	}
	return report, err
}

func (r *offloadRouter) group(kind string) *clickytask.Group {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.groups[kind] == nil {
		var options []clickytask.TaskGroupOption
		if clicky.Flags.NoProgress {
			options = append(options, clickytask.WithNoRender())
		}
		r.groups[kind] = clicky.StartGroup[remoteJobResult](remoteTaskGroupName(kind), options...).Group
	}
	return r.groups[kind]
}

func (r *offloadRouter) shardJob(shard router.Shard, env map[string]string) job.Job {
	if shard.Units[0].Kind == job.KindLint {
		j := r.lintJob
		j.Env, j.Slots, j.Linters = env, shard.Slots, nil
		for _, unit := range shard.Units {
			j.Linters = append(j.Linters, unit.Name)
		}
		// Units of one shard share a project root (their Group).
		j.Paths = pathsWithin(r.lintJob.Paths, shard.Units[0].Path)
		return j
	}
	j := r.testJob
	j.Env, j.Slots, j.Packages = env, shard.Slots, true
	for _, unit := range shard.Units {
		j.Paths, j.WholeSuites = append(j.Paths, unitPaths(unit)...), j.WholeSuites || unit.WholeSuites
		for _, name := range frameworkNames(testrunner.UnitFrameworks(unit)) {
			j.Frameworks = appendNew(j.Frameworks, name)
		}
	}
	return j
}

// pathsWithin are the parts of the selected paths inside root: root itself
// when none is selected or one holds it, and no path for a whole repository.
func pathsWithin(selected []string, root string) []string {
	if root != "." {
		root += "/"
	}
	var within []string
	for _, path := range selected {
		switch {
		case root == "." || strings.HasPrefix(path, root):
			within = append(within, path)
		case path == "." || strings.HasPrefix(root, path+"/"):
			return []string{strings.TrimSuffix(root, "/")}
		}
	}
	if len(within) == 0 && root != "." {
		return []string{strings.TrimSuffix(root, "/")}
	}
	return within
}

// shardWork names what a shard runs. Why it runs there is its route's Reason.
func shardWork(shard router.Shard) string {
	first := shard.Units[0]
	switch {
	case first.Kind == job.KindLint:
		var names []string
		for _, unit := range shard.Units {
			names = append(names, unit.Name)
		}
		return strings.Join(names, ", ")
	case len(shard.Units) > 1:
		return fmt.Sprintf("%d packages", len(shard.Units))
	}
	return first.Name + " " + first.Path
}

func shardOutcome(progress *jobProgress, result remoteJobResult, err error) string {
	var loss *router.LostError
	var unfit *router.UnfitError
	switch {
	case errors.Is(err, router.ErrBusy):
		return progress.job.name + ": no free slot, placed again"
	case errors.As(err, &loss):
		return progress.job.name + ": runner lost, placed again"
	case errors.As(err, &unfit):
		return fmt.Sprintf("%s: %v, placed again", progress.job.name, unfit)
	case err != nil:
		return progress.failedName()
	}
	return progress.outcomeName(result.snapshot)
}

// stepError is err unless the router places the shard's units again, which is
// not a failure of the run.
func stepError(err error) error {
	var loss *router.LostError
	var unfit *router.UnfitError
	if errors.Is(err, router.ErrBusy) || errors.As(err, &loss) || errors.As(err, &unfit) {
		return nil
	}
	return err
}

// repositoryPath is a result's directory as units spell it; the result's paths
// are already those of this checkout.
func repositoryPath(gitRoot, workDir, dir string) string {
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(workDir, dir)
	}
	rel, err := filepath.Rel(gitRoot, dir)
	if err != nil {
		return dir
	}
	return filepath.ToSlash(rel)
}

// testReport reads the units' times and failures from a shard's tests. A shard
// of one unit takes as long as the job when its tests carry no time.
func testReport(tests []parsers.Test, units []router.Unit, gitRoot string, took time.Duration) router.Report {
	report := router.Report{Durations: map[string]time.Duration{}}
	byPath := map[string]string{}
	for _, unit := range units {
		for _, path := range unitPaths(unit) {
			byPath[path] = unit.Key()
		}
	}
	cached := map[string]bool{}
	for _, leaf := range collectLeaves(tests, func(test parsers.Test) bool { return test.PackagePath != "" }) {
		key, ok := byPath[repositoryPath(gitRoot, leaf.WorkDir, leaf.PackagePath)]
		if !ok {
			continue
		}
		cached[key] = cached[key] || leaf.Cached
		report.Durations[key] += leaf.Duration
		if leaf.Failed && !slices.Contains(report.Uncached, key) {
			report.Uncached = append(report.Uncached, key)
		}
	}
	for key := range cached {
		if cached[key] {
			delete(report.Durations, key)
		}
	}
	if key := units[0].Key(); len(units) == 1 && report.Durations[key] == 0 && !cached[key] {
		report.Durations[key] = took
	}
	return report
}

// missingTests fails a shard that says nothing of a package discovered here to
// have tests, rather than let it pass unseen. Packages that are only compiled
// have no results. A failure that names no package, such as a runner that timed
// out, fails the run by itself and says why.
func missingTests(tests []parsers.Test, units []router.Unit, gitRoot string) error {
	if len(collectLeaves(tests, func(test parsers.Test) bool { return test.Failed && test.PackagePath == "" })) > 0 {
		return nil
	}
	seen := map[string]bool{}
	for _, leaf := range collectLeaves(tests, func(test parsers.Test) bool { return test.PackagePath != "" }) {
		seen[repositoryPath(gitRoot, leaf.WorkDir, leaf.PackagePath)] = true
	}
	var missing []string
	for _, unit := range units {
		if len(unit.Packages) == 0 && !seen[unit.Path] {
			missing = append(missing, unit.Path)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf("returned no result for %s", strings.Join(missing, ", "))
}

// lintReport keeps the results of the shard's units: linting one project root
// also reaches those nested in it, which are units of their own. A linter the
// runner skipped or gave no result of is unfit there.
func lintReport(results []*linters.LinterResult, units []router.Unit, gitRoot string) ([]*linters.LinterResult, router.Report, error) {
	report := router.Report{Durations: map[string]time.Duration{}}
	var kept []*linters.LinterResult
	var unfit []string
	var reasons []error
	for _, unit := range units {
		reason := "gave no result"
		found := false
		for _, result := range results {
			switch {
			case result == nil || result.Linter != unit.Name:
			case result.Skipped:
				reason = result.Error
			case repositoryPath(gitRoot, "", result.WorkDir) == unit.Path:
				kept, found = append(kept, result), true
				report.Durations[unit.Key()] += result.Duration
				if result.Error != "" && !slices.Contains(report.Uncached, unit.Key()) {
					report.Uncached = append(report.Uncached, unit.Key())
				}
			}
		}
		if !found {
			unfit, reasons = append(unfit, unit.Key()), append(reasons, fmt.Errorf("%s: %s", unit.Name, reason))
		}
	}
	if len(unfit) > 0 {
		return kept, report, &router.UnfitError{Units: unfit, Err: errors.Join(reasons...)}
	}
	return kept, report, nil
}

// finish saves each runner's shards as one local run and returns their tests
// and lint results. Nothing may be running.
func (r *offloadRouter) finish() (tests []remoteTests, lint []*linters.LinterResult, err error) {
	if r == nil {
		return nil, nil, nil
	}
	r.close() // before the UI is held, which would hold the runners' worktrees too
	var errs []error
	for _, name := range slices.Sorted(maps.Keys(r.runners)) {
		snapshot := r.merged(name)
		if snapshot == nil {
			continue
		}
		if snapshot.Tests != nil {
			tests = append(tests, remoteTests{runner: name, tests: snapshot.Tests})
		}
		lint = append(lint, snapshot.Lint...)
		errs = append(errs, r.offload.saveRemoteRun(&remoteJob{runner: name, builderJobs: r.offload.startedOn(name)}, snapshot))
	}
	return tests, lint, errors.Join(errs...)
}

// checkTests fails a run whose dispatched tests ran nowhere, as testrunner
// does one that runs none here: it cannot tell, having seen only its share.
func (r *offloadRouter) checkTests(m offloadMerge) error {
	if r == nil || !r.tests || m.AllowEmpty || m.Result == nil {
		return nil
	}
	if tests, _ := (*m.Result).([]parsers.Test); len(tests) > 0 {
		return nil
	}
	return testrunner.ErrNoTestsExecuted
}

// merged is a runner's shards as the snapshot of one run on it, in the order
// they finished; nil when it finished none.
func (r *offloadRouter) merged(runner string) *testui.Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	var merged *testui.Snapshot
	for _, shard := range r.shards {
		if shard.runner != runner {
			continue
		}
		snapshot := shard.result.snapshot
		if merged == nil {
			first := *snapshot
			first.Tests, first.Lint = slices.Clone(first.Tests), slices.Clone(first.Lint)
			if first.Metadata != nil {
				metadata := *first.Metadata
				first.Metadata = &metadata
			}
			merged = &first
			continue
		}
		merged.Tests, merged.Lint = append(merged.Tests, snapshot.Tests...), append(merged.Lint, snapshot.Lint...)
		if merged.Metadata != nil && snapshot.Metadata != nil {
			merged.Metadata.AI = aiuse.Sum(merged.Metadata.AI, snapshot.Metadata.AI)
		}
	}
	return merged
}
