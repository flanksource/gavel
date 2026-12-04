package editor

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/pageruntime/runtimetest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("editor preview connections", func() {
	It("serves the connections service on the runtime origin a form's connectionApiBase names", func() {
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		cache := GinkgoT().TempDir()
		GinkgoT().Setenv("FACET_CACHE_DIR", cache)
		runtimetest.Install(cache, runtimetest.NamedRuntime{Name: "facet", Version: "2.0.0", ID: "579fe4e5-c9e1-493d-9199-96d8effc4413", BuiltAt: "2026-11-16T10:00:00Z"})
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, `{"path":"`+r.URL.Path+`","kind":"`+r.URL.Query().Get("kind")+`"}`)
		}))
		DeferCleanup(upstream.Close)
		const connection = "oipa-dev"
		workDir := GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(workDir, ".connections"), 0o700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(workDir, ".connections", connection+".yaml"), []byte("apiVersion: mission-control.flanksource.com/v1\nkind: Connection\nmetadata:\n  name: "+connection+
			"\nspec:\n  type: http\n  url:\n    value: "+upstream.URL+"\n"), 0o600)).To(Succeed())
		document := filepath.Join(workDir, "form.yaml")
		Expect(os.WriteFile(document, []byte("name: example\n"), 0o600)).To(Succeed())
		store, err := NewStore(StoreOptions{Paths: []string{document}})
		Expect(err).NotTo(HaveOccurred())
		service, err := dbconn.Service(GinkgoT().Context(), workDir, dbconn.Options{})
		Expect(err).NotTo(HaveOccurred())
		server := &Server{Store: store, Connections: service}
		stop, err := server.StartPreview(GinkgoT().Context(), PreviewOptions{HostOrigin: "http://127.0.0.1:9000", CacheRoot: cache, Directory: cache})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(stop)

		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/file/"+store.Files()[0].ID+"/preview", nil))
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		var preview PreviewContext
		Expect(json.Unmarshal(response.Body.Bytes(), &preview)).To(Succeed())
		Expect(preview.ConnectionAPIBase).To(Equal(preview.RuntimeOrigin + ConnectionAPIPrefix))

		get := func(path string) (int, string) {
			response, err := http.Get(preview.ConnectionAPIBase + path)
			Expect(err).NotTo(HaveOccurred())
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			Expect(err).NotTo(HaveOccurred())
			return response.StatusCode, string(body)
		}
		status, body := get("/connection?__lookup=filters&__lookup_filter=connection&types=http")
		Expect(status).To(Equal(http.StatusOK), body)
		var lookup struct {
			Filters map[string]struct {
				Options map[string]any `json:"options"`
			} `json:"filters"`
		}
		Expect(json.Unmarshal([]byte(body), &lookup)).To(Succeed())
		Expect(lookup.Filters["connection"].Options).To(HaveLen(1))

		status, body = get("/connections/" + connection + "/proxy/api/v1/schema?kind=pickers")
		Expect(status).To(Equal(http.StatusOK), body)
		Expect(body).To(MatchJSON(`{"path":"/api/v1/schema","kind":"pickers"}`))
	})
})
