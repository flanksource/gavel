package router

import (
	"context"
	"time"
)

// unknownWait is how long a slot is first expected to take to come free when only
// other processes hold them. The longer that lasts, the longer it is expected to go on.
const unknownWait = 10 * time.Second

type targetState int

const (
	untouched targetState = iota
	contacted             // its load is known
	opening
	ready
	lost
)

// target is what the router knows of a Target.
type target struct {
	Target
	local  bool
	ctx    context.Context // of Load and Open; a lost target's shards may still finish
	cancel context.CancelFunc
	state  targetState
	loss   *LostError

	room            Load // as last read
	slots, free     int
	running         map[int]*push
	loading, reload bool
	pushed          int // slots pushed since the current Load began, which may miss them
	warned          bool
	away            bool // its last Load failed with ErrAway

	loadedAt, openedAt, retryAt time.Time
	takenAt                     time.Time // since when only other processes hold its slots, zero when they do not
	backoff                     time.Duration
}

func newTarget(ctx context.Context, t Target, local bool) *target {
	added := &target{Target: t, local: local, running: map[int]*push{}}
	added.ctx, added.cancel = context.WithCancel(ctx)
	return added
}

func (t *target) contactedAndIdle() bool {
	return !t.loading && t.state != untouched && t.state != lost
}

func (t *target) opened() bool { return t.state == opening || t.state == ready }

func (t *target) refreshEvery() time.Duration {
	if t.local && t.free == 0 {
		return localRefresh
	}
	return refreshEvery
}

func (t *target) canPush() bool {
	return t.state == ready && !t.away && t.free >= max(1, t.room.PerShard) && !t.retryAt.After(time.Now())
}

// shardRoom is how many slots the next shard may take.
func (t *target) shardRoom() int {
	if t.room.PerShard > 0 {
		return t.room.PerShard
	}
	return t.free
}

// held is how many slots this run's shards have there.
func (t *target) held() int {
	held := 0
	for _, p := range t.running {
		held += p.shard.Slots
	}
	return held
}

func (t *target) setRoom(room Load) {
	t.room, t.slots, t.loadedAt, t.away = room, room.Slots, time.Now(), false
	t.free = max(0, min(room.Free-t.pushed, room.Slots-t.held()))
	switch {
	case t.free > 0 || len(t.running) > 0:
		t.takenAt = time.Time{}
	case t.takenAt.IsZero():
		t.takenAt = t.loadedAt
	}
	if t.state == untouched {
		t.state = contacted
	}
}

func (t *target) take(p *push) {
	t.running[p.shard.ID] = p
	t.free -= p.shard.Slots
	t.pushed += p.shard.Slots
}

func (t *target) release(p *push) {
	delete(t.running, p.shard.ID)
	t.free = max(0, min(t.free+p.shard.Slots, t.slots-t.held()))
}

// busy holds the target back for longer each time it turns a shard away, but
// counts shards turned away together once.
func (t *target) busy() {
	t.free = 0
	if now := time.Now(); !t.retryAt.After(now) {
		t.backoff = min(max(2*t.backoff, firstBackoff), maxBackoff)
		if t.local {
			t.backoff = localRefresh
		}
		t.retryAt = now.Add(t.backoff)
	}
}

// slotTimes is how long until each slot this run may use is expected to be free.
func (t *target) slotTimes(now time.Time) []time.Duration {
	lead := max(0, t.retryAt.Sub(now))
	if t.away {
		lead = max(lead, refreshEvery)
	}
	switch t.state {
	case untouched, contacted:
		lead = max(lead, t.OpenCost())
	case opening:
		lead = max(lead, remaining(t.OpenCost(), now.Sub(t.openedAt)))
	}
	if t.state == untouched {
		return []time.Duration{lead}
	}
	var times []time.Duration
	for range t.free {
		times = append(times, lead)
	}
	for _, p := range t.running {
		left := max(lead, remaining(p.estimate, now.Sub(p.route.Started)))
		for range p.shard.Slots {
			times = append(times, left)
		}
	}
	if len(times) == 0 {
		wait := unknownWait
		if !t.takenAt.IsZero() {
			wait += now.Sub(t.takenAt)
		}
		times = append(times, max(lead, wait))
	}
	return times
}

// remaining is what is left of an estimate; the later work is, the longer it is
// expected to still take.
func remaining(estimate, elapsed time.Duration) time.Duration {
	return max(estimate-elapsed, elapsed/4)
}
