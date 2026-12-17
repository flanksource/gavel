package entity

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/prwatch"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// watch is a pr status call through the real provider, as an MCP caller makes it.
func watch(ctx context.Context, ref string, opts StatusOptions) (*Status, error) {
	if opts.Interval == "" {
		opts.Interval = "1ms"
	}
	return Deps{}.withDefaults().status(entity.ContextWithOperationSurface(ctx, "mcp"), ref, opts)
}

const (
	jobURL      = "https://github.com/acme/widgets/actions/runs/101/job/"
	runURL      = "https://github.com/acme/widgets/actions/runs/101"
	lintJobLogs = "/repos/acme/widgets/actions/jobs/8/logs"
)

var _ = Describe("Actions URL status", func() {
	var requests []string
	var polls int
	BeforeEach(func() {
		requests, polls = nil, 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests = append(requests, r.URL.Path)
			switch r.URL.Path {
			case "/repos/acme/widgets/actions/runs/101":
				fmt.Fprint(w, `{"id":101,"name":"CI","status":"in_progress","head_sha":"abc123","head_branch":"main","pull_requests":[]}`)
			case "/repos/acme/widgets/actions/runs/101/jobs":
				polls++
				status, conclusion := "in_progress", ""
				if polls > 1 {
					status, conclusion = "completed", "success"
				}
				fmt.Fprintf(w, `{"total_count":2,"jobs":[{"id":7,"run_id":101,"name":"build","status":%q,"conclusion":%q},{"id":8,"run_id":101,"name":"lint","status":"completed","conclusion":"failure"}]}`, status, conclusion)
			case "/repos/acme/widgets/actions/jobs/7":
				polls++
				status, conclusion := "in_progress", ""
				if polls > 1 {
					status, conclusion = "completed", "success"
				}
				fmt.Fprintf(w, `{"id":7,"run_id":101,"name":"build","status":%q,"conclusion":%q}`, status, conclusion)
			case "/repos/acme/widgets/actions/jobs/8":
				fmt.Fprint(w, `{"id":8,"run_id":101,"name":"lint","status":"completed","conclusion":"failure","steps":[{"name":"Run ./action","number":1,"status":"completed","conclusion":"failure"},{"name":"Post Run ./action","number":2,"status":"completed","conclusion":"success"}]}`)
			case "/repos/acme/widgets/actions/jobs/8/logs":
				fmt.Fprint(w, `##[group]Run ./action
shell: bash
##[endgroup]
opening output
##[start-action display=Lint workspace;id=lint]
##[group]Diagnostics
early lint output
##[error]Process completed with exit code 1.
checking workspace
lint failed: invalid configuration
##[endgroup]
##[end-action id=lint;outcome=failure]
Post job cleanup.
##[start-action display=Lint workspace;id=lint]
post-action output
##[end-action id=lint;outcome=success]
##[group]Post Run ./action
cleanup output
##[endgroup]
`)
			default:
				http.Error(w, "unexpected request", http.StatusNotFound)
			}
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		GinkgoT().Setenv("GITHUB_TOKEN", "test-token")
		GinkgoT().Setenv("GAVEL_DB", "off")
	})

	It("follows a main-branch job without resolving a PR or waiting for siblings", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		status, err := watch(ctx, jobURL+"7", StatusOptions{Follow: true})
		Expect(err).NotTo(HaveOccurred())
		Expect(status.PR).To(BeNil())
		Expect(status.Runs[101].Jobs).To(HaveLen(1))
		Expect(status.Runs[101].Jobs[0].DatabaseID).To(Equal(int64(7)))
		Expect(polls).To(Equal(2))
		Expect(status.Failure()).NotTo(HaveOccurred())
		Expect(requests).NotTo(ContainElement(ContainSubstring("/pulls")))
		Expect(requests).NotTo(ContainElement(runURL[len("https://github.com"):] + "/jobs"))
	})

	It("is not green for a run URL containing a failed job", func() {
		status, err := watch(GinkgoT().Context(), runURL, StatusOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(status.Failure()).To(MatchError("the Actions run is not green"))
	})

	It("fails with the provider's reason when the URL's job is absent from the run", func() {
		_, err := watch(GinkgoT().Context(), jobURL+"999", StatusOptions{})
		Expect(err).To(MatchError(ContainSubstring("jobs/999: status 404")))
	})

	It("fetches only the linked job's logs and renders their grouped step and job tails", func() {
		status, err := watch(GinkgoT().Context(), jobURL+"8", StatusOptions{Logs: true, TailLogs: 2})
		Expect(err).NotTo(HaveOccurred())
		Expect(requests).To(ContainElement(lintJobLogs))
		Expect(status.Runs[101].Jobs[0].Steps[0].Logs).To(Equal("checking workspace\nlint failed: invalid configuration"))
		payload, err := json.Marshal(status.PRWatchResult)
		Expect(err).NotTo(HaveOccurred())
		var decoded prwatch.PRWatchResult
		Expect(json.Unmarshal(payload, &decoded)).To(Succeed())
		Expect(decoded.Pretty().String()).To(MatchRegexp(`(?s)Lint workspace.*Diagnostics.*lint failed: invalid configuration.*Log tail.*cleanup output`))
	})

	It("refuses a run whose commit is not --head-sha", func() {
		_, err := watch(GinkgoT().Context(), runURL, StatusOptions{HeadSHA: strings.Repeat("f", 40)})
		Expect(err).To(HaveOccurred())
	})

	DescribeTable("rejects PR-only options before fetching a run", func(opts StatusOptions, flag string) {
		_, err := watch(GinkgoT().Context(), jobURL+"7", opts)
		Expect(err).To(MatchError(ContainSubstring(flag)))
		Expect(requests).To(BeEmpty())
	},
		Entry("whole PR", StatusOptions{WholePR: true}, "--whole-pr"),
		Entry("comments", StatusOptions{Comments: []string{"@reviewer"}}, "--comments"),
		Entry("merge rules", StatusOptions{Rules: true}, "--rules"),
	)
})
