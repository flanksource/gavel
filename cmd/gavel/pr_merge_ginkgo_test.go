package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/flanksource/gavel/github"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// prMutationStub serves the GraphQL calls the `gavel pr merge` and
// `gavel pr reopen` commands make: by-number PR fetches answered with a PR in
// the given state, and the mutations they send. It records each mutation's
// name and variables in arrival order, so specs can assert both what was sent
// and — for states that must stop early — that nothing was.
type prMutationStub struct {
	server *httptest.Server
	// failures maps a mutation name to the GraphQL error message it returns.
	failures  map[string]string
	mutations []string
	variables map[string]map[string]any
}

var prStubMutations = []string{"mergePullRequest", "enablePullRequestAutoMerge", "reopenPullRequest", "addComment"}

func newPRMutationStub(prState string) *prMutationStub {
	stub := &prMutationStub{failures: map[string]string{}, variables: map[string]map[string]any{}}
	stub.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var payload struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		Expect(json.Unmarshal(body, &payload)).To(Succeed())

		for _, name := range prStubMutations {
			if !strings.Contains(payload.Query, name+"(input") {
				continue
			}
			stub.mutations = append(stub.mutations, name)
			stub.variables[name] = payload.Variables
			if message, failed := stub.failures[name]; failed {
				_, _ = fmt.Fprintf(w, `{"errors":[{"message":%q}]}`, message)
				return
			}
			_, _ = fmt.Fprintf(w, `{"data":{%q:{"pullRequest":{"number":7}}}}`, name)
			return
		}
		_, _ = fmt.Fprintf(w, `{"data":{"repository":{"pullRequest":{
			"id":"PR_node_7","number":7,"title":"Add widget cache","state":%q,"isDraft":false,
			"headRefOid":"abc123","url":"https://github.com/acme/widgets/pull/7","headRefName":"feat/cache","baseRefName":"main"
		}}}}`, prState)
	}))
	return stub
}

func usePRMutationStub(state string) *prMutationStub {
	stub := newPRMutationStub(state)
	DeferCleanup(stub.server.Close)
	GinkgoT().Setenv("GITHUB_API_URL", stub.server.URL)
	GinkgoT().Setenv("GITHUB_TOKEN", "test-token")
	return stub
}

var _ = Describe("gavel pr merge", func() {
	const repo = "acme/widgets"

	It("merges an open PR now with the chosen method, pinned to its head", func() {
		stub := usePRMutationStub("OPEN")

		result, err := runPRMerge(GinkgoT().Context(), PRMergeOptions{Repo: repo, Method: "squash", Title: "feat: cache", Args: []string{"7"}})
		Expect(err).ToNot(HaveOccurred())

		Expect(stub.mutations).To(Equal([]string{"mergePullRequest"}))
		Expect(stub.variables["mergePullRequest"]).To(Equal(map[string]any{
			"prId": "PR_node_7", "method": "SQUASH", "head": "abc123", "headline": "feat: cache",
		}))
		Expect(result).To(Equal(&PRMergeResult{
			Number: 7, Title: "Add widget cache", URL: "https://github.com/acme/widgets/pull/7",
			Method: "squash", Status: prMergeStatusMerged,
		}))
	})

	It("enables auto-merge instead of merging with --auto", func() {
		stub := usePRMutationStub("OPEN")

		result, err := runPRMerge(GinkgoT().Context(), PRMergeOptions{Repo: repo, Method: "rebase", Auto: true, Args: []string{"7"}})
		Expect(err).ToNot(HaveOccurred())

		Expect(stub.mutations).To(Equal([]string{"enablePullRequestAutoMerge"}))
		Expect(stub.variables["enablePullRequestAutoMerge"]["method"]).To(Equal("REBASE"))
		Expect(result.(*PRMergeResult).Status).To(Equal(prMergeStatusAutoMerge))
	})

	DescribeTable("refuses a PR that is not open before sending any mutation",
		func(state, message string) {
			stub := usePRMutationStub(state)

			_, err := runPRMerge(GinkgoT().Context(), PRMergeOptions{Repo: repo, Method: "rebase", Args: []string{"7"}})
			Expect(err).To(MatchError(ContainSubstring(message)))
			Expect(stub.mutations).To(BeEmpty())
		},
		Entry("merged", "MERGED", "already merged"),
		Entry("closed", "CLOSED", "is closed"),
	)

	It("rejects an unknown --method before contacting GitHub", func() {
		stub := usePRMutationStub("OPEN")

		_, err := runPRMerge(GinkgoT().Context(), PRMergeOptions{Repo: repo, Method: "fast-forward", Args: []string{"7"}})
		Expect(err).To(MatchError(ContainSubstring("want rebase, squash, or merge")))
		Expect(stub.mutations).To(BeEmpty())
	})

	It("refuses a PR whose head moved from --head-sha", func() {
		stub := usePRMutationStub("OPEN")

		_, err := runPRMerge(GinkgoT().Context(), PRMergeOptions{Repo: repo, Method: "rebase", HeadSHA: "0123456789abcdef0123456789abcdef01234567", Args: []string{"7"}})
		Expect(err).To(MatchError(ContainSubstring("PR head changed")))
		Expect(stub.mutations).To(BeEmpty())
	})

	It("suggests squash when GitHub cannot rebase the branch", func() {
		stub := usePRMutationStub("OPEN")
		stub.failures["mergePullRequest"] = "This branch can't be rebased"

		_, err := runPRMerge(GinkgoT().Context(), PRMergeOptions{Repo: repo, Method: "rebase", Args: []string{"7"}})
		Expect(errors.Is(err, github.ErrRebaseNotAllowed)).To(BeTrue(), "error: %v", err)
		Expect(err).To(MatchError(ContainSubstring("--method squash")))
	})
})
