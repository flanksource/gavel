package branchrebase_test

import (
	"context"
	"path/filepath"

	"github.com/flanksource/gavel/git/branchrebase"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Resolving conflicts of a paused operation", func() {
	const (
		shared       = "shared file.txt"
		branchText   = "topic conflict\n"
		targetText   = "main conflict\n"
		resolvedText = "combined\n"
	)
	var repo, worktree string
	var opts branchrebase.Options
	BeforeEach(func() {
		repo = GinkgoT().TempDir()
		git(repo, "init", "-qb", "main")
		git(repo, "config", "user.email", "test@example.com")
		git(repo, "config", "user.name", "Test")
		commit(repo, shared, "base\n")
		worktree = filepath.Join(GinkgoT().TempDir(), "topic")
		git(repo, "worktree", "add", "-qb", "topic", worktree)
		head := commit(worktree, shared, branchText)
		commit(repo, shared, targetText)
		write(worktree, "local.txt", "local\n")
		opts = branchrebase.Options{Action: "start", Worktree: worktree, Branch: "topic", Target: "refs/heads/main", ExpectedHead: head}
	})

	conflicted := func() *branchrebase.Operation {
		op, err := branchrebase.Run(context.Background(), opts)
		ExpectWithOffset(1, err).To(HaveOccurred())
		ExpectWithOffset(1, op.Conflicts).To(Equal([]string{shared}))
		return op
	}

	It("reads the working file with its base, target and replayed-commit sides", func() {
		op := conflicted()
		file, err := branchrebase.ReadConflict(context.Background(), branchrebase.ConflictRequest{Worktree: worktree, Operation: op.ID, Path: shared})
		Expect(err).NotTo(HaveOccurred())
		Expect(file.Path).To(Equal(shared))
		Expect(file.Exists).To(BeTrue())
		Expect(file.Content).To(ContainSubstring("<<<<<<<"))
		Expect(file.Base).To(Equal(branchrebase.ConflictSide{Label: "common ancestor", Content: "base\n", Present: true}))
		Expect(file.Ours.Content).To(Equal(targetText))
		Expect(file.Ours.Label).To(Equal("main"))
		Expect(file.Theirs.Content).To(Equal(branchText))
		Expect(file.Theirs.Label).To(ContainSubstring("change " + shared))
	})

	It("refuses content that still holds conflict markers and leaves the path unmerged", func() {
		op := conflicted()
		_, err := branchrebase.Resolve(context.Background(), branchrebase.ResolveRequest{Worktree: worktree, Operation: op.ID, Path: shared, Content: "<<<<<<< HEAD\nx\n=======\ny\n>>>>>>> topic\n"})
		Expect(err).To(MatchError(ContainSubstring("conflict markers at line 1")))
		Expect(git(worktree, "diff", "--name-only", "--diff-filter=U")).To(Equal(shared))
	})

	It("refuses paths that are not conflicted", func() {
		op := conflicted()
		_, err := branchrebase.Resolve(context.Background(), branchrebase.ResolveRequest{Worktree: worktree, Operation: op.ID, Path: "../escape.txt", Content: resolvedText})
		Expect(err).To(MatchError(ContainSubstring("is not a conflicted path")))
	})

	It("refuses a stale operation ID", func() {
		conflicted()
		_, err := branchrebase.Resolve(context.Background(), branchrebase.ResolveRequest{Worktree: worktree, Operation: "stale", Path: shared, Content: resolvedText})
		Expect(err).To(MatchError(ContainSubstring("operation")))
	})

	It("refuses to continue while paths are unmerged", func() {
		op := conflicted()
		result, err := branchrebase.Run(context.Background(), branchrebase.Options{Action: "continue", Worktree: worktree, Operation: op.ID})
		Expect(err).To(MatchError(ContainSubstring("unresolved conflicts: " + shared)))
		Expect(result.Conflicts).To(Equal([]string{shared}))
	})

	DescribeTable("stages the edited resolution, continues and restores saved edits", func(strategy branchrebase.Strategy, parents int) {
		opts.Strategy = strategy
		op := conflicted()
		op, err := branchrebase.Resolve(context.Background(), branchrebase.ResolveRequest{Worktree: worktree, Operation: op.ID, Path: shared, Content: resolvedText})
		Expect(err).NotTo(HaveOccurred())
		Expect(op.Conflicts).To(BeEmpty())
		op, err = branchrebase.Run(context.Background(), branchrebase.Options{Action: "continue", Worktree: worktree, Operation: op.ID})
		Expect(err).NotTo(HaveOccurred())
		Expect(op.Phase).To(Equal("done"))
		Expect(filepath.Join(worktree, shared)).To(HaveContents(resolvedText))
		Expect(filepath.Join(worktree, "local.txt")).To(HaveContents("local\n"))
		Expect(git(worktree, "branch", "--show-current")).To(Equal("topic"))
		Expect(git(worktree, "rev-list", "--parents", "-n1", "HEAD")).To(HaveLen(41*parents + 40))
	},
		Entry("rebase replays the commit", branchrebase.StrategyRebase, 1),
		Entry("merge records a merge commit", branchrebase.StrategyMerge, 2),
	)

	It("resolves by deleting the path", func() {
		op := conflicted()
		op, err := branchrebase.Resolve(context.Background(), branchrebase.ResolveRequest{Worktree: worktree, Operation: op.ID, Path: shared, Delete: true})
		Expect(err).NotTo(HaveOccurred())
		Expect(op.Conflicts).To(BeEmpty())
		Expect(filepath.Join(worktree, shared)).NotTo(BeAnExistingFile())
	})
})
