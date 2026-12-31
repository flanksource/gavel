package github

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("GitHub resource reads", func() {
	DescribeTable("recognizes incomplete reads as transient", func(err error) {
		Expect(transientRESTError(err)).NotTo(BeEmpty())
	}, Entry("client timeout on a live caller", &url.Error{Op: "Get", Err: context.DeadlineExceeded}), Entry("truncated body", io.ErrUnexpectedEOF))

	It("caches diff and author independently for the same commit without HTTP validators", func() {
		var calls atomic.Int32
		sha := strings.Repeat("a", 40)
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			if r.Header.Get("If-None-Match") != "" {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			w.Header().Set("ETag", `"same"`)
			if r.Header.Get("Accept") == "application/vnd.github.diff" {
				fmt.Fprint(w, "diff --git a/x b/x")
				return
			}
			fmt.Fprintf(w, `{"sha":%q,"author":{"login":"alice"}}`, sha)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts := Options{Token: "test", Repo: "acme/widgets"}
		for range 2 {
			diff, err := FetchCommitDiff(opts, sha)
			Expect(err).NotTo(HaveOccurred())
			Expect(diff.Diff).To(Equal("diff --git a/x b/x"))
			Expect(commitAuthor(GinkgoT().Context(), opts, sha)).To(Equal("alice"))
		}
		Expect(calls.Load()).To(Equal(int32(2)))
	})

	It("invalidates all unversioned patches for one pull request while retaining other requests", func(ctx SpecContext) {
		var calls atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `[{"filename":"example.txt","patch":"@@ -1 +1 @@\n-old\n+version %d"}]`, calls.Add(1))
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts := Options{Context: ctx, Token: "test", Repo: "acme/widgets"}
		first := PRFilePatchRequest{Number: 1, Filename: "example.txt"}
		second := PRFilePatchRequest{Number: 2, Filename: "example.txt"}
		for _, request := range []PRFilePatchRequest{first, second, first} {
			_, err := FetchPRFilePatch(opts, request)
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(calls.Load()).To(Equal(int32(2)))
		Expect(InvalidatePRFilePatches(opts, 1)).To(Succeed())
		updated, err := FetchPRFilePatch(opts, first)
		Expect(err).NotTo(HaveOccurred())
		unchanged, err := FetchPRFilePatch(opts, second)
		Expect(err).NotTo(HaveOccurred())
		Expect(updated.Diff).To(ContainSubstring("+version 3"))
		Expect(unchanged.Diff).To(ContainSubstring("+version 2"))
		Expect(calls.Load()).To(Equal(int32(3)))
	})

	It("validates cold versioned patches and reloads them when the base changes", func(ctx SpecContext) {
		base := strings.Repeat("a", 40)
		newBase := strings.Repeat("b", 40)
		head := strings.Repeat("c", 40)
		var changed atomic.Bool
		var patches, revisions atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			current := base
			if changed.Load() {
				current = newBase
			}
			if strings.HasSuffix(r.URL.Path, "/files") {
				patches.Add(1)
				fmt.Fprintf(w, `[{"filename":"example.txt","patch":%q}]`, "@@ -1 +1 @@\n-old\n+"+current)
				return
			}
			revisions.Add(1)
			fmt.Fprintf(w, `{"data":{"repository":{"pullRequest":{"number":1,"baseRef":{"target":{"oid":%q}},"headRefOid":%q}}}}`, current, head)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts := Options{Context: ctx, Token: "test", Repo: "acme/widgets"}
		request := PRFilePatchRequest{Number: 1, Filename: "example.txt", BaseSHA: base, HeadSHA: head}
		for range 2 {
			payload, err := FetchPRFilePatch(opts, request)
			Expect(err).NotTo(HaveOccurred())
			Expect(payload.Diff).To(ContainSubstring("+" + base))
		}
		Expect(patches.Load()).To(Equal(int32(1)))
		Expect(revisions.Load()).To(Equal(int32(1)))

		changed.Store(true)
		Expect(InvalidatePRFilePatches(opts, request.Number)).To(Succeed())
		_, err := FetchPRFilePatch(opts, request)
		Expect(err).To(MatchError(ContainSubstring("pull request revisions changed")))
		request.BaseSHA = newBase
		payload, err := FetchPRFilePatch(opts, request)
		Expect(err).NotTo(HaveOccurred())
		Expect(payload.Diff).To(ContainSubstring("+" + newBase))
	})

	It("keeps an invalidated in-flight patch from replacing its successor", func(ctx SpecContext) {
		var calls atomic.Int32
		started, release := make(chan struct{}), make(chan struct{})
		finish := sync.OnceFunc(func() { close(release) })
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			version := calls.Add(1)
			if version == 1 {
				close(started)
				select {
				case <-release:
				case <-r.Context().Done():
					return
				}
			}
			fmt.Fprintf(w, `[{"filename":"example.txt","patch":"@@ -1 +1 @@\n-old\n+version %d"}]`, version)
		}))
		DeferCleanup(api.Close)
		DeferCleanup(finish)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts := Options{Context: ctx, Token: "test", Repo: "acme/widgets"}
		request := PRFilePatchRequest{Number: 1, Filename: "example.txt"}
		done := make(chan error, 1)
		go func() {
			_, err := FetchPRFilePatch(opts, request)
			done <- err
		}()
		Eventually(started).Should(BeClosed())
		Expect(InvalidatePRFilePatches(opts, request.Number)).To(Succeed())
		payload, err := FetchPRFilePatch(opts, request)
		Expect(err).NotTo(HaveOccurred())
		Expect(payload.Diff).To(ContainSubstring("+version 2"))
		finish()
		Eventually(done).Should(Receive(Succeed()))
		payload, err = FetchPRFilePatch(opts, request)
		Expect(err).NotTo(HaveOccurred())
		Expect(payload.Diff).To(ContainSubstring("+version 2"))
		Expect(calls.Load()).To(Equal(int32(2)))
	})

	It("revalidates a pull request before returning permission-sensitive details", func(ctx SpecContext) {
		var requests atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch requests.Add(1) {
			case 1:
				fmt.Fprint(w, `{"data":{"repository":{"pullRequest":{"number":7,"title":"Ready to merge","mergeStateStatus":"CLEAN"}}}}`)
			case 2:
				w.Header().Set("X-RateLimit-Remaining", "0")
				// The window is over, so the next read may ask again.
				w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Unix(), 10))
				w.WriteHeader(http.StatusForbidden)
			default:
				w.WriteHeader(http.StatusForbidden)
			}
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts := Options{Context: ctx, Token: "test", Repo: "acme/widgets"}
		pr, err := FetchPR(opts, 7)
		Expect(err).NotTo(HaveOccurred())
		Expect(pr.MergeState).To(Equal("CLEAN"))
		pr, err = FetchPR(opts, 7)
		Expect(err).To(MatchError(ContainSubstring("status 403")))
		Expect(err).NotTo(MatchError(ErrPRUnavailable))
		Expect(pr).To(BeNil())
		pr, err = FetchPR(opts, 7)
		Expect(err).To(MatchError(ErrPRUnavailable))
		Expect(pr).To(BeNil())
	})

	It("revalidates a hosted branch's open pull request and preserves its base", func(ctx SpecContext) {
		var requests atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("head") != "acme:feature/read-cache" || r.URL.Query().Get("state") != "open" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if requests.Add(1) > 1 {
				fmt.Fprint(w, `[]`)
				return
			}
			fmt.Fprint(w, `[{"number":7,"base":{"ref":"main"}}]`)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts := Options{Context: ctx, Token: "test", Repo: "acme/widgets"}
		pr, err := OpenPRFrom(opts, "feature/read-cache")
		Expect(err).NotTo(HaveOccurred())
		Expect(pr.Base).To(Equal("main"))
		pr, err = OpenPRFrom(opts, "feature/read-cache")
		Expect(err).NotTo(HaveOccurred())
		Expect(pr).To(BeNil())
	})
})
