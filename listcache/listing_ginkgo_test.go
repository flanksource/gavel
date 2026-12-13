package listcache

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/clicky/cache/registry"
	"github.com/flanksource/clicky/route"
	"github.com/flanksource/clicky/rpc"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/tenant"
)

type item struct {
	Org       uuid.UUID `json:"org"`
	ID        string    `json:"id"`
	Status    string    `json:"status" index:"-"`
	UpdatedAt time.Time `json:"updated_at" index:"-,sort"`
	// Unread is the caller's own state, set by the listing's View per request.
	Unread bool `json:"unread"`
	// Owner, when set, makes the row private to that user.
	Owner string `json:"owner,omitempty"`
}

const (
	// readHeader names the rows the caller has read, standing in for per-user state.
	readHeader = "X-Read"
	// userHeader names the caller, whose private partition is included.
	userHeader = "X-User"
)

func requestHeader(ctx context.Context, name string) (string, error) {
	req, ok := rpc.RequestFromContext(ctx)
	if !ok {
		return "", fmt.Errorf("no request")
	}
	return req.Header.Get(name), nil
}

var (
	bob  = uuid.NewSHA1(uuid.NameSpaceOID, []byte("bob"))
	orgA = uuid.MustParse("00000000-0000-0000-0000-00000000000a")
	orgB = uuid.MustParse("00000000-0000-0000-0000-00000000000b")
)

var _ = Describe("Complete listing", func() {
	It("reconciles resident rows even after shared storage expires", func(ctx SpecContext) {
		store, err := OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		listing, err := Open(ctx, store, Spec[item]{
			Name: "catalog", ID: func(i item) string { return i.ID }, Org: func(i item) uuid.UUID { return i.Org },
			Prewarm: collection.Prewarm{All: true}, TTL: 100 * time.Millisecond,
		})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listing.Close)
		Expect(listing.WarmOrg(ctx, orgA)).To(Succeed())
		row := item{Org: orgA, ID: "archived"}
		Expect(listing.Put(ctx, row)).To(Succeed())
		Eventually(func() int {
			page, err := listing.Stored(ctx, collection.Query[item]{Scopes: []string{orgA.String()}})
			Expect(err).NotTo(HaveOccurred())
			return page.Total
		}).Should(BeZero())
		Expect(listing.Held(ctx, orgA, nil)).To(Equal([]item{row}))
		Expect(listing.Delete(ctx, Key(orgA, row.ID))).To(Succeed())
		Expect(listing.Held(ctx, orgA, nil)).To(BeEmpty())
	})
})

