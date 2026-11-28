package gitstate_test

import (
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/git/gitstate"
	"github.com/flanksource/gavel/internal/safefs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// removeLockedWorktree adds a locked, detached worktree holding one commit to
// r and removes its directory, returning its path and that commit.
func removeLockedWorktree(r *trackedRepo) (path, head string) {
	GinkgoHelper()
	path = filepath.Join(filepath.Dir(r.root), "wt-initializing")
	git(r.root, "worktree", "add", "--detach", path, r.base)
	head = commit(path, "detached.txt", "historical snapshot\n", "test: detached snapshot")
	git(r.root, "worktree", "lock", "--reason", "initializing", path)
	Expect(safefs.SafeRemove(path, safefs.RemoveContext{AllowedRoot: filepath.Dir(path)})).To(Succeed())
	return path, head
}

var _ = Describe("Missing locked worktrees", func() {
	It("loads healthy branches and records a missing detached checkout's error separately", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		missing, head := removeLockedWorktree(r)
		at, err := time.Parse(time.RFC3339, git(r.root, "log", "-1", "--format=%cI", head))
		Expect(err).NotTo(HaveOccurred())

		state, err := r.tracker.State(ctx, r.root)

		Expect(err).NotTo(HaveOccurred())
		Expect(state.Error).To(BeEmpty())
		Expect(state.Branches).To(HaveLen(1))
		Expect(state.Branches[0].Name).To(Equal("feature"))
		Expect(state.Worktrees).To(HaveLen(3))
		Expect(state.Worktrees[0].StatusError).To(BeEmpty())
		Expect(state.Worktrees).To(ContainElement(And(
			HaveField("Path", missing), HaveField("Head", head),
			HaveField("LastCommitAt", at.UTC()),
			HaveField("StatusError", ContainSubstring("no such file or directory")),
		)))
	})

	It("records the failure of a scan that keeps failing the same way once", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		missing, _ := removeLockedWorktree(r)
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		recordedAt := func() (at time.Time) {
			GinkgoHelper()
			Expect(r.db.Raw(`SELECT status_scanned_at FROM git_worktrees WHERE path = ?`, missing).Scan(&at).Error).To(Succeed())
			return at
		}
		first := recordedAt()
		Expect(first).NotTo(BeZero())

		Expect(r.tracker.Rescan(ctx, r.root)).To(MatchError(ContainSubstring("no such file or directory")))

		Expect(recordedAt()).To(BeTemporally("==", first))
	})
})
