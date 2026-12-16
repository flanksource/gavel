package proxygrant

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Which caches a workspace's cache volume publishes back", func() {
	const defaultBranch = "main"

	allStores := []string{"go-mod", "go-build", "pnpm", "golangci-lint"}

	DescribeTable("only a workspace of the repository's default branch, not shared, publishes",
		func(spec Publication, branch string, want []string) {
			Expect(PublishStores(spec, branch)).To(Equal(want))
		},
		Entry("a ref of the default branch", Publication{Ref: "main"}, defaultBranch, allStores),
		Entry("its full ref name", Publication{Ref: "refs/heads/main"}, defaultBranch, allStores),
		Entry("a run of the default branch", Publication{Ref: "main"}, defaultBranch, allStores),
		Entry("a feature branch", Publication{Ref: "feature/x"}, defaultBranch, nil),
		Entry("a branch whose name only ends in main", Publication{Ref: "refs/heads/not-main"}, defaultBranch, nil),
		Entry("a tag named like the default branch", Publication{Ref: "refs/tags/main"}, defaultBranch, nil),
		Entry("a run of no ref", Publication{}, defaultBranch, nil),
		Entry("a sticky sandbox's, which runs of any ref share", Publication{Ref: "main", Shared: true}, defaultBranch, nil),
		Entry("a repository without a default branch", Publication{Ref: "main"}, "", nil),
	)
})
