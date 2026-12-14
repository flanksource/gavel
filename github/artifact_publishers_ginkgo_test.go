package github

import (
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("artifact publishers", func() {
	It("only accepts additional publishers explicitly trusted by the host", func() {
		const body = "<!-- sticky-comment:gavel --> [View full results](https://github.com/acme/example/actions/runs/1/artifacts/2)"
		comments := []model.PRComment{
			{ID: 1, Author: "release-bot[bot]", Body: body},
			{ID: 2, Author: "release-bot", Body: body},
			{ID: 3, Author: "reviewer", Body: body},
			{ID: 4, Author: "release-bot[bot]", Body: body, IsReviewThread: true},
			{ID: 5, Author: "ci-user", Body: "quoted " + body},
		}
		GinkgoT().Setenv("GAVEL_TRUSTED_ARTIFACT_PUBLISHERS", "")
		Expect(FindGavelArtifacts(comments)).To(BeEmpty())
		GinkgoT().Setenv("GAVEL_TRUSTED_ARTIFACT_PUBLISHERS", "ci-user, Release-Bot[bot]")
		Expect(FindGavelArtifacts(comments)).To(ConsistOf(HaveField("CommentID", int64(1))))
		comments[0].Author = "ci-user"
		Expect(FindGavelArtifacts(comments)).To(ConsistOf(HaveField("CommentID", int64(1))))
	})
})
