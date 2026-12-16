package azuredevops

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/flanksource/gavel/pr/comment"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR comment images", func() {
	It("uploads raw Azure attachments under the PR and publishes a thread", func(ctx SpecContext) {
		client := testClient(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			body, err := io.ReadAll(r.Body)
			Expect(err).NotTo(HaveOccurred())
			switch {
			case r.Method == "GET":
				fmt.Fprint(w, fixtureRepository)
			case strings.HasSuffix(r.URL.Path, "/repo-id/pullrequests/27/attachments/logo.png"):
				Expect(r.Method).To(Equal("POST"))
				Expect(r.Header.Get("Content-Type")).To(Equal("application/octet-stream"))
				Expect(string(body)).To(Equal("image bytes"))
				fmt.Fprint(w, `{"url":"https://example.org/logo.png"}`)
			case strings.HasSuffix(r.URL.Path, "/repo-id/pullrequests/27/threads"):
				Expect(string(body)).To(ContainSubstring("![Logo](https://example.org/logo.png)"))
				fmt.Fprint(w, `{"id":7,"status":"active","comments":[{"id":11,"content":"body","commentType":"text"}]}`)
			default:
				Fail(r.URL.Path)
			}
		})
		target := client.CommentTarget(27)
		link, err := target.Upload(ctx, comment.Image{Name: "logo.png", Data: []byte("image bytes")})
		Expect(err).NotTo(HaveOccurred())
		Expect(target.Post(ctx, "![Logo]("+link+")")).To(HaveSuffix("?discussionId=7"))
	})
})