var _ = Describe("Listing", func() {
	var (
		listing *Listing[item]
		source  map[collection.Key]item
		server  *httptest.Server
	)
	BeforeEach(func(ctx SpecContext) {
		store, err := OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		source = map[collection.Key]item{}
		listing, err = Open(ctx, store, Spec[item]{
			Name: "items",
			ID:   func(i item) string { return i.ID },
			Org:  func(i item) uuid.UUID { return i.Org },
			Source: func(_ context.Context, org uuid.UUID, id string) (item, error) {
				row, ok := source[Key(org, id)]
				if !ok {
					return item{}, collection.ErrNotFound
				}
				return row, nil
			},
			View: func(ctx context.Context) (func(item) item, error) {
				read, err := requestHeader(ctx, readHeader)
				if err != nil {
					return nil, err
				}
				return func(row item) item {
					row.Unread = !slices.Contains(strings.Split(read, ","), row.ID)
					return row
				}, nil
			},
			PrivateOwner: func(i item) string { return i.Owner },
		})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func(ctx SpecContext) { Expect(listing.Close(ctx)).To(Succeed()) })
		base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		for _, row := range []item{
			{Org: orgA, ID: "a1", Status: "open", UpdatedAt: base},
			{Org: orgA, ID: "a2", Status: "done", UpdatedAt: base.Add(time.Hour)},
			{Org: orgB, ID: "b1", Status: "open", UpdatedAt: base.Add(time.Minute)},
			{Org: orgA, ID: "a3", Status: "open", UpdatedAt: base.Add(-time.Hour), Owner: bob.String()},
		} {
			source[Key(row.Org, row.ID)] = row
			Expect(listing.Put(ctx, row)).To(Succeed())
		}
		reg := &registry.Registry{}
		Expect(Register(reg, listing)).To(Succeed())
		router := route.NewRouter(nil)
		reg.RegisterRoutes(router, "/api/cache-data")
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			org := uuid.MustParse(r.Header.Get("X-Org"))
			user := uuid.NewSHA1(uuid.NameSpaceOID, []byte(r.Header.Get(userHeader)))
			router.ServeHTTP(w, r.WithContext(tenant.WithScope(r.Context(), tenant.Scope{OrgID: org, UserID: &user})))
		}))
		DeferCleanup(server.Close)
	})

	getAs := func(ctx context.Context, path string, org uuid.UUID, user string) *http.Response {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+path, nil)
		Expect(err).NotTo(HaveOccurred())
		req.Header.Set("X-Org", org.String())
		req.Header.Set(readHeader, "a2")
		req.Header.Set(userHeader, user)
		res, err := server.Client().Do(req)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(res.Body.Close)
		return res
	}
	get := func(ctx context.Context, path string, org uuid.UUID) *http.Response {
		return getAs(ctx, path, org, "alice")
	}
	ids := func(res *http.Response) []string {
		var rows []item
		Expect(json.NewDecoder(res.Body).Decode(&rows)).To(Succeed())
		out := []string{}
		for _, row := range rows {
			out = append(out, row.ID)
		}
		return out
	}

	DescribeTable("lists only the request organization's rows, newest first",
		func(ctx SpecContext, org uuid.UUID, query string, want []string) {
			res := get(ctx, "/api/cache-data/items"+query, org)
			Expect(res.StatusCode).To(Equal(http.StatusOK))
			Expect(ids(res)).To(Equal(want))
		},
		Entry("org A, unfiltered", orgA, "", []string{"a2", "a1"}),
		Entry("org A, filtered by status", orgA, "?status=eq.open", []string{"a1"}),
		Entry("org A, filtered by the caller's view", orgA, "?unread=eq.true", []string{"a1"}),
		Entry("org B", orgB, "", []string{"b1"}),
	)

	DescribeTable("looks up a row only within the request organization",
		func(ctx SpecContext, key collection.Key, org uuid.UUID, status int) {
			changeKey := url.QueryEscape(key.Scope) + "/" + url.QueryEscape(key.ID)
			Expect(get(ctx, "/api/cache-data/items/"+url.PathEscape(changeKey), org).StatusCode).To(Equal(status))
		},
		Entry("own row", Key(orgA, "a1"), orgA, http.StatusOK),
		Entry("another organization's row", Key(orgA, "a1"), orgB, http.StatusNotFound),
	)

	It("refreshes a row from its source, and removes one the source no longer has", func(ctx SpecContext) {
		changed := source[Key(orgA, "a1")]
		changed.Status = "done"
		source[Key(orgA, "a1")] = changed
		delete(source, Key(orgA, "a2"))
		Expect(listing.Refresh(ctx, Key(orgA, "a1"), Key(orgA, "a2"))).To(Succeed())
		Expect(ids(get(ctx, "/api/cache-data/items?status=eq.done", orgA))).To(Equal([]string{"a1"}))
		Expect(ids(get(ctx, "/api/cache-data/items", orgA))).To(Equal([]string{"a1"}))
	})

	It("lists a private row only to its owner", func(ctx SpecContext) {
		Expect(ids(getAs(ctx, "/api/cache-data/items", orgA, "bob"))).To(Equal([]string{"a2", "a1", "a3"}))
	})

	It("resets the public feed when the viewer or role changes", func(ctx SpecContext) {
		resource := listing.Resource(listing.options())
		feed := func(user uuid.UUID, role string) cache.ChangeFeed {
			viewer := tenant.WithScope(ctx, tenant.Scope{OrgID: orgA, UserID: &user, Role: role})
			f, err := resource.Changes(viewer)
			Expect(err).NotTo(HaveOccurred())
			return f
		}
		original := feed(bob, "org:admin")
		Expect(original.SamePartitionAuthorization(feed(bob, "org:member"))).To(BeFalse())
	})

	DescribeTable("looks up a private row only for its owner",
		func(ctx SpecContext, user string, status int) {
			changeKey := url.QueryEscape(orgA.String()+"/user/"+bob.String()) + "/a3"
			Expect(getAs(ctx, "/api/cache-data/items/"+url.PathEscape(changeKey), orgA, user).StatusCode).To(Equal(status))
		},
		Entry("the owner", "bob", http.StatusOK),
		Entry("another member", "alice", http.StatusNotFound),
	)

	It("excludes private updates and removals from other viewers' feed partitions", func(ctx SpecContext) {
		alice := uuid.New()
		own := tenant.WithScope(ctx, tenant.Scope{OrgID: orgA, UserID: &bob})
		other := tenant.WithScope(ctx, tenant.Scope{OrgID: orgA, UserID: &alice})
		private := listing.KeyOf(source[Key(orgA, "a3")])
		access := listing.Access(collection.ResourceOptions[item]{Scopes: listing.readScopes})
		bobFeed, err := access.Changes(own)
		Expect(err).NotTo(HaveOccurred())
		aliceFeed, err := access.Changes(other)
		Expect(err).NotTo(HaveOccurred())
		bobCursor, err := bobFeed.SnapshotCursor(own)
		Expect(err).NotTo(HaveOccurred())
		aliceCursor, err := aliceFeed.SnapshotCursor(other)
		Expect(err).NotTo(HaveOccurred())
		changed := source[Key(orgA, "a3")]
		changed.Status = "done"
		Expect(listing.Put(ctx, changed)).To(Succeed())
		Expect(listing.Delete(ctx, private)).To(Succeed())
		Expect(bobFeed.Read(own, bobCursor, 10)).To(HaveLen(2))
		Expect(aliceFeed.Read(other, aliceCursor, 10)).To(BeEmpty())
	})

	It("moves a row between public and creator partitions without retaining the old lookup", func(ctx SpecContext) {
		row := source[Key(orgA, "a1")]
		row.Owner = bob.String()
		source[Key(orgA, "a1")] = row
		Expect(listing.Move(ctx, Key(orgA, "a1"), row)).To(Succeed())
		Expect(ids(get(ctx, "/api/cache-data/items", orgA))).To(Equal([]string{"a2"}))
		Expect(ids(getAs(ctx, "/api/cache-data/items", orgA, "bob"))).To(Equal([]string{"a2", "a1", "a3"}))
		Expect(get(ctx, "/api/cache-data/items/"+url.PathEscape(orgA.String()+"/a1"), orgA).StatusCode).To(Equal(http.StatusNotFound))
	})
})
