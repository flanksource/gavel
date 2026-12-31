package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Dashboard re-run of failed jobs", func() {
	It("takes what to re-run from the request body", func() {
		var reruns []string
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reruns = append(reruns, r.Method+" "+r.URL.Path)
			w.WriteHeader(http.StatusCreated)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		GinkgoT().Setenv("GITHUB_TOKEN", "test-token")

		request := httptest.NewRequest(http.MethodPost, "/api/v1/pr/rerun", strings.NewReader(`{"id":"https://github.com/acme/widgets/actions/runs/101"}`))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "application/json")
		recorder := httptest.NewRecorder()
		(&Server{}).Handler().ServeHTTP(recorder, request)

		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		Expect(recorder.Body.String()).To(MatchJSON(`{"repo":"acme/widgets","started":[{"id":101,"url":"https://github.com/acme/widgets/actions/runs/101"}]}`))
		Expect(reruns).To(Equal([]string{"POST /repos/acme/widgets/actions/runs/101/rerun-failed-jobs"}))
	})
})
