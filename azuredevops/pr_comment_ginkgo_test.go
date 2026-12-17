package azuredevops

import (
	"context"
	"fmt"
	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/gavel/pr/comment"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"io"
	"net/http"
	"strings"
)

type commentTransport func(*http.Request) (*http.Response, error)

func (f commentTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type commentProvider struct{ git.Provider }

func (commentProvider) CommentPullRequest(_ context.Context, repo git.RepoURL, number int, body string) (string, error) {
	Expect(repo.Name).To(Equal("site"))
	Expect(number).To(Equal(27))
	Expect(body).To(Equal("![Logo](https://example.org/logo.png)"))
	return "https://example.org/pullrequest/27?discussionId=7", nil
}

var _ = Describe("PR comment images", func() {
	It("uploads a binary attachment using the owning connection and posts through the repository provider", func(ctx SpecContext) {
		repo, err := git.ParseRepoURL("https://dev.azure.com/acme/web/_git/site", "")
		Expect(err).NotTo(HaveOccurred())
		previousFind := FindConnection
		DeferCleanup(func() { FindConnection = previousFind })
		FindConnection = func(context.Context, git.RepoURL) (*models.Connection, error) { return nil, nil }
		GinkgoT().Setenv("AZURE_DEVOPS_EXT_PAT", "example")
		previous := http.DefaultTransport
		DeferCleanup(func() { http.DefaultTransport = previous })
		http.DefaultTransport = commentTransport(func(r *http.Request) (*http.Response, error) {
			defer GinkgoRecover()
			Expect(r.URL.Path).To(Equal("/acme/web/_apis/git/repositories/site/pullrequests/27/attachments/logo.png"))
			Expect(r.Method).To(Equal(http.MethodPost))
			Expect(r.Header.Get("Content-Type")).To(Equal("application/octet-stream"))
			_, pass, ok := r.BasicAuth()
			Expect(ok).To(BeTrue())
			Expect(pass).To(Equal("example"))
			data, err := io.ReadAll(r.Body)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(data)).To(Equal("image bytes"))
			return &http.Response{StatusCode: 201, Body: io.NopCloser(strings.NewReader(`{"url":"https://example.org/logo.png"}`))}, nil
		})
		target := CommentTarget(&git.Repository{URL: repo, Provider: commentProvider{}}, 27)
		link, err := target.Upload(ctx, comment.Image{Name: "logo.png", Data: []byte("image bytes")})
		Expect(err).NotTo(HaveOccurred())
		Expect(target.Post(ctx, fmt.Sprintf("![Logo](%s)", link))).To(HaveSuffix("?discussionId=7"))
	})
})
