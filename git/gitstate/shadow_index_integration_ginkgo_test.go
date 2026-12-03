package gitstate_test

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/git/gitstate"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// shadowed is a tracked repository whose status scans run against index
// copies kept under the returned directory.
func shadowed(ctx context.Context) (*trackedRepo, string) {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	return newTrackedRepo(ctx, gitstate.Options{ShadowDir: dir}), dir
}

// indexCopies lists the index copies under dir.
func indexCopies(dir string) []string {
	GinkgoHelper()
	copies, err := filepath.Glob(filepath.Join(dir, "*", "index"))
	Expect(err).NotTo(HaveOccurred())
	return copies
}

// touched gives a tracked file a new modification time and the content it
// had: a status scan re-reads it and has its new stat to record in an index.
func touched(dir, file string) {
	GinkgoHelper()
	at := time.Now().Add(-time.Hour)
	Expect(os.Chtimes(filepath.Join(dir, file), at, at)).To(Succeed())
}

var _ = Describe("a status scan against an index copy", func() {
	It("records what git refreshes and caches in the copy, leaving the worktree's own index as it was", func(ctx SpecContext) {
		r, dir := shadowed(ctx)
		index := filepath.Join(r.root, ".git", "index")
		before, err := os.ReadFile(index)
		Expect(err).NotTo(HaveOccurred())
		info, err := os.Stat(index)
		Expect(err).NotTo(HaveOccurred())
		touched(r.root, "README.md")

		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())

		after, err := os.ReadFile(index)
		Expect(err).NotTo(HaveOccurred())
		Expect(after).To(Equal(before))
		unchanged, err := os.Stat(index)
		Expect(err).NotTo(HaveOccurred())
		Expect(unchanged.ModTime()).To(Equal(info.ModTime()))
		copied, err := os.ReadFile(gitstate.ShadowIndex(dir, r.root))
		Expect(err).NotTo(HaveOccurred())
		Expect(copied).NotTo(Equal(before), "the refreshed stat went to the copy")
		Expect(string(copied)).To(ContainSubstring("UNTR"), "git's untracked cache")
	})

	It("reports a file staged since the copy was made", func(ctx SpecContext) {
		r, _ := shadowed(ctx)
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		write(r.feature, "staged.txt", "s\n")
		git(r.feature, "add", "staged.txt")

		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())

		state, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Worktrees[1].Changes.Staged).To(Equal(1))
	})

	It("lists a file created in an untracked directory the cache already holds", func(ctx SpecContext) {
		r, _ := shadowed(ctx)
		Expect(os.MkdirAll(filepath.Join(r.feature, "dir", "sub"), 0o755)).To(Succeed())
		write(r.feature, "dir/a.txt", "a\n")
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		write(r.feature, "dir/sub/b.txt", "b\n")

		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())

		files, err := r.tracker.Files(ctx, r.root, r.feature)
		Expect(err).NotTo(HaveOccurred())
		paths := make([]string, len(files))
		for i, file := range files {
			paths[i] = file.Path
		}
		Expect(paths).To(ConsistOf("dir/a.txt", "dir/sub/b.txt"))
	})

	It("waits for another tracker's scan of the same worktree", func(ctx SpecContext) {
		r, dir := shadowed(ctx)
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		other := gitstate.NewTracker(gitstate.Options{Store: gitstate.NewStore(r.db), Context: r.runCtx, ShadowDir: dir})
		waiting, release := heldGitStatus()
		first, second := make(chan error, 1), make(chan error, 1)

		go func() { first <- r.tracker.Rescan(ctx, r.root) }()
		Eventually(waiting).WithTimeout(10 * time.Second).WithPolling(20 * time.Millisecond).Should(BeTrue())
		go func() { second <- other.Rescan(ctx, r.root) }()

		Consistently(heldStatusCalls).WithTimeout(time.Second).Should(Equal(1), "the second scan has not reached git")
		release()
		Eventually(first).WithTimeout(30 * time.Second).Should(Receive(BeNil()))
		Eventually(second).WithTimeout(30 * time.Second).Should(Receive(BeNil()))
	})

	It("runs no hook of the repository when git writes the copy, from its hooks directory or its configuration", func(ctx SpecContext) {
		r, _ := shadowed(ctx)
		markers := GinkgoT().TempDir()
		hooks := filepath.Join(r.root, ".git", "hooks")
		Expect(os.MkdirAll(hooks, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(hooks, "post-index-change"),
			[]byte("#!/bin/sh\n: > '"+filepath.Join(markers, "directory")+"'\n"), 0o755)).To(Succeed())
		git(r.root, "config", "hook.probe.event", "post-index-change")
		git(r.root, "config", "hook.probe.command", ": > '"+filepath.Join(markers, "configuration")+"'")
		touched(r.root, "README.md")

		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())

		ran, err := os.ReadDir(markers)
		Expect(err).NotTo(HaveOccurred())
		Expect(ran).To(BeEmpty())
	})

	It("scans a worktree whose index records a nested repository against its own index, leaving the nested repository's index as it was", func(ctx SpecContext) {
		// Git runs the nested repository's status in a child process that reads
		// that repository's own index whichever index the parent was given, and
		// would rewrite it if the parent may take locks. No .gitmodules is
		// needed for that: adding the directory is enough.
		r, _ := shadowed(ctx)
		nested := filepath.Join(r.feature, "nested")
		Expect(os.MkdirAll(nested, 0o755)).To(Succeed())
		git(nested, "init", "-q", "-b", "main")
		git(nested, "config", "user.email", "test@example.com")
		git(nested, "config", "user.name", "Test User")
		commit(nested, "n.txt", "n\n", "chore: nested")
		git(r.feature, "add", "nested")
		index := filepath.Join(nested, ".git", "index")
		before, err := os.ReadFile(index)
		Expect(err).NotTo(HaveOccurred())
		touched(nested, "n.txt")

		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())

		after, err := os.ReadFile(index)
		Expect(err).NotTo(HaveOccurred())
		Expect(after).To(Equal(before))
		state, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Worktrees[1].Changes.Staged).To(Equal(1), "the nested repository, added")
	})

	It("fails the scan of a worktree whose directory is gone instead of taking it to have no index", func(ctx SpecContext) {
		r, _ := shadowed(ctx)
		removeLockedWorktree(r)

		Expect(r.tracker.Rescan(ctx, r.root)).To(MatchError(ContainSubstring("find the git directory of worktree")))
	})

	It("refuses to keep the copies inside a worktree they are copies for", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		inside := gitstate.NewTracker(gitstate.Options{
			Store: gitstate.NewStore(r.db), Context: r.runCtx, ShadowDir: filepath.Join(r.root, ".copies"),
		})

		Expect(inside.Rescan(ctx, r.root)).To(MatchError(ContainSubstring("is inside worktree " + r.root)))
	})

	It("scans every worktree against its own index when git.shadowIndex is off", func(ctx SpecContext) {
		r, dir := shadowed(ctx)
		setProperty(gitstate.PropertyShadowIndex, "false")

		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())

		Expect(indexCopies(dir)).To(BeEmpty())
	})

	It("fails the scan, storing nothing, when the copies' directory is not an absolute path", func(ctx SpecContext) {
		// Git would look for the copy under the worktree, find no index and
		// report every tracked file deleted.
		r := newTrackedRepo(ctx, gitstate.Options{ShadowDir: "index-copies"})

		Expect(r.tracker.Rescan(ctx, r.root)).To(MatchError(ContainSubstring("must be an absolute path")))

		Expect(r.count(`SELECT count(*) FROM git_worktrees WHERE path IN (?, ?) AND (staged > 0 OR untracked > 0)`, r.root, r.feature)).To(BeZero())
	})

	It("copies the index of the worktree now at a path, not of the worktree that was there before", func(ctx SpecContext) {
		r, _ := shadowed(ctx)
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		// The moved worktree keeps its admin directory, and its index there;
		// the one added at its old path has another.
		git(r.root, "worktree", "move", r.feature, r.feature+"-moved")
		git(r.root, "worktree", "add", "-q", "-b", "second", r.feature, r.base)

		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())

		state, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Worktrees).To(ContainElement(And(
			HaveField("Path", r.feature), HaveField("Branch", "second"),
			HaveField("Changes", gitstate.Changes{}),
		)), "the moved worktree's index against these files reports its commit's file added and deleted")
	})

	It("removes the copy of a worktree that is gone, and every copy of a repository it stops tracking", func(ctx SpecContext) {
		r, dir := shadowed(ctx)
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		Expect(indexCopies(dir)).To(HaveLen(2))

		git(r.root, "worktree", "remove", "--force", r.feature)
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		Expect(indexCopies(dir)).To(Equal([]string{gitstate.ShadowIndex(dir, r.root)}))

		Expect(r.tracker.Untrack(r.root)).To(Succeed())
		Expect(indexCopies(dir)).To(BeEmpty())
	})
})
