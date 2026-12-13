package ui

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("dashboard debug console", func() {
	It("inspects the dashboard listing registry and records armed cache queries", func(ctx SpecContext) {
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		listings, err := OpenListings(ctx, store)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listings.Close)
		base := newDashboardTestServer(&Server{listings: listings}).URL
		resp := doRequest(newRequest(http.MethodGet, base+"/api/v1/devtools/cache", nil, nil))
		Expect(resp.StatusCode).To(Equal(http.StatusOK))
		var rows []struct {
			Resource string
			Scopes   []struct{ Tiers []struct{ Tier string } }
		}
		Expect(json.NewDecoder(resp.Body).Decode(&rows)).To(Succeed())
		Expect(rows).To(ConsistOf(
			HaveField("Resource", "prs"), HaveField("Resource", "pr-details"), HaveField("Resource", "projects"),
			HaveField("Resource", "todos"), HaveField("Resource", "comments"),
		))
		for _, row := range rows {
			Expect(row.Scopes).To(HaveLen(1), row.Resource)
			Expect(row.Scopes[0].Tiers).To(HaveLen(3), row.Resource)
		}
		events := openDashboardEvents(base)
		Expect(events.subscribe("changes", "/api/v1/devtools/events/prs").StatusCode).To(Equal(http.StatusNoContent))
		Expect(listings.PRs.Put(ctx, PRRow{Org: tenant.LocalOrgID, PRListItem: github.PRListItem{Repo: "acme/example", Number: 42}})).To(Succeed())
		Expect(events.nextDataFrame().Event).To(Equal("changes/added"))
		Expect(events.subscribe("console", "/api/v1/devtools/stream").StatusCode).To(Equal(http.StatusNoContent))
		resp = doRequest(newRequest(http.MethodGet, base+"/api/cache-data/prs", http.Header{"X-Debug-Level": {"debug"}}, nil))
		Expect(resp.StatusCode).To(Equal(http.StatusOK))
		Expect(events.nextDataFrame().Event).To(Equal("console/record"))
		Expect(resp.Header.Get("X-Debug-Id")).NotTo(BeEmpty())
		records := doRequest(newRequest(http.MethodGet, base+"/api/v1/devtools/records", nil, nil))
		var page struct {
			Records []struct {
				ID           string
				ServerTiming string
				Rows         int
				Source       map[string]string
			}
		}
		Expect(json.NewDecoder(records.Body).Decode(&page)).To(Succeed())
		Expect(page.Records).To(HaveLen(1))
		Expect(page.Records[0].ID).To(Equal(resp.Header.Get("X-Debug-Id")))
		Expect(page.Records[0].Source["profile"]).To(Equal("cache.prs.query"))
		Expect(page.Records[0].Rows).To(Equal(1))
		Expect(page.Records[0].ServerTiming).To(Equal(resp.Header.Get("Server-Timing")))
		Expect(serverTimingMetricNames(page.Records[0].ServerTiming)).To(ContainElements(
			"cache.index", "cache.l0", "cache.access", "changelog.cursor", "query.parse", "query.rows", "query.evaluate", "response.encode",
		))
		Expect(listings.PRs.Stats(tenant.LocalOrgID.String()).Hits.QueryL0).To(BeNumerically(">", 0))
	})
	It("reports the phases of a PR detail lookup served by L1", func(ctx SpecContext) {
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		listings, err := OpenListings(ctx, store)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listings.Close)
		base := newDashboardTestServer(&Server{listings: listings}).URL
		item := github.PRListItem{Repo: "acme/example", Number: 42}
		Expect(listings.PRDetails.Put(ctx, PRDetailRow{Org: tenant.LocalOrgID, PRListItem: item})).To(Succeed())
		key := tenant.LocalOrgID.String() + "/" + url.QueryEscape(prKey(item))
		resp := doRequest(newRequest(http.MethodGet, base+"/api/cache-data/pr-details/"+url.PathEscape(key), http.Header{"X-Debug-Level": {"debug"}}, nil))
		Expect(resp.StatusCode).To(Equal(http.StatusOK))
		Expect(listings.PRDetails.Stats(tenant.LocalOrgID.String()).Hits.L1).To(Equal(int64(1)))
		Expect(serverTimingMetricNames(resp.Header.Get("Server-Timing"))).To(ContainElements(
			"cache.l1", "cache.access", "cache.record", "cache.project", "response.encode",
		))
	})
	It("keeps captures and cache statistics off hosted dashboards", func() {
		base := hostedTestServer()
		for _, path := range []string{"records", "cache", "stream", "events", "events/prs"} {
			resp := doRequest(newRequest(http.MethodGet, base+"/api/v1/devtools/"+path, nil, nil))
			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
		}
	})
})
