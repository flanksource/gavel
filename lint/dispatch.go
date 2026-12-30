package lint

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/utils"
)

// dispatches reports whether Dispatcher places the linters of the repository
// at root.
func (o Options) dispatches(root string) (bool, error) {
	if o.Dispatcher == nil {
		return false, nil
	}
	if o.Dirs.GitRoot == "" {
		return false, errors.New("dispatch linters: Dirs.GitRoot, which unit paths are relative to, is not set")
	}
	var reason string
	switch {
	case o.Fix || o.AIFix:
		reason = "they fix files here"
	case root != filepath.Clean(o.Dirs.GitRoot):
		reason = "it is not the repository at " + o.Dirs.GitRoot
	default:
		return true, nil
	}
	logger.Infof("Running every linter of %s on this machine: %s", root, reason)
	return false, nil
}

// lintUnits are the invocations the dispatcher places, by unit, and those that
// can only run here. The partitions of one linter at one root are one unit.
type lintUnits struct {
	units []router.Unit
	jobs  map[string][]*lintJob // by Unit.Key
	here  []*lintJob
}

func (p *lintPlan) lintUnits() (lintUnits, error) {
	placed := lintUnits{jobs: map[string][]*lintJob{}}
	var units []router.Unit
	for _, lint := range p.jobs {
		path, err := filepath.Rel(p.root, lint.inv.projectRoot)
		if err != nil {
			return placed, fmt.Errorf("dispatch %s: %w", lint.inv.linter.Name(), err)
		}
		// A runner can run every linter of a project root in one gavel lint.
		unit := router.Unit{Kind: job.KindLint, Name: lint.inv.linter.Name(), Path: filepath.ToSlash(path), Group: "lint " + filepath.ToSlash(path)}
		if placed.jobs[unit.Key()] == nil {
			units = append(units, unit)
		}
		placed.jobs[unit.Key()] = append(placed.jobs[unit.Key()], lint)
	}
	for _, unit := range units {
		if jobs := placed.jobs[unit.Key()]; slices.ContainsFunc(jobs, func(lint *lintJob) bool { return lint.onlyHere(p.root) }) {
			placed.here = append(placed.here, jobs...)
			delete(placed.jobs, unit.Key())
			continue
		}
		placed.units = append(placed.units, unit)
	}
	return placed, nil
}

// preview shows where a run would send the requested linters, if it would.
func (o Options) preview(registry *linters.Registry, requested []string, explicit bool) error {
	if o.Dispatcher == nil {
		return nil
	}
	plan, err := o.plan(o.runContext(), registry, requested, explicit)
	if err != nil || !plan.dispatched {
		return err
	}
	placed, err := plan.lintUnits()
	if err != nil || len(placed.units) == 0 {
		return err
	}
	return o.Dispatcher.Preview(o.runContext(), placed.units)
}

// onlyHere is a linter that changes this checkout, is part of this process, or
// checks a project another checkout of the repository at root would not have.
func (j *lintJob) onlyHere(root string) bool {
	return j.opts.Fix || linters.IsInProcess(j.inv.linter) || !utils.IsWithin(j.inv.projectRoot, root) || utils.FindGitRoot(j.inv.projectRoot) != root
}

// dispatch has dispatcher place the scheduled invocations. The group runs those
// that stay here one at a time, as it does without a dispatcher.
func (p *lintPlan) dispatch(ctx context.Context, group clickytask.TypedGroup[*linters.LinterResult], dispatcher router.Dispatcher) error {
	placed, err := p.lintUnits()
	if err != nil {
		return err
	}
	here := p.startAll(ctx, group, "linters of this machine", placed.here)
	if len(placed.units) > 0 {
		err = p.dispatchUnits(ctx, group, dispatcher, placed)
	}
	return errors.Join(err, p.await(ctx, group, here, &router.Report{Durations: map[string]time.Duration{}}))
}

func (p *lintPlan) dispatchUnits(ctx context.Context, group clickytask.TypedGroup[*linters.LinterResult], dispatcher router.Dispatcher, placed lintUnits) error {
	var mu sync.Mutex
	ran := map[string]bool{}
	err := dispatcher.Dispatch(ctx, placed.units, func(ctx context.Context, shard router.Shard) (router.Report, error) {
		report := router.Report{Durations: map[string]time.Duration{}}
		for _, unit := range shard.Units {
			key := unit.Key()
			jobs, ok := placed.jobs[key]
			if !ok {
				return router.Report{}, fmt.Errorf("shard %d: unknown unit %s", shard.ID, key)
			}
			mu.Lock()
			ran[key] = true
			mu.Unlock()
			if err := p.await(ctx, group, p.startAll(ctx, group, key, jobs), &report); err != nil {
				return router.Report{}, err
			}
		}
		return report, ctx.Err()
	})
	for _, unit := range placed.units {
		if !ran[unit.Key()] {
			p.progress.withdrawn(len(placed.jobs[unit.Key()]))
			p.elsewhere = append(p.elsewhere, unit.Name)
		}
	}
	return err
}

