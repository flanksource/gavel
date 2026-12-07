package statecache

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/swr"
	"github.com/flanksource/commons/logger"
)

type refreshJob struct {
	key        string
	run        func(context.Context, []string) (map[string]time.Time, error)
	invalidate func(context.Context, []string) error
}

type watched struct {
	id     string
	scope  swr.Scope
	due    time.Time
	retry  time.Time
	seen   time.Time
	change string
	job    refreshJob
}

type Worker struct {
	mu      sync.Mutex
	watches map[string]watched
}

func StartWorker(ctx context.Context) *Worker {
	if !Enabled() {
		return nil
	}
	w := &Worker{watches: make(map[string]watched)}
	go w.run(ctx)
	return w
}

func (w *Worker) Context(ctx context.Context) context.Context {
	if w == nil {
		return ctx
	}
	return context.WithValue(ctx, readerKey{}, reader{worker: w})
}

// Changed marks watched snapshots stale before their normal reconciliation.
func (w *Worker) Changed(ctx context.Context, domain Domain, prefixes []string) {
	if w == nil {
		return
	}
	groups := make(map[string][]watched)
	label, now := ":"+string(domain), time.Now()
	w.mu.Lock()
	for key, entry := range w.watches {
		if !strings.HasSuffix(entry.scope.Prefix, label) || !matchesPrefix(entry.id, prefixes) {
			continue
		}
		entry.due, entry.change = now, rand.Text()
		entry.retry = time.Time{}
		w.watches[key] = entry
		groups[entry.job.key] = append(groups[entry.job.key], entry)
	}
	w.mu.Unlock()
	for _, entries := range groups {
		for chunk := range slices.Chunk(entries, swr.BatchSize) {
			ids := make([]string, len(chunk))
			for i, entry := range chunk {
				ids[i] = entry.id
			}
			if err := chunk[0].job.invalidate(ctx, ids); err != nil && ctx.Err() == nil {
				logger.Debugf("state cache invalidation: %v", err)
			}
		}
	}
}

func matchesPrefix(id string, prefixes []string) bool {
	return len(prefixes) == 0 || slices.ContainsFunc(prefixes, func(prefix string) bool {
		return strings.HasPrefix(id, prefix)
	})
}

func (w *Worker) watch(scope swr.Scope, id string, due time.Time, job refreshJob) {
	key := scope.ControlKey("watch:" + id)
	w.mu.Lock()
	defer w.mu.Unlock()
	entry, exists := w.watches[key]
	if !exists && len(w.watches) >= 10000 {
		return
	}
	if !exists {
		entry = watched{id: id, scope: scope, due: due, change: rand.Text()}
	} else if due.Before(entry.due) {
		entry.due = due
	}
	entry.seen, entry.job = time.Now(), job
	w.watches[key] = entry
}

func (s *service) hint(ctx context.Context, scope swr.Scope, id string) {
	ctx, cancel := context.WithTimeout(ctx, readBudget)
	defer cancel()
	key := scope.ControlKey("pending")
	deadline := time.Now().Add(5 * time.Minute).UnixMilli()
	if s.shared.ZAdd(ctx, key, float64(deadline), id) == nil {
		_ = s.shared.Expire(ctx, key, 5*time.Minute)
	}
}

func (w *Worker) run(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			w.refresh(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (w *Worker) refresh(ctx context.Context) {
	svc, err := current()
	if err != nil || svc == nil {
		return
	}
	now := time.Now()
	w.mu.Lock()
	watches := make([]watched, 0, len(w.watches))
	for key, entry := range w.watches {
		if now.Sub(entry.seen) > 6*time.Hour {
			delete(w.watches, key)
			continue
		}
		watches = append(watches, entry)
	}
	w.mu.Unlock()
	groups := make(map[string][]watched)
	hints := make(map[swr.Scope][]string)
	for _, entry := range watches {
		if ctx.Err() != nil {
			return
		}
		if now.Before(entry.retry) {
			continue
		}
		pending, exists := hints[entry.scope]
		if !exists {
			pending, _ = svc.shared.ZRangeByScore(ctx, entry.scope.ControlKey("pending"), cache.Inclusive(float64(now.UnixMilli())), cache.PosInf)
			hints[entry.scope] = pending
		}
		if !entry.due.After(now) || slices.Contains(pending, entry.id) {
			groups[entry.job.key] = append(groups[entry.job.key], entry)
		}
	}
	for _, entries := range groups {
		for batch := range slices.Chunk(entries, swr.BatchSize) {
			w.refreshBatch(ctx, batch)
		}
	}
}

func (w *Worker) refreshBatch(ctx context.Context, entries []watched) {
	ids := make([]string, len(entries))
	for i, entry := range entries {
		ids[i] = entry.id
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	deadlines, err := entries[0].job.run(ctx, ids)
	if err != nil && ctx.Err() == nil {
		logger.Debugf("state cache background refresh: %v", err)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, entry := range entries {
		key := entry.scope.ControlKey("watch:" + entry.id)
		current := w.watches[key]
		if current.change != entry.change {
			continue
		}
		if due, ok := deadlines[entry.id]; ok {
			current.due, current.retry = due, time.Time{}
		} else {
			current.retry = time.Now().Add(30 * time.Second)
		}
		w.watches[key] = current
	}
}

func makeJob[T any](original context.Context, svc *service, family *swr.Cache[json.RawMessage], scope swr.Scope,
	load func(context.Context, []string) (map[string]swr.Loaded[T], error), ids []string,
) refreshJob {
	actor := carryTenant(context.Background(), original)
	return refreshJob{key: scope.ControlKey(Identity(ids)), invalidate: func(ctx context.Context, ids []string) error {
		return family.Invalidate(ctx, scope, swr.Invalidation{IDs: ids})
	}, run: func(ctx context.Context, ids []string) (map[string]time.Time, error) {
		ctx = carryTenant(ctx, actor)
		return refreshWithLease(ctx, svc, family, scope, ids, func(ctx context.Context) (map[string]swr.Loaded[json.RawMessage], error) {
			loaded, err := load(ctx, ids)
			if err != nil {
				return nil, err
			}
			return encode(loaded)
		})
	}}
}

func refreshWithLease(ctx context.Context, svc *service, family *swr.Cache[json.RawMessage], scope swr.Scope, ids []string,
	load func(context.Context) (map[string]swr.Loaded[json.RawMessage], error),
) (map[string]time.Time, error) {
	lease, token := scope.ControlKey("lease"), []byte(rand.Text())
	guard := cache.Guard{Key: lease, Value: token}
	acquired, err := svc.shared.Apply(ctx, cache.ConditionalBatch{Guards: []cache.Guard{{Key: lease}},
		Writes: []cache.Write{{Key: lease, Value: token, TTL: time.Minute}}})
	if err != nil || !acquired {
		return nil, err
	}
	defer releaseLease(ctx, svc.shared, guard)
	if err := family.Revalidate(ctx, scope, swr.Refresh[json.RawMessage]{IDs: ids, Guards: []cache.Guard{guard},
		Load: func(ctx context.Context, _ map[string]string) (map[string]swr.Loaded[json.RawMessage], error) {
			return load(ctx)
		},
	}); err != nil {
		return nil, err
	}
	entries, err := family.Lookup(ctx, scope, ids)
	due := make(map[string]time.Time, len(entries))
	for _, id := range ids {
		_ = svc.shared.ZRem(ctx, scope.ControlKey("pending"), id)
		if entry, ok := entries[id]; ok {
			due[id] = entry.FreshUntil
		}
	}
	return due, err
}
