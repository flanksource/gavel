package ui

import (
	"github.com/flanksource/commons-db/git"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR lifecycle artifacts", func() {
	It("accepts only a trusted publisher's issue comment", func() {
		GinkgoT().Setenv("GAVEL_TRUSTED_ARTIFACT_PUBLISHERS", "")
		const body = "<!-- sticky-comment:gavel --> [View full results](https://github.com/acme/project/actions/runs/17/artifacts/21)"
		artifacts, err := lifecycleArtifacts(7, []git.PullRequestActivity{
			{Kind: git.PullRequestComment, ID: "/issues/7/comments:11", Author: "github-actions", Body: body},
			{Kind: git.PullRequestComment, ID: "/pulls/7/comments:12", Author: "github-actions", Body: body},
			{Kind: git.PullRequestComment, ID: "/issues/7/comments:13", Author: "contributor", Body: body},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(artifacts).To(HaveLen(1))
		Expect(artifacts[0].CommentID).To(Equal(int64(11)))
	})
})
