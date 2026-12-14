package ui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Remote runner settings", func() {
	It("checks a new project file against inherited runners without copying them into the draft", func() {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		Expect(os.WriteFile(filepath.Join(home, verify.GavelConfigFileName), []byte("remote:\n  runners:\n    shared:\n      ssh: {url: 'ssh://shared.example'}\n"), 0o600)).To(Succeed())
		draft := verify.RemoteConfig{Rules: []verify.RemoteRule{{Runner: "shared", Frameworks: []string{"-go"}}}}
		Expect(validateRouting(filepath.Join(GinkgoT().TempDir(), verify.GavelConfigFileName), draft)).To(Succeed())
		Expect(draft.Runners).To(BeNil())
	})

	DescribeTable("rejects invalid rules before overwriting settings", func(rule, message string) {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		path := filepath.Join(home, verify.GavelConfigFileName)
		const initial = "remote:\n  runners:\n    old:\n      ssh: {url: 'ssh://old.example'}\n"
		Expect(os.WriteFile(path, []byte(initial), 0o600)).To(Succeed())
		rec := httptest.NewRecorder()
		body := `{"remote":{"runners":{"new":{"ssh":{"url":"ssh://new.example"}}},"rules":[` + rule + `]}}`
		(&Server{}).handleSettingsGavel(rec, httptest.NewRequest(http.MethodPut, "/api/settings/gavel?scope=global", strings.NewReader(body)))
		Expect(rec.Code).To(Equal(http.StatusBadRequest), rec.Body.String())
		Expect(rec.Body.String()).To(ContainSubstring(message))
		Expect(os.ReadFile(path)).To(Equal([]byte(initial)))
	},
		Entry("removed runner", `{"runner":"old","frameworks":["go"]}`, "unknown runner"),
		Entry("invalid expression", `{"runner":"new","linters":["-eslint"],"when":"os"}`, "must be a bool"),
	)

	It("rejects an invalid proxy endpoint before overwriting the current settings", func() {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		path := filepath.Join(home, verify.GavelConfigFileName)
		const initial = "remote:\n  runners:\n    builder:\n      ssh: {url: 'ssh://builder.example'}\n"
		Expect(os.WriteFile(path, []byte(initial), 0o600)).To(Succeed())
		rec := httptest.NewRecorder()
		body := `{"remote":{"runners":{"builder":{"ssh":{"url":"https://proxy.example"}}}}}`
		(&Server{}).handleSettingsGavel(rec, httptest.NewRequest(http.MethodPut, "/api/settings/gavel?scope=global", strings.NewReader(body)))
		Expect(rec.Code).To(Equal(http.StatusBadRequest), rec.Body.String())
		Expect(rec.Body.String()).To(ContainSubstring("remote runner builder"))
		Expect(os.ReadFile(path)).To(Equal([]byte(initial)))
	})
})
