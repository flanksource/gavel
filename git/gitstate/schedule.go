package gitstate

import (
	"math/rand/v2"
	"time"
)

// pollSchedule is when one scan key falls due: its hot interval counts from
// last, its idle interval ends at next, which backs off while consecutive
// scans find nothing changed. dirty is set by a file event in the worktree and
// cleared when a scan of it starts. sweep is when a worktree file events cover
// is scanned regardless, in case an event was lost unreported: the longest idle
// interval after its last scan, since a change there is otherwise reported and
// needs no closer look for having been recent.
type pollSchedule struct {
	last, next, sweep time.Time
	streak            int
	dirty             bool
}

// record notes a scan that finished at now. A change resets the idle interval;
// an unchanged or failed scan doubles it, up to maxIdle.
func (s *pollSchedule) record(now time.Time, changed bool, idle, maxIdle time.Duration) {
	if changed {
		s.streak = 0
	} else {
		s.streak++
	}
	s.last = now
	s.next = now.Add(jitter(backoff(idle, maxIdle, s.streak)))
	s.sweep = now.Add(jitter(maxIdle))
}

// backoff is the idle interval after streak consecutive unchanged scans.
func backoff(idle, maxIdle time.Duration, streak int) time.Duration {
	interval := idle
	for range streak {
		if interval >= maxIdle {
			break
		}
		interval *= 2
	}
	return min(interval, maxIdle)
}

// jitter spreads interval by up to a tenth either way, so keys first scanned
// together do not stay due in the same second.
func jitter(interval time.Duration) time.Duration {
	spread := int64(interval / 5)
	if spread == 0 {
		return interval
	}
	return interval - interval/10 + time.Duration(rand.Int64N(spread+1))
}
