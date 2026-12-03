package github

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"

	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/internal/database"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// An artifact's zip never changes once uploaded, so a cached one is served
// without the GitHub round trip a revalidation costs.
var _ = Describe("Artifact download cache", func() {
	const (
		artifactID = int64(4242)
		results    = `{"tests":[{"name":"Alpha","passed":true}]}`
	)
	var (
		options  Options
		requests int
	)

	BeforeEach(func() {
		GinkgoT().Setenv(cache.EnvDatabaseDSN, dbtest.ForGinkgo(dbtest.Options{Name: "gavel_artifact_cache"}).DSN())
		GinkgoT().Setenv(cache.EnvDSN, "")
		GinkgoT().Setenv(cache.EnvDisable, "")
		GinkgoT().Setenv(cache.EnvDatabaseDisable, "")
		migrated, err := database.Open(GinkgoT().Context(), database.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		Expect(migrated.Close()).To(Succeed())
		store, err := cache.Open()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)

		var archive bytes.Buffer
		writer := zip.NewWriter(&archive)
		entry, err := writer.Create("gavel-results.json")
		Expect(err).NotTo(HaveOccurred())
		_, err = entry.Write([]byte(results))
		Expect(err).NotTo(HaveOccurred())
		Expect(writer.Close()).To(Succeed())

		requests = 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests++
			if r.Header.Get("If-None-Match") == `"zip-v1"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"zip-v1"`)
			_, _ = w.Write(archive.Bytes())
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		options = Options{Repo: "acme/widgets", Token: "test-token", Cache: store}
	})

	It("serves a downloaded artifact again without asking GitHub", func() {
		first, err := DownloadArtifact(options, artifactID)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(first)).To(Equal(results))
		Expect(requests).To(Equal(1))

		again, err := DownloadArtifact(options, artifactID)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(again)).To(Equal(results))
		Expect(requests).To(Equal(1), "a cached artifact zip is immutable and needs no revalidation")
	})
})
