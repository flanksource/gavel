package proxygrant

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Which caches a workspace's cache volume publishes back", func() {
	const defaultBranch = "main"

	allStores := []string{"go-mod", "go-build", "pnpm", "golangci-lint"}

	DescribeTable("only a test, lint or push-check run of the repository's default branch, not shared, publishes",
		func(spec Publication, branch string, want []string) {
			Expect(PublishStores(spec, branch)).To(Equal(want))
		},
		Entry("a ref of the default branch", Publication{Kind: "test", Ref: "main"}, defaultBranch, allStores),
		Entry("its full ref name", Publication{Kind: "test", Ref: "refs/heads/main"}, defaultBranch, allStores),
		Entry("a run of the default branch", Publication{Kind: "test", Ref: "main"}, defaultBranch, allStores),
		Entry("a feature branch", Publication{Kind: "test", Ref: "feature/x"}, defaultBranch, nil),
		Entry("a branch whose name only ends in main", Publication{Kind: "test", Ref: "refs/heads/not-main"}, defaultBranch, nil),
		Entry("a tag named like the default branch", Publication{Kind: "test", Ref: "refs/tags/main"}, defaultBranch, nil),
		Entry("a run of no ref", Publication{Kind: "test"}, defaultBranch, nil),
		Entry("a sticky sandbox's, which runs of any ref share", Publication{Kind: "test", Ref: "main", Shared: true}, defaultBranch, nil),
		Entry("a lint run of the default branch", Publication{Kind: "lint", Ref: "main"}, defaultBranch, allStores),
		Entry("a push check of the default branch", Publication{Kind: "push-check", Ref: "main"}, defaultBranch, allStores),
		Entry("an agent run of the default branch", Publication{Kind: "agent", Ref: "main"}, defaultBranch, nil),
		Entry("a workspace of no run", Publication{Ref: "main"}, defaultBranch, nil),
		Entry("a repository without a default branch", Publication{Kind: "test", Ref: "main"}, "", nil),
	)
})
