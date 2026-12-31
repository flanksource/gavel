package github

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// loading is the context a collection hands its loader, for specs of the reads
// loaders share.
func loading(ctx context.Context) (load resource.LoadContext) {
	Expect(resource.Stream(ctx, func(ctx resource.LoadContext) error { load = ctx; return nil })).To(Succeed())
	return load
}

var _ = Describe("GitHub rate limits", func() {
	var (
		mu       sync.Mutex
		requests []string
		counters map[string]int // remaining, by route suffix
		reset    time.Time
		opts     Options
	)
	const run = `{"id":101,"run_attempt":1,"name":"CI","status":"in_progress"}`
	count := func(suffix string) (n int) {
		mu.Lock()
		defer mu.Unlock()
		for _, r := range requests {
			if strings.HasSuffix(r, suffix) {
				n++
			}
		}
		return n
	}
	exhaust := func(suffix string) { mu.Lock(); defer mu.Unlock(); counters[suffix] = 0 }

	BeforeEach(func() {
		requests, reset = nil, time.Now().Add(10*time.Minute).Truncate(time.Second)
		counters = map[string]int{"/runs/101": 4000, "/jobs": 4829, "/artifacts": 4829}
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			defer mu.Unlock()
			requests = append(requests, r.URL.Path)
			for suffix, remaining := range counters {
				if !strings.HasSuffix(r.URL.Path, suffix) {
					continue
				}
				// Both counters call themselves "core".
				w.Header().Set("X-RateLimit-Resource", "core")
				w.Header().Set("X-RateLimit-Limit", "5000")
				w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
				w.Header().Set("X-RateLimit-Used", strconv.Itoa(5000-remaining))
				w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
				if remaining == 0 {
					w.WriteHeader(http.StatusForbidden)
					fmt.Fprintf(w, `{"message":"API rate limit exceeded, request ID %d"}`, len(requests))
					return
				}
			}
			switch {
			case strings.HasSuffix(r.URL.Path, "/artifacts"):
				fmt.Fprint(w, `{"total_count":0,"artifacts":[]}`)
			case strings.HasSuffix(r.URL.Path, "/jobs"):
				fmt.Fprint(w, `{"total_count":0,"jobs":[]}`)
			default:
				w.Header().Set("ETag", `"v1"`)
				if r.Header.Get("If-None-Match") == `"v1"` {
					w.WriteHeader(http.StatusNotModified)
					return
				}
				fmt.Fprint(w, run)
			}
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts = Options{Context: GinkgoT().Context(), Token: "test", Repo: "acme/widgets"}
	})

	It("stops asking for runs once their counter is spent, while artifacts stay available", func() {
		exhaust("/runs/101")
		_, err := FetchRunJobs(opts, 101, RunLogOptions{})
		Expect(err).To(MatchError(ContainSubstring("rate limit reached")))
		Expect(err).NotTo(MatchError(ContainSubstring("request ID")), "a refusal reads the same each time")
		Expect(RetryAt(err)).To(BeTemporally("==", reset))
		var first string
		for range 5 {
			_, err = FetchRunJobs(opts, 101, RunLogOptions{Revalidate: true})
			Expect(RetryAt(err)).To(BeTemporally("==", reset))
			if first == "" {
				first = err.Error()
			}
			Expect(err).To(MatchError(first))
		}
		Expect(count("/runs/101")).To(Equal(1))

		_, err = FindRunGavelArtifacts(opts, []int64{101})
		Expect(err).NotTo(HaveOccurred())
		Expect(count("/artifacts")).To(Equal(1))
	})

	It("keeps the first GraphQL Retry-After deadline", func() {
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", reset.UTC().Format(http.TimeFormat))
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		_, _, err := readGraphQL(loading(opts.Context), opts.Token, graphqlEndpoint(), "search", "{ viewer { login } }", nil)
		Expect(RetryAt(err)).To(BeTemporally("==", reset))
	})

	It("uses the observed secondary cooldown when primary quota remains", func() {
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("X-RateLimit-Limit", "5000")
			w.Header().Set("X-RateLimit-Remaining", "4000")
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		_, _, first := readGraphQL(loading(opts.Context), opts.Token, graphqlEndpoint(), "search", "{ viewer { login } }", nil)
		_, _, blocked := readGraphQL(loading(opts.Context), opts.Token, graphqlEndpoint(), "search", "{ viewer { login } }", nil)
		Expect(RetryAt(first)).To(BeTemporally(">", time.Now()))
		Expect(RetryAt(first)).To(BeTemporally("<", reset))
		Expect(RetryAt(first)).To(BeTemporally("==", RetryAt(blocked)))
	})

	It("shares an installation budget across rotating tokens", func() {
		opts.installationID = 42
		opts.TokenSource = func() (string, error) { return "first", nil }
		exhaust("/runs/101")
		_, err := FetchRunJobs(opts, 101, RunLogOptions{})
		Expect(err).To(HaveOccurred())
		opts.TokenSource = func() (string, error) { return "second", nil }
		Expect(RateLimits(opts)).To(HaveLen(1))
		_, err = FetchRunJobs(opts, 101, RunLogOptions{})
		Expect(RetryAt(err)).To(BeTemporally("==", reset))
		Expect(count("/runs/101")).To(Equal(1))
		opts.installationID++
		Expect(RateLimits(opts)).To(BeEmpty())
	})

	DescribeTable("reports only on-demand reserve blocks", func(remaining int, blocked bool) {
		counters["/runs/101"] = remaining
		_, err := FetchRunJobs(opts, 101, RunLogOptions{})
		Expect(err).NotTo(HaveOccurred())
		budgets, err := RateLimits(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(budgets[0].BlockedUntil == reset.Unix()).To(Equal(blocked))
	}, Entry("foreground", 100, true), Entry("scheduled only", 500, false))

	It("serves the last run as stale while its counter is spent", func() {
		_, err := FetchRunJobs(opts, 101, RunLogOptions{})
		Expect(err).NotTo(HaveOccurred())
		exhaust("/runs/101")
		for range 3 {
			held, err := FetchRunJobs(opts, 101, RunLogOptions{Revalidate: true})
			Expect(err).NotTo(HaveOccurred())
			Expect(held.Name).To(Equal("CI"))
			Expect(held.Stale).To(ContainSubstring("rate limit"))
		}
		Expect(count("/runs/101")).To(Equal(2))
	})

	It("shares one read of an unfinished run between background refreshes, and revalidates it with its ETag", func() {
		scheduled := opts
		scheduled.Context = limit.WithPriority(opts.Context, limit.Scheduled)
		for range 3 {
			_, err := FetchRunJobs(scheduled, 101, RunLogOptions{Checks: model.StatusChecks{
				{Status: "IN_PROGRESS", DetailsURL: "https://github.com/acme/widgets/actions/runs/101"},
			}})
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(count("/runs/101")).To(Equal(1))
		again, err := FetchRunJobs(opts, 101, RunLogOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(count("/runs/101")).To(Equal(2))
		Expect(again.Name).To(Equal("CI"), "an unchanged answer has no body of its own")
	})

	It("reports the tightest budget first and never another account's", func() {
		_, err := FetchRunJobs(opts, 101, RunLogOptions{})
		Expect(err).NotTo(HaveOccurred())
		exhaust("/runs/101")
		_, _ = FetchRunJobs(opts, 101, RunLogOptions{Revalidate: true})
		limits, err := RateLimits(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(limits).To(Equal([]RateLimit{
			{Class: "actions/runs/*", Resource: "core", Limit: 5000, Used: 5000, Reset: reset.Unix(), BlockedUntil: reset.Unix()},
			{Class: "actions/runs/*/attempts/*/jobs", Resource: "core", Limit: 5000, Remaining: 4829, Used: 171, Reset: reset.Unix()},
		}))
		other := opts
		other.Token = "someone-else"
		Expect(RateLimits(other)).To(BeEmpty())
	})

	DescribeTable("groups requests by route", func(method, path, class string, priority limit.Priority) {
		req, err := http.NewRequest(method, githubAPIBase()+path, nil)
		Expect(err).NotTo(HaveOccurred())
		req.Header.Set("Authorization", "Bearer secret-token")
		call, ok := classify(req)
		Expect(ok).To(BeTrue())
		Expect(call.Class).To(Equal(class))
		Expect(call.Priority).To(Equal(priority))
		Expect(call.Principal).NotTo(ContainSubstring("secret-token"))
	},
		Entry("a run", "GET", "/repos/acme/widgets/actions/runs/52932794770", "actions/runs/*", limit.OnDemand),
		Entry("a run's jobs", "GET", "/repos/acme/widgets/actions/runs/5/attempts/1/jobs?per_page=100&page=1", "actions/runs/*/attempts/*/jobs", limit.OnDemand),
		Entry("branch rules", "GET", "/repos/acme/widgets/rules/branches/fix%2Freport?page=1", "rules", limit.OnDemand),
		Entry("a commit", "GET", "/repos/acme/widgets/commits/"+strings.Repeat("a", 40), "commits", limit.OnDemand),
		Entry("a repository", "GET", "/repos/acme/widgets", "repos", limit.OnDemand),
		Entry("a write", "POST", "/repos/acme/widgets/issues", "write", limit.Write),
	)

	It("leaves other hosts and unauthenticated requests alone", func() {
		for _, url := range []string{"https://storage.example.com/log?sig=x", strings.Replace(githubAPIBase(), "127.0.0.1", "127.0.0.1.example.com", 1) + "/repos"} {
			req, err := http.NewRequest(http.MethodGet, url, nil)
			Expect(err).NotTo(HaveOccurred())
			req.Header.Set("Authorization", "Bearer test")
			_, ok := classify(req)
			Expect(ok).To(BeFalse(), url)
		}
	})

	It("verifies GitHub's certificate", func(ctx SpecContext) {
		untrusted := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "{}") }))
		DeferCleanup(untrusted.Close)
		_, err := newClient("test").R(ctx).Get(untrusted.URL)
		Expect(err).To(MatchError(ContainSubstring("certificate")))
		err = resource.Stream(context.Background(), func(load resource.LoadContext) error {
			GinkgoT().Setenv("GITHUB_API_URL", untrusted.URL)
			_, err := restGet(load, "test", "/user", "")
			return err
		})
		Expect(err).To(MatchError(ContainSubstring("certificate")))
	})
})
