package slots

import (
	"context"
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Adaptive slots", func() {
	// Swap counters are pages over one sampleInterval of 4 KiB pages, so 1024
	// pages is 2 MiB/s and 3000 pages is about 6 MB/s.
	DescribeTable("judges swap, memory level and user/kernel CPU together against the CPU target",
		func(host hostLoad, verdict pressureVerdict, reason string) {
			reading := host.reading()
			Expect(reading.verdict).To(Equal(verdict))
			Expect(reading.reason).To(Equal(reason))
		},
		Entry("swap-in with a memory warning on an idle host grows", hostLoad{user: 7, kernel: 8, swapIn: 3000, level: memoryWarning}, verdictGrow, ""),
		Entry("swap-out with a warning and kernel-dominated CPU thrashes", hostLoad{user: 10, kernel: 30, swapOut: 1024, level: memoryWarning}, verdictThrashing, HostSwapping),
		Entry("swap-out with user-dominated CPU and no warning holds", hostLoad{user: 20, kernel: 5, swapOut: 1024, level: memoryNormal}, verdictHold, ""),
		Entry("background paging below the swap-out threshold grows", hostLoad{user: 20, kernel: 5, swapOut: 4, level: memoryWarning}, verdictGrow, ""),
		Entry("busy CPU above the target band shrinks", hostLoad{user: 80, kernel: 10, level: memoryNormal}, verdictShrink, "cpu-pressure"),
		Entry("busy CPU inside the target band holds", hostLoad{user: 68, kernel: 10, level: memoryNormal}, verdictHold, ""),
		Entry("kernel contention shrinks below the target", hostLoad{user: 20, kernel: 45, level: memoryNormal}, verdictShrink, "kernel-pressure"),
		Entry("a warning with kernel time above user time shrinks", hostLoad{user: 12, kernel: 14, level: memoryWarning}, verdictShrink, "memory-pressure"),
		Entry("critical memory alone shrinks", hostLoad{user: 7, kernel: 8, level: memoryCritical}, verdictShrink, "memory-pressure"),
		Entry("Linux CPU stalls shrink", hostLoad{user: 30, kernel: 5, cpuStall: 600_000}, verdictShrink, "cpu-pressure"),
		Entry("Linux memory stalls shrink", hostLoad{user: 30, kernel: 5, memoryStall: 200_000}, verdictShrink, "memory-pressure"),
		Entry("low Linux headroom shrinks", hostLoad{user: 30, kernel: 5, headroom: new(.05)}, verdictShrink, "memory-pressure"),
		Entry("a configured target moves the band", hostLoad{user: 40, kernel: 5, target: .30}, verdictShrink, "cpu-pressure"),
	)

	It("shrinks after sustained pressure and holds capacity inside the target band", func() {
		state := adaptiveState{Ceiling: 8, Capacity: 8}
		now := time.Unix(1_000, 0)
		hot := hostLoad{user: 80, kernel: 10}.reading()
		for interval := range 3 {
			Expect(state.admission()).To(Equal(8))
			state.apply(hot, now.Add(time.Duration(interval)*sampleInterval))
		}
		Expect(state).To(HaveField("Capacity", 6))
		on := hostLoad{user: 68, kernel: 10}.reading()
		for interval := 3; interval < 20; interval++ {
			state.apply(on, now.Add(time.Duration(interval)*sampleInterval))
		}
		Expect(state.admission()).To(Equal(6))
		Expect(state.Pressure).To(Equal("on-target"))
	})

	It("grows in proportion to the headroom below the target", func() {
		state := adaptiveState{Ceiling: 8, Capacity: 2}
		now := time.Unix(1_000, 0)
		idle := hostLoad{user: 15, kernel: 5}.reading()
		for interval := range 2 {
			state.apply(idle, now.Add(time.Duration(interval)*sampleInterval))
			Expect(state.admission()).To(Equal(2))
		}
		state.apply(idle, now.Add(3*sampleInterval))
		Expect(state.admission()).To(Equal(7))
		Expect(state.Pressure).To(Equal("recovering"))
		for interval := 4; interval < 10; interval++ {
			state.apply(idle, now.Add(time.Duration(interval)*sampleInterval))
		}
		Expect(state.admission()).To(Equal(8))
		Expect(state.Pressure).To(BeEmpty())
	})

	It("pauses admission while thrashing and ramps back from one slot", func() {
		state := adaptiveState{Ceiling: 8, Capacity: 8}
		now := time.Unix(1_000, 0)
		thrash := hostLoad{user: 10, kernel: 30, swapOut: 1024, level: memoryWarning}.reading()
		state.apply(thrash, now)
		Expect(state.admission()).To(Equal(0))
		Expect(state.Swapping).To(BeFalse())
		state.apply(thrash, now.Add(sampleInterval))
		Expect(state.Swapping).To(BeTrue())
		idle := hostLoad{user: 10, kernel: 5, swapIn: 3000, level: memoryWarning}.reading()
		state.apply(idle, now.Add(2*sampleInterval))
		Expect(state).To(And(HaveField("Swapping", false), HaveField("Capacity", 1), HaveField("Pressure", "recovering")))
		for interval := 3; interval < 6; interval++ {
			state.apply(idle, now.Add(time.Duration(interval)*sampleInterval))
		}
		Expect(state.admission()).To(BeNumerically(">", 1))
	})

	It("rejects readings whose counters went backwards, crossed a boot or expired", func() {
		before := pressureSample{Boot: "boot-a", At: time.Unix(1_000, 0), PageSize: 4096, SwapIn: 10_000, SwapOut: 20_000, CPUUser: 10, CPUKernel: 10, CPUTotal: 100}
		after := before
		after.At = after.At.Add(sampleInterval)
		after.SwapIn += 6
		after.CPUUser, after.CPUTotal = 20, 200
		reading, valid := after.since(before, DefaultCPUTarget)
		Expect(valid).To(BeTrue())
		Expect([]float64{reading.swapIn, reading.busy, reading.user, reading.kernel}).To(Equal([]float64{12_288, .10, .10, 0}))
		for _, broken := range []func(*pressureSample){
			func(s *pressureSample) { s.SwapOut = 1 },
			func(s *pressureSample) { s.CPUKernel = 1 },
			func(s *pressureSample) { s.CPUTotal = before.CPUTotal },
			func(s *pressureSample) { s.CPUUser = 500 },
			func(s *pressureSample) { s.Boot = "boot-b" },
			func(s *pressureSample) { s.At = before.At.Add(sampleExpiry + time.Second) },
		} {
			next := after
			broken(&next)
			_, valid = next.since(before, DefaultCPUTarget)
			Expect(valid).To(BeFalse())
		}
	})

	It("counts high-index holders after shrinking the limit", func(ctx SpecContext) {
		c, state := testController()
		low := takeAdaptiveLease(ctx, c, "low", 2)
		high := takeAdaptiveLease(ctx, c, "high", 2)
		Expect(low.Close()).To(Succeed())
		state.Capacity = 1
		Expect(c.save(state)).To(Succeed())

		lease, waiting, _, err := c.try(ctx, []pool{c.global}, Owner{LeaseID: "queued"}, 2)
		Expect(err).NotTo(HaveOccurred())
		Expect(lease).To(BeNil())
		Expect(waiting).NotTo(BeNil())
		Expect(waiting.name).To(Equal("global"))
		Expect(high.Close()).To(Succeed())
		Expect(takeAdaptiveLease(ctx, c, "queued", 2).Count()).To(Equal(1))
	})

	It("revokes the largest supervised lease and waits for it to close before stopping a second test", func(ctx SpecContext) {
		c, state := testController()
		now := state.Sample.At
		c.now = func() time.Time { return now }
		unrelated := takeAdaptiveLease(ctx, c, "non-test", 1)
		small := takeAdaptiveLease(ctx, c, "test-a", 1)
		large := takeAdaptiveLease(ctx, c, "test-b", 2)
		Expect(small.registerTest(ctx)).To(Succeed())
		Expect(large.registerTest(ctx)).To(Succeed())

		for interval := 1; interval <= 3; interval++ {
			now = now.Add(sampleInterval)
			advanceSwap(c, now)
			if interval == 2 {
				Expect(large.checkPressure(ctx)).To(MatchError(ErrHostSwapping))
			} else {
				Expect(large.checkPressure(ctx)).To(Succeed())
			}
			Expect(small.checkPressure(ctx)).To(Succeed())
			Expect(unrelated.checkPressure(ctx)).To(Succeed())
		}
		Expect(large.Close()).To(Succeed())
		now = now.Add(sampleInterval)
		advanceSwap(c, now)
		Expect(small.checkPressure(ctx)).To(Succeed())
		now = now.Add(sampleInterval)
		advanceSwap(c, now)
		Expect(small.checkPressure(ctx)).To(MatchError(ErrHostSwapping))
	})

	It("shares adaptive admission across worktrees and repositories", func() {
		c, state := testController()
		state.Capacity = 2
		Expect(c.save(state)).To(Succeed())
		root := GinkgoT().TempDir()
		repo := slotRepo(root, "repo")
		worktree := filepath.Join(root, "worktree")
		slotGit(repo, "worktree", "add", "--detach", worktree)
		cache := filepath.Dir(filepath.Dir(c.global.dir))
		assertHolderConcurrency(root, cache, []string{repo, worktree, slotRepo(root, "other")}, Limits{Global: 4, Project: 2, Adaptive: true}, 2, state.Checked)
	})
})

