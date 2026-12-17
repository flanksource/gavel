package github

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR activity batches", func() {
	It("reads both pull requests in one query and returns checks for each head in request order", func(ctx SpecContext) {
		var calls atomic.Int32
		received := make(chan map[string]any, 1)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			var request map[string]any
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			select {
			case received <- request:
			default:
			}
			_, _ = w.Write([]byte(`{"data":{"r0":{"pullRequest":{"number":17,"headRefOid":"head-a","state":"OPEN","commits":{"nodes":[{"commit":{"oid":"head-a","statusCheckRollup":{"contexts":{"nodes":[{"__typename":"CheckRun","name":"tests","status":"IN_PROGRESS"}]}}}}]}}},"r1":{"pullRequest":{"number":23,"headRefOid":"head-b","state":"MERGED"}}}}`))
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		rows, _, err := FetchPRActivities(Options{Context: ctx, Token: "test-token"}, []PRListItem{{Repo: "acme/first", Number: 17}, {Repo: "acme/second", Number: 23}})
		Expect(err).NotTo(HaveOccurred())
		Expect(calls.Load()).To(Equal(int32(1)))
		request := <-received
		Expect(request["variables"]).To(Equal(map[string]any{"owner0": "acme", "repo0": "first", "pr0": float64(17), "owner1": "acme", "repo1": "second", "pr1": float64(23)}))
		Expect(rows).To(HaveLen(2))
		Expect(rows[0].PR.HeadRefOID).To(Equal("head-a"))
		Expect(rows[0].Checks.Running).To(Equal(1))
		Expect(rows[1].PR.HeadRefOID).To(Equal("head-b"))
		Expect(rows[1].PR.State).To(Equal("MERGED"))
	})

	It("returns a successful pull request even when a different alias fails", func(ctx SpecContext) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"data":{"r0":{"pullRequest":null},"r1":{"pullRequest":{"number":23,"headRefOid":"head-b"}}},"errors":[{"message":"temporarily unavailable","path":["r0","pullRequest"]}]}`))
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		rows, _, err := FetchPRActivities(Options{Context: ctx, Token: "test-token"}, []PRListItem{{Repo: "acme/first", Number: 17}, {Repo: "acme/second", Number: 23}})
		Expect(err).NotTo(HaveOccurred())
		Expect(rows).To(HaveLen(2))
		Expect(rows[0].Error).To(MatchError("temporarily unavailable"))
		Expect(rows[1].PR.HeadRefOID).To(Equal("head-b"))
	})

	It("rejects a response whose alias contains another pull request", func(ctx SpecContext) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"data":{"r0":{"pullRequest":{"number":23,"headRefOid":"head-b"}}}}`))
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		rows, _, err := FetchPRActivities(Options{Context: ctx, Token: "test-token"}, []PRListItem{{Repo: "acme/first", Number: 17}})
		Expect(err).NotTo(HaveOccurred())
		Expect(rows[0].Error).To(MatchError(ContainSubstring("expected PR acme/first#17, received #23")))
		Expect(rows[0].PR).To(BeNil())
	})

	It("reports definitive access denial on the affected alias", func(ctx SpecContext) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"data":{"r0":null,"r1":{"pullRequest":{"number":23}}},"errors":[{"message":"denied","type":"FORBIDDEN","path":["r0"]}]}`))
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		rows, _, err := FetchPRActivities(Options{Context: ctx, Token: "test-token"}, []PRListItem{{Repo: "acme/first", Number: 17}, {Repo: "acme/second", Number: 23}})
		Expect(err).NotTo(HaveOccurred())
		Expect(rows[0].Error).To(MatchError(ErrPRUnavailable))
		Expect(rows[1].PR.Number).To(Equal(23))
	})
})
