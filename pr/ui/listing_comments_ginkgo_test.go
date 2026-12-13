package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"time"

	"github.com/flanksource/clicky/route"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/projects"
	"github.com/flanksource/gavel/tenant"
)

var _ = Describe("comments listing", func() {
	const scope = "gavel://project/demo"
	var (
		orgA, orgB     = uuid.New(), uuid.New()
		reader, author = uuid.New(), uuid.New()
		listings       *Listings
		servers        map[uuid.UUID]*Server
		api            *httptest.Server
	)
	BeforeEach(func(ctx SpecContext) {
		useProjectsFile(filepath.Join(GinkgoT().TempDir(), "projects.json"))
		Expect(seedProjects([]projects.Project{{Name: "demo", Dir: GinkgoT().TempDir()}})).To(Succeed())
		db := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_comment_listing"})
		Expect(database.Migrate(ctx, db.DSN())).To(Succeed())
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		listings = &Listings{}
		listings.Comments, err = openCommentListing(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func(ctx SpecContext) { Expect(listings.Comments.Close(ctx)).To(Succeed()) })
		Expect(listcache.Register(&listings.registry, listings.Comments)).To(Succeed())
		servers = map[uuid.UUID]*Server{}
		for _, org := range []uuid.UUID{orgA, orgB} {
			servers[org] = &Server{}
			servers[org].SetOrg(org, db.Gorm())
		}
		router := route.NewRouter(nil)
		listings.registry.RegisterRoutes(router, cacheDataPrefix)
		api = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := uuid.MustParse(r.Header.Get("X-User"))
			scope := tenant.Scope{OrgID: uuid.MustParse(r.Header.Get("X-Org")), UserID: &user}
			router.ServeHTTP(w, r.WithContext(tenant.WithScope(r.Context(), scope)))
		}))
		DeferCleanup(api.Close)
	})

	// as is a comments service acting for user in org, as its requests do.
	as := func(ctx context.Context, org, user uuid.UUID) (context.Context, *comments.Service) {
		GinkgoHelper()
		ctx = withEntityServer(tenant.WithScope(ctx, tenant.Scope{OrgID: org, UserID: &user}), servers[org])
		svc, err := OpenComments(ctx)
		Expect(err).NotTo(HaveOccurred())
		return ctx, svc
	}
	create := func(ctx context.Context, org uuid.UUID, file string) comments.Comment {
		GinkgoHelper()
		ctx, svc := as(ctx, org, author)
		c, err := svc.Create(ctx, comments.CreateRequest{Target: comments.Target{URI: scope + "/files/" + file, ScopeURI: scope, Kind: "file"}, Body: "Check " + file, WorkflowID: "human-review", RequestID: org.String() + file})
		Expect(err).NotTo(HaveOccurred())
		return c
	}
	// list is the listing as user of org reads it: each row's version and unread state by id.
	list := func(ctx context.Context, org, user uuid.UUID) map[string][2]any {
		GinkgoHelper()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, api.URL+cacheDataPrefix+"/comments", nil)
		Expect(err).NotTo(HaveOccurred())
		req.Header.Set("X-Org", org.String())
		req.Header.Set("X-User", user.String())
		res, err := api.Client().Do(req)
		Expect(err).NotTo(HaveOccurred())
		defer res.Body.Close()
		Expect(res.StatusCode).To(Equal(http.StatusOK))
		var rows []CommentRow
		Expect(json.NewDecoder(res.Body).Decode(&rows)).To(Succeed())
		out := map[string][2]any{}
		for _, row := range rows {
			out[row.ID] = [2]any{row.Version, row.Unread}
		}
		return out
	}
	attach := func(ctx context.Context) {
		for _, s := range servers {
			s.SetListings(ctx, listings)
		}
	}

	It("warms each organization's threads when its dashboard attaches and serves them only to that organization", func(ctx SpecContext) {
		a, b := create(ctx, orgA, "a.go"), create(ctx, orgB, "b.go")
		Expect(listings.Comments.Put(ctx, CommentRow{Org: orgA, Comment: comments.Comment{ID: uuid.NewString()}})).To(Succeed())
		attach(ctx)
		for _, org := range []uuid.UUID{orgA, orgB} {
			Eventually(func() int { return listings.Comments.Stats(org.String()).Warm.Reached.Count }).WithTimeout(5 * time.Second).Should(Equal(1))
		}
		hits := listings.Comments.Stats(orgA.String()).Hits.QueryL0
		Eventually(func(g Gomega) {
			g.Expect(list(ctx, orgA, reader)).To(Equal(map[string][2]any{a.ID: {a.Version, true}}))
			g.Expect(list(ctx, orgB, reader)).To(Equal(map[string][2]any{b.ID: {b.Version, true}}))
		}).WithContext(ctx).WithTimeout(10 * time.Second).Should(Succeed())
		Expect(listings.Comments.Stats(orgA.String()).Hits.QueryL0).To(BeNumerically(">", hits))
	})

	It("refreshes the threads an organization's comment events name", func(ctx SpecContext) {
		replied, removed := create(ctx, orgA, "a.go"), create(ctx, orgA, "gone.go")
		attach(ctx)
		Eventually(func() int { return len(list(ctx, orgA, reader)) }).WithContext(ctx).WithTimeout(10 * time.Second).Should(Equal(2))
		actx, svc := as(ctx, orgA, author)
		_, err := svc.Act(actx, comments.ActionRequest{ID: replied.ID, ExpectedVersion: replied.Version, Action: "reply", Body: "Done"})
		Expect(err).NotTo(HaveOccurred())
		_, err = svc.Act(actx, comments.ActionRequest{ID: removed.ID, ExpectedVersion: removed.Version, Action: "delete"})
		Expect(err).NotTo(HaveOccurred())
		added := create(ctx, orgA, "new.go")
		Eventually(func() map[string][2]any { return list(ctx, orgA, reader) }).WithContext(ctx).WithTimeout(10 * time.Second).Should(Equal(map[string][2]any{
			replied.ID: {replied.Version + 1, true},
			added.ID:   {added.Version, true},
		}))
		Expect(listings.Comments.Stats(orgA.String()).Warm.Reached.Count).To(Equal(2))
	})

	It("shows each caller only their own read state", func(ctx SpecContext) {
		c := create(ctx, orgA, "a.go")
		rctx, svc := as(ctx, orgA, reader)
		_, err := svc.MarkRead(rctx, c.ID, c.Version)
		Expect(err).NotTo(HaveOccurred())
		attach(ctx)
		Eventually(func() map[string][2]any { return list(ctx, orgA, reader) }).WithContext(ctx).WithTimeout(10 * time.Second).Should(Equal(map[string][2]any{c.ID: {c.Version, false}}))
		Expect(list(ctx, orgA, author)).To(Equal(map[string][2]any{c.ID: {c.Version, true}}))
	})
})
