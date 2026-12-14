package resource

import (
	"context"
	"strings"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/clicky/cache/registry"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("GitHub collection stores", func() {
	It("registers one job log collection while honoring each record's TTL", func(ctx SpecContext) {
		c := &catalog{registry: &registry.Registry{}}
		DeferCleanup(c.close)
		reader := context.WithValue(ctx, catalogKey{}, c)
		req := Request{Name: "job-logs", Scope: tenant.LocalOrgID.String() + ":principal", ID: "long", TTL: 720 * time.Hour}
		Expect(Put(reader, req, "retained")).To(Succeed())
		short := req
		short.ID, short.TTL = "short", 100*time.Millisecond
		Expect(Put(reader, short, "temporary")).To(Succeed())
		Expect(c.registry.Names()).To(Equal([]string{"github-job-logs"}))
		Eventually(func() bool {
			_, found, err := Peek[string](reader, short)
			Expect(err).NotTo(HaveOccurred())
			return found
		}).Should(BeFalse())
		value, found, err := Peek[string](reader, req)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())
		Expect(value).To(Equal("retained"))
	})

	It("rejects snapshots beyond the original freshness deadline", func(ctx SpecContext) {
		req := Request{Name: "expiry", Scope: tenant.LocalOrgID.String() + ":principal", ID: uuid.NewString(), TTL: time.Minute}
		rows, key, err := bind[string](ctx, req)
		Expect(err).NotTo(HaveOccurred())
		row := req.newSnapshot(key, []byte(`"stale"`))
		row.ExpiresAt = time.Now().Add(-req.TTL)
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
