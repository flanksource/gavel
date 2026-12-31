package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/gavel/github"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Displayed GitHub rate limits", func() {
	now := time.Now()
	reset := now.Add(10 * time.Minute).Unix()
	graphql := github.RateLimit{Class: "graphql", Limit: 5000, Remaining: 4900, Used: 100, Reset: reset}
	runs := github.RateLimit{Class: "actions/runs/*", Resource: "core", Limit: 5000, Used: 5000, Reset: reset, BlockedUntil: reset}

	It("keeps foreground refusals typed through source backoff", func(ctx SpecContext) {
		block := &limit.ErrBlocked{Until: time.Now().Add(time.Minute)}
		read := func(context.Context) error { return block }
		Expect(prSourceMiddleware()[0](ctx, collection.SourceCall{Reason: collection.LoadRefresh}, read)).To(BeIdenticalTo(block))
	})

	It("keeps blocked connection groups visible after another hosted search succeeds", func() {
		s := &Server{hosted: true}
		s.NoteRateLimits(github.RepoGroup{Name: "first"}.Options(), &runs)
		s.NoteRateLimits(github.RepoGroup{Name: "second"}.Options(), &graphql)
		Expect(s.tightestRateLimitLocked()).To(Equal(&runs))
	})

	It("keeps each hosted detail refresh under its search account", func() {
		s := &Server{hosted: true}
		first := github.RepoGroup{Name: "first", Token: func() (string, error) { return "one", nil }}.Options()
		second := github.RepoGroup{Name: "second", Token: func() (string, error) { return "two", nil }}.Options()
		s.NoteRateLimits(first, &runs)
		s.NoteRateLimits(second, &graphql)
		Expect(s.tightestRateLimitLocked()).To(Equal(&runs))
		s.NoteRateLimits(first, &graphql)
		Expect(s.tightestRateLimitLocked()).To(Equal(&graphql))
	})

	It("passes an absolute batch refusal to each scheduled row", func(ctx SpecContext) {
		until := time.Unix(reset, 0)
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", until.UTC().Format(http.TimeFormat))
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		ds := NewDetailSyncer(&Server{}, nil, github.Options{Token: "example"})
		items := []github.PRListItem{{Repo: "acme/widgets", Number: 1}, {Repo: "acme/widgets", Number: 2}}
		deadlines := make([]time.Time, len(items))
		kept, err := ds.readActivities(limit.WithPriority(ctx, limit.Scheduled), items, func(i int, _ github.Options, activity *github.PRActivity) bool {
			deadlines[i] = github.RetryAt(activity.Error)
			return true
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(kept).To(Equal([]bool{true, true}))
		for _, deadline := range deadlines {
			Expect(deadline).To(BeTemporally("==", until))
		}
	})

	It("shows the blocked budget over a healthy one, and degrades the status", func() {
		s := &Server{auth: github.AuthProbeResult{State: github.AuthStateOK, RateLimit: &github.RateLimit{Limit: 5000, Remaining: 4969, Resource: "core"}},
			rateLimits: map[string][]github.RateLimit{"local": {graphql, runs}}}
		Expect(s.snapshotLocked().RateLimit).To(Equal(&runs))
		status := s.statusFromGitHub()
		Expect(status.Severity).To(Equal(SeverityDegraded))
		Expect(status.Message).To(ContainSubstring("actions/runs/*"))
		Expect(status.Message).To(ContainSubstring(time.Unix(reset, 0).Format(time.RFC3339)))
		Expect(status.Detail).To(HaveKeyWithValue("rateLimit", &runs))
	})

	It("forgets a budget once its window ends", func() {
		past := runs
		past.Reset, past.BlockedUntil = now.Add(-time.Minute).Unix(), now.Add(-time.Minute).Unix()
		s := &Server{rateLimits: map[string][]github.RateLimit{"local": {graphql, past}}}
		Expect(s.tightestRateLimitLocked()).To(Equal(&graphql))
		s.rateLimits = map[string][]github.RateLimit{"local": {past}}
		Expect(s.tightestRateLimitLocked()).To(BeNil())
	})

	It("keeps what a response reported when nothing is known of the account", func() {
		s := &Server{hosted: true}
		s.NoteRateLimits(github.Options{}, &graphql)
		Expect(s.tightestRateLimitLocked()).To(Equal(&graphql))
		s.NoteRateLimits(github.Options{}, nil)
		Expect(s.tightestRateLimitLocked()).To(Equal(&graphql))
	})

	It("waits for GitHub's retry time before refreshing a refused row", func() {
		item := github.PRListItem{Repo: "acme/widgets", State: "OPEN", UpdatedAt: now}
		viewed := collection.RefreshContext{Now: now, LastAccessedAt: now}
		Expect(PRRow{PRListItem: item}.RefreshAfter(viewed)).To(Equal(prDetailViewRefresh))
		Expect(PRRow{PRListItem: item, RetryAt: now.Add(time.Hour)}.RefreshAfter(viewed)).To(Equal(time.Hour))
		Expect(PRRow{PRListItem: item, RetryAt: now.Add(-time.Hour)}.RefreshAfter(viewed)).To(Equal(prDetailViewRefresh))
		Expect(PRDetailRow{PRListItem: item, Opened: true, RetryAt: now.Add(time.Hour)}.RefreshAfter(viewed)).To(Equal(time.Hour))
		viewed.LastRefreshedAt = now.Add(-30 * time.Minute)
		row := PRRow{PRListItem: item, RefreshError: "blocked", RetryAt: now.Add(time.Hour)}
		Expect(applyPRDiscovery(row.Org, row, item).RetryAt).To(Equal(row.RetryAt))
		Expect(row.RefreshAfter(viewed)).To(Equal(90 * time.Minute))
		Expect(PRDetailRow{PRListItem: item, Opened: true, RetryAt: row.RetryAt}.RefreshAfter(viewed)).To(Equal(90 * time.Minute))
	})
})
