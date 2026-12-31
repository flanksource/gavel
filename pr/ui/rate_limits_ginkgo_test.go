package ui

import (
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/gavel/github"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Displayed GitHub rate limits", func() {
	now := time.Now()
	reset := now.Add(10 * time.Minute).Unix()
	graphql := github.RateLimit{Class: "graphql", Limit: 5000, Remaining: 4900, Used: 100, Reset: reset}
	runs := github.RateLimit{Class: "actions/runs/*", Resource: "core", Limit: 5000, Used: 5000, Reset: reset, BlockedUntil: reset}

	It("shows the blocked budget over a healthy one, and degrades the status", func() {
		s := &Server{auth: github.AuthProbeResult{State: github.AuthStateOK, RateLimit: &github.RateLimit{Limit: 5000, Remaining: 4969, Resource: "core"}},
			rateLimits: map[int64][]github.RateLimit{0: {graphql, runs}}}
		Expect(s.snapshotLocked().RateLimit).To(Equal(&runs))
		status := s.statusFromGitHub()
		Expect(status.Severity).To(Equal(SeverityDegraded))
		Expect(status.Message).To(ContainSubstring("actions/runs/*"))
		Expect(status.Detail).To(HaveKeyWithValue("rateLimit", &runs))
	})

	It("forgets a budget once its window ends", func() {
		past := runs
		past.Reset, past.BlockedUntil = now.Add(-time.Minute).Unix(), now.Add(-time.Minute).Unix()
		s := &Server{rateLimits: map[int64][]github.RateLimit{0: {graphql, past}}}
		Expect(s.tightestRateLimitLocked()).To(Equal(&graphql))
		s.rateLimits = map[int64][]github.RateLimit{0: {past}}
		Expect(s.tightestRateLimitLocked()).To(BeNil())
	})

	It("keeps what a response reported when nothing is known of the account", func() {
		s := &Server{hosted: true}
		s.noteRateLimits(github.Options{}, &graphql)
		Expect(s.tightestRateLimitLocked()).To(Equal(&graphql))
		s.noteRateLimits(github.Options{}, nil)
		Expect(s.tightestRateLimitLocked()).To(Equal(&graphql))
	})

	It("waits for GitHub's retry time before refreshing a refused row", func() {
		item := github.PRListItem{State: "OPEN", UpdatedAt: now}
		viewed := collection.RefreshContext{Now: now, LastAccessedAt: now}
		Expect(PRRow{PRListItem: item}.RefreshAfter(viewed)).To(Equal(prDetailViewRefresh))
		Expect(PRRow{PRListItem: item, RetryAt: now.Add(time.Hour)}.RefreshAfter(viewed)).To(Equal(time.Hour))
		Expect(PRRow{PRListItem: item, RetryAt: now.Add(-time.Hour)}.RefreshAfter(viewed)).To(Equal(prDetailViewRefresh))
		Expect(PRDetailRow{PRListItem: item, Opened: true, RetryAt: now.Add(time.Hour)}.RefreshAfter(viewed)).To(Equal(time.Hour))
	})
})
