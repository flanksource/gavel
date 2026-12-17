package gitstate

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/memory"
	"github.com/google/uuid"
)

type snapshots struct {
	load     sync.Mutex
	mu       sync.Mutex
	values   *memory.Cache[State]
	epoch    uint64
	revision uint64
}

// InvalidateSnapshots evicts a changed repository. A new LISTEN connection
// starts a fresh epoch because notifications may have been lost.
func (t *Tracker) InvalidateSnapshots(id uuid.UUID) error {
	s := &t.snapshots
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revision++
	if id == uuid.Nil {
		s.epoch++
		return nil
	}
	if s.values == nil {
		return nil
	}
	return s.values.Del(context.Background(), s.key(id))
}

func (s *snapshots) key(id uuid.UUID) string {
	return strconv.FormatUint(s.epoch, 10) + ":" + id.String()
}

func (s *snapshots) lookup(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]State, []uuid.UUID, uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.values == nil {
		values, err := memory.NewCache[State](memory.Options{MaxEntries: 256})
		if err != nil {
			return nil, nil, 0, err
		}
		s.values = values
	}
	hits := make(map[uuid.UUID]State, len(ids))
	var misses []uuid.UUID
	for _, id := range ids {
		state, err := s.values.Get(ctx, s.key(id))
		switch {
		case errors.Is(err, cache.ErrKeyNotFound):
			misses = append(misses, id)
		case err != nil:
			return nil, nil, 0, err
		default:
			hits[id] = state
		}
	}
	return hits, misses, s.revision, nil
}

func (t *Tracker) loadSnapshots(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]State, error) {
	s := &t.snapshots
	// Collapse simultaneous dashboard reads without blocking the change feed on SQL.
	s.load.Lock()
	defer s.load.Unlock()
	states, missing, revision, err := s.lookup(ctx, ids)
	if err != nil || len(missing) == 0 {
		return states, err
	}
	rows, err := t.store.Load(ctx, missing)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, row := range rows {
		states[id] = row
		if revision != s.revision || row.ComputedAt.IsZero() {
			continue
		}
		if err := s.values.Set(ctx, s.key(id), row, 15*time.Second); err != nil {
			return nil, err
		}
	}
	return states, nil
}
