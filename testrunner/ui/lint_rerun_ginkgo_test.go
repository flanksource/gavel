package testui_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Server.SetLintRerun", func() {
	const (
		workDir  = "/rules"
		embedded = "oipa-transaction"
	)
	var (
		srv   *testui.Server
		calls [][]string
	)
	rerun := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/rerun", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rr, req)
		return rr
	}
	BeforeEach(func() {
		calls = nil
		srv = testui.NewServer()
		srv.SetLintResults([]*linters.LinterResult{
			{Linter: "typescript", WorkDir: workDir, Success: true},
			{Linter: embedded, WorkDir: workDir, Success: false, Error: "stale"},
		})
		srv.SetLintRerun([]string{embedded}, func(_ context.Context, names, files []string) ([]*linters.LinterResult, error) {
			calls = append(calls, append(append([]string(nil), names...), files...))
			return []*linters.LinterResult{{Linter: embedded, WorkDir: workDir, Success: true}}, nil
		})
	})

	It("runs a rerun of the linters it claims and upserts the results, keeping the others", func() {
		response := rerun(`{"lint":true,"lint_linters":["oipa-transaction"],"lint_files":["tr/Fee"]}`)

		Expect(response.Code).To(Equal(http.StatusAccepted), response.Body.String())
		Expect(calls).To(Equal([][]string{{embedded, "tr/Fee"}}))
		Expect(srv.Snapshot().Lint).To(Equal([]*linters.LinterResult{
			{Linter: "typescript", WorkDir: workDir, Success: true},
			{Linter: embedded, WorkDir: workDir, Success: true},
		}))
	})

	It("refuses a rerun mixing claimed and unclaimed linters", func() {
		response := rerun(`{"lint":true,"lint_linters":["oipa-transaction","typescript"]}`)

		Expect(response.Code).To(Equal(http.StatusBadRequest))
		Expect(response.Body.String()).To(ContainSubstring("typescript"))
		Expect(calls).To(BeEmpty())
	})
})

var _ = Describe("POST /api/rerun work_dir", func() {
	const (
		lintDir = "/repo/web"
		testDir = "/modules/svc"
		gitRoot = "/repo"
	)
	var workDirs []string
	rerun := func(workDir string) *httptest.ResponseRecorder {
		srv := testui.NewServer()
		srv.SetGitRoot(gitRoot)
		srv.SetLintResults([]*linters.LinterResult{{Linter: "eslint", WorkDir: lintDir}})
		srv.SetResults([]parsers.Test{{Name: "pkg", Children: parsers.Tests{{Name: "TestX", WorkDir: testDir}}}})
		srv.SetRerunFunc(func(req testui.RerunRequest, _ *testui.RerunOutputBuffer) error {
			workDirs = append(workDirs, req.WorkDir)
			return nil
		})
		body := `{"lint":true,"work_dir":"` + workDir + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/rerun", strings.NewReader(body))
		rr := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rr, req)
		return rr
	}
	BeforeEach(func() { workDirs = nil })

	DescribeTable("hands the rerun the work_dir it is allowed to name", func(requested, want string) {
		response := rerun(requested)

		Expect(response.Code).To(Equal(http.StatusAccepted), response.Body.String())
		Expect(workDirs).To(Equal([]string{want}))
	},
		Entry("a lint result's work dir", lintDir, lintDir),
		Entry("a nested test's work dir", testDir, testDir),
		Entry("a directory inside the git root", "/repo/api/../api", "/repo/api"),
		Entry("the git root itself", gitRoot, gitRoot),
		Entry("no work dir", "", ""),
	)

	DescribeTable("refuses a work_dir outside the lint results and the git root", func(requested string) {
		response := rerun(requested)

		Expect(response.Code).To(Equal(http.StatusBadRequest))
		Expect(response.Body.String()).To(ContainSubstring("work_dir"))
		Expect(workDirs).To(BeEmpty())
	},
		Entry("an unrelated absolute path", "/etc"),
		Entry("a traversal out of the git root", "/repo/../etc"),
		Entry("a sibling sharing the git root's prefix", "/repository"),
		Entry("a relative path", "web"),
	)
})
