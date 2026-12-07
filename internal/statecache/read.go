package statecache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/flanksource/clicky/cache/swr"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/tenant"
)

type readerKey struct{}

type reader struct {
	worker *Worker
	stale  func(time.Duration)
}

func CLI(ctx context.Context, stale func(time.Duration)) context.Context {
	return context.WithValue(ctx, readerKey{}, reader{stale: stale})
}

func IsReader(ctx context.Context) bool {
	if !Enabled() {
		return false
	}
	_, ok := ctx.Value(readerKey{}).(reader)
	return ok
}

type Request[T any] struct {
	Domain       Domain
	Group        string
	Keys         []string
	Revisions    map[string]string
	MaxAge       time.Duration
	Refresh      bool
	RefreshStale bool
	Load         func(context.Context, []string) (map[string]swr.Loaded[T], error)
}

// Read's callers resolve the current visibility of Keys before calling it.
func Read[T any](ctx context.Context, request Request[T]) (map[string]T, error) {
	if len(request.Keys) == 0 {
		return map[string]T{}, nil
	}
	svc, err := current()
	if err != nil {
		return nil, err
	}
	if svc == nil {
		loaded, err := request.Load(ctx, request.Keys)
		return values(loaded), err
	}
	scope, err := svc.scope(ctx, request.Domain, request.Group)
	if err != nil {
		return nil, err
	}
	family, err := svc.family(request.Domain)
	if err != nil {
		return nil, err
	}
	result := make(map[string]T, len(request.Keys))
	readCtx, cancel := context.WithTimeout(ctx, readBudget)
	entries := lookup(readCtx, family, scope, request.Domain, request.Keys)
	cancel()
	for ids := range slices.Chunk(request.Keys, swr.BatchSize) {
		batch, err := readBatch(ctx, svc, family, scope, request, ids, entries)
		if err != nil {
			return nil, err
		}
		for id, value := range batch {
			result[id] = value
		}
	}
	return result, nil
}

func lookup(ctx context.Context, family *swr.Cache[json.RawMessage], scope swr.Scope, domain Domain, ids []string) map[string]swr.Value[json.RawMessage] {
	started := time.Now()
	defer func() { lookupDuration.WithLabelValues(string(domain)).Observe(time.Since(started).Seconds()) }()
	result := make(map[string]swr.Value[json.RawMessage], len(ids))
	for batch := range slices.Chunk(ids, swr.BatchSize) {
		entries, err := family.Lookup(ctx, scope, batch)
		for key, entry := range entries {
			result[key] = entry
		}
		if err != nil {
			if ctx.Err() == nil {
				logger.Debugf("state cache lookup for %s: %v", domain, err)
			}
			break
		}
	}
	return result
}

func readBatch[T any](ctx context.Context, svc *service, family *swr.Cache[json.RawMessage], scope swr.Scope, request Request[T], ids []string, entries map[string]swr.Value[json.RawMessage]) (map[string]T, error) {
	result := make(map[string]T, len(ids))
	misses := make([]string, 0, len(ids))
	viewer, _ := ctx.Value(readerKey{}).(reader)
	job := makeJob(ctx, svc, family, scope, request.Load, ids)
	now := time.Now()
	var staleAge time.Duration
	for _, id := range ids {
		entry, ok := entries[id]
		observed := request.Revisions[id]
		stale := entry.State == swr.Stale || (observed != "" && observed != entry.Revision)
		if !ok || request.Refresh || request.RefreshStale && stale || (request.MaxAge > 0 && now.Sub(entry.ValidatedAt) >= request.MaxAge) {
			lookupCount.WithLabelValues(string(request.Domain), "source", "miss").Inc()
			misses = append(misses, id)
			continue
		}
		var value T
		if json.Unmarshal(entry.Data, &value) != nil {
			misses = append(misses, id)
			continue
		}
		result[id] = value
		status := string(swr.Fresh)
		if stale {
			status = string(swr.Stale)
		}
		lookupCount.WithLabelValues(string(request.Domain), entry.Tier, status).Inc()
		if stale {
			staleAge = max(staleAge, now.Sub(entry.ValidatedAt))
			if viewer.worker != nil {
				viewer.worker.watch(scope, id, now, job)
			} else {
				svc.hint(ctx, scope, id)
			}
		} else if viewer.worker != nil {
			viewer.worker.watch(scope, id, entry.FreshUntil, job)
		}
	}
	if staleAge > 0 && viewer.stale != nil {
		viewer.stale(staleAge)
	}
	if len(misses) > 0 {
		loaded, err := loadBatch(ctx, family, scope, misses, request.Load)
		if err != nil {
			return nil, err
		}
		for id, value := range loaded {
			result[id] = value
			if viewer.worker != nil {
				policy, _ := policyFor(request.Domain)
				viewer.worker.watch(scope, id, now.Add(policy.FreshFor), job)
			}
		}
	}
	return result, nil
}

