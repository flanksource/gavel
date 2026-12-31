package git_test

import (
	gavelgit "github.com/flanksource/gavel/git"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a branch that shares no history with base", func() {
	const emptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

	orphanBranch := func(r worktreeRepo) string {
		GinkgoHelper()
		runGit(r.root, "checkout", "-q", "--orphan", "imported")
		runGit(r.root, "rm", "-rfq", ".")
		commitIn(r.root, "x.txt", "x1\nx2\n", "feat: x")
		head := commitIn(r.root, "y.txt", "y1\n", "feat: y")
		runGit(r.root, "checkout", "-q", "main")
		return head
	}

	It("is compared from the empty tree, so all of its content counts as added", func() {
		r := newWorktreeRepo()
		head := orphanBranch(r)

		compare, err := gavelgit.CompareRange(r.root, r.mainHead, head)

		Expect(err).NotTo(HaveOccurred())
		Expect(compare).To(Equal(gavelgit.RangeCompare{
			MergeBase: emptyTree, Ahead: 2, Behind: 2,
			Diff: gavelgit.DiffStat{Commits: 2, Files: 2, Adds: 3},
		}))
	})

	It("lists the files changed since that merge base", func() {
		r := newWorktreeRepo()
		head := orphanBranch(r)
		base, err := gavelgit.MergeBase(r.root, r.mainHead, head)
		Expect(err).NotTo(HaveOccurred())

		files, err := gavelgit.CommitFiles(r.root, gavelgit.CommitDiffOptions{Base: base, Head: head, NoScopes: true})

		Expect(err).NotTo(HaveOccurred())
		Expect(files).To(Equal([]gavelgit.CommitFile{
			{Path: "x.txt", Status: "added", Adds: 2},
			{Path: "y.txt", Status: "added", Adds: 1},
		}))
	})

	It("still reports a merge base of a missing commit as an error", func() {
		r := newWorktreeRepo()

		_, err := gavelgit.MergeBase(r.root, r.mainHead, "feedfacefeedfacefeedfacefeedfacefeedface")

		Expect(err).To(HaveOccurred())
	})
})
