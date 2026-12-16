package github

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/flanksource/gavel/pr/comment"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR comment images", func() {
	It("never follows a redirect with attachment bytes", func(ctx SpecContext) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/user-attachments/assets" {
				http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
				return
			}
			fmt.Fprint(w, `{"url":"https://example.org/logo.png"}`)
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		api := CommentAPI{Options: Options{Repo: "acme/demo", Token: "fixture-token"}}
		Expect(api.request(ctx, http.MethodPost, "/user-attachments/assets", comment.Image{Data: []byte("image")}, nil)).To(HaveOccurred())
	})
	It("uploads GitHub user attachments using the base repository ID before commenting", func(ctx SpecContext) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			body, err := io.ReadAll(r.Body)
			Expect(err).NotTo(HaveOccurred())
			switch r.URL.Path {
			case "/repos/acme/demo/pulls/27":
				fmt.Fprint(w, `{"base":{"repo":{"id":321}}}`)
			case "/user-attachments/assets":
				Expect(r.URL.Query().Get("repository_id")).To(Equal("321"))
				Expect(r.URL.Query().Get("name")).To(Equal("logo.png"))
				Expect(r.Header.Get("Content-Type")).To(Equal("image/png"))
				Expect(r.Header.Get("Accept")).To(Equal("application/json"))
				Expect(string(body)).To(Equal("image bytes"))
				fmt.Fprint(w, `{"url":"https://example.org/logo.png"}`)
			case "/repos/acme/demo/issues/27/comments":
				Expect(string(body)).To(ContainSubstring("![Logo](https://example.org/logo.png)"))
				fmt.Fprint(w, `{"id":7,"html_url":"https://github.com/acme/demo/pull/27#issuecomment-7"}`)
			default:
				Fail(r.URL.Path)
			}
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		api := CommentAPI{Options: Options{Repo: "acme/demo", Token: "fixture-token"}}
		target := api.CommentTarget(27)
		link, err := target.Upload(ctx, comment.Image{Name: "logo.png", MediaType: "image/png", Data: []byte("image bytes")})
		Expect(err).NotTo(HaveOccurred())
		Expect(target.Post(ctx, "![Logo]("+link+")")).To(HaveSuffix("#issuecomment-7"))
	})
})
