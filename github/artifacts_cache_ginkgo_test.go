package github

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/flanksource/gavel/github/cache"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Artifact download cache", func() {
	const (
		artifactID = int64(4242)
		results    = `{"tests":[{"name":"Alpha","passed":true}]}`
	)
	var options Options
	var requests atomic.Int32
	var archive []byte
	var status int

	BeforeEach(func() {
		archive = ginkgoArtifactZip(map[string]string{"gavel-results.json": results})
		requests.Store(0)
		status = http.StatusOK
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			if r.Header.Get("Authorization") == "" || r.Header.Get("If-None-Match") != "" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.WriteHeader(status)
			_, _ = w.Write(archive)
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		options = Options{Repo: "acme/widgets", Token: "test-token", ArtifactCacheDir: GinkgoT().TempDir(), Cache: &cache.Store{}}
	})

	download := func(opts Options) {
		GinkgoHelper()
		data, err := DownloadArtifact(opts, artifactID)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(Equal(results))
	}

	It("serves an immutable zip from disk even without a database", func() {
		options.Cache = nil
		GinkgoT().Setenv(cache.EnvDatabaseDisable, "off")
		download(options)
		download(options)
		Expect(requests.Load()).To(Equal(int32(1)))
		var files []string
		Expect(filepath.WalkDir(options.ArtifactCacheDir, func(name string, d os.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() {
				files = append(files, name)
			}
			return err
		})).To(Succeed())
		Expect(files).To(HaveLen(1))
		Expect(files[0]).NotTo(ContainSubstring(options.Token))
		Expect(os.ReadFile(files[0])).To(Equal(archive))
		Expect(os.WriteFile(files[0], []byte("corrupt"), 0600)).To(Succeed())
		download(options)
		Expect(requests.Load()).To(Equal(int32(2)))
	})

	It("isolates the same id by organization, repo and credentials", func() {
		download(options)
		other := options
		other.Cache = options.Cache.ForOrg(uuid.New())
		download(other)
		other = options
		other.Token = "other-token"
		download(other)
		other = options
		other.Repo = "acme/other"
		download(other)
		download(options)
		Expect(requests.Load()).To(Equal(int32(4)))
	})

	It("never publishes a failed download or invalid zip", func() {
		good := archive
		status = http.StatusBadGateway
		_, err := DownloadArtifact(options, artifactID)
		Expect(err).To(MatchError(ContainSubstring("502")))
		status = http.StatusOK
		archive = []byte("not a zip")
		_, err = DownloadArtifact(options, artifactID)
		Expect(err).To(HaveOccurred())
		archive = good
		download(options)
		Expect(requests.Load()).To(Equal(int32(3)))
	})

	It("discards a zip with a damaged compressed entry before publication", func() {
		r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		Expect(err).NotTo(HaveOccurred())
		offset, err := r.File[0].DataOffset()
		Expect(err).NotTo(HaveOccurred())
		archive[offset] ^= 0xff
		_, err = DownloadArtifact(options, artifactID)
		Expect(err).To(HaveOccurred())
		files, err := os.ReadDir(options.ArtifactCacheDir)
		Expect(err).NotTo(HaveOccurred())
		Expect(files).To(BeEmpty())
	})

	It("keeps credentials off signed redirects and caches by artifact identity", func() {
		var redirected atomic.Int32
		storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			redirected.Add(1)
			if r.Header.Get("Authorization") != "" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			_, _ = w.Write(archive)
		}))
		DeferCleanup(storage.Close)
		origin := httptest.NewServer(http.RedirectHandler(storage.URL+"/archive?signature=ephemeral", http.StatusFound))
		DeferCleanup(origin.Close)
		GinkgoT().Setenv("GITHUB_API_URL", origin.URL)
		download(options)
		download(options)
		Expect(redirected.Load()).To(Equal(int32(1)))
	})

	It("respects cancellation on hits", func() {
		download(options)
		ctx, cancel := context.WithCancel(GinkgoT().Context())
		cancel()
		options.Context = ctx
		_, err := DownloadArtifact(options, artifactID)
		Expect(err).To(MatchError(context.Canceled))
		Expect(requests.Load()).To(Equal(int32(1)))
	})
})
