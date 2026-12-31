package ui

import (
	"slices"
	"strconv"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
)

func (s *Server) noteRateLimits(opts github.Options, seen *github.RateLimit) {
	s.NoteSearchRateLimits("", opts, seen)
}

// NoteSearchRateLimits records a group's budget even when the transport refused the search.
func (s *Server) NoteSearchRateLimits(group string, opts github.Options, seen *github.RateLimit) {
	var limits []github.RateLimit
	if !s.hosted || opts.TokenSource != nil || opts.Token != "" {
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
		s.rateLimits = map[string][]github.RateLimit{}
	}
	key := "connection:" + group
	if id := opts.InstallationID(); id > 0 {
		key = "installation:" + strconv.FormatInt(id, 10)
	}
	s.rateLimits[key] = limits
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
