package gitstate_test

import (
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/git/gitstate"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("idle poll backoff", func() {
	const (
		idle    = time.Minute
		maxIdle = 30 * time.Minute
	)

	DescribeTable("doubles the idle interval per unchanged scan, up to the cap",
		func(streak int, expected time.Duration) {
			Expect(gitstate.Backoff(idle, maxIdle, streak)).To(Equal(expected))
		},
		Entry("after a change", 0, idle),
		Entry("after one unchanged scan", 1, 2*idle),
		Entry("after four unchanged scans", 4, 16*idle),
		Entry("when doubling would pass the cap", 5, maxIdle),
		Entry("after a streak long enough to overflow a shift", 100, maxIdle),
	)

	It("spreads an interval by at most a tenth either way", func() {
		const samples = 200
		for range samples {
			Expect(gitstate.Jitter(idle)).To(BeNumerically(">=", idle-idle/10))
			Expect(gitstate.Jitter(idle)).To(BeNumerically("<=", idle+idle/10))
		}
	})
})

var _ = Describe("focused repo refs", func() {
	It("rescans the refs of a repository at the hot cadence while one of its worktrees is focused", func(ctx SpecContext) {
		const hot = 200 * time.Millisecond
		r := newTrackedRepo(ctx, gitstate.Options{Idle: time.Hour, MaxIdle: time.Hour, Hot: hot})
		Expect(r.tracker.Start()).To(Succeed())
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		before := enqueued("refs", "cadence")

		Consistently(func() uint64 { return enqueued("refs", "cadence") }).
			WithTimeout(1500*time.Millisecond).Should(Equal(before), "unfocused refs wait out the idle interval")

		r.tracker.Focus(r.feature, time.Minute)

		Eventually(func() uint64 { return enqueued("refs", "cadence") }).
			WithTimeout(5 * time.Second).Should(BeNumerically(">=", before+2))
	})
})

var _ = Describe("the hot cadence", func() {
	const (
		hot  = 10 * time.Minute
		idle = 8 * time.Hour
	)

	It("rescans an agent's worktree at the hot interval after a change and half as often after each unchanged scan", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{Hot: hot, Idle: idle, MaxIdle: idle})
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		r.tracker.SetActive([]string{r.feature})
		Expect(r.tracker.DueWorktrees(time.Now().Add(hot+time.Minute))).To(Equal([]string{r.feature}),
			"the first scan recorded a change")

		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())

		Expect(r.tracker.DueWorktrees(time.Now().Add(hot+hot/2))).To(BeEmpty(), "one unchanged scan doubles the interval")
		Expect(r.tracker.DueWorktrees(time.Now().Add(2*hot + time.Minute))).To(Equal([]string{r.feature}))
	})

	It("keeps rescanning a focused worktree at the hot interval however long it stays unchanged", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{Hot: hot, Idle: idle, MaxIdle: idle})
		for range 3 {
			Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		}
		r.tracker.SetActive([]string{r.feature})
		Expect(r.tracker.DueWorktrees(time.Now().Add(hot + time.Minute))).To(BeEmpty())
		scans := statusScans()

		r.tracker.Focus(r.feature, 24*time.Hour)
		Eventually(statusScans).WithTimeout(10*time.Second).Should(Equal(scans+1), "taking the focus scans once")

		Expect(r.tracker.DueWorktrees(time.Now().Add(hot + time.Minute))).To(Equal([]string{r.feature}))
	})
})

