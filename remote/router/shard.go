package router

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// kindLint is job.KindLint; importing job would pull in the runner protocol.
const kindLint = "lint"

// push is a shard on its target.
type push struct {
	shard    Shard
	items    []*item
	estimate time.Duration
	route    Route
}

func (r *router) push(t *target, units []assignment) {
	p := &push{shard: Shard{ID: r.nextID(), Target: t.Name(), Reason: reason(t, units)}}
	var work, longest time.Duration
	for _, a := range units {
		p.items, p.shard.Units = append(p.items, a.item), append(p.shard.Units, a.Unit)
		work, longest = work+a.estimate.Duration, max(longest, a.estimate.Duration)
	}
	// The shard takes as long as its longest unit however many slots it has.
	width := 1
	if units[0].Kind != kindLint && longest > 0 {
		width = min(t.shardRoom(), len(units), int((work+longest-1)/longest))
	}
	p.shard.Slots = max(width, t.room.PerShard)
	p.estimate = max(longest, work/time.Duration(width))
	p.route = Route{ID: p.shard.ID, Target: t.Name(), Kind: units[0].Kind, Units: keys(p.items), Slots: p.shard.Slots,
		Reason: p.shard.Reason, Outcome: RouteRunning, Started: time.Now()}
	r.queue = slices.DeleteFunc(r.queue, func(queued *item) bool { return slices.Contains(p.items, queued) })
	t.take(p)
	r.running++
	r.emit(p.route)
	r.async(func() func() {
		report, err := t.Run(r.ctx, p.shard)
		return func() { r.settle(t, p, report, err) }
	})
}

// settle records how a shard ended, and requeues its units if they did not run.
func (r *router) settle(t *target, p *push, report Report, err error) {
	t.release(p)
	r.running--
	var loss *LostError
	var unfit *UnfitError
	switch {
	case errors.As(err, &unfit):
		p.route.Outcome = RouteDone
		t.backoff = 0
		r.settleUnfit(t, p, report, unfit)
	case err == nil:
		p.route.Outcome = RouteDone
		t.backoff = 0
		r.Estimator.Record(t.Name(), p.shard.Units, report)
	case r.ctx.Err() != nil:
		p.route.Outcome = RouteCancelled
		r.queue = append(r.queue, p.items...)
	case errors.As(err, &loss):
		p.route.Outcome = RouteLost
		for _, unit := range p.items {
			unit.losses++
		}
		r.queue = append(r.queue, p.items...)
	case errors.Is(err, ErrBusy):
		p.route.Outcome = RouteBusy
		r.queue = append(r.queue, p.items...)
		t.busy()
	default:
		p.route.Outcome = RouteFailed
		r.errs = append(r.errs, fmt.Errorf("%s on %s: %w", describe(p.items), t.Name(), err))
	}
	if err != nil {
		p.route.Error = err.Error()
	}
	p.route.Finished = time.Now()
	r.emit(p.route)
	if p.route.Outcome == RouteLost {
		r.lose(t, loss)
	}
	r.load(t)
}

// settleUnfit requeues the units t cannot run and leaves them out of the route.
func (r *router) settleUnfit(t *target, p *push, report Report, unfit *UnfitError) {
	p.route.Units = nil
	var done []Unit
	for _, unit := range p.items {
		if !slices.Contains(unfit.Units, unit.Key()) {
			done, p.route.Units = append(done, unit.Unit), append(p.route.Units, unit.Key())
			continue
		}
		if unit.unfit == nil {
			unit.unfit = map[string]error{}
		}
		unit.unfit[t.Name()] = fmt.Errorf("%s: %w", t.Name(), unfit.Err)
		r.queue = append(r.queue, unit)
	}
	r.Estimator.Record(t.Name(), done, report)
}

// failStranded fails units with no candidate left that can run them.
func (r *router) failStranded() {
	stranded := map[string][]*item{}
	var order []string
	r.queue = slices.DeleteFunc(r.queue, func(queued *item) bool {
		if len(r.live(queued)) > 0 {
			return false
		}
		group := fmt.Sprintf("%s|%t|%s", queued.Kind, queued.Pinned, strings.Join(queued.Candidates, ", "))
		if stranded[group] == nil {
			order = append(order, group)
		}
		stranded[group] = append(stranded[group], queued)
		return true
	})
	for _, group := range order {
		units := stranded[group]
		candidates := strings.Join(units[0].Candidates, ", ")
		var losses []error
		for _, name := range units[0].Candidates {
			if loss := r.byName[name].loss; loss != nil {
				losses = append(losses, loss)
			}
			losses = append(losses, units[0].unfit[name])
		}
		how := "could run on"
		if units[0].Pinned {
			how = "is pinned to"
		}
		err := fmt.Errorf("%s did not run: it %s %s: %w", describe(units), how, candidates, errors.Join(losses...))
		r.errs = append(r.errs, err)
		now := time.Now()
		r.emit(Route{ID: r.nextID(), Target: candidates, Kind: units[0].Kind, Units: keys(units), Outcome: RouteFailed,
			Error: err.Error(), Started: now, Finished: now})
	}
}

// reason is why the units went to t, for progress output.
func reason(t *target, units []assignment) string {
	var parts []string
	warm := 0
	for _, a := range units {
		warm += warmth(a)
	}
	switch {
	case units[0].Pinned:
		parts = append(parts, "pinned")
	case t.local && units[0].losses >= 2:
		parts = append(parts, "lost twice elsewhere")
	case units[0].gain > 0:
		parts = append(parts, fmt.Sprintf("%s sooner than here", units[0].gain.Round(time.Second)))
	}
	if warm == len(units) {
		parts = append(parts, "warm")
	} else if warm > 0 {
		parts = append(parts, fmt.Sprintf("%d warm", warm))
	}
	return strings.Join(append(parts, fmt.Sprintf("%d free slots", t.free)), ", ")
}

func keys(units []*item) []string {
	all := make([]string, len(units))
	for i, unit := range units {
		all[i] = unit.Key()
	}
	return all
}

// describe names a shard's work in errors: its first units and how many more.
func describe(units []*item) string {
	var paths []string
	for _, unit := range units[:min(3, len(units))] {
		paths = append(paths, unit.Name+" "+unit.Path)
	}
	if more := len(units) - len(paths); more > 0 {
		paths = append(paths, fmt.Sprintf("%d more", more))
	}
	return strings.Join(paths, ", ")
}
