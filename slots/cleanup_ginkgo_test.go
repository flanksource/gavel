package slots

import (
	"context"
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Project pool cleanup", func() {
	var root, cache, repo, dir string
	var now time.Time
	var request Request
	BeforeEach(func() {
		root = GinkgoT().TempDir()
		cache = filepath.Join(root, "cache")
		repo = slotRepo(root, "repo")
		request = Request{Limits: Limits{Global: 2, Project: 1}, WorkDir: repo, CacheDir: cache, Command: "go test"}
		lease, err := Acquire(context.Background(), request)
		Expect(err).NotTo(HaveOccurred())
		Expect(lease.Close()).To(Succeed())
		_, id, err := ProjectDir(context.Background(), repo)
		Expect(err).NotTo(HaveOccurred())
		dir = filepath.Join(cache, "slots", "projects", id)
		now = time.Now()
	})
	sweep := func(delta time.Duration, dry bool) []Candidate {
		candidates, err := cleanup(cache, CleanupOptions{DryRun: dry}, now.Add(delta))
		Expect(err).NotTo(HaveOccurred())
		return candidates
	}
	It("requires 24 hours of observed absence, resetting when the repo returns", func() {
		Expect(os.Rename(repo, repo+"-away")).To(Succeed())
		Expect(sweep(0, true)).To(BeEmpty())
		Expect(sweep(25*time.Hour, false)).To(BeEmpty())
		Expect(sweep(48*time.Hour, false)).To(BeEmpty())
		Expect(os.Rename(repo+"-away", repo)).To(Succeed())
		Expect(sweep(49*time.Hour, false)).To(BeEmpty())
		Expect(os.Rename(repo, repo+"-away")).To(Succeed())
		Expect(sweep(50*time.Hour, false)).To(BeEmpty())
		Expect(sweep(74*time.Hour, true)).To(HaveLen(1))
		Expect(dir).To(BeADirectory())
		Expect(sweep(74*time.Hour, false)).To(HaveLen(1))
		Expect(dir).NotTo(BeADirectory())
		Expect(sweep(75*time.Hour, false)).To(BeEmpty())
	})
	It("removes only idle project metadata after 30 days", func() {
		Expect(sweep(29*24*time.Hour, false)).To(BeEmpty())
		Expect(sweep(30*24*time.Hour, false)).To(HaveLen(1))
		Expect(filepath.Join(repo, ".git")).To(BeADirectory())
		Expect(filepath.Join(cache, "slots", "global", "0.lock")).To(BeAnExistingFile())
		lease, err := Acquire(context.Background(), request)
		Expect(err).NotTo(HaveOccurred())
		Expect(lease.Close()).To(Succeed())
		Expect(dir).To(BeADirectory())
	})
	It("throttles automatic sweeps across acquisition and inspection", func(ctx SpecContext) {
		Expect(sweep(0, false)).To(BeEmpty())
		old := now.Add(-31 * 24 * time.Hour)
		Expect(os.Chtimes(filepath.Join(dir, "0.lock"), old, old)).To(Succeed())
		Expect(Inspect(cache, ToolLimits{})).To(HaveLen(2))
		Expect(os.Chtimes(filepath.Join(cache, "slots", "last-cleanup"), old, old)).To(Succeed())
		request.Limits.Project = 0
		lease, err := Acquire(ctx, request)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(lease.Close)
		Expect(dir).NotTo(BeADirectory())
	})
	It("protects an unlocked project while its request waits for global capacity", func(ctx SpecContext) {
		request.Limits.Global = 1
		blocker := request
		blocker.Limits.Project = 0
		lease, err := Acquire(ctx, blocker)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(lease.Close)
		wait, cancel := context.WithCancel(ctx)
		defer cancel()
		done := make(chan error, 1)
		go func() {
			_, err := Acquire(wait, request)
			done <- err
		}()
		Eventually(Leases).Should(ContainElement(HaveField("State", "waiting")))
		Expect(sweep(31*24*time.Hour, false)).To(BeEmpty())
		cancel()
		Expect(<-done).To(MatchError(context.Canceled))
		Expect(sweep(31*24*time.Hour, false)).To(HaveLen(1))
	})
	It("keeps pools on unavailable volumes and never treats the outage as absence", func() {
		p := projectSweep{root: filepath.Join(cache, "slots"), id: filepath.Base(dir), now: now}
		Expect(p.reason("/Volumes/gavel-test-unmounted-volume/repo/.git", now.Add(-40*24*time.Hour), now.Add(-48*time.Hour))).To(BeEmpty())
		Expect(filepath.Join(dir, missingMarker)).NotTo(BeAnExistingFile())
	})
	It("skips symlinks and leaves their targets untouched", func() {
		target := filepath.Join(root, "target")
		Expect(os.WriteFile(target, []byte("retain"), 0600)).To(Succeed())
		Expect(os.Symlink(target, filepath.Join(dir, "1.lock"))).To(Succeed())
		Expect(sweep(31*24*time.Hour, false)).To(BeEmpty())
		Expect(os.ReadFile(target)).To(Equal([]byte("retain")))
	})
	It("skips a holder and its queued successor across processes", func() {
		first := holderRequest{Request: request, Ready: filepath.Join(root, "first"), Hold: time.Second}
		cmd, out := startHolder(first)
		Eventually(first.Ready, 5*time.Second).Should(BeAnExistingFile())
		second := holderRequest{Request: request, Ready: filepath.Join(root, "second"), Hold: time.Second}
		next, log := startHolder(second)
		Expect(sweep(31*24*time.Hour, false)).To(BeEmpty())
		Expect(cmd.Wait()).To(Succeed(), out.String())
		Eventually(second.Ready, 5*time.Second).Should(BeAnExistingFile())
		Expect(sweep(31*24*time.Hour, false)).To(BeEmpty())
		Expect(next.Wait()).To(Succeed(), log.String())
	})
	DescribeTable("keeps ambiguous metadata", func(file string) {
		Expect(os.WriteFile(filepath.Join(dir, file), []byte("invalid"), 0600)).To(Succeed())
		Expect(sweep(31*24*time.Hour, false)).To(BeEmpty())
		Expect(dir).To(BeADirectory())
	}, Entry("unknown file", "notes"), Entry("malformed record", "0.lock"))
})
