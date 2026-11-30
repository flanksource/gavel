package pageruntime

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/flanksource/gavel/editor/preview"
)

// Sessions are an editor's runtime hosts: a default host (the pinned runtime,
// else the newest installed named runtime, else the stock runtime) and one
// host per installed runtime a preview selects, each on its own origin so its
// browser worker keeps a single package profile.
type Sessions struct {
	Options Options
	// Pinned is the runtime every preview uses (`gavel edit --facet-runtime`).
	Pinned    string
	Installed []string
	Default   *Host

	mu    sync.Mutex
	hosts map[string]*Host
}

// StartSessions starts the default host. Without a pinned runtime or local
// packages it defaults to the newest installed named runtime.
func StartSessions(ctx context.Context, opts Options, pinned string) (*Sessions, error) {
	var installed []string
	selector := pinned
	if selector == "" && len(opts.Local) == 0 {
		var err error
		if installed, err = preview.ListNamedRuntimes(opts.Directory); err != nil {
			return nil, fmt.Errorf("list installed Facet runtimes: %w", err)
		}
		if len(installed) != 0 {
			selector = installed[0]
		}
	}
	host, err := Start(ctx, opts, selector)
	if err != nil {
		return nil, err
	}
	return &Sessions{Options: opts, Pinned: pinned, Installed: installed, Default: host, hosts: map[string]*Host{selector: host}}, nil
}

// Select returns the host for an installed runtime, starting it on first use;
// "" or a pinned session returns the default host.
func (s *Sessions) Select(ctx context.Context, selector string) (*Host, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hosts == nil {
		return nil, fmt.Errorf("browser runtime is closed")
	}
	if selector == "" || s.Pinned != "" {
		return s.Default, nil
	}
	if host, ok := s.hosts[selector]; ok {
		return host, nil
	}
	if !slices.Contains(s.Installed, selector) {
		return nil, fmt.Errorf("facet runtime %q is unavailable in this editor session", selector)
	}
	host, err := Start(ctx, s.Options, selector)
	if err != nil {
		return nil, err
	}
	s.hosts[selector] = host
	return host, nil
}

func (s *Sessions) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var err error
	for _, host := range s.hosts {
		err = errors.Join(err, host.Close())
	}
	s.hosts = nil
	return err
}

// StockRuntime is the selector for the stock page runtime, with the Managed
// clicky-ui and facet versions resolved from npm.
const StockRuntime = "clicky-ui"

// NamedSelector maps a fixture runtime selector to Start's: StockRuntime or ""
// is the stock runtime, anything else ("facet", "facet@1.2.0", a folder) a
// named Facet runtime.
func NamedSelector(selector string) string {
	if selector == StockRuntime {
		return ""
	}
	return selector
}

// PoolKey identifies a pooled host: its runtime selector and embedding origin.
type PoolKey struct {
	Selector   string
	HostOrigin string
}

// Pool starts one host per PoolKey on first use and closes them together.
type Pool struct {
	Options Options

	mu     sync.Mutex
	hosts  map[PoolKey]*Host
	closed bool
}

// Get returns the host for key, starting it with Options (HostOrigin taken
// from the key) on first use. Selectors follow NamedSelector.
func (p *Pool) Get(ctx context.Context, key PoolKey) (*Host, error) {
	key.Selector = NamedSelector(key.Selector)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, fmt.Errorf("page runtime pool is closed")
	}
	if host, ok := p.hosts[key]; ok {
		return host, nil
	}
	opts := p.Options
	opts.HostOrigin = key.HostOrigin
	host, err := Start(ctx, opts, key.Selector)
	if err != nil {
		return nil, fmt.Errorf("page runtime %q: %w", key.Selector, err)
	}
	if p.hosts == nil {
		p.hosts = map[PoolKey]*Host{}
	}
	p.hosts[key] = host
	return host, nil
}

func (p *Pool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	var err error
	for _, host := range p.hosts {
		err = errors.Join(err, host.Close())
	}
	p.hosts, p.closed = nil, true
	return err
}
