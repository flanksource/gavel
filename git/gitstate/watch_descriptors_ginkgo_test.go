package gitstate_test

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/git/gitstate"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func openDescriptors() int {
	GinkgoHelper()
	entries, err := os.ReadDir("/dev/fd")
	Expect(err).NotTo(HaveOccurred())
	return len(entries)
}

var _ = Describe("git metadata and worktree watches", func() {
	const (
		gitEntries     = 300
		extraWorktrees = 10
		refCycles      = 10
		// maxGrowth allows for scans' database connections and git children; a
		// descriptor per .git entry, per worktree ancestor or per recreated refs
		// directory exceeds it many times over.
		maxGrowth = 40
	)

	It("holds no descriptor per .git entry, per worktree or per recreated refs directory", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{Debounce: 20 * time.Millisecond, Idle: time.Hour, Hot: time.Hour})
		Expect(r.tracker.Start()).To(Succeed())
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		before := openDescriptors()

		for i := range gitEntries {
			write(filepath.Join(r.root, ".git"), fmt.Sprintf("entry-%d", i), "x")
		}
		worktrees := []string{r.root, r.feature}
		for i := range extraWorktrees {
			path := filepath.Join(filepath.Dir(r.root), fmt.Sprintf("wt-%02d", i))
			git(r.root, "worktree", "add", "-q", "-b", fmt.Sprintf("extra-%d", i), path, r.base)
			worktrees = append(worktrees, path)
		}
		for range refCycles {
			git(r.root, "branch", "fix/cycle", r.base)
			git(r.root, "branch", "-D", "fix/cycle")
		}
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		if gitstate.WorktreeEventsAvailable {
			Eventually(r.tracker.WatchedWorktrees).WithTimeout(10 * time.Second).Should(HaveLen(len(worktrees)))
		}

		Consistently(func() int { return openDescriptors() - before }).WithTimeout(3 * time.Second).
			Should(BeNumerically("<", maxGrowth))
	})

	It("rescans refs when a branch is created under a new refs/heads prefix", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{Debounce: 20 * time.Millisecond, Idle: time.Hour, Hot: time.Hour})
		Expect(r.tracker.Start()).To(Succeed())
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		before := enqueued("refs", "watch")

		git(r.root, "branch", "topic/new-prefix", r.base)

		Eventually(func() uint64 { return enqueued("refs", "watch") }).
			WithTimeout(10 * time.Second).Should(BeNumerically(">", before))
	})

	It("rescans the refs of a watched worktree that is moved away", func(ctx SpecContext) {
		if !gitstate.WorktreeEventsAvailable {
			Skip("this build cannot watch worktrees for file events")
		}
		r := newTrackedRepo(ctx, gitstate.Options{Hot: 200 * time.Millisecond, Idle: time.Hour, MaxIdle: time.Hour})
		Expect(r.tracker.Start()).To(Succeed())
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		Eventually(r.tracker.WatchedWorktrees).WithTimeout(10 * time.Second).Should(Equal([]string{r.root, r.feature}))
		before := enqueued("refs", "events")

		Expect(os.Rename(r.feature, r.feature+"-moved")).To(Succeed())

		Eventually(func() uint64 { return enqueued("refs", "events") }).
			WithTimeout(10 * time.Second).Should(BeNumerically(">", before))
	})
})
