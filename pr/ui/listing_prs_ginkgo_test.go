package ui

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/collection"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/github"
	ghcache "github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/listcache"
)

var _ = Describe("PR listing", func() {
	var (
		orgA, orgB = uuid.New(), uuid.New()
		listings   *Listings
		srvA, srvB *Server
		changes    []collection.Change[PRRow]
		changesMu  sync.Mutex
	)
	updated := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	fix := github.PRListItem{Repo: "acme/app", Number: 1, Title: "Fix", Author: "alice", State: "OPEN", URL: "https://github.com/acme/app/pull/1", UpdatedAt: updated}
	feat := github.PRListItem{Repo: "acme/api", Number: 7, Title: "Feature", Author: "bob", State: "OPEN", IsDraft: true, URL: "https://github.com/acme/api/pull/7", UpdatedAt: updated.Add(time.Hour)}

	// newServer attaches a Server for org until the spec ends; the BeforeEach
	// context would detach it as soon as setup returns.
	newServer := func(org uuid.UUID) *Server {
		s := &Server{githubCache: &ghcache.Store{}, knownBots: map[string]struct{}{}}
		s.SetOrg(org, nil)
		ctx, cancel := context.WithCancel(context.Background())
		DeferCleanup(cancel)
		s.SetListings(ctx, listings)
		return s
	}
	rows := func(ctx SpecContext, org uuid.UUID) map[string]github.PRListItem {
		page, err := listings.PRs.Query(ctx, collection.Query[PRRow]{Scopes: []string{org.String()}})
		Expect(err).NotTo(HaveOccurred())
		out := map[string]github.PRListItem{}
		for _, row := range page.Items {
			Expect(row.Org).To(Equal(org))
			out[prKey(row.PRListItem)] = row.PRListItem
		}
		return out
	}
	changed := func() []string {
		changesMu.Lock()
		defer changesMu.Unlock()
		out := []string{}
		for _, c := range changes {
			out = append(out, string(c.Kind)+" "+c.Key.ID)
		}
		slices.Sort(out)
		changes = nil
		return out
	}

	BeforeEach(func(ctx SpecContext) {
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		listings = &Listings{}
		listings.PRs, err = openPRListing(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func(ctx SpecContext) { Expect(listings.PRs.Close(ctx)).To(Succeed()) })
		srvA, srvB = newServer(orgA), newServer(orgB)
		cancel := listings.PRs.Listen(func(c collection.Change[PRRow]) {
			changesMu.Lock()
			defer changesMu.Unlock()
			changes = append(changes, c)
		})
		DeferCleanup(cancel)
		Expect(srvA.SetResults(github.PRSearchResults{fix, feat}, false)).To(Succeed())
	})

	It("lists the server's PRs under its organization only", func(ctx SpecContext) {
		Expect(rows(ctx, orgA)).To(Equal(map[string]github.PRListItem{"acme/app#1": fix, "acme/api#7": feat}))
		Expect(rows(ctx, orgB)).To(BeEmpty())
		Expect(changed()).To(Equal([]string{string(cache.Added) + " acme/api#7", string(cache.Added) + " acme/app#1"}))
	})

	It("writes only the PRs that changed", func(ctx SpecContext) {
		changed()
		retitled := fix
		retitled.Title, retitled.UpdatedAt = "Fix the parser", updated.Add(2*time.Hour)
		Expect(srvA.SetResults(github.PRSearchResults{retitled, feat}, true)).To(Succeed())
		Expect(changed()).To(Equal([]string{string(cache.Updated) + " acme/app#1"}))
		Expect(rows(ctx, orgA)["acme/app#1"]).To(Equal(retitled))
	})

	It("deletes a PR that a full fetch no longer returns", func(ctx SpecContext) {
		changed()
		Expect(srvA.SetResults(github.PRSearchResults{feat}, false)).To(Succeed())
		Expect(changed()).To(Equal([]string{string(cache.Removed) + " acme/app#1"}))
		Expect(rows(ctx, orgA)).To(Equal(map[string]github.PRListItem{"acme/api#7": feat}))
	})

	It("refreshes a row from its organization's server, never another organization's", func(ctx SpecContext) {
		Expect(listings.PRs.Delete(ctx, listcache.Key(orgA, "acme/app#1"))).To(Succeed())
		Expect(listings.PRs.Refresh(ctx, listcache.Key(orgA, "acme/app#1"), listcache.Key(orgB, "acme/app#1"))).To(Succeed())
		Expect(rows(ctx, orgA)).To(Equal(map[string]github.PRListItem{"acme/app#1": fix, "acme/api#7": feat}))
		Expect(rows(ctx, orgB)).To(BeEmpty())
		Expect(srvB.prs).To(BeEmpty())
	})
})
