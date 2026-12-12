package listcache

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/flanksource/clicky/cache/registry"
	"github.com/flanksource/clicky/route"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/tenant"
)

// recent is a row ranked and ordered by its update time.
type recent struct {
	Org       uuid.UUID `json:"org"`
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updatedAt" index:"updatedAt,sort" cache:"ref"`
}

var _ = Describe("Listing window", func() {
	const window = 7 * 24 * time.Hour

	It("answers a request bounded inside the window from L0, and a wider one from its system", func(ctx SpecContext) {
		now := time.Now()
		rows := []recent{
			{Org: orgA, ID: "today", Status: "open", UpdatedAt: now.Add(-time.Hour)},
			{Org: orgA, ID: "last-week", Status: "open", UpdatedAt: now.Add(-window + time.Hour)},
			{Org: orgA, ID: "last-month", Status: "open", UpdatedAt: now.Add(-30 * 24 * time.Hour)},
		}
		var reads atomic.Int32
		store, err := OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		listing, err := Open(ctx, store, Spec[recent]{
			Name: "windowed",
			ID:   func(i recent) string { return i.ID },
			Org:  func(i recent) uuid.UUID { return i.Org },
			Window: &Window[recent]{
				Updated: func(i recent) time.Time { return i.UpdatedAt },
				Since:   window,
				Changed: func(_ context.Context, _ uuid.UUID, since time.Time) ([]recent, error) {
					reads.Add(1)
					var changed []recent
					for _, row := range rows {
						if !row.UpdatedAt.Before(since) {
							changed = append(changed, row)
						}
					}
					return changed, nil
				},
			},
		})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func(ctx SpecContext) { Expect(listing.Close(ctx)).To(Succeed()) })
		Expect(listing.WarmOrg(ctx, orgA)).To(Succeed())
		Eventually(func() bool { return listing.Stats(orgA.String()).Warm.Warming }).Should(BeFalse())
		reg := &registry.Registry{}
		Expect(Register(reg, listing)).To(Succeed())
		router := route.NewRouter(nil)
		reg.RegisterRoutes(router, "/api/cache-data")
		list := func(since time.Time) []string {
			query := url.Values{"select": {"id"}, "order": {"updatedAt.desc"}}
			if !since.IsZero() {
				query.Set("updatedAt", "gte."+since.UTC().Format(time.RFC3339))
			}
			res := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/cache-data/windowed?"+query.Encode(), nil)
			router.ServeHTTP(res, req.WithContext(tenant.WithScope(ctx, tenant.Scope{OrgID: orgA})))
			Expect(res.Code).To(Equal(http.StatusOK), res.Body.String())
			var listed []recent
			Expect(json.Unmarshal(res.Body.Bytes(), &listed)).To(Succeed())
			ids := []string{}
			for _, row := range listed {
				ids = append(ids, row.ID)
			}
			return ids
		}
		warmed := reads.Load()

		Expect(list(now.Add(-window + 30*time.Minute))).To(Equal([]string{"today", "last-week"}))
		Expect(reads.Load()).To(Equal(warmed), "a bound inside the window is answered from L0")

		Expect(list(now.Add(-60 * 24 * time.Hour))).To(Equal([]string{"today", "last-week", "last-month"}))
		Expect(reads.Load()).To(Equal(warmed+1), "a bound before the window reads the system")

		Expect(list(time.Time{})).To(Equal([]string{"today", "last-week", "last-month"}))
		Expect(reads.Load()).To(Equal(warmed+2), "no bound reads the system")

		held, err := listing.Held(ctx, orgA, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(held).To(ConsistOf(HaveField("ID", "today"), HaveField("ID", "last-week")))
		Expect(reads.Load()).To(Equal(warmed+2), "the held rows are L0's")
	})

	It("refuses a window without its update time, span or change reader", func(ctx SpecContext) {
		store, err := OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		_, err = Open(ctx, store, Spec[recent]{
			Name:   "windowed",
			ID:     func(i recent) string { return i.ID },
			Org:    func(i recent) uuid.UUID { return i.Org },
			Window: &Window[recent]{Since: window},
		})
		Expect(err).To(MatchError(ContainSubstring("a window needs Updated, a positive Since and Changed")))
	})
})
