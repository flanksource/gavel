package ui

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/pr/model"
	"github.com/muesli/termenv"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type recordingTerminal struct{ bytes.Buffer }

func (*recordingTerminal) Fd() uintptr { return ^uintptr(0) }

var _ = Describe("dashboard polling reliability", func() {
	It("replays progressive detail events for a viewer who joins an in-flight refresh", func() {
		flight := &detailFlight{change: make(chan struct{})}
		flight.publish("pr", "current summary")
		seen := make(chan detailEvent, 2)
		result := make(chan prDetail, 1)
		ctx := GinkgoT().Context()
		go func() {
			result <- flight.wait(ctx, func(name string, data any) { seen <- detailEvent{name: name, data: data} })
		}()
		Eventually(seen).Should(Receive(Equal(detailEvent{name: "pr", data: "current summary"})))
		flight.publish("runs", "checks")
		Eventually(seen).Should(Receive(Equal(detailEvent{name: "runs", data: "checks"})))
		flight.mu.Lock()
		flight.result = &prDetail{}
		close(flight.change)
		flight.mu.Unlock()
		Eventually(result).Should(Receive(Equal(prDetail{})))
	})

	It("serves dashboard exports without writing a terminal status query", func() {
		tty := &recordingTerminal{}
		previous := termenv.DefaultOutput()
		termenv.SetDefaultOutput(termenv.NewOutput(tty, termenv.WithTTY(true), termenv.WithUnsafe()))
		DeferCleanup(func() { termenv.SetDefaultOutput(previous) })
		GinkgoT().Setenv("TERM", "xterm-256color")
		report := &exportReport{Tab: "prs", Done: true}
		for _, format := range []string{"json", "yaml", "markdown", "html", "pretty"} {
			response := httptest.NewRecorder()
			writeExportResponse(response, nil, report, format)
			Expect(response.Code).To(Equal(http.StatusOK), format)
			Expect(response.Header().Get("Content-Type")).NotTo(BeEmpty(), format)
			Expect(response.Body.Len()).To(BeNumerically(">", 0), format)
		}
		Expect(tty.Len()).To(BeZero())
	})

	It("keeps the last good list on timeout and recovers on the next attempt", func() {
		const interval = 25 * time.Millisecond
		GinkgoT().Setenv("GAVEL_DB", "off")
		store, err := cache.Open()
		Expect(err).NotTo(HaveOccurred())
		srv := &Server{interval: interval, githubCache: store}
		repo := github.PRListItem{Repo: "acme/gavel", Number: 1, URL: "https://github.com/acme/gavel/pull/1", Title: "Last good"}
		srv.publishResults(github.PRSearchResults{repo}, false)
		search := func(ctx context.Context, _ time.Time) (github.PRSearchResults, *github.RateLimit, error) {
			<-ctx.Done()
			late := repo
			late.Title = "Late result"
			return github.PRSearchResults{late}, nil, nil
		}
		poller := NewPoller(srv, search, interval)
		poller.fetch(GinkgoT().Context(), true)
		Expect(srv.err).To(MatchError(context.DeadlineExceeded))
		Expect(srv.prs).To(Equal(github.PRSearchResults{repo}))
		Expect(srv.statusFromPRPolling(time.Now()).Severity).To(Equal(SeverityDegraded))

		repo.Title = "Refreshed"
		poller.searchFn = func(context.Context, time.Time) (github.PRSearchResults, *github.RateLimit, error) {
			return github.PRSearchResults{repo}, nil, nil
		}
		poller.fetch(GinkgoT().Context(), true)
		Expect(srv.err).NotTo(HaveOccurred())
		Expect(srv.prs).To(Equal(github.PRSearchResults{repo}))
		Expect(srv.statusFromPRPolling(time.Now()).Message).To(Equal("PR list is current"))
		Expect(srv.statusFromPRPolling(srv.fetchedAt.Add(3 * interval)).Message).To(Equal("PR list is stale"))
	})

	It("revalidates an old detail even when the PR list revision matches", func() {
		GinkgoT().Setenv("GAVEL_DB", "off")
		store, err := cache.Open()
		Expect(err).NotTo(HaveOccurred())
		updatedAt := time.Date(2026, time.December, 8, 12, 0, 0, 0, time.UTC)
		gh := &detailGitHub{title: "Current detail", updatedAt: updatedAt, runStatus: http.StatusOK}
		upstream := httptest.NewServer(gh)
		DeferCleanup(upstream.Close)
		GinkgoT().Setenv("GITHUB_API_URL", upstream.URL)
		srv := &Server{detailCache: NewDetailCache(), ghOpts: github.Options{Token: "test-token", Cache: store}}
		const repo, number = "acme/gavel", 1
		const oldTitle = "Cached detail"
		key := SyncStatusKey(repo, number)
		Expect(srv.detailCache.Put(key, srv.detailCache.Begin(), prDetail{
			PR: &model.PRInfo{Number: number, Title: oldTitle, UpdatedAt: updatedAt},
		})).To(BeTrue())
		srv.detailCache.entries[key].FetchedAt = time.Now().Add(-time.Hour)
		srv.publishResults(github.PRSearchResults{{Repo: repo, Number: number, UpdatedAt: updatedAt}}, false)
		response := httptest.NewRecorder()
		request := httptest.NewRequestWithContext(GinkgoT().Context(), http.MethodGet, "/api/prs/detail?repo=acme%2Fgavel&number=1", nil)
		srv.handleDetail(response, request)
		Expect(titles(parseDetailFrames(response.Body.String()))).To(Equal([]string{oldTitle, gh.title}))
	})

	It("propagates a canceled context to GitHub PR search", func() {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"data":{"search":{"issueCount":0,"nodes":[]}}}`))
		}))
		DeferCleanup(upstream.Close)
		GinkgoT().Setenv("GITHUB_API_URL", upstream.URL)
		ctx, cancel := context.WithCancel(GinkgoT().Context())
		cancel()
		_, _, err := github.SearchPRs(github.Options{Context: ctx, Repo: "acme/gavel", Token: "test-token"}, github.PRSearchOptions{})
		Expect(err).To(MatchError(context.Canceled))
	})
})
