package resource

import (
	"context"
	"strings"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("GitHub collection stores", func() {
	It("rejects snapshots beyond the original freshness deadline", func(ctx SpecContext) {
		req := Request{Name: "expiry", Scope: tenant.LocalOrgID.String() + ":principal", ID: uuid.NewString(), TTL: time.Minute}
		rows, key, err := bind[string](ctx, req)
		Expect(err).NotTo(HaveOccurred())
		row := newSnapshot(key, []byte(`"stale"`))
		row.FetchedAt = time.Now().Add(-2 * req.TTL)
		Expect(rows.Put(ctx, row)).To(MatchError(collection.ErrExpired))
	})

	It("shares Valkey data only within the same organization and credential", func(ctx SpecContext) {
		server := miniredis.RunT(GinkgoT())
		open := func(org uuid.UUID) context.Context {
			store, err := listcache.OpenStore(ctx, "redis://"+server.Addr()+"?client_cache=0")
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(store.Close)
			c := &catalog{store: store.ChangeStore}
			DeferCleanup(c.close)
			return context.WithValue(tenant.WithScope(ctx, tenant.Scope{OrgID: org}), catalogKey{}, c)
		}
		org, other := uuid.New(), uuid.New()
		req := Request{Name: "example", Scope: org.String() + ":secret-identity", ID: "private-repo", TTL: time.Minute}
		Expect(Put(open(org), req, "first")).To(Succeed())
		calls := 0
		load := func(context.Context) (string, error) { calls++; return "second", nil }
		reader := open(org)
		Expect(Read(reader, req, load)).To(Equal("first"))
		req.Scope = org.String() + ":separate-identity"
		Expect(Read(reader, req, load)).To(Equal("second"))
		req.Scope = other.String() + ":secret-identity"
		Expect(Read(open(other), req, load)).To(Equal("second"))
		Expect(calls).To(Equal(2))
		keys := strings.Join(server.Keys(), " ")
		Expect(keys).NotTo(Or(ContainSubstring("identity"), ContainSubstring("private-repo")))
	})
})
