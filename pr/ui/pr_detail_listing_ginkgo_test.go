package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/gavel/github"
	ghcache "github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR detail refresh policy", func() {
	It("refreshes active PRs and runs, expires viewer renewals and stops terminal and historical records", func() {
		now := time.Now()
		summary := PRRow{PRListItem: github.PRListItem{State: "OPEN", UpdatedAt: now.Add(-time.Hour)}}
		state := collection.RefreshContext{Now: now}
		Expect(summary.RefreshAfter(state)).To(Equal(30 * time.Second))

		state.LastAccessedAt = now.Add(-10 * time.Second)
		Expect(summary.RefreshAfter(state)).To(Equal(5 * time.Second))
		state.LastAccessedAt = now.Add(-30 * time.Second)
		Expect(summary.RefreshAfter(state)).To(Equal(30 * time.Second))
		summary.State = "MERGED"
		summary.ActiveRuns = []int64{1}
		Expect(summary.RefreshAfter(state)).To(Equal(30*time.Second), "pending runs survive closure outside detail L0")
		summary.ActiveRuns = nil
		Expect(summary.RefreshAfter(state)).To(BeZero())

		row := PRDetailRow{PRListItem: summary.PRListItem, Detail: prDetail{PR: &model.PRInfo{State: "MERGED"}, Runs: map[int64]*model.WorkflowRun{1: {Status: "in_progress"}}}}
		state.LastAccessedAt = now.Add(-10 * time.Second)
		Expect(row.RefreshAfter(state)).To(BeZero(), "the summary owns the recent PR even while details are visible")
		row.Opened = true
		Expect(row.RefreshAfter(state)).To(Equal(5 * time.Second))
		row.Detail.Runs[1].Status = "completed"
		Expect(row.RefreshAfter(state)).To(BeZero())
		row.Refresh = true
		Expect(row.RefreshAfter(state)).To(Equal(5 * time.Second))
		state.LastAccessedAt = now.Add(-30 * time.Second)
		Expect(row.RefreshAfter(state)).To(BeZero())
	})

	It("rejects a hosted detail request outside the organization's repositories before reading GitHub", func() {
		server := &Server{hosted: true}
		var tokenReads atomic.Int32
		syncer := NewDetailSyncer(server, nil, github.Options{})
		syncer.SetSources(func(context.Context) ([]PRDetailSource, error) {
			return []PRDetailSource{{Repos: []string{"acme/visible"}, Options: github.Options{TokenSource: func() (string, error) {
				tokenReads.Add(1)
				return "unused-token", nil
			}}}}, nil
		})
		server.SetDetailSyncer(syncer)
		response := httptest.NewRecorder()
		server.handleDetail(response, httptest.NewRequest("GET", "/api/prs/detail?repo=other%2Fprivate&number=1", nil))
		Expect(response.Code).To(Equal(http.StatusNotFound))
		Expect(tokenReads.Load()).To(BeZero())
	})

	It("retries full discovery after the initial discovery fails", func() {
		server := &Server{githubCache: &ghcache.Store{}, knownBots: map[string]struct{}{}}
		var timestamps []time.Time
		poller := NewPoller(server, func(since time.Time) (github.PRSearchResults, *github.RateLimit, error) {
			timestamps = append(timestamps, since)
			if len(timestamps) == 1 {
				return nil, nil, errors.New("discovery temporarily unavailable")
			}
			return nil, nil, nil
		}, time.Minute)
		poller.fetchFull()
		poller.fetchIncremental()
		Expect(timestamps).To(Equal([]time.Time{{}, {}}))
		Expect(poller.lastFull).NotTo(BeZero())
	})

	It("fills a hot stub with complete details and reloads comments when a closed PR changes", func(ctx SpecContext) {
		now := time.Now().UTC().Truncate(time.Second)
		var version atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			current := version.Load()
			fmt.Fprintf(w, `{"data":{"repository":{"pullRequest":{"number":1,"body":"Full body","state":"MERGED","headRefOid":"head","updatedAt":%q,"comments":{"nodes":[{"databaseId":1,"body":%q}]}}}}}`,
				now.Add(time.Duration(current)*time.Minute).Format(time.RFC3339), fmt.Sprintf("comment version %d", current))
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts := github.Options{Repo: "acme/app", Token: "test-token", Context: ctx}
		server := &Server{detailCache: NewDetailCache()}
		syncer := NewDetailSyncer(server, nil, opts)
		item := github.PRListItem{Repo: opts.Repo, Number: 1, HeadSHA: "head", State: "MERGED", UpdatedAt: now}
		row := PRDetailRow{PRListItem: item, ResidentFrom: now}
		status := &github.PRActivity{PR: &model.PRInfo{HeadRefOID: "head", State: "MERGED", UpdatedAt: now}}
		Expect(syncer.refreshRow(opts, &row, status)).To(Succeed())
		Expect(row.Complete).To(BeTrue())
		Expect(row.Detail.PR.Body).To(Equal("Full body"))
		Expect(row.Detail.PR.Comments).To(ConsistOf(HaveField("Body", "comment version 0")))

		version.Store(1)
		status.PR.UpdatedAt = now.Add(time.Minute)
		Expect(syncer.refreshRow(opts, &row, status)).To(Succeed())
		Expect(row.Detail.PR.Comments).To(ConsistOf(HaveField("Body", "comment version 1")))
		Expect(row.ResidentFrom).To(Equal(now), "updated details keep their original residency rank")
	})

	It("keeps a closed PR's workflow active while its detail is cold and stops it on the next view after it completes", func(ctx SpecContext) {
		testCtx, cancel := context.WithCancel(context.Background())
		DeferCleanup(cancel)
		var calls atomic.Int32
		var completed atomic.Bool
		now := time.Now().UTC().Truncate(time.Millisecond)
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			status := "in_progress"
			if completed.Load() {
				status = "completed"
			}
			switch r.URL.Path {
			case "/graphql":
				fmt.Fprintf(w, `{"data":{"repository":{"pullRequest":{"number":1,"title":"A refreshed detail","state":"MERGED","headRefOid":"head","updatedAt":%q,"commits":{"nodes":[{"commit":{"statusCheckRollup":{"contexts":{"nodes":[{"__typename":"CheckRun","status":"COMPLETED","conclusion":"SUCCESS","detailsUrl":"https://github.com/acme/app/actions/runs/42/job/7"}]}}}}]}}}}}`, now.Format(time.RFC3339Nano))
			case "/repos/acme/app/actions/runs/42":
				calls.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]any{"id": 42, "status": status, "head_sha": "head"})
			case "/repos/acme/app/actions/runs/42/jobs":
				_ = json.NewEncoder(w).Encode(map[string]any{"total_count": 1, "jobs": []map[string]any{{"id": 7, "status": status}}})
			default:
				http.NotFound(w, r)
			}
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		GinkgoT().Setenv("GAVEL_DB", "off")
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		listings := &Listings{}
		listings.PRs, err = openPRListing(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		listings.PRDetails, err = openPRDetails(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listings.Close)
		cache, err := ghcache.Open()
		Expect(err).NotTo(HaveOccurred())
		opts := github.Options{Repo: "acme/app", Token: "test-token", Context: ctx, Cache: cache}
		server := &Server{githubCache: cache, knownBots: map[string]struct{}{}, detailCache: NewDetailCache(), ghOpts: opts}
		server.SetListings(testCtx, listings)
		syncer := NewDetailSyncer(server, nil, opts)
		server.SetDetailSyncer(syncer)
		pr := github.PRListItem{Repo: opts.Repo, Number: 1, HeadSHA: "head", State: "MERGED", CreatedAt: now.Add(-time.Hour), UpdatedAt: now}
		fresh := pr
		fresh.Number, fresh.CreatedAt = 2, now.Add(-5*time.Minute)
		Expect(server.SetResults(github.PRSearchResults{pr, fresh}, false)).To(Succeed())
		key := listcache.Key(server.orgID(), prKey(pr))
		Expect(syncer.syncAll(ctx)).To(Succeed())
		_, freshResident := listings.PRDetails.PeekL0(listcache.Key(server.orgID(), prKey(fresh)))
		Expect(freshResident).To(BeTrue(), "the PR's GitHub creation time seeds detail residency")
		resolved := &model.PRInfo{HeadRefOID: pr.HeadSHA, State: pr.State, UpdatedAt: pr.UpdatedAt, StatusCheckRollup: model.StatusChecks{{Status: "COMPLETED", DetailsURL: "https://github.com/acme/app/actions/runs/42/job/7"}}}
		activity := &github.PRActivity{PR: resolved, Checks: &github.CheckSummary{Passed: 1}}
		detail := prDetail{PR: resolved, Runs: map[int64]*model.WorkflowRun{42: {Status: "in_progress"}}}
		Expect(listings.PRDetails.Put(ctx, PRDetailRow{Org: server.orgID(), PRListItem: pr,
			ResidentFrom: pr.CreatedAt, Detail: detail, Complete: true})).To(Succeed())
		server.storeSharedPRDetail(ctx, pr.Repo, pr.Number, detail)
		_, hot := listings.PRDetails.PeekL0(key)
		Expect(hot).To(BeFalse())
		summary, resident := listings.PRs.PeekL0(key)
		Expect(resident).To(BeTrue(), "the catalog holds the PR before any dashboard reads")
		Expect(summary.ActiveRuns).To(Equal([]int64{42}))
		Expect(syncer.refreshSummary(opts, &summary, activity)).To(Succeed())
		Expect(calls.Load()).To(Equal(int32(1)))
		Expect(summary.RefreshAfter(collection.RefreshContext{Now: now})).To(Equal(prDetailIdleRefresh))
		_, hot = listings.PRDetails.PeekL0(key)
		Expect(hot).To(BeFalse(), "cold background refresh did not revive detail L0")
		_, available := server.sharedPRDetail(ctx, pr.Repo, pr.Number)
		Expect(available).To(BeTrue(), "the stale detail is still available as an initial frame")
		response := httptest.NewRecorder()
		server.handleDetail(response, httptest.NewRequest("GET", "/api/prs/detail?repo=acme%2Fapp&number=1", nil).WithContext(ctx))
		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Body.String()).To(ContainSubstring("A refreshed detail"))
		reopened, hot := listings.PRDetails.PeekL0(key)
		Expect(hot).To(BeTrue(), "the detail GET registers a view without a separate heartbeat")
		Expect(reopened.Refresh).To(BeFalse(), "the cold detail was revalidated on reopen")
		_, err = listings.PRDetails.Update(ctx, key, func(row *PRDetailRow) error {
			row.Detail.Comments = []model.PRComment{}
			return nil
		})
		Expect(err).NotTo(HaveOccurred())
		completed.Store(true)
		Expect(syncer.refreshSummary(opts, &summary, activity)).To(Succeed())
		Expect(calls.Load()).To(Equal(int32(3)))
		Expect(summary.RefreshAfter(collection.RefreshContext{Now: now})).To(BeZero())
		reopened, hot = listings.PRDetails.PeekL0(key)
		Expect(hot).To(BeTrue())
		Expect(reopened.Detail.Runs[42].Status).To(Equal("completed"))
	})
})
