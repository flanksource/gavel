package github

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("GitHub job logs", func() {
	const jobID = int64(4317)
	const terminalLog = "##[group]Run tests\r\n##[endgroup]\r\n##[group]Diagnostics\r\nstarting tests\r\nFAIL\r\n##[endgroup]\r\n"
	var opts Options
	var requests atomic.Int32
	var active atomic.Bool
	newJob := func(conclusion string) *model.Job {
		return &model.Job{DatabaseID: jobID, Conclusion: conclusion, Steps: []model.Step{{Name: "Run tests", Conclusion: conclusion}}}
	}

	BeforeEach(func() {
		requests.Store(0)
		active.Store(false)
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			call := requests.Add(1)
			if r.Header.Get("Authorization") != "Bearer test-token" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if active.Load() {
				if call == 1 {
					_, _ = io.WriteString(w, "starting\n")
				} else {
					_, _ = io.WriteString(w, "still running\n")
				}
				return
			}
			_, _ = io.WriteString(w, terminalLog)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts = Options{Repo: "acme/widgets", Token: "test-token", Cache: &cache.Store{}, ArtifactCacheDir: GinkgoT().TempDir()}
	})

	It("reuses terminal bytes for different tails and keeps denied credentials isolated", func(ctx SpecContext) {
		opts.Context = ctx
		job := newJob("failure")
		Expect(FetchJobLogs(opts, job, 1)).To(Succeed())
		Expect(job.Logs).To(Equal("FAIL"))
		Expect(job.Steps[0].Logs).To(Equal("FAIL"))
		Expect(job.Steps[0].LogHeadings).To(HaveLen(1))

		Expect(FetchJobLogs(opts, job, 0)).To(Succeed())
		Expect(job.Logs).To(Equal("starting tests\nFAIL"))
		Expect(job.Steps[0].Logs).To(Equal(job.Logs))
		Expect(requests.Load()).To(Equal(int32(1)))
		path := fmt.Sprintf("/repos/%s/actions/jobs/%d/logs", opts.Repo, jobID)
		request := resource.Request{Name: "job-logs", Scope: opts.readScope(opts.Token), ID: path, TTL: cache.Retention()}
		ref, found, err := resource.Peek[actionsBlobRef](ctx, request)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())
		Expect(ref).To(Equal(actionsBlobRef{Key: request.Scope + path, Size: int64(len(terminalLog))}))

		denied := opts
		denied.Token = "denied-token"
		deniedJob := newJob("failure")
		Expect(FetchJobLogs(denied, deniedJob, 0)).To(MatchError(ContainSubstring("403")))
		Expect(deniedJob.Logs).To(BeEmpty())
		Expect(requests.Load()).To(Equal(int32(2)))
	})

	It("fetches active logs fresh and caches only the terminal response", func() {
		active.Store(true)
		job := newJob("")
		Expect(FetchJobLogs(opts, job, 0)).To(Succeed())
		Expect(job.Logs).To(Equal("starting"))
		Expect(FetchJobLogs(opts, job, 0)).To(Succeed())
		Expect(job.Logs).To(Equal("still running"))
		Expect(os.ReadDir(opts.ArtifactCacheDir)).To(BeEmpty())

		active.Store(false)
		job = newJob("failure")
		Expect(FetchJobLogs(opts, job, 1)).To(Succeed())
		Expect(FetchJobLogs(opts, job, 1)).To(Succeed())
		Expect(job.Logs).To(Equal("FAIL"))
		Expect(requests.Load()).To(Equal(int32(3)))
	})

	It("restores missing bytes in a populated collection and respects cancellation", func(ctx SpecContext) {
		opts.Context = ctx
		job := newJob("failure")
		Expect(FetchJobLogs(opts, job, 0)).To(Succeed())
		files, err := os.ReadDir(opts.ArtifactCacheDir)
		Expect(err).NotTo(HaveOccurred())
		Expect(files).To(HaveLen(1))
		file := filepath.Join(opts.ArtifactCacheDir, files[0].Name())
		Expect(os.ReadFile(file)).To(Equal([]byte(terminalLog)))
		Expect(os.Remove(file)).To(Succeed())
		Expect(FetchJobLogs(opts, job, 0)).To(Succeed())
		Expect(requests.Load()).To(Equal(int32(2)))

		canceled, cancel := context.WithCancel(ctx)
		cancel()
		opts.Context = canceled
		Expect(FetchJobLogs(opts, newJob("failure"), 0)).To(MatchError(context.Canceled))
		Expect(requests.Load()).To(Equal(int32(2)))
	})

	It("shares one download across concurrent terminal reads", func(ctx SpecContext) {
		opts.Context = ctx
		const callers = 8
		start := make(chan struct{})
		results := make(chan error, callers)
		for range callers {
			go func() {
				<-start
				results <- FetchJobLogs(opts, newJob("failure"), 1)
			}()
		}
		close(start)
		for range callers {
			Eventually(results).Should(Receive(BeNil()))
		}
		Expect(requests.Load()).To(Equal(int32(1)))
	})

	It("retains each step's own tail when later output replaces the job tail", func(ctx SpecContext) {
		const log = "##[group]Run tests\n##[endgroup]\nstarting tests\n##[error]Process completed with exit code 1.\nPost job cleanup.\nfinished cleanup\n"
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, log)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts.Context = ctx
		job := newJob("failure")
		Expect(FetchJobLogs(opts, job, 1)).To(Succeed())
		Expect(job.Logs).To(Equal("finished cleanup"))
		Expect(job.Steps[0].Logs).To(Equal("Process completed with exit code 1."))
	})
})
