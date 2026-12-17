package ui

import (
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("website comment setup", func() {
	It("serves both setup entry points as comment routes", func() {
		for _, path := range []string{"/review/", "/comments/setup?method=extension&step=1"} {
			req, ok := parseRouteRequest(httptest.NewRequest(http.MethodGet, path, nil))
			Expect(ok).To(BeTrue())
			Expect(req.Tab).To(Equal(viewTabComments))
			Expect(req.IsExport).To(BeFalse())
		}
	})

	It("proxies review artifacts from Vite's public directory in development", func() {
		s := &Server{}
		s.SetDevProxy(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Path", r.URL.Path)
		}))
		response := httptest.NewRecorder()
		s.handleDevRoute(response, httptest.NewRequest(http.MethodGet, "/_assets/review/web.html", nil))
		Expect(response.Header().Get("X-Path")).To(Equal("/review/web.html"))
	})
})
