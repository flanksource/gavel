package commit

import (
	"context"

	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("grouped staging preferences", func() {
	DescribeTable("selects the intended files with an empty index", func(mode string, expected []string) {
		repo := initCommitRepo(GinkgoT())
		writeFile(GinkgoT(), repo, "notes.txt", "untracked\n")
		opts := Options{WorkDir: repo, CommitAll: true}.WithGavelConfig(verify.GavelConfig{
			Commit: verify.CommitConfig{Stage: mode},
		})
		Expect(stageCommitAllSource(context.Background(), opts)).To(Succeed())
		Expect(stagedFiles(repo)).To(ConsistOf(expected))
	},
		Entry("default includes untracked files", "", []string{"notes.txt"}),
		Entry("staged keeps the index empty", StageStaged, []string{}),
		Entry("unstaged excludes untracked files", StageUnstaged, []string{}),
		Entry("all includes untracked files", StageAll, []string{"notes.txt"}),
	)
})
