package ui

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/github/resource"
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
		Expect(resource.Put(ctx, resource.Request{Name: "example", Scope: tenant.LocalOrgID.String() + ":identity:", ID: "private", TTL: time.Minute}, "private data")).To(Succeed())
		resp := doRequest(newRequest(http.MethodGet, base+"/api/v1/devtools/cache", nil, nil))
		Expect(resp.StatusCode).To(Equal(http.StatusOK))
		var rows []struct {
			Resource string
			Scopes   []struct{ Tiers []struct{ Tier string } }
		}
		Expect(json.NewDecoder(resp.Body).Decode(&rows)).To(Succeed())
		Expect(rows).To(ConsistOf(
			HaveField("Resource", "prs"), HaveField("Resource", "pr-details"), HaveField("Resource", "projects"),
			HaveField("Resource", "todos"), HaveField("Resource", "comments"), HaveField("Resource", "github-example-1m0s"),
		))
		for _, row := range rows {
			Expect(row.Scopes).To(HaveLen(1), row.Resource)
			Expect(row.Scopes[0].Tiers).To(HaveLen(3), row.Resource)
		}
		statsURL := base + "/v1/github-example-1m0s"
		stats := doRequest(newRequest(http.MethodGet, statsURL, nil, nil))
		Expect(stats.StatusCode).To(Equal(http.StatusOK))
		body, err := io.ReadAll(stats.Body)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(body)).To(ContainSubstring(tenant.LocalOrgID.String()))
		Expect(string(body)).NotTo(Or(ContainSubstring("private"), ContainSubstring("identity")))
		Expect(stats.Header.Get("X-Change-Cursor")).To(BeEmpty())
		Expect(doRequest(newRequest(http.MethodGet, statsURL+"/private", nil, nil)).StatusCode).To(Equal(http.StatusNotFound))
		events := openDashboardEvents(base)
		Expect(events.subscribe("changes", "/api/v1/devtools/events/prs").StatusCode).To(Equal(http.StatusNoContent))
		Expect(listings.PRs.Put(ctx, PRRow{Org: tenant.LocalOrgID, PRListItem: github.PRListItem{Repo: "acme/example", Number: 42}})).To(Succeed())
		Expect(events.nextDataFrame().Event).To(Equal("changes/added"))
		Expect(events.subscribe("console", "/api/v1/devtools/stream").StatusCode).To(Equal(http.StatusNoContent))
		resp = doRequest(newRequest(http.MethodGet, base+"/v1/prs", http.Header{"X-Debug-Level": {"debug"}}, nil))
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
	It("documents versioned list, lookup, and stream paths", func() {
		document := projectsOpenAPI()
		addDashboardCacheOpenAPI(document)
		paths := document["paths"]
		for _, path := range []string{"/v1/{resource}", "/v1/{resource}/{id}", "/v1/{resource}/changes"} {
			Expect(paths).To(HaveKeyWithValue(path, HaveKey("get")))
		}
	})

	It("subscribes to versioned listing changes through the hub", func(ctx SpecContext) {
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		listings, err := OpenListings(ctx, store)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listings.Close)
		base := newDashboardTestServer(&Server{listings: listings}).URL
		events := openDashboardEvents(base)
		Expect(events.subscribe("listing", "/v1/prs/changes").StatusCode).To(Equal(http.StatusNoContent))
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
		resp := doRequest(newRequest(http.MethodGet, base+"/v1/pr-details/"+url.PathEscape(key), http.Header{"X-Debug-Level": {"debug"}}, nil))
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
