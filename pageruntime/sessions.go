package pageruntime

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/flanksource/gavel/editor/preview"
)

// Sessions are an editor's runtime hosts: the pinned runtime's host, else one
// host per installed runtime a preview selects ("" is the newest installed
// runtime, else the stock runtime), each on its own origin so its browser
// worker keeps a single package profile. Installed runtimes are listed afresh
// on every selection, and a host whose build was reinstalled is replaced.
type Sessions struct {
	Options Options
	// Pinned is the runtime every preview uses (`gavel edit --facet-runtime`).
	Pinned string
	// Default is the pinned runtime's host.
	Default *Host

	mu    sync.Mutex
	hosts map[string]*Host
}

// StartSessions starts the pinned runtime's host, else the default selection's.
func StartSessions(ctx context.Context, opts Options, pinned string) (*Sessions, error) {
	sessions := &Sessions{Options: opts, Pinned: pinned, hosts: map[string]*Host{}}
	if pinned == "" {
		if _, err := sessions.Select(ctx, ""); err != nil {
			return nil, err
		}
		return sessions, nil
	}
	host, err := Start(ctx, opts, pinned)
	if err != nil {
		return nil, err
	}
	sessions.Default, sessions.hosts[pinned] = host, host
	return sessions, nil
}

// Installed lists the installed named runtimes, newest first.
func (s *Sessions) Installed() ([]preview.InstalledRuntime, error) {
	installed, err := preview.ListNamedRuntimes(s.Options.Directory)
	if err != nil {
		return nil, fmt.Errorf("list installed Facet runtimes: %w", err)
	}
	return installed, nil
}

// Select returns the host for an installed runtime's current build, starting
// it on first use or after a reinstall; a pinned session returns Default.
func (s *Sessions) Select(ctx context.Context, selector string) (*Host, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hosts == nil {
		return nil, fmt.Errorf("browser runtime is closed")
	}
	if s.Pinned != "" {
		return s.Default, nil
	}
	installed, err := s.Installed()
	if err != nil {
		return nil, err
	}
	build, err := currentBuild(installed, selector)
	if err != nil {
		return nil, err
	}
	current, ok := s.hosts[build.Selector]
	if ok && (current.Cache.Pinned == nil || current.Cache.Pinned.ID == build.ID) {
		return current, nil
	}
	host, err := Start(ctx, s.Options, build.Selector)
	if err != nil {
		return nil, err
	}
	s.hosts[build.Selector] = host
	if ok {
		if err := current.Close(); err != nil {
			return nil, fmt.Errorf("close the replaced %s runtime host: %w", build.Selector, err)
		}
	}
	return host, nil
}

// currentBuild is selector's installed build; "" is the newest installed
// build, or the stock runtime (a zero build) when none is installed.
func currentBuild(installed []preview.InstalledRuntime, selector string) (preview.InstalledRuntime, error) {
	if selector == "" {
		if len(installed) == 0 {
			return preview.InstalledRuntime{}, nil
		}
		return installed[0], nil
	}
	for _, build := range installed {
		if build.Selector == selector {
			return build, nil
		}
	}
	return preview.InstalledRuntime{}, fmt.Errorf("facet runtime %q is not installed", selector)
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