func loadBatch[T any](ctx context.Context, family *swr.Cache[json.RawMessage], scope swr.Scope, ids []string,
	load func(context.Context, []string) (map[string]swr.Loaded[T], error),
) (map[string]T, error) {
	var loaded map[string]swr.Loaded[T]
	var sourceErr error
	ran := false
	err := family.Revalidate(ctx, scope, swr.Refresh[json.RawMessage]{IDs: ids,
		Load: func(loadCtx context.Context, _ map[string]string) (map[string]swr.Loaded[json.RawMessage], error) {
			ran = true
			loaded, sourceErr = load(loadCtx, ids)
			if sourceErr != nil {
				return nil, sourceErr
			}
			return encode(loaded)
		},
	})
	if !ran {
		loaded, sourceErr = load(ctx, ids)
	}
	if err != nil && sourceErr == nil && !errors.Is(err, swr.ErrSuperseded) {
		logger.Debugf("state cache publication: %v", err)
	}
	return values(loaded), sourceErr
}

func values[T any](loaded map[string]swr.Loaded[T]) map[string]T {
	out := make(map[string]T, len(loaded))
	for id, entry := range loaded {
		if !entry.Deleted {
			out[id] = entry.Data
		}
	}
	return out
}

func encode[T any](loaded map[string]swr.Loaded[T]) (map[string]swr.Loaded[json.RawMessage], error) {
	out := make(map[string]swr.Loaded[json.RawMessage], len(loaded))
	for id, entry := range loaded {
		data, err := json.Marshal(entry.Data)
		if err != nil {
			return nil, err
		}
		out[id] = swr.Loaded[json.RawMessage]{Data: data, Revision: entry.Revision, Deleted: entry.Deleted}
	}
	return out, nil
}

type SingleRequest[T any] struct {
	Domain   Domain
	Group    string
	Key      string
	Revision string
	MaxAge   time.Duration
	Refresh  bool
	Load     func(context.Context) (T, string, error)
}

func ReadOne[T any](ctx context.Context, request SingleRequest[T]) (T, error) {
	result, err := Read(ctx, Request[T]{Domain: request.Domain, Group: request.Group, Keys: []string{request.Key},
		Revisions: map[string]string{request.Key: request.Revision}, MaxAge: request.MaxAge, Refresh: request.Refresh,
		Load: func(ctx context.Context, _ []string) (map[string]swr.Loaded[T], error) {
			value, revision, err := request.Load(ctx)
			if err != nil {
				return nil, err
			}
			return map[string]swr.Loaded[T]{request.Key: {Data: value, Revision: revision}}, nil
		},
	})
	return result[request.Key], err
}

func ReportCLI(ctx context.Context) context.Context {
	return CLI(ctx, func(age time.Duration) {
		fmt.Fprintf(os.Stderr, "State cache snapshot is %s old\n", age.Round(time.Second))
	})
}

// carryTenant binds a scheduled authority check to the original tenant scope.
func carryTenant(ctx, original context.Context) context.Context {
	return tenant.WithScope(ctx, tenant.FromContext(original))
}
