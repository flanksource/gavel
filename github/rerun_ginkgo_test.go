package github

import (
	"net/http"
	"net/http/httptest"

	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("RerunJobs", func() {
	send := func(status int, in model.RerunInput) (string, error) {
		var called string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = r.Method + " " + r.URL.Path
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"message":"This workflow is already running"}`))
		}))
		defer server.Close()
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		err := RerunJobs(Options{Token: "tok", Repo: "acme/widgets"}, in)
		return called, err
	}

	DescribeTable("posts to the endpoint of what it reruns", func(in model.RerunInput, path string) {
		called, err := send(http.StatusCreated, in)
		Expect(err).NotTo(HaveOccurred())
		Expect(called).To(Equal("POST /repos/acme/widgets/actions/" + path))
	},
		Entry("failed jobs", model.RerunInput{RunID: 7}, "runs/7/rerun-failed-jobs"),
		Entry("every job", model.RerunInput{RunID: 7, All: true}, "runs/7/rerun"),
		Entry("one job", model.RerunInput{RunID: 7, JobID: 8}, "jobs/8/rerun"),
	)

	It("returns GitHub's refusal and what a rerun needs", func() {
		_, err := send(http.StatusForbidden, model.RerunInput{RunID: 7})
		Expect(err).To(MatchError(And(ContainSubstring("already running"), ContainSubstring("write access to Actions"))))
	})
})
