package ui

import (
	"slices"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
)

// noteRateLimits records the budgets of the account opts acts as. seen is the
// budget of the response just read, for a caller whose opts name no account: a
// hosted poller searches with several.
func (s *Server) noteRateLimits(opts github.Options, seen *github.RateLimit) {
	var limits []github.RateLimit
	if !s.hosted || opts.InstallationID() > 0 {
		var err error
		if limits, err = github.RateLimits(opts); err != nil {
			logger.Debugf("read GitHub rate limits: %v", err)
		}
	}
	if len(limits) == 0 && seen != nil {
		limits = []github.RateLimit{*seen}
	}
	if len(limits) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rateLimits == nil {
		s.rateLimits = map[int64][]github.RateLimit{}
	}
	s.rateLimits[opts.InstallationID()] = limits
}

// tightestRateLimitLocked is the budget closest to stopping requests, or the
// one that already has. The caller holds s.mu.
func (s *Server) tightestRateLimitLocked() *github.RateLimit {
	now := time.Now().Unix()
	var current []github.RateLimit
	for _, limits := range s.rateLimits {
		for _, rl := range limits {
			if rl.BlockedUntil <= now {
				rl.BlockedUntil = 0
			}
			if rl.BlockedUntil > 0 || rl.Reset > now {
				current = append(current, rl)
			}
		}
	}
	if len(current) == 0 {
		return nil
	}
	tightest := slices.MinFunc(current, github.CompareRateLimits)
	return &tightest
}
