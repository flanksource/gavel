package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/flanksource/gavel/github"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Dashboard re-run failed jobs", func() {
	var reruns []string

	BeforeEach(func() {
		reruns = nil
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reruns = append(reruns, r.Method+" "+r.URL.Path)
			if r.URL.Path == "/repos/acme/widgets/actions/runs/8/rerun-failed-jobs" {
				w.WriteHeader(http.StatusForbidden)
				_, _ = io.WriteString(w, `{"message":"Resource not accessible by integration"}`)
				return
			}
			w.WriteHeader(http.StatusCreated)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
	})

	post := func(body string) *httptest.ResponseRecorder {
		s := &Server{ghOpts: github.Options{Token: "test-token"}, refreshCh: make(chan struct{}, 1)}
		rec := httptest.NewRecorder()
		s.handlePRRerunFailed(rec, httptest.NewRequest(http.MethodPost, "/api/prs/rerun-failed", strings.NewReader(body)))
		return rec
	}

	It("re-runs every listed run's failed jobs", func() {
		rec := post(`{"repo":"acme/widgets","number":36,"runIds":[4,5]}`)
		Expect([]any{rec.Code, reruns}).To(Equal([]any{http.StatusOK, []string{
			"POST /repos/acme/widgets/actions/runs/4/rerun-failed-jobs",
			"POST /repos/acme/widgets/actions/runs/5/rerun-failed-jobs",
		}}))
	})

	It("attempts every run and reports the one GitHub refused", func() {
		rec := post(`{"repo":"acme/widgets","number":36,"runIds":[8,5]}`)
		Expect(rec.Code).To(Equal(http.StatusBadGateway))
		Expect(rec.Body.String()).To(ContainSubstring("run 8: HTTP 403"))
		Expect(reruns).To(HaveLen(2))
	})

	DescribeTable("rejects incomplete requests without calling GitHub",
		func(body string) {
			Expect(post(body).Code).To(Equal(http.StatusBadRequest))
			Expect(reruns).To(BeEmpty())
		},
		Entry("malformed json", `{nope`),
		Entry("no runs", `{"repo":"acme/widgets","number":36,"runIds":[]}`),
		Entry("no PR number", `{"repo":"acme/widgets","runIds":[4]}`),
	)
})