func testController() (*controller, adaptiveState) {
	global := pool{name: "global", dir: filepath.Join(GinkgoT().TempDir(), "slots", "global"), limit: 4}
	Expect(os.MkdirAll(global.dir, 0o700)).To(Succeed())
	at := time.Unix(1_000, 0).UTC()
	controller := newController(global)
	controller.now = func() time.Time { return at }
	state := adaptiveState{Ceiling: 4, Capacity: 4, Ready: true, Checked: at, Sample: pressureSample{Boot: "test-boot", At: at, PageSize: 4096}}
	Expect(controller.save(state)).To(Succeed())
	return controller, state
}

func takeAdaptiveLease(ctx context.Context, c *controller, id string, count int) *Lease {
	lease, waiting, _, err := c.try(ctx, []pool{c.global}, Owner{LeaseID: id}, count)
	Expect(err).NotTo(HaveOccurred())
	Expect(waiting).To(BeNil())
	Expect(lease).NotTo(BeNil())
	DeferCleanup(lease.Close)
	return lease
}

func advanceSwap(c *controller, now time.Time) {
	state, err := readPressureState(c.global.dir)
	Expect(err).NotTo(HaveOccurred())
	next := state.Sample
	next.At = now
	next.SwapOut += 1024
	next.MemoryLevel = memoryWarning
	next.CPUUser, next.CPUKernel, next.CPUTotal = next.CPUUser+10, next.CPUKernel+30, next.CPUTotal+100
	Expect(c.update(state, next, nil)).To(Succeed())
}

// hostLoad describes one sampleInterval of host activity as percentages of
// CPU time and 4 KiB swap pages.
type hostLoad struct {
	user, kernel          float64
	swapIn, swapOut       uint64
	level                 string
	cpuStall, memoryStall uint64
	headroom              *float64
	target                float64
}

func (h hostLoad) reading() pressure {
	before := pressureSample{Boot: "boot", At: time.Unix(1_000, 0), PageSize: 4096}
	after := before
	after.At = before.At.Add(sampleInterval)
	after.CPUUser, after.CPUKernel, after.CPUTotal = h.user, h.kernel, 100
	after.SwapIn, after.SwapOut, after.MemoryLevel, after.Headroom = h.swapIn, h.swapOut, h.level, h.headroom
	if h.cpuStall+h.memoryStall > 0 {
		before.Stalls = map[string]stallCounters{"host": {}}
		after.Stalls = map[string]stallCounters{"host": {CPU: h.cpuStall, Memory: h.memoryStall}}
	}
	target := h.target
	if target == 0 {
		target = DefaultCPUTarget
	}
	reading, valid := after.since(before, target)
	Expect(valid).To(BeTrue())
	return reading
}
