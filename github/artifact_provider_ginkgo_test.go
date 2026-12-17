package github

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/retention"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("GitHub artifact provider", func() {
	It("restores a validated archive in a fresh cache directory without another GitHub call", func(ctx SpecContext) {
		db := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_github_artifact_provider"})
		GinkgoT().Setenv(cache.EnvDatabaseDSN, db.DSN())
		GinkgoT().Setenv(cache.EnvDatabaseDisable, "")
		GinkgoT().Setenv(cache.EnvDisable, "")
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		root := GinkgoT().TempDir()
		GinkgoT().Setenv("XDG_CACHE_HOME", root)
		store, err := cache.Open()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		const payload = `{"tests":[]}`
		archive := ginkgoArtifactZip(map[string]string{"results.json": payload})
		var calls atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) > 2 {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			_, _ = w.Write(archive)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts := Options{Context: ctx, Repo: "acme/widgets", Token: "test-token", Cache: store, ArtifactCacheDir: GinkgoT().TempDir()}
		_, err = DownloadArtifact(opts, 123)
		Expect(err).To(MatchError(ContainSubstring("run gavel serve")))
		Expect(calls.Load()).To(BeZero())
		Expect(database.Migrate(ctx, db.DSN())).To(Succeed())
		Expect(DownloadArtifact(opts, 123)).To(Equal([]byte(payload)))
		opts.ArtifactCacheDir = GinkgoT().TempDir()
		Expect(DownloadArtifact(opts, 123)).To(Equal([]byte(payload)))
		Expect(calls.Load()).To(Equal(int32(1)))

		var row artifact.Artifact
		Expect(db.Gorm().Where("tenant_id = ?", tenant.LocalOrgID).Take(&row).Error).To(Succeed())
		Expect(row.Content).To(BeEmpty())
		Expect(row.ContentType).To(Equal("application/zip"))
		Expect(row.Ref).NotTo(ContainSubstring(opts.Token))
		Expect(row.ExpiresAt).NotTo(BeNil())
		providerPath := filepath.Join(root, "gavel", "blobs", row.Path)
		Expect(os.ReadFile(providerPath)).To(Equal(archive))
		info, err := os.Stat(providerPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o600)))

		Expect(os.WriteFile(providerPath, []byte("damaged"), 0o600)).To(Succeed())
		opts.ArtifactCacheDir = GinkgoT().TempDir()
		Expect(DownloadArtifact(opts, 123)).To(Equal([]byte(payload)))
		Expect(calls.Load()).To(Equal(int32(2)))
		Expect(db.Gorm().Take(&row).Error).To(Succeed())
		providerPath = filepath.Join(root, "gavel", "blobs", row.Path)
		Expect(os.ReadFile(providerPath)).To(Equal(archive))
		otherOrg := uuid.New()
		Expect(db.Gorm().Exec("INSERT INTO orgs (id,issuer,clerk_org_id,name) VALUES (?, 'https://example.test', ?, 'Other')", otherOrg, otherOrg.String()).Error).To(Succeed())
		opts.Cache = store.ForOrg(otherOrg)
		_, err = DownloadArtifact(opts, 123)
		Expect(err).To(MatchError(ContainSubstring("403")))
		Expect(calls.Load()).To(Equal(int32(3)))
		report, err := retention.Run(ctx, db.Gorm(), retention.Stores{ExpireArtifacts: store.ExpireArtifacts}, row.ExpiresAt.Add(time.Minute))
		Expect(err).NotTo(HaveOccurred())
		Expect(report.Artifacts).To(Equal(1))
		_, err = os.Stat(providerPath)
		Expect(os.IsNotExist(err)).To(BeTrue())
	})
})
