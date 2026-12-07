package gitstate

import (
	"context"
	"database/sql"
	"strconv"
	"strings"

	"github.com/flanksource/clicky/cache/swr"
	"github.com/flanksource/gavel/internal/statecache"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (s *Store) loadCached(ctx context.Context, repoIDs []uuid.UUID) (map[uuid.UUID]State, error) {
	generations, err := s.Generations(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(repoIDs))
	var missing []uuid.UUID
	for _, id := range repoIDs {
		generation := generations[id]
		if generation <= 0 {
			missing = append(missing, id)
			continue
		}
		ids = append(ids, id.String()+"/"+strconv.FormatInt(generation, 10))
	}
	rows, err := statecache.Read(statecache.CLI(ctx, nil), statecache.Request[State]{
		Domain: statecache.Git, Group: "repo-state:" + s.org.String(), Keys: ids, Load: s.loadStateRevisions,
	})
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]State, len(repoIDs))
	for _, id := range repoIDs {
		if row, ok := rows[id.String()+"/"+strconv.FormatInt(generations[id], 10)]; ok {
			out[id] = row
		} else if generations[id] > 0 {
			missing = append(missing, id)
		}
	}
	fresh, err := s.load(ctx, missing)
	if err != nil {
		return nil, err
	}
	for id, state := range fresh {
		out[id] = state
	}
	return out, nil
}

func (s *Store) loadStateRevisions(ctx context.Context, keys []string) (map[string]swr.Loaded[State], error) {
	ids := make([]uuid.UUID, 0, len(keys))
	requested := make(map[uuid.UUID]string, len(keys))
	for _, key := range keys {
		prefix, _, _ := strings.Cut(key, "/")
		id, err := uuid.Parse(prefix)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
		requested[id] = key
	}
	var states map[uuid.UUID]State
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		store := *s
		store.db = tx
		var err error
		states, err = store.load(ctx, ids)
		return err
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	out := make(map[string]swr.Loaded[State], len(states))
	for id, state := range states {
		revision := strconv.FormatInt(state.Generation, 10)
		if requested[id] != id.String()+"/"+revision || state.Error != "" || state.ComputedAt.IsZero() {
			continue
		}
		out[requested[id]] = swr.Loaded[State]{Data: state, Revision: revision}
	}
	return out, nil
}
