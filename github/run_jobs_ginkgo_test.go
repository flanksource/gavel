package github

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"

	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/tenant"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Actions job targets", func() {
	DescribeTable("rejects zero IDs before PR resolution", func(url string) {
		_, _, _, err := ParseRunURL(url)
		Expect(err).To(MatchError(ContainSubstring("positive integer")))
	},
		Entry("run", "https://github.com/acme/widgets/actions/runs/0"),
		Entry("job", "https://github.com/acme/widgets/actions/runs/101/job/0"),
	)

	var requests []string
	var options Options
	var active atomic.Bool
	var incomplete atomic.Bool
	BeforeEach(func() {
		GinkgoT().Setenv("GAVEL_DB", "off")
		store, err := cache.Open()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		options = Options{Repo: "acme/widgets", Token: "test-token", Cache: store}
		requests = nil
		active.Store(false)
		incomplete.Store(false)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests = append(requests, r.URL.RequestURI())
			switch r.URL.Path {
			case "/repos/acme/widgets/actions/runs/101":
				status := "completed"
				if active.Load() {
					status = "in_progress"
				}
				fmt.Fprintf(w, `{"id":101,"run_attempt":2,"name":"CI","status":%q,"path":".github/workflows/ci.yml"}`, status)
			case "/repos/acme/widgets/actions/jobs/7":
				fmt.Fprint(w, `{"id":7,"run_id":101,"name":"old attempt","status":"completed","conclusion":"success"}`)
			case "/repos/acme/widgets/actions/jobs/8":
				fmt.Fprint(w, `{"id":8,"run_id":999,"name":"other run","status":"completed","conclusion":"success"}`)
			case "/repos/acme/widgets/actions/jobs/10":
				fmt.Fprint(w, `{"id":10,"run_id":101,"name":"latest attempt","status":"completed","conclusion":"success"}`)
			case "/repos/acme/widgets/actions/runs/101/attempts/2/jobs":
				if r.URL.Query().Get("page") == "1" {
					status := "completed"
					if active.Load() {
						status = "in_progress"
					}
					fmt.Fprintf(w, `{"total_count":2,"jobs":[{"id":10,"run_id":101,"name":"latest attempt","status":%q}]}`, status)
				} else if incomplete.Load() {
					fmt.Fprint(w, `{"total_count":1,"jobs":[]}`)
				} else {
					fmt.Fprint(w, `{"total_count":2,"jobs":[{"id":11,"run_id":101,"name":"later failure","status":"completed","conclusion":"failure"}]}`)
				}
			default:
				http.Error(w, "unexpected request", http.StatusNotFound)
			}
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
	})

	It("fetches an exact job from an earlier attempt without consulting latest jobs", func() {
		run, err := FetchRunJobs(options, 101, RunLogOptions{JobID: 7})
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Jobs).To(HaveLen(1))
		Expect(run.Jobs[0].Name).To(Equal("old attempt"))
		Expect(run.WorkflowPath).To(Equal(".github/workflows/ci.yml"))
		Expect(requests).To(Equal([]string{"/repos/acme/widgets/actions/runs/101", "/repos/acme/widgets/actions/jobs/7"}))
	})

	It("rejects a job that belongs to another run", func() {
		_, err := FetchRunJobs(options, 101, RunLogOptions{JobID: 8})
		Expect(err).To(MatchError(ContainSubstring("belongs to run 999")))
	})

	It("retains failing jobs beyond the first page", func() {
		run, err := FetchRunJobs(options, 101, RunLogOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Attempt).To(Equal(2))
		Expect(run.Jobs).To(HaveLen(2))
		Expect(run.Jobs[1].Conclusion).To(Equal("failure"))
		Expect(requests).To(ContainElement("/repos/acme/widgets/actions/runs/101/attempts/2/jobs?per_page=100&page=2"))
	})

	It("serves an exact job seeded by the complete attempt without an upstream request", func() {
		run, err := FetchRunJobs(options, 101, RunLogOptions{})
		Expect(err).NotTo(HaveOccurred())
		requests = nil

		job, err := FetchJob(options, 101, run.Jobs[1].DatabaseID)
		Expect(err).NotTo(HaveOccurred())
		Expect(job).To(Equal(&run.Jobs[1]))
		Expect(requests).To(BeEmpty())
	})

	It("refreshes a seeded active job once so a log read can observe its terminal state", func() {
		active.Store(true)
		run, err := FetchRunJobs(options, 101, RunLogOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Jobs[0].Status).To(Equal("in_progress"))
		requests = nil

		job, err := FetchJob(options, 101, run.Jobs[0].DatabaseID)
		Expect(err).NotTo(HaveOccurred())
		Expect(job.Status).To(Equal("completed"))
		Expect(requests).To(Equal([]string{"/repos/acme/widgets/actions/jobs/10"}))
	})

	It("refreshes the active run without refetching a settled exact job", func() {
		active.Store(true)
		for range 2 {
			run, err := FetchRunJobs(options, 101, RunLogOptions{JobID: 7})
			Expect(err).NotTo(HaveOccurred())
			Expect(run.Status).To(Equal("in_progress"))
			Expect(run.Jobs[0].Status).To(Equal("completed"))
		}
		Expect(requests).To(Equal([]string{
			"/repos/acme/widgets/actions/runs/101", "/repos/acme/widgets/actions/jobs/7", "/repos/acme/widgets/actions/runs/101",
		}))
	})

	It("does not seed a partial jobs result when its total shrinks during pagination", func() {
		incomplete.Store(true)
		_, err := FetchRunJobs(options, 101, RunLogOptions{})
		Expect(err).To(MatchError(ContainSubstring("jobs count fell from 2 to 1")))
		requests = nil
		_, err = FetchJob(options, 101, 10)
		Expect(err).NotTo(HaveOccurred())
		Expect(requests).To(Equal([]string{"/repos/acme/widgets/actions/jobs/10"}))
	})

	It("revalidates a concurrent cold snapshot if the caller's checks contradict it", func(ctx SpecContext) {
		reader, err := newWorkflowReader(options)
		Expect(err).NotTo(HaveOccurred())
		req := reader.request("workflow-runs", "101")
		started, checked, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
		var once sync.Once
		DeferCleanup(func() { once.Do(func() { close(release) }) })
		first := make(chan error, 1)
		go func() {
			_, err := resource.Read(ctx, req, func(resource.LoadContext) (model.WorkflowRun, error) {
				close(started)
				<-release
				return model.WorkflowRun{DatabaseID: 101, Attempt: 1, Status: "completed"}, nil
			})
			first <- err
		}()
		Eventually(started).Should(BeClosed())

		var checks atomic.Int32
		options.Context = tenant.WithMembershipCheck(ctx, func(context.Context, tenant.Scope) error {
			if checks.Add(1) == 2 {
				close(checked)
			}
			return nil
		})
		second := make(chan *model.WorkflowRun, 1)
		secondErr := make(chan error, 1)
		go func() {
			run, err := FetchRunJobs(options, 101, RunLogOptions{Checks: model.StatusChecks{{
				Status: "COMPLETED", DetailsURL: "https://github.com/acme/widgets/actions/runs/101/job/10",
			}}})
			second <- run
			secondErr <- err
		}()
		Eventually(checked).Should(BeClosed())
		once.Do(func() { close(release) })
		Eventually(first).Should(Receive(BeNil()))
		Eventually(secondErr).Should(Receive(BeNil()))
		Eventually(second).Should(Receive(HaveField("Attempt", 2)))
		Expect(requests).To(HaveLen(3))
	})

	It("reads a historical job once without fetching run metadata or the latest job list", func() {
		job, err := FetchJob(options, 101, 7)
		Expect(err).NotTo(HaveOccurred())
		Expect(job.Name).To(Equal("old attempt"))

		again, err := FetchJob(options, 101, 7)
		Expect(err).NotTo(HaveOccurred())
		Expect(again).To(Equal(job))
		Expect(requests).To(Equal([]string{"/repos/acme/widgets/actions/jobs/7"}))
	})

	It("does not seed a job under a mismatched run ID", func() {
		_, err := FetchJob(options, 101, 8)
		Expect(err).To(MatchError(ContainSubstring("belongs to run 999")))
		job, err := FetchJob(options, 999, 8)
		Expect(err).NotTo(HaveOccurred())
		Expect(job.Name).To(Equal("other run"))
		Expect(requests).To(Equal([]string{"/repos/acme/widgets/actions/jobs/8", "/repos/acme/widgets/actions/jobs/8"}))
	})
})
