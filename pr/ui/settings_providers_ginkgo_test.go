package ui

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"

	"github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/captainconfig"
	captaincli "github.com/flanksource/captain/pkg/cli"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Provider setup", func() {
	var mux *http.ServeMux
	BeforeEach(func() {
		mux = http.NewServeMux()
		registerProviderSettings(mux)
		captainconfig.SetPathForTesting(filepath.Join(GinkgoT().TempDir(), ".captain.yaml"))
		DeferCleanup(captainconfig.SetPathForTesting, "")
	})

	request := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "http://localhost:9092"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://localhost:9092")
		req.RemoteAddr = "127.0.0.1:1234"
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		return res
	}

	It("projects the enabled model choices without leaking adapter credentials", func() {
		old := runCaptainWhoami
		DeferCleanup(func() { runCaptainWhoami = old })
		runCaptainWhoami = func(opts captaincli.WhoamiOptions) (any, error) {
			Expect(opts.Models).To(BeTrue())
			return captaincli.WhoamiResult{
				DefaultProvider: "bash",
				Runtimes: []api.RuntimeFamily{{Family: "bash", Provider: "bash", Modes: []api.RuntimeModeEntry{
					{Mode: "api", Keyless: true, Availability: api.Available(), DefaultModel: "bash"},
				}}},
				Adapters: []captaincli.AdapterStatus{{Provider: "anthropic", Mode: "api", ModelDetails: []ai.ModelDef{{ID: "other-provider"}}},
					{Provider: "bash", Mode: "api", AuthDetail: "private-identity",
						ModelDetails: []ai.ModelDef{{ID: "bash"}, {ID: "excluded", Disabled: true}}}},
			}, nil
		}
		res := request("GET", "/api/settings/providers", "")
		Expect(res.Code).To(Equal(200))
		Expect(res.Body.String()).To(ContainSubstring(`"keyless":true`))
		Expect(res.Body.String()).To(ContainSubstring(`"id":"bash"`))
		Expect(res.Body.String()).NotTo(ContainSubstring("private-identity"))
		Expect(res.Body.String()).NotTo(ContainSubstring("excluded"))
		Expect(res.Body.String()).NotTo(ContainSubstring("other-provider"))
	})

	It("saves Bash defaults locally without a key or remote model request", func() {
		res := request("PUT", "/api/captain/ai/providers/bash/defaults", `{"mode":"api","model":"bash","effort":"","makeDefault":true}`)
		Expect(res.Code).To(Equal(200), res.Body.String())
		cfg, _, err := captainconfig.Load()
		Expect(err).NotTo(HaveOccurred())
		Expect(cfg.AI.Providers["bash"].Model).To(Equal("bash"))
		Expect(cfg.AI.DefaultProvider).To(Equal("bash"))
	})

	It("only advertises setup operations on the local dashboard", func() {
		for _, hosted := range []bool{false, true} {
			res := httptest.NewRecorder()
			(&Server{hosted: hosted}).handleOpenAPI(res, httptest.NewRequest("GET", "/api/openapi.json", nil))
			Expect(res.Code).To(Equal(200))
			for _, path := range []string{"/api/settings/providers", "/api/captain/ai/providers/{provider}/defaults", "/api/captain/ai/providers/{provider}/token"} {
				Expect(strings.Contains(res.Body.String(), path)).To(Equal(!hosted), path)
			}
		}
	})

	It("rejects token writes for keyless providers", func() {
		res := request("PUT", "/api/captain/ai/providers/bash/token", `{"token":"unused"}`)
		Expect(res.Code).To(Equal(400))
		Expect(res.Body.String()).To(ContainSubstring("does not use an API key"))
	})

	DescribeTable("blocks cross-origin changes before reading the body", func(scheme, origin string) {
		req := httptest.NewRequest("PUT", scheme+"://localhost:9092/api/captain/ai/providers/openai/token", nil)
		req.RemoteAddr = "127.0.0.1:1234"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		Expect(res.Code).To(Equal(403))
	},
		Entry("different port", "http", "http://localhost:9900"),
		Entry("secure origin over HTTP", "http", "https://localhost:9092"),
		Entry("insecure origin over HTTPS", "https", "http://localhost:9092"),
	)
})
