package github

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/pr/model"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type attemptTransport struct {
	attempt int
	jobs    []string
}

func (t *attemptTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	const runPath = "/repos/acme/widgets/actions/runs/101"
	w := httptest.NewRecorder()
	switch req.URL.Path {
	case runPath:
		fmt.Fprintf(w, `{"id":101,"status":"completed","run_attempt":%d}`, t.attempt)
	case fmt.Sprintf("%s/attempts/%d/jobs", runPath, t.attempt):
		t.jobs = append(t.jobs, req.URL.Path)
		fmt.Fprintf(w, `{"total_count":1,"jobs":[{"id":%d,"run_id":101,"status":"completed"}]}`, 100+t.attempt)
	default:
		return nil, fmt.Errorf("unexpected request %s", req.URL)
	}
	return w.Result(), nil
}

var _ = Describe("Workflow attempt jobs", func() {
	var opts Options
	var transport *attemptTransport
	BeforeEach(func() {
		GinkgoT().Setenv("GAVEL_DB", "off")
		store, err := cache.Open()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		opts = Options{Repo: "acme/widgets", Token: uuid.NewString(), Cache: store}
		transport = &attemptTransport{attempt: 1}
		original := readClient.Transport
		DeferCleanup(func() { readClient.Transport = original })
		readClient.Transport = transport
	})

	It("reuses completed jobs when revalidating the same attempt and fetches the next attempt", func() {
		for _, attempt := range []int{1, 1, 2} {
			transport.attempt = attempt
			run, err := FetchRunJobs(opts, 101, RunLogOptions{Revalidate: true})
			Expect(err).NotTo(HaveOccurred())
			Expect(run.Jobs).To(HaveExactElements(HaveField("DatabaseID", int64(100+attempt))))
		}
		Expect(transport.jobs).To(Equal([]string{
			"/repos/acme/widgets/actions/runs/101/attempts/1/jobs",
			"/repos/acme/widgets/actions/runs/101/attempts/2/jobs",
		}))
	})

	It("reloads jobs when checks contradict a completed attempt", func() {
		_, err := FetchRunJobs(opts, 101, RunLogOptions{})
		Expect(err).NotTo(HaveOccurred())
		_, err = FetchRunJobs(opts, 101, RunLogOptions{Checks: model.StatusChecks{{
			Status: "COMPLETED", DetailsURL: "https://github.com/acme/widgets/actions/runs/101/job/999",
		}}})
		Expect(err).NotTo(HaveOccurred())
		Expect(transport.jobs).To(HaveLen(2))
	})
})
