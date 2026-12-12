// Package listcache keeps gavel's project, pull request, comment and TODO
// listings in clicky cache collections, scoped by organization, and serves
// them through a clicky cache registry with PostgREST filters and change feeds.
package listcache

import (
	"context"
	"fmt"

	"github.com/flanksource/clicky/cache"
	clickyvalkey "github.com/flanksource/clicky/valkey"
	"github.com/valkey-io/valkey-go"
)

// Store is the shared L2 the listings' collections write through to.
type Store struct {
	cache.ChangeStore
	close func()
}

// Close releases the store's connection; a memory store holds none.
func (s *Store) Close() {
	if s.close != nil {
		s.close()
	}
}

// OpenStore opens Valkey at url, or a process-local store when url is empty.
// A configured url that cannot be reached is an error, not a fallback.
func OpenStore(ctx context.Context, url string) (*Store, error) {
	if url == "" {
		return &Store{ChangeStore: cache.NewMemory().(cache.ChangeStore)}, nil
	}
	opt, err := valkey.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("listing cache url: %w", err)
	}
	client, err := valkey.NewClient(opt)
	if err != nil {
		return nil, fmt.Errorf("listing cache: connect %s: %w", opt.InitAddress, err)
	}
	if err := client.Do(ctx, client.B().Ping().Build()).Error(); err != nil {
		client.Close()
		return nil, fmt.Errorf("listing cache: ping %s: %w", opt.InitAddress, err)
	}
	store, ok := clickyvalkey.NewStore(client).(cache.ChangeStore)
	if !ok {
		client.Close()
		return nil, fmt.Errorf("listing cache: the valkey store does not keep a changelog")
	}
	return &Store{ChangeStore: store, close: client.Close}, nil
}
