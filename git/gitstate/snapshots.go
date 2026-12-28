package gitstate

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
)

// snapshotTTL bounds how old a snapshot can be when its change was lost while
// the feed reconnected, and how far its scan times lag: a scan that changed
// nothing is not announced.
const snapshotTTL = 15 * time.Second

// snapshots holds the States batch reads loaded, for as long as a change feed
// says when each one is outdated. Without a feed nothing is held.
type snapshots struct {
	mu   sync.Mutex
	live bool
	// epoch and versions fence off a load that began before an invalidation.
	epoch    uint64
	versions map[uuid.UUID]uint64
	values   map[uuid.UUID]snapshot
	// reported is the newest generation Generations returned for each
	// repository: an older snapshot missed a change not yet announced.
	reported map[uuid.UUID]int64
}

type snapshot struct {
	state   State
	expires time.Time
}

// StartSnapshots lets States reuse what it read until InvalidateSnapshot. Call
// it whenever a subscription to ChangeChannel is established: it drops every
// snapshot, since changes were missed while nobody listened.
func (t *Tracker) StartSnapshots() { t.snapshots.reset(true) }

// StopSnapshots makes States read the store every time, for when no
// subscription reports changes any more.
func (t *Tracker) StopSnapshots() { t.snapshots.reset(false) }

// InvalidateSnapshot drops the snapshot of the changed repository id.
func (t *Tracker) InvalidateSnapshot(id uuid.UUID) {
	s := &t.snapshots
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.live {
		s.versions[id]++
		delete(s.values, id)
	}
}

// Generations returns every repository's generation. States then never returns an
// older one, even before the change feed has announced the change.
func (t *Tracker) Generations(ctx context.Context) (map[uuid.UUID]int64, error) {
	generations, err := t.store.Generations(ctx)
	if err != nil {
		return nil, err
	}
	t.snapshots.report(generations)
	return generations, nil
}

func (s *snapshots) report(generations map[uuid.UUID]int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.live {
		return
	}
	for id, generation := range generations {
		s.reported[id] = max(s.reported[id], generation)
	}
}

func (s *snapshots) reset(live bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.live = live
	s.epoch++
	s.versions, s.values, s.reported = map[uuid.UUID]uint64{}, map[uuid.UUID]snapshot{}, map[uuid.UUID]int64{}
}

// snapshotFence is what the snapshots were when a load of versions began.
type snapshotFence struct {
	epoch    uint64
	versions map[uuid.UUID]uint64
}

func (s *snapshots) lookup(ids []uuid.UUID) (map[uuid.UUID]State, []uuid.UUID, snapshotFence) {
	s.mu.Lock()
	defer s.mu.Unlock()
	hits := make(map[uuid.UUID]State, len(ids))
	fence := snapshotFence{epoch: s.epoch, versions: map[uuid.UUID]uint64{}}
	var misses []uuid.UUID
	for _, id := range ids {
		if held, ok := s.values[id]; ok && held.state.Generation >= s.reported[id] && time.Now().Before(held.expires) {
			hits[id] = held.state.clone()
			continue
		}
		misses = append(misses, id)
		fence.versions[id] = s.versions[id]
	}
	return hits, misses, fence
}

func (s *snapshots) store(rows map[uuid.UUID]State, fence snapshotFence) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.live || s.epoch != fence.epoch {
		return
	}
	for id, state := range rows {
		if s.versions[id] == fence.versions[id] {
			s.values[id] = snapshot{state: state.clone(), expires: time.Now().Add(snapshotTTL)}
		}
	}
}

func (t *Tracker) loadSnapshots(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]State, error) {
	states, missing, fence := t.snapshots.lookup(ids)
	if len(missing) == 0 {
		return states, nil
	}
	rows, err := t.store.Load(ctx, missing)
	if err != nil {
		return nil, err
	}
	t.snapshots.store(rows, fence)
	for id, state := range rows {
		states[id] = state
	}
	return states, nil
}

func (state State) clone() State {
	state.Branches = slices.Clone(state.Branches)
	state.Worktrees = slices.Clone(state.Worktrees)
	for i := range state.Worktrees {
		wt := &state.Worktrees[i]
		wt.TouchedAt, wt.StatusScannedAt = cloneTime(wt.TouchedAt), cloneTime(wt.StatusScannedAt)
	}
	return state
}

func cloneTime(at *time.Time) *time.Time {
	if at == nil {
		return nil
	}
	copied := *at
	return &copied
}
