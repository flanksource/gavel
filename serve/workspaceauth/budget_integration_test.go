// Tests of the limits gavel-proxy is given for an organization, read from gavel's database.
package workspaceauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/internal/database"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

var _ = Describe("Giving gavel-proxy an organization's limits", Ordered, func() {
	var (
		db  *gorm.DB
		org uuid.UUID
	)

	BeforeAll(func() {
		GinkgoT().Setenv(database.EnvDSN, dbtest.ForGinkgo(dbtest.Options{Name: "gavel_proxy_limits"}).DSN())
		opened, err := database.Open(context.Background(), database.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })
		db, org = opened.Gorm(), uuid.New()
		Expect(db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, slug, name) VALUES (?, 'https://clerk.example', ?, 'acme', 'Acme')`, org, org.String()).Error).To(Succeed())
		for _, b := range []budget.Budget{
			{Resource: budget.Storage, Kind: budget.Concurrent, Amount: 20},
			{Resource: budget.CPU, Kind: budget.Concurrent, Amount: 8},
		} {
			_, err := (budget.Store{DB: db}).Set(context.Background(), org, nil, b)
			Expect(err).NotTo(HaveOccurred())
		}
	})

	// synced is the policy gavel-proxy is sent, which it answers with as the limits left.
	synced := func(cachesOnly bool) BudgetPolicy {
		var policy BudgetPolicy
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			Expect(r.URL.Path).To(Equal("/internal/budget/" + org.String()))
			Expect(json.NewDecoder(r.Body).Decode(&policy)).To(Succeed())
			Expect(json.NewEncoder(w).Encode(Snapshot{Epoch: "epoch", Version: policy.Version, Buckets: policy.Limits})).To(Succeed())
		}))
		defer proxy.Close()
		service := &Service{DB: db, ServiceToken: "service-token", ProxyURL: proxy.URL, Client: proxy.Client(), CachesOnly: cachesOnly}
		Expect(service.Sync(context.Background(), org)).To(Succeed())
		return policy
	}

	It("holds caches and SSH workspaces to the storage budget together", func() {
		Expect(synced(false).Limits).To(ConsistOf(
			Limit{Resource: "storage", Kind: "concurrent", Unit: "bytes", Amount: 20 << 30},
			Limit{Resource: "cpu", Kind: "concurrent", Unit: "millicores", Amount: 8000},
		))
	})

	It("doesn't count caches towards the storage budget when gavel-proxy serves nothing else", func() {
		Expect(synced(true).Limits).To(ConsistOf(Limit{Resource: "cpu", Kind: "concurrent", Unit: "millicores", Amount: 8000}))
	})

	It("says why gavel-proxy can't be given them", func() {
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }))
		defer proxy.Close()
		service := &Service{DB: db, ProxyURL: proxy.URL, Client: proxy.Client(), CachesOnly: true}
		Expect(service.Sync(context.Background(), org)).To(MatchError("give gavel-proxy the limits of organization " + org.String() + ": proxy balance: 503 Service Unavailable"))
	})
})
