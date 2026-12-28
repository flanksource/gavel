package ui

import (
	"encoding/json"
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
	request := func(method, path, body string) *httptest.ResponseRecorder {
		mux := http.NewServeMux()
		registerRemoteSettings(mux)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}

	It("offers the runner form with its defaults and what rules can select", func() {
		rec := request("GET", "/api/settings/remote", "")
		Expect(rec.Code).To(Equal(200), rec.Body.String())
		var settings remoteSettings
		Expect(json.Unmarshal(rec.Body.Bytes(), &settings)).To(Succeed())
		Expect(settings.Schema).To(MatchJSON(verify.RunnerFormSchema(verify.RunnerFormOptions{Edit: true})))
		Expect(string(settings.Schema)).NotTo(ContainSubstring("Install gavel"))
		Expect(settings.Defaults).To(HaveKeyWithValue("runtime", "ssh"))
		Expect(settings.Defaults).To(HaveKeyWithValue("image", verify.DefaultRunnerImage))
		Expect(settings.Aliases).To(HaveKeyWithValue("go", BeEquivalentTo("go test")))
		Expect(settings.Linters).To(ContainElement("golangci-lint"))
	})

	It("shows a runner in the form and applies the answers without losing what the form leaves out", func() {
		runner := `{"kubernetes":{"image":"old","serviceAccount":"builder"}}`
		rec := request("POST", "/api/settings/remote/runner/form", runner)
		Expect(rec.Code).To(Equal(200), rec.Body.String())
		var values map[string]any
		Expect(json.Unmarshal(rec.Body.Bytes(), &values)).To(Succeed())
		Expect(values).To(HaveKeyWithValue("runtime", "kubernetes"))
		values["image"] = "new"
		answers, err := json.Marshal(values)
		Expect(err).NotTo(HaveOccurred())

		rec = request("POST", "/api/settings/remote/runner", `{"name":"pods","base":`+runner+`,"values":`+string(answers)+`}`)
		Expect(rec.Code).To(Equal(200), rec.Body.String())
		var got verify.RemoteRunner
		Expect(json.Unmarshal(rec.Body.Bytes(), &got)).To(Succeed())
		Expect(got.Kubernetes.Image).To(Equal("new"))
		Expect(got.Kubernetes.ServiceAccount).To(Equal("builder"))
	})

	DescribeTable("refuses a runner that gavel could not use", func(body, message string) {
		rec := request("POST", "/api/settings/remote/runner", body)
		Expect(rec.Code).To(Equal(400), rec.Body.String())
		Expect(rec.Body.String()).To(ContainSubstring(message))
	},
		Entry("name", `{"name":"Not Valid","values":{"runtime":"https","url":"https://example.com/acme/app"}}`, "Not Valid"),
		Entry("missing url", `{"name":"web","values":{"runtime":"https"}}`, "url"),
		Entry("wrong scheme", `{"name":"web","values":{"runtime":"https","url":"ssh://example.com"}}`, "https"),
		Entry("unknown field", `{"name":"web","values":{"runtime":"https","password":"x"}}`, "password"),
	)

	DescribeTable("evaluates a rule's condition on the sample only", func(body string, status int, want string) {
		GinkgoT().Setenv("PRIVATE_SAMPLE", "private-value")
		rec := request("POST", "/api/settings/remote/when", body)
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

	It("describes the endpoints on a local dashboard only", func() {
		for _, hosted := range []bool{false, true} {
			rec := httptest.NewRecorder()
			(&Server{hosted: hosted}).handleOpenAPI(rec, httptest.NewRequest("GET", "/api/openapi.json", nil))
			Expect(rec.Code).To(Equal(200), rec.Body.String())
			Expect(strings.Contains(rec.Body.String(), "/api/settings/remote/runner")).To(Equal(!hosted))
		}
	})

	Describe("saving", func() {
		var path string
		save := func(body string) *httptest.ResponseRecorder {
			rec := httptest.NewRecorder()
			(&Server{}).handleSettingsGavel(rec, httptest.NewRequest(http.MethodPut, "/api/settings/gavel?scope=global", strings.NewReader(body)))
			return rec
		}
		write := func(content string) {
			Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
		}
		BeforeEach(func() {
			home := GinkgoT().TempDir()
			GinkgoT().Setenv("HOME", home)
			path = filepath.Join(home, verify.GavelConfigFileName)
		})

		DescribeTable("refuses broken remote settings and keeps the file", func(remote, message string) {
			const initial = "remote:\n  runners:\n    old:\n      ssh: {url: 'ssh://old.example'}\n"
			write(initial)
			rec := save(`{"remote":` + remote + `}`)
			Expect(rec.Code).To(Equal(http.StatusBadRequest), rec.Body.String())
			Expect(rec.Body.String()).To(ContainSubstring(message))
			Expect(os.ReadFile(path)).To(Equal([]byte(initial)))
		},
			Entry("rule for a removed runner", `{"runners":{"new":{"ssh":{"url":"ssh://new.example"}}},"rules":[{"runner":"old","frameworks":["go"]}]}`, "unknown runner"),
			Entry("invalid condition", `{"runners":{"new":{"ssh":{"url":"ssh://new.example"}}},"rules":[{"runner":"new","linters":["eslint"],"when":"os"}]}`, "must be a bool"),
			Entry("invalid runner", `{"runners":{"old":{"ssh":{"url":"https://old.example"}}}}`, "remote runner old"),
		)

		It("lets a rule name a runner of an earlier layer", func() {
			write("remote:\n  runners:\n    shared:\n      ssh: {url: 'ssh://shared.example'}\n")
			draft := verify.RemoteConfig{Rules: []verify.RemoteRule{{Runner: "shared", Frameworks: []string{"go"}}}}
			Expect(validateRemoteSettings(filepath.Join(GinkgoT().TempDir(), verify.GavelConfigFileName), draft)).To(Succeed())
			Expect(draft.Runners).To(BeNil())
		})

		It("saves other settings beside a rule for a runner that only a project has", func() {
			write("remote:\n  rules:\n    - runner: project-only\n      frameworks: [go]\n")
			rec := save(`{"commit":{"gitignore":["*.log"]},"remote":{"rules":[{"runner":"project-only","frameworks":["go"]}]}}`)
			Expect(rec.Code).To(Equal(200), rec.Body.String())
		})
	})
})
