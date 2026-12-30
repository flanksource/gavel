package slots

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Pushing work to free slots", func() {
	var repo, cache string
	BeforeEach(func() {
		root := GinkgoT().TempDir()
		repo, cache = slotRepo(root, "repo"), filepath.Join(root, "cache")
	})

	request := func(limits Limits, count int) Request {
		return Request{Limits: limits, WorkDir: repo, CacheDir: cache, Command: "pushed", Count: count}
	}
	hold := func(limits Limits, count int) *Lease {
		lease, err := TryAcquire(context.Background(), request(limits, count))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(lease.Close)
		return lease
	}
	free := func(limits Limits) Availability {
		found, err := Available(context.Background(), request(limits, 0))
		Expect(err).NotTo(HaveOccurred())
		return found
	}
	cpus := func() int {
		n, err := EffectiveCPUs()
		Expect(err).NotTo(HaveOccurred())
		return n
	}

	DescribeTable("reports and grants the least any pool has free",
		func(limits, others Limits, held, wantLimit, wantFree int) {
			if held > 0 {
				hold(others, held)
			}
			Expect(free(limits)).To(Equal(Availability{Limit: wantLimit, Free: wantFree}))
			if wantFree == 0 {
				_, err := TryAcquire(context.Background(), request(limits, 9))
				Expect(err).To(MatchError(ErrNoFreeSlot))
				return
			}
			Expect(hold(limits, 9).Count()).To(Equal(wantFree))
			Expect(free(limits)).To(Equal(Availability{Limit: wantLimit}))
		},
		Entry("nothing held", Limits{Global: 3}, Limits{}, 0, 3, 3),
		Entry("others hold some", Limits{Global: 3}, Limits{Global: 3}, 2, 3, 1),
		Entry("a full pool", Limits{Global: 3}, Limits{Global: 3}, 3, 3, 0),
		Entry("the project's share is smaller", Limits{Global: 4, Project: 2}, Limits{Global: 4}, 1, 2, 2),
		Entry("the global pool is fuller", Limits{Global: 4, Project: 3}, Limits{Global: 4}, 3, 3, 1),
		Entry("a holder above a limit that shrank", Limits{Global: 1}, Limits{Global: 3}, 3, 1, 0),
	)

	It("caps a machine without limits at its CPUs and creates no pool to say so", func() {
		Expect(free(Limits{})).To(Equal(Availability{Limit: cpus(), Free: cpus()}))
		Expect(cache).NotTo(BeADirectory())

		limits, err := Limits{}.OrCPUs()
		Expect(err).NotTo(HaveOccurred())
		hold(limits, 1)
		Expect(free(Limits{})).To(Equal(Availability{Limit: cpus(), Free: cpus() - 1}), "pushed jobs of other clients count")
	})

	It("leaves no slot locked when a later pool is dry", func() {
		blocker := hold(Limits{Global: 1}, 1)
		_, err := TryAcquire(context.Background(), request(Limits{Global: 1, Project: 2}, 2))
		Expect(err).To(MatchError(ErrNoFreeSlot))
		Expect(free(Limits{Project: 2, Global: 9})).To(Equal(Availability{Limit: 2, Free: 2}))
		Expect(Leases()).To(HaveLen(1), "only the blocker's, with no pool published as waited for")
		Expect(blocker.Close()).To(Succeed())
		Expect(hold(Limits{Global: 1, Project: 2}, 2).Count()).To(Equal(1))
	})

	It("tells a nested gavel how many shared slots it runs on", func() {
		GinkgoT().Setenv(HeldEnv, "")
		parent := hold(Limits{Global: 3}, 2)
		Expect(parent.Env()).To(Equal(map[string]string{HeldEnv: "1", CountEnv: "2"}))
		for name, value := range parent.Env() {
			GinkgoT().Setenv(name, value)
		}
		Expect(Inherited()).To(Equal(2))
		Expect(free(Limits{Global: 3})).To(Equal(Availability{Limit: 2, Free: 2}))
		Expect(hold(Limits{Global: 3}, 3).Env()).To(Equal(parent.Env()))
		tool := hold(Limits{Named: map[string]int{"tools/scanner": 1}, Pool: "tools/scanner"}, 1)
		Expect(tool.Env()).To(Equal(map[string]string{HeldEnv: "1,tools/scanner", CountEnv: "2"}), "a tool's own pool says nothing about the shared slots")

		GinkgoT().Setenv(HeldEnv, "tools/scanner")
		Expect(Inherited()).To(BeZero(), "a count without the shared lease is a leftover")
		GinkgoT().Setenv(HeldEnv, "1")
		GinkgoT().Setenv(CountEnv, "many")
		_, err := Inherited()
		Expect(err).To(MatchError(ContainSubstring(`GAVEL_SLOT_COUNT="many"`)))
	})

	Describe("with adaptive admission", func() {
		limits := Limits{Global: 4, Adaptive: true}
		// host is the controller of a machine whose pressure probe reports an
		// idle CPU, or fails.
		host := func(clock func() time.Time, probeErr error) func(pool) *controller {
			return func(global pool) *controller {
				c := newController(global)
				c.now = clock
				c.sample = func(context.Context) (pressureSample, error) {
					seconds := float64(clock().UnixNano()) / float64(time.Second)
					return pressureSample{Boot: "boot", PageSize: 4096, CPUUser: seconds / 10, CPUTotal: seconds}, probeErr
				}
				return c
			}
		}
		at := func(now time.Time) func() time.Time { return func() time.Time { return now } }
		start := time.Unix(1_000, 0)

		It("reports the capacity a stale or missing sample leaves, then the admitted one", func(ctx SpecContext) {
			Expect(available(ctx, request(limits, 0), host(at(start), nil))).To(Equal(Availability{Limit: 4, Free: 4}), "never sampled")
			state, err := readPressureState(filepath.Join(cache, "slots", "global"))
			Expect(err).NotTo(HaveOccurred())
			Expect(state.fresh(start)).To(BeFalse())

			next := at(start.Add(sampleInterval))
			lease, err := tryAcquire(ctx, request(limits, 3), host(next, nil))
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(lease.Close)
			Expect(lease.Count()).To(Equal(3))
			Expect(available(ctx, request(limits, 0), host(next, nil))).To(Equal(Availability{Limit: 4, Free: 1}))

			c := host(next, nil)(pool{name: globalPool, dir: filepath.Join(cache, "slots", "global"), limit: 4})
			state, err = readPressureState(c.global.dir)
			Expect(err).NotTo(HaveOccurred())
			state.Capacity = 2
			Expect(c.save(state)).To(Succeed())
			Expect(available(ctx, request(limits, 0), host(next, nil))).To(Equal(Availability{Limit: 4}), "admission is below what is held")
			Expect(available(ctx, request(limits, 0), host(at(start.Add(time.Hour)), nil))).To(Equal(Availability{Limit: 4}), "a stale sample keeps the last capacity")
			Expect(lease.Close()).To(Succeed())
			Expect(available(ctx, request(limits, 0), host(at(start.Add(time.Hour)), nil))).To(Equal(Availability{Limit: 4, Free: 2}))
		})

		It("waits for the first comparable sample, but not for a paused host", func(ctx SpecContext) {
			lease, err := tryAcquire(ctx, request(limits, 2), host(time.Now, nil))
			Expect(err).NotTo(HaveOccurred())
			Expect(lease.Count()).To(Equal(2))
			Expect(lease.Close()).To(Succeed())

			c := host(time.Now, nil)(pool{name: globalPool, dir: filepath.Join(cache, "slots", "global"), limit: 4})
			state, err := readPressureState(c.global.dir)
			Expect(err).NotTo(HaveOccurred())
			state.Swapping, state.Pressure = true, HostSwapping
			Expect(c.save(state)).To(Succeed())
			started := time.Now()
			_, err = tryAcquire(ctx, request(limits, 2), host(at(state.Checked), nil))
			Expect(err).To(And(MatchError(ErrNoFreeSlot), MatchError(ContainSubstring(HostSwapping))))
			Expect(time.Since(started)).To(BeNumerically("<", time.Second))
		})

		It("fails rather than guess when pressure was never readable", func(ctx SpecContext) {
			broken := host(at(start), errors.New("no counters"))
			_, err := available(ctx, request(limits, 0), broken)
			Expect(err).To(MatchError("slots.adaptive: no counters"))
			_, err = tryAcquire(ctx, request(limits, 1), broken)
			Expect(err).To(MatchError("slots.adaptive: no counters"))
		})
	})
})
