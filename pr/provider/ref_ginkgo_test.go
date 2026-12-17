package provider

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR references", func() {
	DescribeTable("parse to the repository and PR, or Actions run or job, they name",
		func(ref string, want Target) {
			Expect(ParseTarget(ref)).To(Equal(want))
		},
		Entry("nothing: the checkout's branch PR", "", Target{}),
		Entry("bare number", "12", Target{PR: 12}),
		Entry("hash prefixed", "#12", Target{PR: 12}),
		Entry("repo qualified", "acme/widgets#12", Target{Repo: "acme/widgets", PR: 12}),
		Entry("pull request URL", "https://github.com/acme/widgets/pull/12", Target{Repo: "acme/widgets", PR: 12}),
		Entry("actions job URL", "https://github.com/acme/widgets/actions/runs/101/job/7", Target{Repo: "acme/widgets", RunID: 101, JobID: 7}),
		Entry("actions run URL", "https://github.com/acme/widgets/actions/runs/101", Target{Repo: "acme/widgets", RunID: 101}),
		Entry("GitLab merge request URL", "https://gitlab.com/acme/platform/api/-/merge_requests/12/diffs", Target{Repo: "https://gitlab.com/acme/platform/api", PR: 12}),
		Entry("Azure DevOps PR URL", "https://dev.azure.com/acme/product/_git/service/pullrequest/27", Target{Repo: "https://dev.azure.com/acme/product/_git/service", PR: 27}),
		Entry("legacy Azure DevOps PR URL", "https://acme.visualstudio.com/product/_git/service/pullrequest/27", Target{Repo: "https://dev.azure.com/acme/product/_git/service", PR: 27}),
	)

	DescribeTable("refuse what names no PR",
		func(ref string) {
			_, err := ParseTarget(ref)
			Expect(err).To(HaveOccurred())
		},
		Entry("a branch name", "main"),
		Entry("zero", "0"),
		Entry("negative", "-3"),
		Entry("an issue URL", "https://github.com/acme/widgets/issues/12"),
		Entry("a malformed actions URL", "https://github.com/acme/widgets/actions/runs/abc"),
		Entry("a repo that is not owner/repo", "acme#12"),
	)
})