// cover leaves a project to the dispatched root above it. Whether that root's
// linter can run at all is only known where it is placed.
func (p *lintPlan) cover(inv linterInvocation) {
	if !p.dispatched {
		return
	}
	for _, job := range p.jobs {
		if job.inv.linter.Name() == inv.linter.Name() && isProjectRootCovered(inv.projectRoot, []string{job.inv.projectRoot}) {
			job.covers = append(job.covers, inv)
			return
		}
	}
}

// uncovered schedules the projects above did not lint after all.
func (p *lintPlan) uncovered(ctx context.Context, above *lintJob) ([]*lintJob, error) {
	nested := &lintPlan{progress: p.progress, root: p.root, explicit: p.explicit, single: p.single}
	if err := nested.schedule(ctx, p.options, above.inv.linter, above.covers); err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.results = append(p.results, nested.results...)
	return nested.jobs, nil
}

// lintUnit is a unit's invocations, running here.
type lintUnit struct {
	key     string
	jobs    []*lintJob
	running []clickytask.TypedTask[*linters.LinterResult]
}

func (p *lintPlan) startAll(ctx context.Context, group clickytask.TypedGroup[*linters.LinterResult], key string, jobs []*lintJob) lintUnit {
	unit := lintUnit{key: key, jobs: jobs}
	for _, lint := range jobs {
		unit.running = append(unit.running, p.start(ctx, group, lint))
	}
	return unit
}

// await reports on the unit once it has run, and what it left uncovered too.
func (p *lintPlan) await(ctx context.Context, group clickytask.TypedGroup[*linters.LinterResult], unit lintUnit, report *router.Report) error {
	key := unit.key
	for i, task := range unit.running {
		result, err := task.GetResult()
		if err == nil && result != nil && result.Skipped && len(unit.jobs[i].covers) > 0 {
			var nested []*lintJob
			if nested, err = p.uncovered(ctx, unit.jobs[i]); err == nil {
				err = p.await(ctx, group, p.startAll(ctx, group, key, nested), report)
			}
		}
		switch {
		case err != nil:
			return err
		case result == nil:
			return fmt.Errorf("%s: %w", key, context.Canceled)
		case result.Error != "" && !result.Skipped && !slices.Contains(report.Uncached, key):
			report.Uncached = append(report.Uncached, key)
		}
		if result.Duration > 0 {
			report.Durations[key] += result.Duration
		}
	}
	return nil
}

// runReady runs a dispatched linter, whose preparation waited until it was known
// to run here.
func (p *lintPlan) runReady(ctx context.Context, t *clicky.Task, lint *lintJob) (*linters.LinterResult, error) {
	unrunnable, err := lint.ready(ctx, p.root)
	if err != nil {
		return nil, err
	}
	if unrunnable != nil {
		p.progress.finished()
		if unrunnable.Skipped {
			t.SetName(fmt.Sprintf("%s: skipped, %s", unrunnable.Linter, unrunnable.Error))
			t.SetStatus(clickytask.StatusSKIP)
		} else {
			t.SetName(fmt.Sprintf("%s: %s", unrunnable.Linter, unrunnable.Error))
			t.Failed()
		}
		return unrunnable, nil
	}
	return p.lint(ctx, t, lint), nil
}

// withoutRepeatedSkips leaves the first skip of each linter that ran nowhere:
// a linter missing here is reported once, and not at all if it ran at another
// root or elsewhere.
func (p *lintPlan) withoutRepeatedSkips(results []*linters.LinterResult) []*linters.LinterResult {
	ran := slices.Clone(p.elsewhere)
	for _, result := range results {
		if !result.Skipped {
			ran = append(ran, result.Linter)
		}
	}
	return slices.DeleteFunc(results, func(result *linters.LinterResult) bool {
		if !result.Skipped {
			return false
		}
		repeated := slices.Contains(ran, result.Linter)
		ran = append(ran, result.Linter)
		return repeated
	})
}
