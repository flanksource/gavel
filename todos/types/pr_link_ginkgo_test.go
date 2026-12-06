package types

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR link references", func() {
	DescribeTable("derive the provider, repository key and number from a hosted PR URL",
		func(raw string, want PRRef) {
			ref, err := PRRefFromURL(raw)
			Expect(err).NotTo(HaveOccurred())
			Expect(ref).To(Equal(want))
		},
		Entry("GitHub keys the repository case-insensitively", "https://github.com/Acme/Widgets/pull/12",
			PRRef{Provider: PRProviderGitHub, Repo: "acme/widgets", Number: 12, URL: "https://github.com/Acme/Widgets/pull/12"}),
		Entry("Azure with a project", "https://dev.azure.com/Org/Product/_git/Service/pullrequest/28",
			PRRef{Provider: PRProviderAzure, Repo: "org/product/service", Number: 28, URL: "https://dev.azure.com/Org/Product/_git/Service/pullrequest/28"}),
		Entry("Azure without a project", "https://dev.azure.com/org/_git/service/pullrequest/3",
			PRRef{Provider: PRProviderAzure, Repo: "org/service", Number: 3, URL: "https://dev.azure.com/org/_git/service/pullrequest/3"}),
		Entry("Azure legacy host drops DefaultCollection", "https://org.visualstudio.com/DefaultCollection/product/_git/service/pullrequest/27",
			PRRef{Provider: PRProviderAzure, Repo: "org/product/service", Number: 27, URL: "https://org.visualstudio.com/DefaultCollection/product/_git/service/pullrequest/27"}),
		Entry("Azure DevOps Server keys the repository by host and collection path", "https://forge.example:8443/tfs/Collection/Platform/_git/App/pullrequest/12",
			PRRef{Provider: PRProviderAzure, Repo: "forge.example:8443/tfs/collection/platform/app", Number: 12, URL: "https://forge.example:8443/tfs/Collection/Platform/_git/App/pullrequest/12"}),
		Entry("GitLab keys a nested group's project by its whole path, as the PR index does", "https://gitlab.example.com/Acme/Platform/API/-/merge_requests/5",
			PRRef{Provider: PRProviderGitLab, Repo: "acme/platform/api", Number: 5, URL: "https://gitlab.example.com/Acme/Platform/API/-/merge_requests/5"}),
	)

	DescribeTable("refuses a URL that is not a hosted PR", func(raw string) {
		_, err := PRRefFromURL(raw)
		Expect(err).To(MatchError(ContainSubstring("unsupported PR URL")))
	},
		Entry("GitHub issue", "https://github.com/acme/widgets/issues/12"),
		Entry("Azure DevOps Server without a collection", "https://forge.example/Platform/_git/App/pullrequest/12"),
		Entry("Azure DevOps Server with a path traversal segment", "https://forge.example/Collection/%2e%2e/_git/App/pullrequest/12"),
		Entry("Azure DevOps Server with an escaped slash in a path component", "https://forge.example/Collection/Platform/_git/App%2FOther/pullrequest/12"),
	)

	It("keys two spellings of one PR identically", func() {
		upper, err := PRRefFromURL("https://github.com/ACME/widgets/pull/12")
		Expect(err).NotTo(HaveOccurred())
		lower, err := PRRefFromURL("https://github.com/acme/widgets/pull/12")
		Expect(err).NotTo(HaveOccurred())
		Expect(upper.SamePR(lower)).To(BeTrue())
		Expect(upper.SamePR(PRRef{Provider: PRProviderGitHub, Repo: "acme/widgets", Number: 13})).To(BeFalse())
	})

	DescribeTable("parses the PR relation, defaulting to related",
		func(raw string, want PRRelation, fails bool) {
			got, err := ParsePRRelation(raw)
			if fails {
				Expect(err).To(HaveOccurred())
				return
			}
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(want))
		},
		Entry("empty", "", PRRelationRelated, false),
		Entry("implements", " Implements ", PRRelationImplements, false),
		Entry("related", "related", PRRelationRelated, false),
		Entry("unknown", "fixes", PRRelation(""), true),
	)

	It("accepts only the known link sources", func() {
		Expect(PRLinkSourceTriage.Validate()).To(Succeed())
		Expect(PRLinkSourceManual.Validate()).To(Succeed())
		Expect(PRLinkSource("bot").Validate()).To(MatchError(ContainSubstring("unknown PR link source")))
	})
})
