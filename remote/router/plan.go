package router

import (
	"cmp"
	"slices"
	"time"
)

// assignment is a queued unit on one of its targets.
type assignment struct {
	*item
	target   *target
	estimate Estimate
	// gain is how much sooner than this machine a remote target finishes it.
	gain time.Duration
}

// plan assigns every queued unit, longest first, to the target expected to
// finish it earliest. Each assignment occupies a slot, so units beyond a
// target's free slots queue for it there or go elsewhere, whichever is sooner.
func (r *router) plan() map[*target][]assignment {
	now := time.Now()
	slots := map[*target][]time.Duration{}
	for _, t := range r.targets {
		if t.state != lost {
			slots[t] = t.slotTimes(now)
		}
	}
	plan := map[*target][]assignment{}
	for _, options := range r.ranked() {
		pick := r.choose(options, slots)
		*earliest(slots[pick.target]) += pick.estimate.Duration
		plan[pick.target] = append(plan[pick.target], pick)
	}
	return plan
}

// ranked is each queued unit's options, the longest unit first. It leaves out
// units that may run here until this machine's load is known.
func (r *router) ranked() [][]assignment {
	var units [][]assignment
	for _, queued := range r.queue {
		live := r.live(queued)
		if slices.ContainsFunc(live, func(t *target) bool { return t.local && t.state == untouched }) {
			if here := r.byName[r.Local]; !here.loading {
				r.load(here)
			}
			continue
		}
		options := make([]assignment, 0, len(live))
		for _, t := range live {
			options = append(options, assignment{item: queued, target: t, estimate: r.Estimator.Estimate(t.Name(), queued.Unit)})
		}
		units = append(units, options)
	}
	slices.SortStableFunc(units, func(a, b []assignment) int {
		return cmp.Or(cmp.Compare(shortest(b), shortest(a)), cmp.Compare(a[0].order, b[0].order))
	})
	return units
}

// live is the targets left for a unit: this machine alone after two losses.
func (r *router) live(queued *item) []*target {
	var live []*target
	for _, name := range queued.Candidates {
		t := r.byName[name]
		if t.state == lost || queued.unfit[name] != nil || !r.suits(t, queued) {
			continue
		}
		if t.local && queued.losses >= 2 {
			return []*target{t}
		}
		live = append(live, t)
	}
	return live
}

func (r *router) suits(t *target, queued *item) bool {
	return r.Suits == nil || t.local || queued.Pinned || t.state == untouched || r.Suits(queued.Unit, t.room)
}

func (r *router) choose(options []assignment, slots map[*target][]time.Duration) assignment {
	var here, away *assignment
	var hereEnd, awayEnd time.Duration
	for i := range options {
		option := &options[i]
		end := *earliest(slots[option.target]) + option.estimate.Duration
		switch {
		case option.target.local:
			here, hereEnd = option, end
		case away == nil || end < awayEnd:
			away, awayEnd = option, end
		}
	}
	if away == nil || here != nil && awayEnd+r.MinGain > hereEnd {
		return *here
	}
	if here != nil {
		away.gain = hereEnd - awayEnd
	}
	return *away
}

func shortest(options []assignment) time.Duration {
	least := options[0].estimate.Duration
	for _, option := range options[1:] {
		least = min(least, option.estimate.Duration)
	}
	return least
}

func earliest(times []time.Duration) *time.Duration {
	at := 0
	for i := range times {
		if times[i] < times[at] {
			at = i
		}
	}
	return &times[at]
}

// shardWork is how much work the next shard gets for each slot it takes: half
// an even share of the slots this run has or may take. Counting the slots its
// running shards hold keeps a lone freed slot from being given half of
// everything left; counting targets that are planned work but still opening
// keeps this machine from taking theirs meanwhile. One whose load is still
// unknown counts as large as this machine.
func (r *router) shardWork(plan map[*target][]assignment) time.Duration {
	var work time.Duration
	for _, assigned := range plan {
		for _, a := range assigned {
			work += a.estimate.Duration
		}
	}
	slots := 0
	for _, t := range r.targets {
		switch {
		case t.state == ready || len(plan[t]) > 0 && t.state != untouched:
			slots += t.free + t.held()
		case len(plan[t]) > 0:
			slots += max(1, r.localSlots())
		}
	}
	return work / time.Duration(2*max(1, slots))
}

// localSlots is how many slots this machine has, 0 when it takes no part.
func (r *router) localSlots() int {
	if here := r.byName[r.Local]; here != nil {
		return here.slots
	}
	return 0
}

// cut takes the longest unit assigned to a target and adds others of its group,
// warm ones first, up to perSlot of work for each of the free slots. A lint
// shard runs its linters in turn, on one slot.
func cut(assigned []assignment, perSlot time.Duration, free int) []assignment {
	size := perSlot * time.Duration(free)
	if assigned[0].Kind == kindLint {
		size = perSlot
	}
	shard, work := assigned[:1:1], assigned[0].estimate.Duration
	rest := slices.Clone(assigned[1:])
	slices.SortStableFunc(rest, func(a, b assignment) int { return warmth(b) - warmth(a) })
	for _, a := range rest {
		if a.Group == shard[0].Group && work+a.estimate.Duration <= size {
			shard, work = append(shard, a), work+a.estimate.Duration
		}
	}
	return shard
}

func warmth(a assignment) int {
	if a.estimate.Warm {
		return 1
	}
	return 0
}
