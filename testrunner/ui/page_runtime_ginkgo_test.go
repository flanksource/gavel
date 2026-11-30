package testui_test

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing/fstest"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/pageruntime"
	"github.com/flanksource/gavel/pageruntime/runtimetest"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

type pageRuntimeResponse struct {
	RuntimeOrigin string            `json:"runtimeOrigin"`
	Runtime       string            `json:"runtime"`
	Dependencies  map[string]string `json:"dependencies"`
}

var _ = Describe("page runtime endpoint", func() {
	It("starts one runtime host per selector, embeddable by the requesting origin, and stops them with the server", func() {
		cache := GinkgoT().TempDir()
		GinkgoT().Setenv("FACET_CACHE_DIR", cache)
		const selector, version = "reports", "1.4.0"
		runtimetest.Install(cache, runtimetest.NamedRuntime{Name: selector, Version: version, ID: "679fe4e5-c9e1-493d-9199-96d8effc4413", BuiltAt: "2026-11-17T10:00:00Z"})
		srv := testui.NewServer()
		srv.SetPageRuntime(pageruntime.Options{CacheRoot: cache, Directory: cache, Assets: fstest.MapFS{"bootstrap.html": {Data: []byte("<html></html>")}}})
		handler := srv.Handler()
		get := func() pageRuntimeResponse {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "http://ui.example:8080/api/page-runtime?runtime="+url.QueryEscape(selector), nil))
			Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
			var body pageRuntimeResponse
			Expect(json.Unmarshal(response.Body.Bytes(), &body)).To(Succeed())
			return body
		}
		first := get()
		Expect(first.Runtime).To(Equal(selector + "@" + version))
		Expect(first.Dependencies).To(Equal(map[string]string{"@flanksource/facet": version, "@flanksource/clicky-ui": version}))
		Expect(get()).To(Equal(first))

		client := &http.Client{Timeout: 5 * time.Second}
		response, err := client.Get(first.RuntimeOrigin + "/profile.json")
		Expect(err).NotTo(HaveOccurred())
		var profile struct {
			Embedders []string `json:"embedders"`
		}
		Expect(json.NewDecoder(response.Body).Decode(&profile)).To(Succeed())
		Expect(response.Body.Close()).To(Succeed())
		Expect(profile.Embedders).To(Equal([]string{"http://ui.example:8080"}))

		Expect(srv.ClosePageRuntime()).To(Succeed())
		_, err = client.Get(first.RuntimeOrigin + "/profile.json")
		Expect(err).To(HaveOccurred())
	})

	It("fails loudly when the server has no page runtime configured", func() {
		response := httptest.NewRecorder()
		testui.NewServer().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/page-runtime", nil))
		Expect(response.Code).To(Equal(http.StatusServiceUnavailable))
	})
})

var _ = Describe("step files endpoint", func() {
	It("serves only files a step attached, inline with the attached media type", func() {
		dir := GinkgoT().TempDir()
		report := filepath.Join(dir, "report.html")
		other := filepath.Join(dir, "secret.txt")
		Expect(os.WriteFile(report, []byte("<h1>Nightly</h1>"), 0o600)).To(Succeed())
		Expect(os.WriteFile(other, []byte("not attached"), 0o600)).To(Succeed())
		attached := fixtures.StepFile{Path: report, Name: "Nightly report.html", Mime: "text/html"}
		srv := testui.NewServer()
		srv.SetResults([]parsers.Test{{Name: "report.fixture.yaml", Children: parsers.Tests{
			{Name: "render", Detail: map[string]any{fixtures.FilesMetadataKey: []fixtures.StepFile{attached}}},
		}}})
		handler := srv.Handler()
		get := func(path string) *httptest.ResponseRecorder {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/step-files?path="+url.QueryEscape(path), nil))
			return response
		}

		served := get(report)
		Expect(served.Code).To(Equal(http.StatusOK))
		Expect(served.Body.String()).To(Equal("<h1>Nightly</h1>"))
		Expect(served.Header().Get("Content-Type")).To(Equal(attached.Mime))
		disposition, params, err := mime.ParseMediaType(served.Header().Get("Content-Disposition"))
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{disposition, params["filename"]}).To(Equal([]any{"inline", attached.Name}))

		Expect(get(other).Code).To(Equal(http.StatusForbidden))
		Expect(get(filepath.Join(dir, "..", filepath.Base(dir), "secret.txt")).Code).To(Equal(http.StatusForbidden))
		Expect(get("report.html").Code).To(Equal(http.StatusBadRequest))
	})
})
