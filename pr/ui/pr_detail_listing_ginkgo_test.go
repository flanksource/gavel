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
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR detail refresh policy", func() {
	It("promotes an existing open PR and its project only when its head changes", func(ctx SpecContext) {
		GinkgoT().Setenv("GAVEL_DB", "off")
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		listings := &Listings{}
		listings.PRs, err = openPRListing(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		listings.PRDetails, err = openPRDetails(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		listings.Projects, err = openProjectListing(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listings.Close)
		server := &Server{knownBots: map[string]struct{}{}}
		server.SetListings(ctx, listings)
		syncer := NewDetailSyncer(server, nil, github.Options{})
		org := server.orgID()
		item := github.PRListItem{Repo: "acme/app", Number: 8, State: "OPEN", HeadSHA: "first", UpdatedAt: time.Now()}
		key := listcache.Key(org, prKey(item))
		project := listcache.Key(org, "workspace")
		Expect(listings.Projects.Put(ctx, ProjectRow{Org: org, projectInfo: projectInfo{Name: project.ID, Repos: []string{item.Repo}}})).To(Succeed())
		other := listcache.Key(org, "other")
		Expect(listings.Projects.Put(ctx, ProjectRow{Org: org, projectInfo: projectInfo{Name: other.ID, Repos: []string{"acme/other"}}})).To(Succeed())
		publish := func() {
			Expect(server.SetResults(github.PRSearchResults{item}, false)).To(Succeed())
			Expect(syncer.syncAll(ctx)).To(Succeed())
		}
		publish()
		item.UpdatedAt = item.UpdatedAt.Add(time.Minute)
		publish()
		_, hot := listings.PRDetails.PeekL0(key)
		Expect(hot).To(BeFalse())
		Expect(listings.PRDetails.Put(ctx, PRDetailRow{
			Org: org, PRListItem: item, ResidentFrom: time.Now().Add(-time.Hour),
			Complete: true, Detail: prDetail{PR: &model.PRInfo{HeadRefOID: item.HeadSHA}},
		})).To(Succeed())
		before := time.Now().Truncate(time.Millisecond)
		item.HeadSHA = "second"
		publish()
		row, hot := listings.PRDetails.PeekL0(key)
		Expect(hot).To(BeTrue())
		Expect(row.HeadSHA).To(Equal(item.HeadSHA))
		Expect(row.Refresh).To(BeTrue())
		touched, found := listings.Projects.LastRef(project)
		Expect(found).To(BeTrue())
		Expect(touched).To(BeTemporally(">=", before))
		untouched, found := listings.Projects.LastRef(other)
		Expect(found).To(BeTrue())
		Expect(untouched).To(BeTemporally("<", before))
	})

	It("loads a historical detail on collection lookup and revalidates it on manual refresh", func(ctx SpecContext) {
		GinkgoT().Setenv("GAVEL_DB", "off")
		gh := &detailGitHub{title: "Historical title", updatedAt: time.Now().Add(-2 * PRWatchWindow)}
		api := httptest.NewServer(gh)
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		listings := &Listings{}
		listings.PRDetails, err = openPRDetails(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listings.Close)
		server := &Server{detailCache: NewDetailCache(), ghOpts: github.Options{Token: "test-token"}}
		server.SetListings(ctx, listings)
		key := server.prDetailKey("acme/app", 1)
		row, err := listings.PRDetails.Get(ctx, key)
		Expect(err).NotTo(HaveOccurred())
		Expect(row.Detail.PR.Title).To(Equal("Historical title"))
		Expect(gh.prRequests()).To(Equal(1))
		gh.setTitle("Updated title")
		response := httptest.NewRecorder()
		server.handleDetail(response, httptest.NewRequest("GET", "/api/prs/detail?repo=acme%2Fapp&number=1&refresh=1", nil).WithContext(ctx))
		Expect(titles(parseDetailFrames(response.Body.String()))).To(Equal([]string{"Updated title"}))
		row, err = listings.PRDetails.Get(ctx, key)
		Expect(err).NotTo(HaveOccurred())
		Expect(row.Detail.PR.Title).To(Equal("Updated title"))
		Expect(gh.prRequests()).To(Equal(2))
		response = httptest.NewRecorder()
		server.handleDetail(struct{ http.ResponseWriter }{response}, httptest.NewRequest("GET", "/api/prs/detail?repo=acme%2Fapp&number=1", nil).WithContext(ctx))
		var detail prDetail
		Expect(json.Unmarshal(response.Body.Bytes(), &detail)).To(Succeed())
		Expect(detail.PR.Title).To(Equal("Updated title"))
		node := &PRViewNode{Repo: "acme/app", Number: 1}
		Expect(server.populatePRDetail(ctx, node)).To(Succeed())
		Expect(node.PR.Title).To(Equal("Updated title"))
		Expect(gh.prRequests()).To(Equal(2), "warm JSON and export reuse the stored detail")
	})

	It("refreshes a discovered summary through its single-record source", func(ctx SpecContext) {
		GinkgoT().Setenv("GAVEL_DB", "off")
		now := time.Now().UTC().Truncate(time.Second)
		var requests atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			requests.Add(1)
			fmt.Fprintf(w, `{"data":{"r0":{"pullRequest":{"number":1,"title":"Current title","state":"MERGED","headRefOid":"head","updatedAt":%q}}}}`, now.Format(time.RFC3339))
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		listings := &Listings{}
		listings.PRs, err = openPRListing(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listings.Close)
		opts := github.Options{Token: "test-token"}
		server := &Server{ghOpts: opts, knownBots: map[string]struct{}{}}
		server.SetListings(ctx, listings)
		server.SetDetailSyncer(NewDetailSyncer(server, nil, opts))
		item := github.PRListItem{Repo: "acme/app", Number: 1, Title: "Discovery title", State: "OPEN", UpdatedAt: now.Add(-time.Minute)}
		Expect(server.SetResults(github.PRSearchResults{item}, false)).To(Succeed())
		key := listcache.Key(server.orgID(), prKey(item))
		Expect(listings.PRs.Refresh(ctx, key)).To(Succeed())
		summary, err := listings.PRs.Get(ctx, key)
		Expect(err).NotTo(HaveOccurred())
		Expect(summary).To(And(HaveField("Title", "Current title"), HaveField("State", "MERGED")))
		Expect(requests.Load()).To(Equal(int32(1)))
	})

	It("refreshes a hosted PR through the collection scheduler without a request", func(ctx SpecContext) {
		useHostedTenancy(GinkgoT())
		GinkgoT().Setenv("GAVEL_DB", "off")
		now := time.Now().UTC().Truncate(time.Second)
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintf(w, `{"data":{"r0":{"pullRequest":{"number":1,"title":"Scheduled update","state":"MERGED","headRefOid":"head","updatedAt":%q}}}}`, now.Format(time.RFC3339))
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		listings := &Listings{}
		listings.PRs, err = openPRListing(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listings.Close)
		org := uuid.New()
		server := &Server{hosted: true, org: org}
		server.SetListings(ctx, listings)
		opts := github.Options{Token: "test-token", Cache: (&ghcache.Store{}).ForOrg(org)}
		syncer := NewDetailSyncer(server, nil, opts)
		syncer.SetSources(func(context.Context) ([]PRDetailSource, error) {
			return []PRDetailSource{{Repos: []string{"acme/app"}, Options: opts}}, nil
		})
		server.SetDetailSyncer(syncer)
		item := github.PRListItem{Repo: "acme/app", Number: 1, State: "OPEN", HeadSHA: "head", UpdatedAt: now}
		Expect(server.writePRListing(ctx, org, github.PRSearchResults{item}, false)).To(Succeed())
		key := listcache.Key(org, prKey(item))
		Expect(listings.PRs.Touch(ctx, key)).To(Succeed())
		Eventually(func() string {
			row, _ := listings.PRs.PeekL0(key)
			return row.Title
		}, 15*time.Second, 100*time.Millisecond).Should(Equal("Scheduled update"))
	})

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
		useHostedTenancy(GinkgoT())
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

	It("keeps connection PRs in the hosted listing without sending them to GitHub", func(ctx SpecContext) {
		useHostedTenancy(GinkgoT())
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		listings := &Listings{}
		listings.PRs, err = openPRListing(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listings.Close)
		org := uuid.New()
		server := &Server{hosted: true}
		server.SetOrg(org, nil)
		server.SetListings(ctx, listings)
		item := github.PRListItem{Provider: "azure", Repo: "acme/team/app", URL: "https://example.com/app/1", Number: 1, State: "open", UpdatedAt: time.Now()}
		server.publishResults(github.PRSearchResults{item})
		Expect(server.writePRListing(ctx, org, github.PRSearchResults{item}, false)).To(Succeed())
		scoped := tenant.WithScope(ctx, tenant.Scope{OrgID: org})
		page, err := listings.PRs.QueryFor(scoped, collection.Query[PRRow]{})
		Expect(err).NotTo(HaveOccurred())
		Expect(page.Items).To(HaveLen(1))
		Expect(page.Items[0].RefreshAfter(collection.RefreshContext{Now: item.UpdatedAt})).To(BeZero())
		server.publishResults(nil)
		page, err = listings.PRs.QueryFor(scoped, collection.Query[PRRow]{})
		Expect(err).NotTo(HaveOccurred())
		Expect(page.Items).To(BeEmpty())
	})

	It("fences hosted details from a former installation and resets the feed when grants change", func(ctx SpecContext) {
		useHostedTenancy(GinkgoT())
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		listings := &Listings{}
		listings.PRDetails, err = openPRDetails(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listings.Close)
		org := uuid.New()
		server := &Server{hosted: true, detailCache: NewDetailCache()}
		server.SetOrg(org, nil)
		server.SetListings(ctx, listings)
		syncer := NewDetailSyncer(server, nil, github.Options{})
		allowed := true
		const originalInstallation = int64(42)
		installation := originalInstallation
		syncer.SetSources(func(context.Context) ([]PRDetailSource, error) {
			if allowed {
				return []PRDetailSource{{Repos: []string{"acme/app"}, Options: github.Options{}.ForInstallation(detailInstallation{}, installation)}}, nil
			}
			return nil, nil
		})
		server.SetDetailSyncer(syncer)
		now := time.Now()
		Expect(listings.PRDetails.Prewarm(ctx, org.String())).To(Succeed())
		item := github.PRListItem{Repo: "acme/app", Number: 1, Title: "Privileged title", UpdatedAt: now}
		row := PRDetailRow{Org: org, PRListItem: item, ResidentFrom: now, Complete: true, InstallationID: originalInstallation,
			Detail: prDetail{PR: &model.PRInfo{Number: 1, Body: "Privileged body", UpdatedAt: now}}}
		Expect(listings.PRDetails.Put(ctx, row)).To(Succeed())
		scoped := tenant.WithScope(ctx, tenant.Scope{OrgID: org})
		q := collection.Query[PRDetailRow]{}
		page, err := listings.PRDetails.QueryFor(scoped, q)
		Expect(err).NotTo(HaveOccurred())
		Expect(page.Items).To(ConsistOf(And(HaveField("Title", "Privileged title"), HaveField("Detail", prDetail{}))))
		feed, err := listings.PRDetails.ChangesFor(scoped)
		Expect(err).NotTo(HaveOccurred())
		installation++
		revoked, err := listings.PRDetails.ChangesFor(scoped)
		Expect(err).NotTo(HaveOccurred())
		Expect(feed.SamePartitionAuthorization(revoked)).To(BeFalse())
		page, err = listings.PRDetails.QueryFor(scoped, q)
		Expect(err).NotTo(HaveOccurred())
		Expect(page.Items).To(BeEmpty())
		_, visible := server.sharedPRDetail(scoped, item.Repo, item.Number)
		Expect(visible).To(BeFalse())
		allowed = false
		response := httptest.NewRecorder()
		server.handleDetail(response, httptest.NewRequest("GET", "/api/prs/detail?repo=acme%2Fapp&number=1", nil).WithContext(scoped))
		Expect(response.Code).To(Equal(http.StatusNotFound))
		Expect(response.Body.String()).NotTo(ContainSubstring("Privileged"))
	})

	DescribeTable("keeps the first workflow refusal on both the partial detail and summary", func(ctx SpecContext, cached bool) {
		reset := time.Now().Add(time.Hour).Truncate(time.Second)
		var refuse atomic.Bool
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !refuse.Load() {
				if r.URL.Path == "/repos/acme/widgets/actions/runs/91" {
					fmt.Fprint(w, `{"id":91,"status":"in_progress"}`)
				} else {
					fmt.Fprint(w, `{"total_count":1,"jobs":[{"id":7,"run_id":91,"status":"in_progress"}]}`)
				}
				return
			}
			if cached {
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("X-RateLimit-Reset", fmt.Sprint(reset.Unix()))
			} else {
				w.Header().Set("Retry-After", reset.UTC().Format(http.TimeFormat))
			}
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		GinkgoT().Setenv("GAVEL_DB", "off")
		opts := github.Options{Repo: "acme/widgets", Context: ctx, Token: "test"}
		if cached {
			_, err := github.FetchRunJobs(opts, 91, github.RunLogOptions{})
			Expect(err).NotTo(HaveOccurred())
		}
		refuse.Store(true)
		pr := &model.PRInfo{State: "MERGED", HeadRefOID: "head", StatusCheckRollup: model.StatusChecks{
			{Status: "IN_PROGRESS", DetailsURL: "https://github.com/acme/widgets/actions/runs/91/job/7"},
		}}
		row := PRRow{PRListItem: github.PRListItem{Repo: opts.Repo, Number: 1, HeadSHA: "head", State: pr.State}}
		var saved PRDetailRow
		snapshot := &prDetailSnapshot{
			row:    PRDetailRow{PRListItem: row.PRListItem, Complete: true, Detail: prDetail{PR: pr}},
			commit: func(next PRDetailRow) (bool, error) { saved = next; return true, nil },
		}
		syncer := NewDetailSyncer(&Server{}, nil, opts)
		Expect(syncer.refreshSummary(opts, &row, snapshot, &github.PRActivity{PR: pr})).To(Succeed())
		if cached {
			Expect(row.RetryAt).To(BeTemporally("==", reset))
			Expect(saved.Detail.RunsError).To(BeEmpty())
			Expect(saved.Detail.Runs[91].Stale).To(ContainSubstring("rate limit"))
			Expect(refreshSummaryRuns(opts, &row, pr, false)).To(Succeed())
		} else {
			Expect(saved.Detail.RunsError).To(ContainSubstring("rate limit"))
		}
		Expect(saved.RetryAt).To(BeTemporally("==", reset))
		Expect(row.RetryAt).To(BeTemporally("==", reset))
	}, Entry("without a cached run", false), Entry("with a stale run", true))

	It("retries full discovery after the initial discovery fails", func() {
		server := &Server{githubCache: &ghcache.Store{}, knownBots: map[string]struct{}{}}
		var timestamps []time.Time
		poller := NewPoller(server, func(_ context.Context, since time.Time) (github.PRSearchResults, *github.RateLimit, error) {
			timestamps = append(timestamps, since)
			if len(timestamps) == 1 {
				return nil, nil, errors.New("discovery temporarily unavailable")
			}
			return nil, nil, nil
		}, time.Minute)
		poller.fetchFull(GinkgoT().Context())
		poller.fetchIncremental(GinkgoT().Context())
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
				_ = json.NewEncoder(w).Encode(map[string]any{"total_count": 1, "jobs": []map[string]any{{"id": 7, "run_id": 42, "status": status}}})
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
		Expect(server.storeActiveRuns(ctx, key, detail)).To(Succeed())
		_, hot := listings.PRDetails.PeekL0(key)
		Expect(hot).To(BeFalse())
		summary, resident := listings.PRs.PeekL0(key)
		Expect(resident).To(BeTrue(), "the catalog holds the PR before any dashboard reads")
		Expect(summary.ActiveRuns).To(Equal([]int64{42}))
		snapshot, err := syncer.hotPRDetail(ctx, key)
		Expect(err).NotTo(HaveOccurred())
		Expect(syncer.refreshSummary(opts, &summary, snapshot, activity)).To(Succeed())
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
		snapshot, err = syncer.hotPRDetail(ctx, key)
		Expect(err).NotTo(HaveOccurred())
		Expect(syncer.refreshSummary(opts, &summary, snapshot, activity)).To(Succeed())
		Expect(calls.Load()).To(Equal(int32(3)))
		Expect(summary.RefreshAfter(collection.RefreshContext{Now: now})).To(BeZero())
		reopened, hot = listings.PRDetails.PeekL0(key)
		Expect(hot).To(BeTrue())
		Expect(reopened.Detail.Runs[42].Status).To(Equal("completed"))
	})
})

type detailInstallation struct{}

func (detailInstallation) InstallationTokenSource(int64) func() (string, error) {
	return func() (string, error) { return "installation-token", nil }
}
