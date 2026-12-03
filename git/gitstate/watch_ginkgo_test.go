package gitstate_test

import (
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/git/gitstate"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func enqueued(kind, source string) uint64 {
	GinkgoHelper()
	return observations("gavel_git_scans_enqueued_total", map[string]string{"kind": kind, "source": source})
}

func statusScans() uint64 {
	GinkgoHelper()
	var total uint64
	for _, result := range []string{"changed", "unchanged", "error"} {
		total += observations("gavel_git_status_scan_duration_seconds",
			map[string]string{"result": result, "fsmonitor": "false", "untracked_cache": "true", "shadow_index": "false"})
	}
	return total
}

var _ = Describe("metadata watcher", func() {
	const debounce = 20 * time.Millisecond

	It("ignores an attribute-only change to an index, as a scan reading it causes, and rescans on a real index write", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{Debounce: debounce, Idle: time.Hour, Hot: time.Hour})
		Expect(r.tracker.Start()).To(Succeed())
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		index := filepath.Join(r.root, ".git", "index")
		info, err := os.Stat(index)
		Expect(err).NotTo(HaveOccurred())
		before := enqueued("status", "watch")

		Expect(os.Chtimes(index, time.Now(), info.ModTime())).To(Succeed())
		Expect(os.Chmod(index, 0o600)).To(Succeed())

		Consistently(func() uint64 { return enqueued("status", "watch") }).
			WithTimeout(20 * debounce).WithPolling(debounce).Should(Equal(before))

		write(r.root, "staged.txt", "s\n")
		git(r.root, "add", "staged.txt")

		Eventually(func() uint64 { return enqueued("status", "watch") }).
			WithTimeout(10 * time.Second).WithPolling(debounce).Should(BeNumerically(">", before))
	})

	It("rescans refs when a fetch writes FETCH_HEAD", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{Debounce: debounce, Idle: time.Hour, Hot: time.Hour})
		Expect(r.tracker.Start()).To(Succeed())
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		before := enqueued("refs", "watch")

		Expect(os.WriteFile(filepath.Join(r.root, ".git", "FETCH_HEAD"), []byte(r.base+"\t\tbranch 'main' of origin\n"), 0o644)).To(Succeed())

		Eventually(func() uint64 { return enqueued("refs", "watch") }).
			WithTimeout(10 * time.Second).WithPolling(debounce).Should(BeNumerically(">", before))
	})
})

