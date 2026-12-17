package github

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Closing issues collection", func() {
	It("publishes only complete issue pages and revalidates the merge input", func(ctx SpecContext) {
		const repo = "acme/widgets"
		const nodeID = "PR_node"
		const firstPage = `{"data":{"node":{"closingIssuesReferences":{"pageInfo":{"hasNextPage":true,"endCursor":"next"},"nodes":[{"body":"first issue"}]}}}}`
		const secondPage = `{"data":{"node":{"closingIssuesReferences":{"pageInfo":{"hasNextPage":false},"nodes":[{"body":"second issue"}]}}}}`
		var calls atomic.Int32
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var query struct {
				Variables map[string]string
			}
			if err := json.NewDecoder(r.Body).Decode(&query); err != nil || query.Variables["id"] != nodeID {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			switch calls.Add(1) {
			case 1, 3:
				_, _ = io.WriteString(w, firstPage)
			case 2:
				if query.Variables["after"] != "next" {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				_, _ = io.WriteString(w, secondPage)
			default:
				w.WriteHeader(http.StatusForbidden)
			}
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		opts := Options{Context: ctx, Repo: repo, Token: "fixture-token"}
		issues, err := ClosingIssues(opts, nodeID)
		Expect(err).NotTo(HaveOccurred())
		Expect(issues).To(Equal([]model.PRComment{{Body: "first issue"}, {Body: "second issue"}}))
		request := resource.Request{Name: "pull-request-closing-issues", Scope: opts.readScope(opts.Token), ID: repo + ":" + nodeID, TTL: 30 * time.Second}
		cached, found, err := resource.Peek[[]model.PRComment](ctx, request)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())
		Expect(cached).To(Equal(issues))

		got, err := ClosingIssues(opts, nodeID)
		Expect(err).To(MatchError(ContainSubstring("403")))
		Expect(got).To(BeEmpty())
		Expect(calls.Load()).To(Equal(int32(4)))
		cached, found, err = resource.Peek[[]model.PRComment](ctx, request)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())
		Expect(cached).To(Equal(issues))
	})
})
