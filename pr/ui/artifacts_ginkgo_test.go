// Tests GET /api/artifacts/stats against a migrated database: the store reaches handlers
// through the server's BaseContext, and the request's organization scopes it.
package ui

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/artifacts"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// testOrgHeader names the organization a test request acts for, standing in for the
// Authenticator that scopes real requests.
const testOrgHeader = "X-Test-Org"

// serveArtifactsAPI serves the dashboard with base as every request's BaseContext.
func serveArtifactsAPI(base context.Context) *httptest.Server {
	GinkgoHelper()
	handler := (&Server{}).Handler()
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if org := r.Header.Get(testOrgHeader); org != "" {
			ctx = tenant.WithScope(ctx, tenant.Scope{OrgID: uuid.MustParse(org)})
		}
		handler.ServeHTTP(w, r.WithContext(ctx))
	}))
	server.Config.BaseContext = func(net.Listener) context.Context { return base }
	server.Start()
	DeferCleanup(server.Close)
	return server
}

func artifactStats(server *httptest.Server, org uuid.UUID) (*http.Response, []byte) {
	GinkgoHelper()
	req, err := http.NewRequest(http.MethodGet, server.URL+"/api/artifacts/stats", nil)
	Expect(err).NotTo(HaveOccurred())
	return sendAs(server, org, req)
}

var _ = Describe("artifact stats API", func() {
	It("reports only the caller organization's artifacts per kind", func() {
		ctx := context.Background()
		GinkgoT().Setenv(database.EnvDSN, dbtest.ForGinkgo(databasetest.Migrated("gavel_prui_artifacts")).DSN())
		opened, err := database.Open(ctx)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })
		store, err := artifacts.Open(artifacts.Options{DB: opened.Gorm(), Blobs: blob.Local(GinkgoT().TempDir())})
		Expect(err).NotTo(HaveOccurred())
		other := uuid.New()
		Expect(opened.Gorm().Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'test', ?, 'Other')`, other, other.String()).Error).To(Succeed())
		expires := time.Now().Add(time.Hour)
		for ref, org := range map[string]uuid.UUID{"local.png": tenant.LocalOrgID, "upload.png": other} {
			_, err := store.Save(tenant.WithScope(ctx, tenant.Scope{OrgID: org}), artifact.SaveRequest{
				Kind: artifacts.KindTodoAttachment, Ref: ref, Body: strings.NewReader(ref), ExpiresAt: &expires})
			Expect(err).NotTo(HaveOccurred())
		}

		server := serveArtifactsAPI(artifact.WithStore(ctx, store))
		resp, body := artifactStats(server, other)
		Expect(resp.StatusCode).To(Equal(http.StatusOK), string(body))
		var stats []artifact.KindStats
		Expect(json.Unmarshal(body, &stats)).To(Succeed())
		Expect(stats).To(Equal([]artifact.KindStats{
			{Kind: artifacts.KindTodoAttachment, Count: 1, Bytes: int64(len("upload.png")), Expiring: 1},
		}))
		resp, body = artifactStats(server, uuid.New())
		Expect(resp.StatusCode).To(Equal(http.StatusOK))
		Expect(body).To(MatchJSON(`[]`))
	})

	It("fails loudly instead of reporting nothing without a store", func() {
		resp, body := artifactStats(serveArtifactsAPI(context.Background()), uuid.Nil)
		Expect(resp.StatusCode).To(Equal(http.StatusInternalServerError))
		Expect(string(body)).To(ContainSubstring(artifact.ErrNoStore.Error()))
	})
})
