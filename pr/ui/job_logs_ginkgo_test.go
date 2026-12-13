package ui

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/github/cache"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Dashboard job logs", func() {
	It("reads an exact terminal job once without retrieving the run", func(ctx SpecContext) {
		var runs, jobs, logs atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/repos/acme/widgets/actions/runs/4":
				runs.Add(1)
				_, _ = io.WriteString(w, `{"id":4,"status":"completed","conclusion":"failure"}`)
			case "/repos/acme/widgets/actions/jobs/5":
				jobs.Add(1)
				_, _ = io.WriteString(w, `{"id":5,"run_id":4,"status":"completed","conclusion":"failure","steps":[{"number":1,"name":"Run tests","conclusion":"failure"}]}`)
			case "/repos/acme/widgets/actions/jobs/5/logs":
				logs.Add(1)
				_, _ = io.WriteString(w, "starting tests\nFAIL\n")
			default:
				http.NotFound(w, r)
			}
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		s := &Server{ghOpts: github.Options{Token: "test-token", Cache: &cache.Store{}, ArtifactCacheDir: GinkgoT().TempDir()}}
		for range 2 {
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/prs/job-logs?repo=acme/widgets&jobId=5&runId=4&tail=1", nil)
			w := httptest.NewRecorder()
			s.handleJobLogs(w, req)
			Expect(w.Code).To(Equal(http.StatusOK))
			var resp jobLogsResponse
			Expect(json.Unmarshal(w.Body.Bytes(), &resp)).To(Succeed())
			Expect(resp.Error).To(BeEmpty())
			Expect(resp.Logs).To(Equal("FAIL"))
			Expect(resp.Steps).To(ContainElement(HaveField("Name", "Run tests")))
		}
		Expect([]int32{runs.Load(), jobs.Load(), logs.Load()}).To(Equal([]int32{0, 1, 1}))
	})
})
