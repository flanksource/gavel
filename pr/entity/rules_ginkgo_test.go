package entity

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR status merge rules", func() {
	It("fetches the PR base branch's effective rules when requested", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			switch r.URL.Path {
			case "/graphql":
				fmt.Fprint(w, `{"data":{"repository":{"pullRequest":{"id":"pr-7","number":7,"state":"OPEN","baseRefName":"main"}}}}`)
			case "/repos/acme/widgets/rules/branches/main":
				fmt.Fprint(w, `[{"type":"pull_request","parameters":{"required_approving_review_count":1}}]`)
			default:
				Fail("unexpected status request: " + r.URL.Path)
			}
		}))
		defer server.Close()
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		GinkgoT().Setenv("GITHUB_TOKEN", "test-token")
		GinkgoT().Setenv("GAVEL_DB", "off")
		status, err := watch(GinkgoT().Context(), "7", StatusOptions{Selector: Selector{Repo: "acme/widgets"}, Rules: true})
		Expect(err).NotTo(HaveOccurred())
		rules := status.PR.MergeRules
		Expect(rules).To(HaveLen(1))
		Expect(string(rules[0])).To(MatchJSON(`{"type":"pull_request","parameters":{"required_approving_review_count":1}}`))
	})
})
