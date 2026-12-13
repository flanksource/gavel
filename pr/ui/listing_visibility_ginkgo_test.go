package ui

import (
	"time"

	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("TODO visibility reconciliation", func() {
	It("moves a public TODO to its creator, restores it and rejects foreign batches", func(ctx SpecContext) {
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		org, owner := uuid.New(), uuid.NewString()
		l := &Listings{}
		l.servers.Store(org, &Server{org: org})
		l.Todos, err = openTodoListing(ctx, store, l)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(l.Todos.Close)
		row := TodoRow{Org: org, UpdatedAt: time.Now(), todoSummary: todoSummary{
			ID: uuid.NewString(), CreatedBy: owner, Visibility: "public",
		}}
		sync := func() error {
			return syncListing(ctx, listingSync[TodoRow]{Listing: l.Todos, Org: org, ID: todoRowID, Rows: []TodoRow{row}})
		}
		Expect(sync()).To(Succeed())
		Expect(l.Todos.KeyOf(row).Scope).To(Equal(org.String()))
		older := row
		older.ID = uuid.NewString()
		older.UpdatedAt = time.Now().Add(-2 * todoWindow)
		Expect(l.Todos.Put(ctx, older)).To(Succeed())
		Expect(sync()).To(Succeed())
		Expect(l.Todos.Held(ctx, org, nil)).To(HaveLen(2), "a recent scan cannot infer deletion of a historical lookup")
		Expect(l.Todos.Delete(ctx, l.Todos.KeyOf(older))).To(Succeed())
		row.Visibility = "private"
		Expect(sync()).To(Succeed())
		Expect(l.Todos.KeyOf(row).Scope).To(Equal(org.String() + "/user/" + owner))
		Expect(l.Todos.Held(ctx, org, nil)).To(ConsistOf(HaveField("Visibility", "private")))
		row.Visibility = "public"
		Expect(sync()).To(Succeed())
		Expect(l.Todos.Held(ctx, org, nil)).To(ConsistOf(HaveField("Visibility", "public")))
		row.Org = tenant.LocalOrgID
		row.Visibility = "private"
		Expect(sync()).To(MatchError(ContainSubstring("outside organization")))
		Expect(l.Todos.KeyOf(row).Scope).To(Equal(tenant.LocalOrgID.String()))
	})
})
