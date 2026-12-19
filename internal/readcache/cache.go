// Package readcache holds bounded, immutable dashboard projections in process.
package readcache

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/flanksource/clicky/cache/memory"
	"github.com/maypok86/otter/v2"
)

// Cache coalesces misses. A generation change fences off loads already in
// flight. The expiry bounds staleness for changes made by other processes.
type Cache[T any] struct {
	once       sync.Once
	values     *memory.Cache[T]
	err        error
	generation atomic.Uint64
}

func (c *Cache[T]) Invalidate() { c.generation.Add(1) }

func (c *Cache[T]) Get(ctx context.Context, key string, load func(context.Context) (T, error)) (T, error) {
	c.once.Do(func() {
		c.values, c.err = memory.NewCache(memory.Options{MaxEntries: 64}, otter.Options[string, T]{
			ExpiryCalculator: otter.ExpiryWriting[string, T](15 * time.Second),
		})
	})
	if c.err != nil {
		var zero T
		return zero, c.err
	}
	key = strconv.FormatUint(c.generation.Load(), 10) + ":" + key
	return c.values.GetOrLoad(ctx, key, otter.LoaderFunc[string, T](func(ctx context.Context, _ string) (T, error) {
		return load(ctx)
	}))
}
