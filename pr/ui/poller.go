package ui

import (
	"context"
	"fmt"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
)

type Poller struct {
	srv              *Server
	searchFn         PRSearch
	interval         time.Duration
	fullRefresh      time.Duration
	known            map[string]github.PRListItem
	lastFetch        time.Time
	lastFull         time.Time
	rateLimitedUntil time.Time
}

type PRSearch func(ctx context.Context, since time.Time) (github.PRSearchResults, *github.RateLimit, error)

func NewPoller(srv *Server, searchFn PRSearch, interval time.Duration) *Poller {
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

// Run polls until ctx ends.
func (p *Poller) Run(ctx context.Context) {
	p.fetch(ctx, true)

	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-p.srv.RefreshCh():
			p.fetch(ctx, true)
		case <-ticker.C:
			if p.srv.IsPaused() {
				continue
			}
			p.fetch(ctx, time.Since(p.lastFull) >= p.fullRefresh)
		}
	}
}

func (p *Poller) fetch(parent context.Context, full bool) {
	started := time.Now()
	if started.Before(p.rateLimitedUntil) {
		return
	}
	ctx, cancel := context.WithTimeout(parent, min(p.interval, 30*time.Second))
	defer cancel()
	p.srv.markPollAttempt(started)
	var since time.Time
	if !full {
		since = p.lastFetch.Add(-30 * time.Second)
	}
	results, rl, err := p.searchFn(ctx, since)
	p.srv.SetRateLimit(rl)
	if rl != nil && rl.Limit > 0 && rl.Remaining == 0 {
		p.rateLimitedUntil = time.Unix(rl.Reset, 0)
	}
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		p.srv.SetError(err)
		logger.Warnf("pr poller: %v", err)
		return
	}
	if full {
		p.known = make(map[string]github.PRListItem, len(results))
		p.lastFull = started
	}
	for _, item := range results {
		p.known[prKey(item)] = item
	}
	p.lastFetch = started
	err = p.srv.SetResults(ctx, p.knownAsList(), !full)
	p.srv.notifyDetailSyncer()
	if err != nil {
		logger.Warnf("pr poller: %v", err)
	}
}

func (p *Poller) knownAsList() github.PRSearchResults {
	result := make(github.PRSearchResults, 0, len(p.known))
	for _, item := range p.known {
		result = append(result, item)
	}
	return result
}
