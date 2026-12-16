package csicontroller

import (
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Which caches a workspace's cache volume publishes back", func() {
	const defaultBranch = "main"
	run := uuid.New()
	allStores := []string{"go-mod", "go-build", "pnpm", "golangci-lint"}

	DescribeTable("only a workspace of the repository's default branch, not shared, publishes",
		func(spec sandbox.WorkspaceSpec, branch string, want []string) {
			Expect(PublishStores(spec, branch)).To(Equal(want))
		},
		Entry("a ref of the default branch", sandbox.WorkspaceSpec{Ref: "main"}, defaultBranch, allStores),
		Entry("its full ref name", sandbox.WorkspaceSpec{Ref: "refs/heads/main"}, defaultBranch, allStores),
		Entry("a run of the default branch", sandbox.WorkspaceSpec{Ref: "main", Run: &run}, defaultBranch, allStores),
		Entry("a feature branch", sandbox.WorkspaceSpec{Ref: "feature/x"}, defaultBranch, nil),
		Entry("a branch whose name only ends in main", sandbox.WorkspaceSpec{Ref: "refs/heads/not-main"}, defaultBranch, nil),
		Entry("a tag named like the default branch", sandbox.WorkspaceSpec{Ref: "refs/tags/main"}, defaultBranch, nil),
		Entry("a run of no ref", sandbox.WorkspaceSpec{Run: &run}, defaultBranch, nil),
		Entry("a sticky sandbox's, which runs of any ref share", sandbox.WorkspaceSpec{Ref: "main", Shared: true}, defaultBranch, nil),
		Entry("a repository without a default branch", sandbox.WorkspaceSpec{Ref: "main"}, "", nil),
	)
})
