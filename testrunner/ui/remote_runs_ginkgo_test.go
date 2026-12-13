package testui

import (
	"net/http"
	"net/http/httptest"
	"net/url"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("remote query pages", func() {
	It("reads the builder's profile schema without granting access to unrelated APIs", func() {
		builder := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/query/run/api/openapi.json" || r.Header.Get("Authorization") != "Bearer run-token" {
				http.Error(w, "unexpected proxy request", http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer builder.Close()
		upstream, err := url.Parse(builder.URL + "/query/run")
		Expect(err).NotTo(HaveOccurred())
		proxy := remoteTraceProxy(upstream, "run-token")
		status := func(method, path string) int {
			response := httptest.NewRecorder()
			proxy.ServeHTTP(response, httptest.NewRequest(method, path, nil))
			return response.Code
		}
		Expect(status(http.MethodGet, "/api/openapi.json")).To(Equal(http.StatusOK))
		Expect(status(http.MethodPost, "/api/openapi.json")).To(Equal(http.StatusNotFound))
		Expect(status(http.MethodGet, "/api/openapi.json/other")).To(Equal(http.StatusNotFound))
	})
})
