package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("dashboard PR discovery", func() {
	It("stops at a cancelled request context without spending search quota", func(ctx SpecContext) {
		var calls atomic.Int32
		serveDiscovery(func(w http.ResponseWriter, _ string, _ *string) {
			calls.Add(1)
			fmt.Fprint(w, `{"data":{"search":{"issueCount":0,"nodes":[]}}}`)
		})
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		_, _, err := SearchPRs(Options{Context: cancelled, Repo: "acme/app", Token: "test"}, PRSearchOptions{Paginate: true})
		Expect(err).To(MatchError(context.Canceled))
		Expect(calls.Load()).To(BeZero())
	})

	It("continues by cursor and retains the current head across pages", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			var req struct {
				Variables struct{ After string }
			}
			Expect(json.NewDecoder(r.Body).Decode(&req)).To(Succeed())
			if req.Variables.After == "" {
				fmt.Fprint(w, `{"data":{"search":{"issueCount":2,"pageInfo":{"hasNextPage":true,"endCursor":"more"},"nodes":[{"number":1,"headRefOid":"head1"}]}}}`)
				return
			}
			Expect(req.Variables.After).To(Equal("more"))
			fmt.Fprint(w, `{"data":{"search":{"issueCount":2,"nodes":[{"number":2,"headRefOid":"head2"}]}}}`)
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		rows, _, err := executeSearch(loading(GinkgoT().Context()), "token", "is:pr", PRSearchOptions{Limit: 1, Paginate: true, Status: true})
		Expect(err).NotTo(HaveOccurred())
		Expect(rows).To(Equal(PRSearchResults{{Number: 1, HeadSHA: "head1"}, {Number: 2, HeadSHA: "head2"}}))
	})

	It("rejects an incomplete result instead of dropping all the other PRs", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"data":{"search":{"issueCount":2,"pageInfo":{"hasNextPage":true},"nodes":[{"number":1}]}}}`)
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		_, _, err := searchMultipleRepos(loading(GinkgoT().Context()), "token", PRSearchOptions{Repos: []string{"acme/app"}, Paginate: true})
		Expect(err).To(MatchError(ContainSubstring("cursor")))
	})

	It("rejects a malformed search response instead of publishing an empty discovery snapshot", func(ctx SpecContext) {
		serveDiscovery(func(w http.ResponseWriter, _ string, _ *string) {
			fmt.Fprint(w, `{"data":{}}`)
		})
		_, _, err := SearchPRs(Options{Context: ctx, Repo: "acme/app", Token: "test"}, PRSearchOptions{Paginate: true})
		Expect(err).To(MatchError(ContainSubstring("missing search nodes")))
	})

	It("splits a capped query into adjacent timestamp ranges and merges the newest copy of each PR", func() {
		var mu sync.Mutex
		var queries []string
		serveDiscovery(func(w http.ResponseWriter, query string, after *string) {
			mu.Lock()
			defer mu.Unlock()
			Expect(after).To(BeNil())
			queries = append(queries, query)
			switch len(queries) {
			case 1:
				fmt.Fprint(w, `{"data":{"search":{"issueCount":1001,"pageInfo":{"hasNextPage":true,"endCursor":"discard"},"nodes":[{"number":99}]}}}`)
			case 2:
				fmt.Fprint(w, `{"data":{"search":{"issueCount":2,"nodes":[{"number":1,"repository":{"nameWithOwner":"Acme/App"},"headRefOid":"newer","updatedAt":"2026-12-13T09:02:00Z"},{"number":1,"repository":{"nameWithOwner":"acme/other"}}]}}}`)
			case 3:
				fmt.Fprint(w, `{"data":{"search":{"issueCount":2,"nodes":[{"number":1,"repository":{"nameWithOwner":"acme/app"},"headRefOid":"older","updatedAt":"2026-12-13T09:01:00Z"},{"number":2,"repository":{"nameWithOwner":"acme/app"}}]}}}`)
			default:
				Fail("unexpected search request")
			}
		})
		since := time.Now().UTC().Truncate(time.Second).Add(-10 * time.Minute)
		rows, _, err := searchMultipleRepos(loading(GinkgoT().Context()), "token", PRSearchOptions{Repos: []string{"acme/app", "acme/other"}, Since: since, Paginate: true, ExcludeAuthors: []string{"pipelinebot"}})
		Expect(err).NotTo(HaveOccurred())
		Expect(rows).To(HaveLen(3))
		Expect(rows[0].HeadSHA).To(Equal("newer"))
		Expect(rows[1].Repo).To(Equal("acme/other"))
		Expect(rows[2].Number).To(Equal(2))
		mu.Lock()
		defer mu.Unlock()
		Expect(queries).To(HaveLen(3))
		start, end := discoveryRange(queries[0])
		newerStart, newerEnd := discoveryRange(queries[1])
		olderStart, olderEnd := discoveryRange(queries[2])
		Expect(start).To(Equal(since))
		Expect(olderStart).To(Equal(start))
		Expect(newerEnd).To(Equal(end))
		Expect(newerStart).To(Equal(olderEnd.Add(time.Second)))
		for _, query := range queries {
			Expect(query).To(ContainSubstring("-author:pipelinebot is:open repo:acme/app repo:acme/other"))
			Expect(query).To(ContainSubstring("sort:updated-desc"))
			Expect(strings.Count(query, "updated:")).To(Equal(1))
		}
	})

	It("rejects a single-second window whose result set is still incomplete", func() {
		serveDiscovery(func(w http.ResponseWriter, _ string, _ *string) {
			fmt.Fprint(w, `{"data":{"search":{"issueCount":2,"nodes":[{"number":1}]}}}`)
		})
		since := time.Now().UTC().Truncate(time.Second)
		rows, _, err := executeSearch(loading(GinkgoT().Context()), "token", "is:pr", PRSearchOptions{Since: since, Paginate: true})
		Expect(rows).To(BeNil())
		Expect(err).To(MatchError(ContainSubstring("single-second")))
	})

	It("stops before splitting a capped query when GitHub reports no quota remaining", func() {
		var requests atomic.Int64
		serveDiscovery(func(w http.ResponseWriter, _ string, _ *string) {
			requests.Add(1)
			w.Header().Set("X-RateLimit-Remaining", "0")
			fmt.Fprint(w, `{"data":{"search":{"issueCount":1001,"nodes":[{"number":1}]}}}`)
		})
		rows, rate, err := executeSearch(loading(GinkgoT().Context()), "token", "is:pr", PRSearchOptions{Since: time.Now().Add(-time.Hour), Paginate: true})
		Expect(rows).To(BeNil())
		Expect(rate).To(HaveField("Remaining", Equal(0)))
		Expect(err).To(MatchError(ContainSubstring("rate limit exhausted")))
		Expect(requests.Load()).To(Equal(int64(1)))
	})

	It("stops before the next repository batch when the completed batch uses the last quota", func() {
		var requests atomic.Int64
		serveDiscovery(func(w http.ResponseWriter, _ string, _ *string) {
			requests.Add(1)
			w.Header().Set("X-RateLimit-Remaining", "0")
			fmt.Fprint(w, `{"data":{"search":{"issueCount":1,"nodes":[{"number":1}]}}}`)
		})
		repos := make([]string, 21)
		for i := range repos {
			repos[i] = fmt.Sprintf("acme/repo-%d", i)
		}
		rows, rate, err := searchMultipleRepos(loading(GinkgoT().Context()), "token", PRSearchOptions{Repos: repos, Paginate: true})
		Expect(rows).To(BeNil())
		Expect(rate).To(HaveField("Remaining", Equal(0)))
		Expect(err).To(MatchError(ContainSubstring("rate limit exhausted before searching")))
		Expect(requests.Load()).To(Equal(int64(1)))
	})
})

func serveDiscovery(handle func(http.ResponseWriter, string, *string)) {
	GinkgoHelper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer GinkgoRecover()
		var req struct {
			Variables struct {
				Query string
				After *string
			}
		}
		Expect(json.NewDecoder(r.Body).Decode(&req)).To(Succeed())
		handle(w, req.Variables.Query, req.Variables.After)
	}))
	DeferCleanup(server.Close)
	GinkgoT().Setenv("GITHUB_API_URL", server.URL)
}

func discoveryRange(query string) (time.Time, time.Time) {
	GinkgoHelper()
	_, interval, found := strings.Cut(query, "updated:")
	Expect(found).To(BeTrue())
	start, end, found := strings.Cut(strings.Fields(interval)[0], "..")
	Expect(found).To(BeTrue())
	from, err := time.Parse(time.RFC3339, start)
	Expect(err).NotTo(HaveOccurred())
	through, err := time.Parse(time.RFC3339, end)
	Expect(err).NotTo(HaveOccurred())
	return from, through
}
