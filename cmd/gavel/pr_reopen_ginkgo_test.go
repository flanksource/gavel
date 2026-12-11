package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("gavel pr reopen", func() {
	const repo = "acme/widgets"

	It("reopens a closed PR and reports its new state", func() {
		stub := usePRMutationStub("CLOSED")

		result, err := runPRReopen(GinkgoT().Context(), PRReopenOptions{Repo: repo, Args: []string{"7"}})
		Expect(err).ToNot(HaveOccurred())

		Expect(stub.mutations).To(Equal([]string{"reopenPullRequest"}))
		Expect(stub.variables["reopenPullRequest"]).To(Equal(map[string]any{"prId": "PR_node_7"}))
		Expect(result).To(Equal(&PRReopenResult{
			Repo: repo, Number: 7, Title: "Add widget cache", State: "OPEN", URL: "https://github.com/acme/widgets/pull/7",
		}))
	})

	DescribeTable("refuses a PR that is not closed before sending any mutation",
		func(state, message string) {
			stub := usePRMutationStub(state)

			_, err := runPRReopen(GinkgoT().Context(), PRReopenOptions{Repo: repo, Args: []string{"7"}})
			Expect(err).To(MatchError(ContainSubstring(message)))
			Expect(stub.mutations).To(BeEmpty())
		},
		Entry("merged", "MERGED", "merged and cannot be reopened"),
		Entry("open", "OPEN", "already open"),
	)

	It("comments after reopening so the note lands on the open PR", func() {
		stub := usePRMutationStub("CLOSED")

		result, err := runPRReopen(GinkgoT().Context(), PRReopenOptions{Repo: repo, Comment: "picking this back up", Args: []string{"7"}})
		Expect(err).ToNot(HaveOccurred())

		Expect(stub.mutations).To(Equal([]string{"reopenPullRequest", "addComment"}))
		Expect(stub.variables["addComment"]["body"]).To(Equal("picking this back up"))
		Expect(result.(*PRReopenResult).Comment).To(Equal("picking this back up"))
	})

	It("reports that the PR was reopened when only the comment fails", func() {
		stub := usePRMutationStub("CLOSED")
		stub.failures["addComment"] = "Resource not accessible by integration"

		_, err := runPRReopen(GinkgoT().Context(), PRReopenOptions{Repo: repo, Comment: "picking this back up", Args: []string{"7"}})
		Expect(err).To(MatchError(And(ContainSubstring("was reopened"), ContainSubstring("Resource not accessible by integration"))))
		Expect(stub.mutations).To(Equal([]string{"reopenPullRequest", "addComment"}))
	})

	It("refuses an Azure DevOps repository as unsupported", func() {
		_, err := runPRReopen(GinkgoT().Context(), PRReopenOptions{Repo: "https://dev.azure.com/acme/product/_git/service", Args: []string{"7"}})
		Expect(err).To(MatchError(ContainSubstring("not supported")))
	})
})
