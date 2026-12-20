package slots

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/sdk/status"
	"github.com/gofrs/flock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/shirou/gopsutil/v4/cpu"
)

var _ = Describe("Inspecting slots", func() {
	It("computes user, kernel and idle shares from two host readings", func() {
		before := cpu.TimesStat{User: 20, Idle: 10}
		after := cpu.TimesStat{User: 48, Nice: 2, System: 15, Irq: 3, Softirq: 2, Idle: 55, Iowait: 5}
		var usage HostUsage
		usage.cpuShares(before, after)
		Expect(usage).To(Equal(HostUsage{User: 30, Kernel: 20, Idle: 50}))
		usage.cpuShares(before, before)
		Expect(usage.CPUErr).To(HaveOccurred())
	})
	It("combines per-core CPU readings before calculating utilization", func() {
		cores := []cpu.TimesStat{{User: 12, Nice: 2, Idle: 3}, {User: 1, System: 5, Idle: 8}}
		Expect(sumCPUTimes(cores)).To(Equal(cpu.TimesStat{User: 13, Nice: 2, System: 5, Idle: 11}))
	})
	var root, cache, repo, project, projectPool string
	limits := Limits{Global: 2, Project: 1}
	BeforeEach(func() {
		root = GinkgoT().TempDir()
		cache = filepath.Join(root, "cache")
		repo = slotRepo(root, "repo")
		var id string
		var err error
		project, id, err = ProjectDir(context.Background(), repo)
		Expect(err).NotTo(HaveOccurred())
		projectPool = "project/" + id
	})
	acquire := func(ctx context.Context, command string) (*Lease, error) {
		return Acquire(ctx, Request{Limits: limits, WorkDir: repo, CacheDir: cache, Command: command})
	}

	It("shows a held lease in both pools until it closes", func(ctx SpecContext) {
		lease, err := acquire(ctx, "go test ./a")
		Expect(err).NotTo(HaveOccurred())

		Expect(Leases()).To(ConsistOf(
			leaseAt(project, projectPool, 1, 0, status.LeaseHeld),
			leaseAt(repo, "global", 2, 0, status.LeaseHeld),
		))
		pools, err := Inspect(cache, ToolLimits{})
		Expect(err).NotTo(HaveOccurred())
		Expect(pools).To(HaveLen(2))
		Expect(pools[0].Name).To(Equal("global"))
		Expect(pools[0].Limit).To(Equal(2))
		Expect(pools[1]).To(SatisfyAll(
			HaveField("Name", projectPool), HaveField("Project", project), HaveField("Limit", 1),
		))
		for _, pool := range pools {
			Expect(pool.Held).To(HaveLen(1))
			Expect(pool.Held[0].Owner).To(SatisfyAll(
				HaveField("PID", os.Getpid()), HaveField("Command", "go test ./a"), HaveField("Started", Not(BeZero())),
			))
		}

		Expect(lease.Close()).To(Succeed())
		Expect(Leases()).To(BeEmpty())
		pools, err = Inspect(cache, ToolLimits{})
		Expect(err).NotTo(HaveOccurred())
		for _, pool := range pools {
			Expect(pool.Held).To(BeEmpty(), "the stale owner record of %s is not a holder", pool.Name)
		}
	})

	It("keeps the global owner's directory and resolves the idle project", func(ctx SpecContext) {
		lease, err := acquire(ctx, "go test")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(lease.Close)
		pools, err := Inspect(cache, ToolLimits{})
		Expect(err).NotTo(HaveOccurred())
		Expect(pools[0].Held[0].Owner.Project).To(Equal(repo))
		Expect(lease.Close()).To(Succeed())
		Expect(Inspect(cache, ToolLimits{})).To(ContainElement(HaveField("Project", project)))
	})

	It("distinguishes linked worktrees even with only a project limit", func(ctx SpecContext) {
		worktree := filepath.Join(root, "branch")
		slotGit(repo, "worktree", "add", "-q", "--detach", worktree)
		lease, err := Acquire(ctx, Request{Limits: Limits{Project: 1}, CacheDir: cache, WorkDir: worktree, Command: "go test"})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(lease.Close)
		pools, err := Inspect(cache, ToolLimits{})
		Expect(err).NotTo(HaveOccurred())
		Expect(pools[0].Project).To(Equal(project))
		Expect(pools[0].Held[0].Owner.WorkDir).To(Equal(worktree))
	})
	It("tracks a queued Acquire until it gives up", func(ctx SpecContext) {
		held, err := acquire(ctx, "go test ./a")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(held.Close)
		waitCtx, cancel := context.WithCancel(ctx)
		errs := make(chan error, 1)
		go func() {
			_, err := acquire(waitCtx, "go test ./b")
			errs <- err
		}()
		Eventually(Leases).Should(ContainElement(leaseAt(project, projectPool, 1, -1, status.LeaseWaiting)))
		cancel()
		Eventually(errs).Should(Receive(MatchError(context.Canceled)))
		Expect(Leases()).To(HaveLen(2))
		Expect(Leases()).NotTo(ContainElement(HaveField("State", status.LeaseWaiting)))
	})

	It("lists the waiters other processes publish under their pool", func() {
		Expect(os.MkdirAll(status.Dir(cache), 0o700)).To(Succeed())
		waiting := status.Lease{Pool: projectPool, Project: project, Limit: 3, Index: -1, State: status.LeaseWaiting, Command: "go test ./c"}
		data, err := json.Marshal(status.Status{PID: os.Getpid(), Slots: []status.Lease{waiting}})
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(status.Path(cache, os.Getpid()), data, 0o600)).To(Succeed())

		pools, err := Inspect(cache, ToolLimits{})
		Expect(err).NotTo(HaveOccurred())
		Expect(pools).To(HaveLen(1))
		Expect(pools[0]).To(SatisfyAll(
			HaveField("Name", projectPool), HaveField("Project", project), HaveField("Limit", 3),
			HaveField("Waiting", ConsistOf(Waiter{PID: os.Getpid(), Lease: waiting})),
		))
	})

	It("names a held slot whose owner record is corrupt", func() {
		dir := filepath.Join(cache, "slots", "global")
		Expect(os.MkdirAll(dir, 0o700)).To(Succeed())
		path := filepath.Join(dir, "0.lock")
		lock := flock.New(path)
		Expect(lock.Lock()).To(Succeed())
		DeferCleanup(lock.Close)
		Expect(os.WriteFile(path, []byte("{not json"), 0o600)).To(Succeed())

		_, err := Inspect(cache, ToolLimits{})
		Expect(err).To(MatchError(ContainSubstring(path)))
	})

	It("is empty before any slot was taken", func() {
		Expect(Inspect(cache, ToolLimits{})).To(BeEmpty())
	})
})

// leaseAt matches a lease by where it is and what state it is in.
func leaseAt(project, pool string, limit, index int, state string) OmegaMatcher {
	return SatisfyAll(
		HaveField("Project", project), HaveField("Pool", pool), HaveField("Limit", limit),
		HaveField("Index", index), HaveField("State", state),
	)
}