var _ = Describe("worktree file events", func() {
	const (
		hot     = 10 * time.Minute
		idle    = 4 * time.Hour
		maxIdle = 16 * time.Hour
	)
	opts := gitstate.Options{Hot: hot, Idle: idle, MaxIdle: maxIdle}
	after := func(d time.Duration) time.Time { return time.Now().Add(d) }

	// scanned is a repository whose worktrees were each scanned once, and found
	// changed, before file events began to cover them.
	scanned := func(ctx SpecContext) *trackedRepo {
		GinkgoHelper()
		r := newTrackedRepo(ctx, opts)
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		return r
	}

	It("scans a focused worktree only once a file in it has changed, and no sooner than the hot interval", func(ctx SpecContext) {
		r := scanned(ctx)
		before := statusScans()
		r.tracker.Focus(r.feature, 24*time.Hour)
		Eventually(statusScans).WithTimeout(10*time.Second).Should(Equal(before+1), "taking the focus scans once")
		r.tracker.WatchWorktrees()
		Expect(r.tracker.DueWorktrees(after(hot+time.Minute))).To(BeEmpty(), "nothing changed")

		r.tracker.FileChanged(filepath.Join(r.feature, "a.txt"))

		Expect(r.tracker.DueWorktrees(after(hot / 2))).To(BeEmpty())
		Expect(r.tracker.DueWorktrees(after(hot + time.Minute))).To(Equal([]string{r.feature}))
	})

	It("scans an agent's changed worktree at the hot interval, doubling it per scan that found nothing", func(ctx SpecContext) {
		r := scanned(ctx)
		r.tracker.SetActive([]string{r.feature})
		r.tracker.WatchWorktrees()
		Expect(r.tracker.DueWorktrees(after(hot+time.Minute))).To(BeEmpty(), "nothing changed")

		r.tracker.FileChanged(filepath.Join(r.feature, "a.txt"))
		Expect(r.tracker.DueWorktrees(after(hot + time.Minute))).To(Equal([]string{r.feature}))

		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		Expect(r.tracker.DirtyWorktrees()).To(BeEmpty(), "a scan takes the change it was told of")
		r.tracker.FileChanged(filepath.Join(r.feature, "a.txt"))

		Expect(r.tracker.DueWorktrees(after(hot + hot/2))).To(BeEmpty())
		Expect(r.tracker.DueWorktrees(after(2*hot + time.Minute))).To(Equal([]string{r.feature}))
	})

	It("scans any other changed worktree at the hot interval, doubling it per scan that found nothing up to the longest idle interval", func(ctx SpecContext) {
		const unchanged = 5 // 32 × hot: past idle, short of maxIdle
		r := scanned(ctx)
		for range unchanged {
			Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		}
		r.tracker.WatchWorktrees()

		r.tracker.FileChanged(filepath.Join(r.feature, "new", "file.txt"))

		Expect(r.tracker.DueWorktrees(after(31 * hot))).To(BeEmpty())
		Expect(r.tracker.DueWorktrees(after(33 * hot))).To(Equal([]string{r.feature}))
	})

	DescribeTable("marks the worktrees whose status a change may alter",
		func(ctx SpecContext, changed func(r *trackedRepo, nested string) string, expected func(r *trackedRepo, nested string) []string) {
			r := newTrackedRepo(ctx, opts)
			nested := filepath.Join(r.root, "nested")
			git(r.root, "worktree", "add", "-q", "-b", "nested", nested, r.base)
			// As a checkout keeps the worktrees inside it: ignored.
			write(filepath.Join(r.root, ".git", "info"), "exclude", "nested/\n")
			state, err := r.tracker.State(ctx, r.root)
			Expect(err).NotTo(HaveOccurred())
			for _, wt := range state.Worktrees {
				Expect(wt.StatusError).To(BeEmpty(), "first scan of %s", wt.Path)
			}
			r.tracker.WatchWorktrees()

			r.tracker.FileChanged(changed(r, nested))

			Expect(r.tracker.DirtyWorktrees()).To(Equal(expected(r, nested)))
		},
		Entry("a file in a worktree: that worktree",
			func(r *trackedRepo, _ string) string { return filepath.Join(r.feature, "dir", "file.txt") },
			func(r *trackedRepo, _ string) []string { return []string{r.feature} }),
		Entry("a file in a worktree nested in another checkout: the nested worktree alone",
			func(_ *trackedRepo, nested string) string { return filepath.Join(nested, "file.txt") },
			func(_ *trackedRepo, nested string) []string { return []string{nested} }),
		Entry("a file under a name differing in case from the worktree's: that worktree",
			func(r *trackedRepo, _ string) string {
				return filepath.Join(filepath.Dir(r.feature), "WT-Feature", "file.txt")
			},
			func(r *trackedRepo, _ string) []string { return []string{r.feature} }),
		Entry("git's objects, refs or index: none, they are the metadata watcher's",
			func(r *trackedRepo, _ string) string { return filepath.Join(r.root, ".git", "objects", "ab") },
			func(*trackedRepo, string) []string { return nil }),
		Entry("the repository's exclude patterns: every worktree of the repository",
			func(r *trackedRepo, _ string) string { return filepath.Join(r.root, ".git", "info") },
			func(r *trackedRepo, nested string) []string { return []string{r.root, nested, r.feature} }),
		Entry("a submodule's git directory: the worktree holding it",
			func(r *trackedRepo, _ string) string { return filepath.Join(r.root, ".git", "modules", "lib") },
			func(r *trackedRepo, _ string) []string { return []string{r.root} }),
		Entry("a directory named like a git directory elsewhere in a worktree: that worktree",
			func(r *trackedRepo, _ string) string { return filepath.Join(r.feature, "vendor", ".git", "config") },
			func(r *trackedRepo, _ string) []string { return []string{r.feature} }),
		Entry("a path outside every worktree: none",
			func(r *trackedRepo, _ string) string { return filepath.Join(filepath.Dir(r.root), "elsewhere") },
			func(*trackedRepo, string) []string { return nil }),
	)

	It("sweeps a worktree no event was reported for only once the longest idle interval has passed", func(ctx SpecContext) {
		r := scanned(ctx) // found changed: an unwatched worktree is polled again an idle interval later
		r.tracker.WatchWorktrees()

		Expect(r.tracker.DueWorktrees(after(idle + idle/2))).To(BeEmpty())
		Expect(r.tracker.DueWorktrees(after(maxIdle + maxIdle/5))).To(Equal([]string{r.root, r.feature}))
	})

	It("keeps a worktree marked when the scan started for its change fails", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, opts)
		missing, _ := removeLockedWorktree(r)
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		r.tracker.WatchWorktrees()
		r.tracker.FileChanged(filepath.Join(missing, "file.txt"))

		Expect(r.tracker.Rescan(ctx, r.root)).NotTo(Succeed())

		Expect(r.tracker.DirtyWorktrees()).To(Equal([]string{missing}))
	})

	It("polls a worktree that file events no longer cover as if they never had, whatever they last reported", func(ctx SpecContext) {
		r := scanned(ctx)
		r.tracker.WatchWorktrees()
		r.tracker.FileChanged(filepath.Join(r.feature, "a.txt"))
		r.tracker.UnwatchWorktrees()

		Expect(r.tracker.DueWorktrees(after(hot + time.Minute))).To(BeEmpty())
	})

	It("scans every worktree under a path whose events were dropped", func(ctx SpecContext) {
		r := scanned(ctx)
		r.tracker.WatchWorktrees()

		r.tracker.EventsDropped(filepath.Dir(r.root))

		Expect(r.tracker.DueWorktrees(after(hot + time.Minute))).To(Equal([]string{r.root, r.feature}))
	})

	It("keeps polling a focused worktree that file events do not cover", func(ctx SpecContext) {
		r := scanned(ctx)
		before := statusScans()
		r.tracker.Focus(r.feature, 24*time.Hour)
		Eventually(statusScans).WithTimeout(10 * time.Second).Should(Equal(before + 1))

		Expect(r.tracker.DueWorktrees(after(hot + time.Minute))).To(Equal([]string{r.feature}))
	})
})

