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
	DescribeTable("lowers the cap for sustained pressure and ramps after recovery",
		func(reading pressure, intervals int) {
			state := adaptiveState{Ceiling: 8, Capacity: 8}
			now := time.Unix(1_000, 0)
			for interval := range intervals {
				Expect(state.admission()).To(Equal(8))
				state.apply(reading, now.Add(time.Duration(interval)*sampleInterval))
			}
			Expect(state.admission()).To(Equal(6))
			Expect(state.Swapping).To(BeFalse())
			for interval := intervals; interval < intervals+9; interval++ {
				state.apply(pressure{healthy: true}, now.Add(time.Duration(interval)*sampleInterval))
			}
			Expect(state.admission()).To(Equal(6))
			state.apply(pressure{healthy: true}, now.Add(time.Duration(intervals+9)*sampleInterval))
			Expect(state.admission()).To(Equal(7))
		},
		Entry("CPU", pressure{cpu: true}, 3),
		Entry("memory", pressure{memory: true}, 6),
	)

	It("uses utilization together with one-minute load and prioritizes CPU over memory", func() {
		before := pressureSample{At: time.Unix(1000, 0)}
		after := pressureSample{At: before.At.Add(sampleInterval), CPUUsed: 95, CPUTotal: 100, CPULoad: 0.5}
		reading, valid := after.since(before)
		Expect(valid).To(BeTrue())
		Expect(reading.cpu).To(BeFalse())
		after.CPULoad, after.MemoryWarning = 1.2, true
		reading, valid = after.since(before)
		Expect(valid).To(BeTrue())
		state := adaptiveState{Ceiling: 4, Capacity: 4}
		state.apply(reading, after.At)
		Expect(state.Pressure).To(Equal("cpu-pressure"))
	})
	It("keeps capacity during background paging and resumes after sustained memory pressure", func() {
		state := adaptiveState{Ceiling: 8, Capacity: 8}
		now := time.Unix(1_000, 0)
		state.apply(pressure{healthy: true}, now)
		state.apply(pressure{swapOut: 4096, healthy: true}, now.Add(sampleInterval))
		Expect(state.admission()).To(Equal(8))
		state.apply(pressure{swapOut: 4096, memory: true}, now.Add(2*sampleInterval))
		Expect(state.admission()).To(Equal(0))
		Expect(state.Swapping).To(BeFalse())
		state.apply(pressure{healthy: true}, now.Add(3*sampleInterval))
		Expect(state.admission()).To(Equal(8))

		for interval := 4; interval <= 5; interval++ {
			state.apply(pressure{swapOut: 4096, memory: true}, now.Add(time.Duration(interval)*sampleInterval))
		}
		Expect(state.Swapping).To(BeTrue())
		Expect(state.admission()).To(Equal(0))

		state.apply(pressure{swapIn: 4096, cpu: true, memory: true}, now.Add(6*sampleInterval))
		Expect(state.admission()).To(Equal(1))
		Expect(state.Swapping).To(BeFalse())
		Expect(state.Pressure).To(Equal("cpu-pressure"))
	})

	It("uses fresh swap counter deltas and ignores retained swap", func() {
		before := pressureSample{Boot: "boot-a", At: time.Unix(1_000, 0), PageSize: 4096, SwapIn: 10_000, SwapOut: 20_000}
		after := before
		after.At = after.At.Add(sampleInterval)
		reading, valid := after.since(before)
		Expect(valid).To(BeTrue())
		Expect(reading).To(Equal(pressure{healthy: true}))
		after.SwapIn += 6
		reading, valid = after.since(before)
		Expect(valid).To(BeTrue())
		Expect(reading.swapIn).To(Equal(12_288.0))
		state := adaptiveState{Ceiling: 3, Capacity: 3}
		state.apply(reading, after.At)
		Expect(state.admission()).To(Equal(3))
		reading.memory = true
		state.apply(reading, after.At.Add(sampleInterval))
		Expect(state.admission()).To(Equal(3))
		after.SwapOut = 1
		_, valid = after.since(before)
		Expect(valid).To(BeFalse())
		after = before
		after.At = after.At.Add(sampleExpiry + time.Second)
		_, valid = after.since(before)
		Expect(valid).To(BeFalse())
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
	next.SwapOut++
	next.MemoryWarning = true
	Expect(c.update(state, next, nil)).To(Succeed())
}
