package pageruntime_test

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/flanksource/gavel/pageruntime"
	"github.com/flanksource/gavel/pageruntime/runtimetest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPageRuntime(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, "Page runtime") }

const embedder = "http://127.0.0.1:9000"

var client = &http.Client{Timeout: 5 * time.Second}

func runtimeOptions(cache string) pageruntime.Options {
	GinkgoT().Setenv("FACET_CACHE_DIR", cache)
	return pageruntime.Options{HostOrigin: embedder, CacheRoot: cache, Directory: cache, Assets: fstest.MapFS{"bootstrap.html": {Data: []byte("<html></html>")}}}
}

func get(url string) (*http.Response, string) {
	response, err := client.Get(url)
	Expect(err).NotTo(HaveOccurred())
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	Expect(err).NotTo(HaveOccurred())
	return response, string(body)
}

func write(path, content string) {
	Expect(os.MkdirAll(filepath.Dir(path), 0700)).To(Succeed())
	Expect(os.WriteFile(path, []byte(content), 0600)).To(Succeed())
}

var _ = Describe("linked runtime origin", func() {
	It("serves link checkout files to the editor and rejects escapes", func() {
		cache := GinkgoT().TempDir()
		opts := runtimeOptions(cache)
		checkout, err := filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		outside := filepath.Join(GinkgoT().TempDir(), "secret.txt")
		const manifest, secret = `{"link":2,"library":"@flanksource/clicky-ui"}`, "outside the checkout"
		write(filepath.Join(checkout, "dist/runtime/link.json"), manifest)
		write(outside, secret)
		Expect(os.Symlink(outside, filepath.Join(checkout, "escape.txt"))).To(Succeed())
		runtimetest.Install(cache, runtimetest.NamedRuntime{Name: "facet-link", Version: "1.0.0", ID: "579fe4e5-c9e1-493d-9199-96d8effc4413", BuiltAt: "2026-11-16T10:00:00Z",
			Links: []map[string]string{{"id": "clicky-ui", "library": "@flanksource/clicky-ui", "checkout": checkout, "build": "dist/runtime/link.json"}}})
		host, err := pageruntime.Start(GinkgoT().Context(), opts, "facet-link@1.0.0")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(host.Close)

		response, body := get(host.Origin + "/links/clicky-ui/dist/runtime/link.json")
		Expect(response.StatusCode).To(Equal(http.StatusOK))
		Expect(body).To(Equal(manifest))
		Expect(response.Header.Get("Cache-Control")).To(Equal("no-store"))
		Expect(response.Header.Get("Access-Control-Allow-Origin")).To(Equal(embedder))
		for path, status := range map[string]int{
			"/links/clicky-ui/escape.txt":              http.StatusBadRequest,
			"/links/clicky-ui/..%2f..%2fsecret.txt":    http.StatusBadRequest,
			"/links/clicky-ui/dist/runtime/missing.js": http.StatusNotFound,
			"/links/unknown/dist/runtime/link.json":    http.StatusNotFound,
		} {
			response, body := get(host.Origin + path)
			Expect(response.StatusCode).To(Equal(status), path)
			Expect(body).NotTo(ContainSubstring(secret), path)
		}
		_, profile := get(host.Origin + "/profile.json")
		var decoded struct{ Links string }
		Expect(json.Unmarshal([]byte(profile), &decoded)).To(Succeed())
		Expect(decoded.Links).To(Equal("allow"))
	})
})

var _ = Describe("editor runtime sessions", func() {
	It("lists runtimes installed after start and replaces a host whose build was reinstalled", func() {
		cache := GinkgoT().TempDir()
		opts := runtimeOptions(cache)
		runtimetest.Install(cache, runtimetest.NamedRuntime{Name: "facet", Version: "1.0.0", ID: "579fe4e5-c9e1-493d-9199-96d8effc4413", BuiltAt: "2026-11-15T10:00:00Z"})
		sessions, err := pageruntime.StartSessions(GinkgoT().Context(), opts, "")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(sessions.Close)
		first, err := sessions.Select(GinkgoT().Context(), "")
		Expect(err).NotTo(HaveOccurred())
		Expect(first.Runtime()).To(Equal("facet@1.0.0"))

		runtimetest.Install(cache, runtimetest.NamedRuntime{Name: "reports", Version: "1.0.0", ID: "679fe4e5-c9e1-493d-9199-96d8effc4413", BuiltAt: "2026-11-16T10:00:00Z"})
		installed, err := sessions.Installed()
		Expect(err).NotTo(HaveOccurred())
		Expect(installed).To(HaveLen(2))
		Expect(installed[0].Selector).To(Equal("reports@1.0.0"))
		reports, err := sessions.Select(GinkgoT().Context(), "reports@1.0.0")
		Expect(err).NotTo(HaveOccurred())
		Expect(reports.Runtime()).To(Equal("reports@1.0.0"))

		runtimetest.Install(cache, runtimetest.NamedRuntime{Name: "facet", Version: "1.0.0", ID: "779fe4e5-c9e1-493d-9199-96d8effc4413", BuiltAt: "2026-11-17T10:00:00Z"})
		reinstalled, err := sessions.Select(GinkgoT().Context(), "")
		Expect(err).NotTo(HaveOccurred())
		Expect(reinstalled.Runtime()).To(Equal("facet@1.0.0"))
		Expect(reinstalled.Origin).NotTo(Equal(first.Origin))
		_, err = client.Get(first.Origin + "/profile.json")
		Expect(err).To(HaveOccurred(), "the replaced host is closed")
		same, err := sessions.Select(GinkgoT().Context(), "facet@1.0.0")
		Expect(err).NotTo(HaveOccurred())
		Expect(same).To(BeIdenticalTo(reinstalled))
		Expect(os.ReadDir(filepath.Join(cache, "named-runtimes/facet/1.0.0/579fe4e5-c9e1-493d-9199-96d8effc4413/.leases"))).To(BeEmpty())
	})
})
