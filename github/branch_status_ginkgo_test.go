package github

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"github.com/flanksource/gavel/github/resource"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Default branch status collections", func() {
	It("publishes a repository status and rechecks access on a later invocation", func(ctx SpecContext) {
		const repo = "acme/widgets"
		const response = `{"data":{"repository":{"nameWithOwner":"acme/widgets","defaultBranchRef":{"name":"main","target":{"oid":"head"}}}}}`
		var calls atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) > 1 {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			_, _ = io.WriteString(w, response)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts := Options{Context: ctx, Repo: repo, Token: "fixture-token"}
		status, err := FetchDefaultBranchStatus(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(status.HeadSHA).To(Equal("head"))
		request := resource.Request{Name: "repo-branch-status", Scope: opts.readScope(opts.Token), ID: repo, TTL: 30 * time.Second}
		cached, found, err := resource.Peek[RepoBranchStatus](ctx, request)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())
		Expect(cached).To(Equal(status))
		_, err = FetchDefaultBranchStatus(opts)
		Expect(err).To(MatchError(ContainSubstring("403")))
		Expect(calls.Load()).To(Equal(int32(2)))

		canceled, cancel := context.WithCancel(ctx)
		cancel()
		opts.Context = canceled
		_, err = FetchDefaultBranchStatus(opts)
		Expect(err).To(MatchError(context.Canceled))
		Expect(calls.Load()).To(Equal(int32(2)))
	})

	It("retains partial organization status and the rate limit when pagination cannot advance", func(ctx SpecContext) {
		const page = `{"data":{"organization":{"repositories":{"pageInfo":{"hasNextPage":true,"endCursor":"repeat"},"nodes":[{"nameWithOwner":"acme/widgets","defaultBranchRef":{"name":"main","target":{"oid":"head"}}}]}}}}`
		var calls atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) > 2 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("X-RateLimit-Remaining", "31")
			_, _ = io.WriteString(w, page)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts := Options{Context: ctx, Token: "fixture-token"}
		status, limit, err := FetchOrgDefaultBranchStatus(opts, OrgStatusOptions{Org: "acme"})
		Expect(err).To(MatchError(ContainSubstring("cursor did not advance")))
		Expect(status.Repos).To(HaveLen(1))
		Expect(status.Repos[0].Repo).To(Equal("acme/widgets"))
		Expect(limit).NotTo(BeNil())
		Expect(limit.Remaining).To(Equal(31))
		Expect(calls.Load()).To(Equal(int32(2)))
	})
})