var _ = Describe("a scan underway", func() {
	It("is not asked for again by the cadence, however long it takes", func(ctx SpecContext) {
		const farFuture = 24 * time.Hour
		r := newTrackedRepo(ctx, gitstate.Options{})
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		Expect(r.tracker.DueWorktrees(time.Now().Add(farFuture))).To(Equal([]string{r.root, r.feature}))
		waiting, release := heldGitStatus()
		scans := statusScans()

		r.tracker.Touch(r.feature)
		Eventually(waiting).WithTimeout(10 * time.Second).WithPolling(20 * time.Millisecond).Should(BeTrue())

		Expect(r.tracker.DueWorktrees(time.Now().Add(farFuture))).To(Equal([]string{r.root}))
		// The held scan is let finish here, not in a later spec's counts.
		release()
		Eventually(statusScans).WithTimeout(30 * time.Second).Should(Equal(scans + 1))
	})
})

var _ = Describe("poll schedule", func() {
	It("backs off after each unchanged scan and returns to the idle interval after a change", func() {
		const (
			idle    = time.Minute
			maxIdle = 4 * time.Minute
		)
		scans := []bool{false, false, false, false, true, false}
		expected := []time.Duration{2 * idle, 4 * idle, maxIdle, maxIdle, idle, 2 * idle}

		intervals := gitstate.IdleIntervals(scans, idle, maxIdle)

		Expect(intervals).To(HaveLen(len(expected)))
		for i, interval := range intervals {
			Expect(interval).To(BeNumerically("~", expected[i], expected[i]/10), "scan %d (changed=%t)", i, scans[i])
		}
	})
})
