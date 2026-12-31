package ui

import (
	"context"
	"fmt"
	"time"

	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
)

type Poller struct {
	srv         *Server
	searchFn    func(ctx context.Context, since time.Time) (github.PRSearchResults, *github.RateLimit, error)
	interval    time.Duration
	fullRefresh time.Duration
	known       map[string]github.PRListItem
	lastFetch   time.Time
	lastFull    time.Time
}

func NewPoller(srv *Server, searchFn func(ctx context.Context, since time.Time) (github.PRSearchResults, *github.RateLimit, error), interval time.Duration) *Poller {
	return &Poller{
		srv:         srv,
		searchFn:    searchFn,
		interval:    interval,
		fullRefresh: 5 * time.Minute,
		known:       make(map[string]github.PRListItem),
	}
}

func prKey(item github.PRListItem) string {
	return fmt.Sprintf("%s#%d", item.Repo, item.Number)
}

// Start runs the poller in the background until ctx ends.
func (p *Poller) Start(ctx context.Context) {
	go p.Run(ctx)
}

// Run polls until ctx ends. A fetch in flight when ctx ends finishes first.
func (p *Poller) Run(ctx context.Context) {
	scheduled := limit.WithPriority(ctx, limit.Scheduled)
	p.fetchFull(scheduled)

	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-p.srv.RefreshCh():
			p.fetchFull(ctx)
		case <-ticker.C:
			if p.srv.IsPaused() {
				continue
			}
			if time.Since(p.lastFull) >= p.fullRefresh {
				p.fetchFull(scheduled)
			} else {
				p.fetchIncremental(scheduled)
			}
		}
	}
}

func (p *Poller) fetchFull(ctx context.Context) {
	logger.Debugf("pr poller: full fetch")
	started := time.Now()
	results, rl, err := p.searchFn(ctx, time.Time{})
	if !p.srv.hosted {
		p.srv.noteRateLimits(p.srv.ghOpts, rl)
	}
	if err != nil {
		logger.Warnf("pr poller: full fetch failed: %v", err)
		p.srv.SetError(err)
		return
	}

	p.known = make(map[string]github.PRListItem, len(results))
	for _, item := range results {
		p.known[prKey(item)] = item
	}
	p.lastFetch, p.lastFull = started, started
	p.publish(false)
	p.srv.notifyDetailSyncer()
}

func (p *Poller) fetchIncremental(ctx context.Context) {
	if p.lastFetch.IsZero() {
		p.fetchFull(ctx)
		return
	}
	since := p.lastFetch.Add(-30 * time.Second)
	logger.Debugf("pr poller: incremental fetch since %s", since.Format(time.RFC3339))

	started := time.Now()
	results, rl, err := p.searchFn(ctx, since)
	if !p.srv.hosted {
		p.srv.noteRateLimits(p.srv.ghOpts, rl)
	}
	if err != nil {
		logger.Warnf("pr poller: incremental fetch failed: %v", err)
		p.srv.SetError(err)
		return
	}

	p.srv.mu.RLock()
	for _, item := range p.srv.prs {
		if _, known := p.known[prKey(item)]; known {
			p.known[prKey(item)] = item
		}
	}
	p.srv.mu.RUnlock()
	for _, item := range results {
		p.known[prKey(item)] = item
	}
	p.lastFetch = started
	p.publish(true)
	p.srv.notifyDetailSyncer()
}

// publish hands the known PRs to the server. A PR index that could not be
// persisted is reported as the dashboard's error, so it is seen rather than
// only logged; the live list itself was already published.
func (p *Poller) publish(incremental bool) {
	if err := p.srv.SetResults(p.knownAsList(), incremental); err != nil {
		logger.Errorf("pr poller: %v", err)
		p.srv.SetError(err)
	}
}

func (p *Poller) knownAsList() github.PRSearchResults {
	result := make(github.PRSearchResults, 0, len(p.known))
	for _, item := range p.known {
		result = append(result, item)
	}
	return result
}
