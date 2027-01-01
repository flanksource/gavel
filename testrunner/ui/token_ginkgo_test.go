package testui_test

import (
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"

	testui "github.com/flanksource/gavel/testrunner/ui"
)

var _ = Describe("the test UI token", func() {
	const token = "s3cret-token"
	var handler http.Handler

	get := func(target string, decorate func(*http.Request)) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, target, nil)
		if decorate != nil {
			decorate(request)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}

	Context("when configured", func() {
		BeforeEach(func() {
			server := testui.NewServer()
			server.SetToken(token)
			handler = server.Handler()
		})

		It("rejects a request without a token", func() {
			Expect(get("/api/tests", nil).Code).To(Equal(http.StatusUnauthorized))
		})

		It("rejects a wrong bearer token", func() {
			response := get("/api/tests", func(r *http.Request) { r.Header.Set("Authorization", "Bearer wrong") })
			Expect(response.Code).To(Equal(http.StatusUnauthorized))
		})

		It("rejects a wrong query token without setting a cookie", func() {
			response := get("/api/tests?token=wrong", nil)
			Expect(response.Code).To(Equal(http.StatusUnauthorized))
			Expect(response.Result().Cookies()).To(BeEmpty())
		})

		It("serves a request carrying the bearer token", func() {
			response := get("/api/tests", func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+token) })
			Expect(response.Code).To(Equal(http.StatusOK))
		})

		It("turns a query token into an HttpOnly strict cookie the next request is served with", func() {
			first := get("/api/tests?token="+token, nil)
			Expect(first.Code).To(Equal(http.StatusOK))
			cookies := first.Result().Cookies()
			Expect(cookies).To(HaveLen(1))
			Expect(*cookies[0]).To(MatchFields(IgnoreExtras, Fields{
				"Name": Equal(testui.TokenCookie), "Value": Equal(token), "Path": Equal("/"),
				"Secure": BeTrue(), "HttpOnly": BeTrue(), "SameSite": Equal(http.SameSiteStrictMode),
			}))

			second := get("/api/tests", func(r *http.Request) { r.AddCookie(cookies[0]) })
			Expect(second.Code).To(Equal(http.StatusOK))
		})
	})

	It("leaves the UI open when no token is configured", func() {
		handler = testui.NewServer().Handler()
		Expect(get("/api/tests", nil).Code).To(Equal(http.StatusOK))
	})
})
