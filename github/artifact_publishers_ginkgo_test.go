package github

import (
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("artifact publishers", func() {
	It("keeps the issue artifact when a trusted reviewer copies its sticky header", func() {
		issue := graphQLCommentNode{DatabaseID: 1, Author: graphQLAuthor{Login: "github-actions"}, Body: "<!-- sticky-comment:gavel --> [View full results](https://github.com/acme/example/actions/runs/1/artifacts/2)"}
		review := issue
		review.DatabaseID = 2
		pr := graphQLPR{}
		pr.Comments.Nodes = []graphQLCommentNode{issue}
		pr.Reviews.Nodes = []graphQLCommentNode{review}
		Expect(FindGavelArtifacts(pr.toPRInfo().Comments)).To(ConsistOf(HaveField("CommentID", int64(1))))
	})

	It("only accepts additional publishers explicitly trusted by the host", func() {
		const body = "<!-- sticky-comment:gavel --> [View full results](https://github.com/acme/example/actions/runs/1/artifacts/2)"
		comments := []model.PRComment{
			{ID: 1, Author: "release-bot[bot]", Body: body, IsIssueComment: true},
			{ID: 2, Author: "release-bot", Body: body, IsIssueComment: true},
			{ID: 3, Author: "reviewer", Body: body, IsIssueComment: true},
			{ID: 4, Author: "release-bot[bot]", Body: body, IsReviewThread: true},
			{ID: 5, Author: "ci-user", Body: "quoted " + body, IsIssueComment: true},
		}
		GinkgoT().Setenv("GAVEL_TRUSTED_ARTIFACT_PUBLISHERS", "")
		Expect(FindGavelArtifacts(comments)).To(BeEmpty())
		GinkgoT().Setenv("GAVEL_TRUSTED_ARTIFACT_PUBLISHERS", "ci-user, Release-Bot[bot]")
		Expect(FindGavelArtifacts(comments)).To(ConsistOf(HaveField("CommentID", int64(1))))
		comments[0].Author = "ci-user"
		Expect(FindGavelArtifacts(comments)).To(ConsistOf(HaveField("CommentID", int64(1))))
	})
})