var _ = Describe("worktree watcher", func() {
	const (
		hot = 200 * time.Millisecond
		// settle is longer than the watcher's latency plus a cadence tick.
		settle = 3 * time.Second
	)

	// watched is a started tracker whose worktrees, neither focused nor an
	// agent's and an hour from their next poll, are covered by file events and
	// have been scanned since.
	watched := func(ctx SpecContext) *trackedRepo {
		GinkgoHelper()
		if !gitstate.WorktreeEventsAvailable {
			Skip("this build cannot watch worktrees for file events")
		}
		r := newTrackedRepo(ctx, gitstate.Options{Hot: hot, Idle: time.Hour, MaxIdle: time.Hour})
		Expect(r.tracker.Start()).To(Succeed())
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		Eventually(r.tracker.WatchedWorktrees).WithTimeout(10 * time.Second).Should(Equal([]string{r.root, r.feature}))
		Eventually(r.tracker.DirtyWorktrees).WithTimeout(10*time.Second).Should(BeEmpty(), "a newly watched worktree is scanned once")
		return r
	}
	unstaged := func(ctx SpecContext, r *trackedRepo) int {
		GinkgoHelper()
		state, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		return state.Worktrees[1].Changes.Unstaged
	}

	It("rescans a worktree soon after a tracked file in it is edited in place", func(ctx SpecContext) {
		r := watched(ctx)
		Expect(unstaged(ctx, r)).To(BeZero())

		file, err := os.OpenFile(filepath.Join(r.feature, "a.txt"), os.O_APPEND|os.O_WRONLY, 0)
		Expect(err).NotTo(HaveOccurred())
		_, err = file.WriteString("a3\n")
		Expect(err).NotTo(HaveOccurred())
		Expect(file.Close()).To(Succeed())

		Eventually(func() int { return unstaged(ctx, r) }).WithTimeout(10 * time.Second).Should(Equal(1))
	})

	It("starts watching a worktree added later without rescanning the ones it already watched", func(ctx SpecContext) {
		r := watched(ctx)
		before := enqueued("status", "events")
		late := filepath.Join(filepath.Dir(r.root), "wt-late")

		git(r.root, "worktree", "add", "-q", "-b", "late", late, r.base)

		Eventually(r.tracker.WatchedWorktrees).WithTimeout(10 * time.Second).Should(Equal([]string{r.root, r.feature, late}))
		Eventually(r.tracker.DirtyWorktrees).WithTimeout(10 * time.Second).Should(BeEmpty())
		Consistently(func() uint64 { return enqueued("status", "events") }).WithTimeout(settle).
			Should(BeNumerically("<=", before+1), "only the new worktree is scanned for having become watched")
	})

	It("stops watching a worktree that is removed without rescanning the ones that remain", func(ctx SpecContext) {
		r := watched(ctx)
		before := enqueued("status", "events")

		git(r.root, "worktree", "remove", "--force", r.feature)

		Eventually(r.tracker.WatchedWorktrees).WithTimeout(10 * time.Second).Should(Equal([]string{r.root}))
		Consistently(func() uint64 { return enqueued("status", "events") }).WithTimeout(settle).Should(Equal(before))
	})

	It("does not rescan a worktree for a write under its .git directory, nor for a scan of it", func(ctx SpecContext) {
		r := watched(ctx)
		before := enqueued("status", "events")
		scans := statusScans()

		objects := filepath.Join(r.root, ".git", "objects", "zz")
		Expect(os.MkdirAll(objects, 0o755)).To(Succeed())
		write(objects, "loose", "x")
		r.tracker.Touch(r.root)
		Eventually(statusScans).WithTimeout(10*time.Second).Should(BeNumerically(">", scans), "the touched worktree is scanned")

		Consistently(func() uint64 { return enqueued("status", "events") }).WithTimeout(settle).Should(Equal(before))
	})

	It("rescans a worktree whose ignored files keep changing fewer times than the cadence ticks", func(ctx SpecContext) {
		const churn = 6 * time.Second // a scan per cadence tick would be 6
		r := watched(ctx)
		before := enqueued("status", "events")
		write(filepath.Join(r.root, ".git", "info"), "exclude", "build/\n")
		build := filepath.Join(r.root, "build")
		Expect(os.MkdirAll(build, 0o755)).To(Succeed())
		Eventually(func() uint64 { return enqueued("status", "events") }).WithTimeout(10*time.Second).
			Should(BeNumerically(">", before), "the new directory and patterns are scanned")
		Eventually(r.tracker.DirtyWorktrees).WithTimeout(10 * time.Second).Should(BeEmpty())
		before = enqueued("status", "events")

		for deadline := time.Now().Add(churn); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			write(build, "out.o", time.Now().String())
		}

		Expect(enqueued("status", "events") - before).To(And(BeNumerically(">=", 1), BeNumerically("<=", 4)))
	})
})

var _ = Describe("scan queue", func() {
	It("runs a scan requested again while it waits for a slot once", func(ctx SpecContext) {
		const requests = 3
		r := newTrackedRepo(ctx, gitstate.Options{Concurrency: 1})
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		before := statusScans()

		release := r.tracker.HoldSlot()
		for range requests {
			r.tracker.Touch(r.feature)
		}
		release()

		Eventually(statusScans).WithTimeout(10 * time.Second).Should(Equal(before + 1))
		Consistently(statusScans).WithTimeout(500 * time.Millisecond).Should(Equal(before + 1))
	})
})
