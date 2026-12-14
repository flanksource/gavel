package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Remote rule playground", func() {
	var mux *http.ServeMux
	BeforeEach(func() {
		mux = http.NewServeMux()
		registerRoutingSettings(mux)
	})
	It("offers the installed framework and linter catalogs", func() {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/settings/remote", nil))
		Expect(rec.Code).To(Equal(200))
		Expect(rec.Body.String()).To(ContainSubstring("vitest"))
		Expect(rec.Body.String()).To(ContainSubstring(`"go":"go test"`))
		Expect(rec.Body.String()).To(ContainSubstring("golangci-lint"))
	})
	DescribeTable("evaluates only supplied inputs with the planner's boolean contract", func(body string, status int, want string) {
		GinkgoT().Setenv("PRIVATE_SAMPLE", "private-value")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/settings/remote/when", strings.NewReader(body)))
		Expect(rec.Code).To(Equal(status), rec.Body.String())
		Expect(rec.Body.String()).To(ContainSubstring(want))
		Expect(rec.Body.String()).NotTo(ContainSubstring("private-value"))
	},
		Entry("sample inputs", `{"when":"ci && os == 'linux' && 'go' in frameworks && 'eslint' in linters && changed.size() == 1 && env.STAGE == 'test'","ci":true,"os":"linux","frameworks":["go"],"linters":["eslint"],"changed":["app.go"],"env":{"STAGE":"test"}}`, 200, `"matches":true`),
		Entry("host environment is absent", `{"when":"'PRIVATE_SAMPLE' in env","os":"linux"}`, 200, `"matches":false`),
		Entry("wrong type", `{"when":"os","os":"linux"}`, 400, "must be a bool"),
		Entry("unknown identifier", `{"when":"branch == 'main'","os":"linux"}`, 400, "undeclared"),
		Entry("missing expression", `{"os":"linux"}`, 400, "expression"),
	)
})
