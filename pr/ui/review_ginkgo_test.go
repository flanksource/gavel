package ui

import (
	"net/http"
	"net/http/httptest"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("website comment setup", func() {
	get := func(handler http.Handler, path string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		return response
	}
	served := func(hosted bool) *Server {
		s := &Server{hosted: hosted}
		Expect(s.SetAssets(fstest.MapFS{
			"prui.js": {Data: []byte("export {}")}, "prui.css": {Data: []byte("a{}")}, "review/web.html": {Data: []byte("panel")},
		})).To(Succeed())
		return s
	}
	paths := []string{"/review/", "/comments/setup?method=extension&step=1"}

	It("serves the setup pages and the panel from a local dashboard", func() {
		s := served(false)
		for _, path := range paths {
			Expect(get(http.HandlerFunc(s.handleRoute), path).Code).To(Equal(http.StatusOK), path)
		}
		Expect(get(s.assetsHandler(), "/_assets/review/web.html").Body.String()).To(Equal("panel"))
	})

	It("serves neither from a hosted dashboard", func() {
		s := served(true)
		for _, path := range paths {
			Expect(get(http.HandlerFunc(s.handleRoute), path).Code).To(Equal(http.StatusNotFound), path)
		}
		for _, path := range []string{"/_assets/review/web.html", "/_assets/review", "/_assets/chunks/../review/web.html"} {
			Expect(get(s.assetsHandler(), path).Code).To(Equal(http.StatusNotFound), path)
		}
		Expect(get(s.assetsHandler(), "/_assets/prui.js").Code).To(Equal(http.StatusOK))
	})

	It("proxies the built panel from Vite's root in development", func() {
		s := &Server{}
		s.SetDevProxy(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Path", r.URL.Path)
		}))
		Expect(get(http.HandlerFunc(s.handleDevRoute), "/_assets/review/web.html").Header().Get("X-Path")).To(Equal("/dist/review/web.html"))
	})
})
