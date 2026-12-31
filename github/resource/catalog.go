package resource

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"iter"
	"os"
	"reflect"
	"sync"
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/clicky/cache/memory"
	"github.com/flanksource/clicky/cache/registry"
	"github.com/flanksource/clicky/shutdown"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
)

type entry struct {
	rows   *collection.Collection[snapshot]
	result reflect.Type
}

type catalog struct {
	mu       sync.Mutex
	store    cache.ChangeStore
	registry *registry.Registry
	sets     map[string]entry
	cli      *listcache.Store
	limits   *limit.Limits
	closed   bool
}

var process = struct {
	sync.RWMutex
	current *catalog
}{}

type catalogKey struct{}

func catalogFor(ctx context.Context) *catalog {
	if c, ok := ctx.Value(catalogKey{}).(*catalog); ok {
		return c
	}
	process.RLock()
	current := process.current
	process.RUnlock()
	if current != nil {
		return current
	}
	return cli()
}

var cli = sync.OnceValue(func() *catalog {
	c := &catalog{}
	shutdown.AddHook("GitHub collections", func() {
		if err := c.close(context.Background()); err != nil {
			logger.Warnf("close GitHub collections: %v", err)
		}
	})
	return c
})

// Attach installs the dashboard's shared store for the lifetime of its server.
// Its owner closes the collections before releasing the store.
func Attach(store cache.ChangeStore, reg *registry.Registry) (func(context.Context) error, error) {
	process.Lock()
	defer process.Unlock()
	if process.current != nil {
		return nil, errors.New("GitHub collection store already attached")
	}
	if store == nil || reg == nil {
		return nil, errors.New("GitHub collection store and registry are required")
	}
	c := &catalog{store: store, registry: reg}
	process.current = c
	return func(ctx context.Context) error {
		process.Lock()
		if process.current == c {
			process.current = nil
		}
		process.Unlock()
		return c.close(ctx)
	}, nil
}

func (c *catalog) close(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	var err error
	for _, v := range c.sets {
		err = errors.Join(err, v.rows.Close(ctx))
	}
	if c.limits != nil {
		err = errors.Join(err, c.limits.Close(ctx))
	}
	if c.cli != nil {
		c.cli.Close()
	}
	return err
}

func (c *catalog) get(ctx context.Context, req Request, kind reflect.Type) (*collection.Collection[snapshot], error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, errors.New("GitHub collections closed")
	}
	name := "github-" + req.Name
	if e, ok := c.sets[name]; ok {
		if kind != e.result {
			return nil, fmt.Errorf("GitHub collection %s stores %s, requested %s", req.Name, e.result, kind)
		}
		return e.rows, nil
	}
	if err := c.open(ctx); err != nil {
		return nil, err
	}
	rows, err := collection.New(ctx, collection.Options[snapshot]{
		Namespace: "gavel:" + name + ":v1", Store: c.store, Partitioned: true,
		// Clicky adds a positive, collection-wide duration to the anchor in both tiers.
		Expiry: collection.Expiry(func(v snapshot) time.Time {
			return v.ExpiresAt.Add(-time.Second)
		}, collection.TTL{L1: time.Second, L2: time.Second}),
		Equal:           func(a, b snapshot) bool { return bytes.Equal(a.Value, b.Value) },
		Scope:           func(v snapshot) string { return v.Org },
		PartitionTenant: func(scope string) string { return scope },
		ID:              func(v snapshot) string { return v.ID },
		Memory:          memory.Options{MaxEntries: 256, MaxBytes: 32 << 20},
		Source:          loadSnapshot,
		Middleware:      []collection.SourceMiddleware{sourceBackoff()},
		ShareLoads:      true,
		OnError:         func(err error) { logger.Warnf("%s: %v", name, err) },
	})
	if err != nil {
		return nil, err
	}
	if c.registry != nil {
		if err := register(c.registry, name, rows); err != nil {
			return nil, errors.Join(err, rows.Close(ctx))
		}
	}
	if c.sets == nil {
		c.sets = map[string]entry{}
	}
	c.sets[name] = entry{rows: rows, result: kind}
	return rows, nil
}

func sourceBackoff() collection.SourceMiddleware {
	backoff := limit.Backoff(limit.DefaultBackoff)
	return func(ctx context.Context, call collection.SourceCall, next func(context.Context) error) error {
		// Nested cache misses and forced reads inherit the outer poll's priority.
		if limit.PriorityOf(ctx) == limit.Scheduled {
			call.Reason = collection.LoadScheduled
		}
		var sourceErr error
		err := backoff(ctx, call, func(ctx context.Context) error {
			sourceErr = next(ctx)
			return sourceErr
		})
		// Only the outer scheduler should translate a typed refusal into a delay.
		if sourceErr != nil {
			return sourceErr
		}
		return err
	}
}

// open connects a command line process to the shared store on first use. The
// caller holds c.mu.
func (c *catalog) open(ctx context.Context) error {
	if c.store != nil {
		return nil
	}
	store, err := listcache.OpenStore(ctx, os.Getenv("GAVEL_CACHE_URL"))
	if err != nil {
		return err
	}
	c.cli, c.store = store, store.ChangeStore
	return nil
}

// Limits are the GitHub rate limits every process on the store shares.
func Limits(ctx context.Context) (*limit.Limits, error) {
	c := catalogFor(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, errors.New("GitHub collections closed")
	}
	if c.limits != nil {
		return c.limits, nil
	}
	if err := c.open(ctx); err != nil {
		return nil, err
	}
	limits, err := limit.New(ctx, limit.Options{Namespace: "gavel:github-limits:v1", Store: c.store,
		OnError: func(err error) { logger.Warnf("GitHub rate limits: %v", err) }})
	if err != nil {
		return nil, err
	}
	c.limits = limits
	return limits, nil
}

// The registry can report tier usage without exposing private payloads or keys.
func register(reg *registry.Registry, name string, rows *collection.Collection[snapshot]) error {
	inspect := rows.Resource(collection.ResourceOptions[snapshot]{
		Scopes: listcache.OrgScopes,
		Authorize: func(ctx context.Context, _ collection.ResourceOperation) error {
			return tenant.CheckMembership(ctx)
		},
	}).Inspect
	return registry.NewResource[registry.ScopeStats](name).From(registry.Source[registry.ScopeStats]{
		Inspect: inspect,
		Rows: func(ctx context.Context, _ registry.Request) (iter.Seq2[registry.ScopeStats, error], error) {
			stats, err := inspect(ctx)
			if err != nil {
				return nil, err
			}
			return func(yield func(registry.ScopeStats, error) bool) {
				for _, s := range stats {
					if !yield(s, nil) {
						return
					}
				}
			}, nil
		},
	}).RegisterIn(reg)
}
