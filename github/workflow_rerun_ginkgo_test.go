package github

import (
	"io"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("RerunFailedJobs", func() {
	const repo, runID = "acme/widgets", int64(4317)
	var status int
	var requests []string

	BeforeEach(func() {
		requests = nil
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests = append(requests, r.Method+" "+r.URL.Path+" "+r.Header.Get("Authorization"))
			w.WriteHeader(status)
			if status != http.StatusCreated {
				_, _ = io.WriteString(w, `{"message":"This workflow run is not completed"}`)
			}
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
	})

	It("posts to the run's rerun-failed-jobs endpoint with the token", func(ctx SpecContext) {
		status = http.StatusCreated
		Expect(RerunFailedJobs(ctx, Options{Token: "test-token"}, repo, runID)).To(Succeed())
		Expect(requests).To(Equal([]string{"POST /repos/acme/widgets/actions/runs/4317/rerun-failed-jobs Bearer test-token"}))
	})

	It("returns GitHub's refusal with its status and message", func(ctx SpecContext) {
		status = http.StatusForbidden
		err := RerunFailedJobs(ctx, Options{Token: "test-token"}, repo, runID)
		Expect(err).To(MatchError(ContainSubstring("HTTP 403: {\"message\":\"This workflow run is not completed\"}")))
	})

	DescribeTable("rejects invalid input before calling GitHub",
		func(ctx SpecContext, repo string, runID int64, message string) {
			Expect(RerunFailedJobs(ctx, Options{Token: "test-token"}, repo, runID)).To(MatchError(ContainSubstring(message)))
			Expect(requests).To(BeEmpty())
		},
		Entry("repo without owner", "widgets", int64(1), "repo must be owner/name"),
		Entry("zero run ID", "acme/widgets", int64(0), "run ID must be positive"),
	)
})
