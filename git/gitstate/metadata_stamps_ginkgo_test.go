package gitstate

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("metadata jobs", func() {
	It("rescans refs for a changed branch and refs and status for a moved HEAD", func() {
		repo := &trackedRepo{root: "/repo", commonDir: "/repo/.git"}
		Expect(metadataJobs(repo, "refs/heads/nested/branch")).To(Equal([]jobKey{{root: "/repo"}}))
		Expect(metadataJobs(repo, "HEAD")).To(Equal([]jobKey{{root: "/repo"}, {root: "/repo", worktree: "/repo"}}))
	})
})
