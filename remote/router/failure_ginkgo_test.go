package router_test

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/flanksource/gavel/remote/router"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func dies(context.Context, router.Shard) error {
	return &router.LostError{Target: "builder", Stage: "run", Err: errors.New("connection reset")}
}

// settled counts each unit's done and failed routes: exactly one per unit.
func settled(routes []router.Route) map[string]int {
	counts := map[string]int{}
	for _, route := range routes {
		if route.Outcome == router.RouteDone || route.Outcome == router.RouteFailed {
			for _, key := range route.Units {
				counts[key]++
			}
		}
	}
	return counts
}

var _ = Describe("failures", func() {
	It("runs a unit here once two runners were lost with it", func() {
		bubble(func() {
			estimates, targets := fixed{here: {"a": seconds(100)}}, []*fakeTarget{newFake(here, 1, 0)}
			candidates := []string{here}
			for i, name := range []string{"one", "two", "three"} {
				target := newFake(name, 1, 0)
				target.onRun = dies
				estimates[name] = map[string]router.Estimate{"a": seconds(float64(i + 1))}
				targets, candidates = append(targets, target), append(candidates, name)
			}
			out := run(context.Background(), estimates, []router.Unit{goUnit("a", candidates...)}, targets...)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(targets[0].ran).To(Equal(map[string]int{"a": 1}))
			Expect([]int{targets[1].pushes, targets[2].pushes, targets[3].pushes}).To(Equal([]int{1, 1, 0}))
			Expect(out.warnings).To(HaveLen(2))
			Expect(out.warnings[0]).To(ContainSubstring("one"))
			Expect(out.routes).To(HaveExactElements(
				HaveField("Outcome", router.RouteLost), HaveField("Outcome", router.RouteLost), HaveField("Outcome", router.RouteDone)))
		})
	})

	It("fails units pinned to a lost runner, naming it, while the others finish", func() {
		bubble(func() {
			local, builder := newFake(here, 2, 0), newFake("builder", 2, time.Second)
			builder.onOpen = func(context.Context) error { return errors.New("push refused") }
			pinned := goUnit("pinned", "builder")
			pinned.Pinned = true
			out := run(context.Background(), fixed{}, append(goUnits(6, here, "builder"), pinned), local, builder)
			Expect(out.err).To(MatchError(And(ContainSubstring("builder"), ContainSubstring("push refused"), ContainSubstring("pinned"))))
			Expect(local.ran).To(HaveLen(6))
			Expect(local.ran).NotTo(HaveKey("pinned"))
			Expect(settled(out.routes)).To(HaveLen(7))
		})
	})

	It("leaves out a runner that does not answer within the load deadline", func() {
		bubble(func() {
			local, builder := newFake(here, 1, 0), newFake("builder", 8, 0)
			builder.onLoad = func(ctx context.Context) error { return sleep(ctx, time.Hour) }
			out := run(context.Background(), fixed{}, goUnits(6, here, "builder"), local, builder)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(local.ran).To(HaveLen(6))
			Expect(builder.opens).To(BeZero())
			Expect(out.warnings).To(ConsistOf(ContainSubstring("builder")))
			Expect(out.took).To(Equal(time.Minute))
		})
	})

	It("does not retry a unit whose error is final", func() {
		bubble(func() {
			local := newFake(here, 2, 0)
			broken := errors.New("go: build failed")
			local.onRun = func(_ context.Context, shard router.Shard) error {
				if shard.Units[0].Group == "bad" {
					return broken
				}
				return nil
			}
			units := goUnits(5, here)
			units[2].Group = "bad"
			out := run(context.Background(), fixed{}, units, local)
			Expect(out.err).To(MatchError(broken))
			Expect(local.ran).To(HaveLen(4))
			Expect(settled(out.routes)).To(And(HaveLen(5), HaveEach(1)))
		})
	})

	It("backs off a target that keeps answering busy", func() {
		bubble(func() {
			builder := newFake("builder", 2, 0)
			started := time.Now()
			builder.onRun = func(context.Context, router.Shard) error {
				if time.Since(started) < time.Minute {
					return router.ErrBusy
				}
				return nil
			}
			out := run(context.Background(), fixed{}, []router.Unit{goUnit("a", "builder")}, builder)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(builder.ran).To(Equal(map[string]int{"a": 1}))
			Expect(builder.pushes).To(BeNumerically("<", 25))
			Expect(builder.loads).To(BeNumerically("<", 50))
			Expect(out.took).To(BeNumerically("<", 80*time.Second))
		})
	})

	It("keeps an open runner through a cut of 20s, giving it no work until it answers again", func() {
		bubble(func() {
			builder, started := newFake("builder", 1, 0), time.Now()
			cut := func() bool { at := time.Since(started); return at >= 15*time.Second && at < 35*time.Second }
			builder.onLoad = func(context.Context) error {
				if cut() {
					return fmt.Errorf("%w: connection refused", router.ErrAway)
				}
				return nil
			}
			builder.onRun = func(context.Context, router.Shard) error {
				if cut() {
					return &router.LostError{Target: "builder", Stage: "run", Err: errors.New("connection refused")}
				}
				return nil
			}
			out := run(context.Background(), fixed{}, goUnits(4, "builder"), builder)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(builder.ran).To(HaveLen(4))
			Expect(out.warnings).To(ConsistOf(ContainSubstring("connection refused")))
			Expect(out.took).To(BeNumerically("~", 58*time.Second, 4*time.Second))
		})
	})

	It("loses an open runner once it says that it is gone", func() {
		bubble(func() {
			local, builder := newFake(here, 1, 0), newFake("builder", 1, 0)
			builder.onLoad = func(context.Context) error {
				if builder.loads < 3 {
					return nil
				}
				return &router.LostError{Target: "builder", Stage: "run", Err: errors.New("the lease ended")}
			}
			out := run(context.Background(), fixed{}, goUnits(12, here, "builder"), local, builder)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(out.warnings).To(ConsistOf(ContainSubstring("the lease ended")))
			Expect(len(local.ran)).To(BeNumerically(">", len(builder.ran)))
		})
	})

	It("keeps this machine when reading its load fails later on", func() {
		bubble(func() {
			local := newFake(here, 1, 0)
			local.onLoad = func(context.Context) error {
				if local.loads > 1 {
					return errors.New("slot daemon timed out")
				}
				return nil
			}
			out := run(context.Background(), fixed{}, goUnits(3, here), local)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(local.ran).To(HaveLen(3))
			Expect(out.warnings).To(ConsistOf(ContainSubstring("slot daemon timed out")))
		})
	})

	It("waits for this machine when it is slow to say how many slots are free", func() {
		bubble(func() {
			local := newFake(here, 1, 0)
			local.onLoad = func(ctx context.Context) error {
				if local.loads <= 2 {
					return sleep(ctx, time.Hour)
				}
				return nil
			}
			out := run(context.Background(), fixed{}, goUnits(3, here), local)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(local.ran).To(HaveLen(3))
			Expect(out.warnings).To(HaveLen(1))
		})
	})

	It("takes a slot of this machine soon after another process frees it", func() {
		bubble(func() {
			local := newFake(here, 1, 0)
			local.others = 1
			started := time.Now()
			var freed time.Duration
			go func() {
				time.Sleep(time.Minute)
				local.mu.Lock()
				local.others = 0
				local.mu.Unlock()
			}()
			local.onRun = func(context.Context, router.Shard) error {
				freed = time.Since(started)
				return nil
			}
			out := run(context.Background(), fixed{}, goUnits(1, here), local)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(freed).To(BeNumerically("~", time.Minute, 300*time.Millisecond))
		})
	})

	It("stops everything when cancelled, without calling a runner lost", func() {
		bubble(func() {
			local, builder, slow := newFake(here, 1, 0), newFake("builder", 1, time.Second), newFake("slow", 1, 10*time.Second)
			builder.onRun = func(ctx context.Context, _ router.Shard) error {
				<-ctx.Done()
				return &router.LostError{Target: "builder", Stage: "run", Err: ctx.Err()}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			out := run(ctx, fixed{}, goUnits(30, here, "builder", "slow"), local, builder, slow)
			Expect(out.err).To(MatchError(context.DeadlineExceeded))
			Expect(out.took).To(Equal(5 * time.Second))
			Expect(out.warnings).To(BeEmpty())
			Expect([]int{builder.pushes, slow.opens}).To(Equal([]int{1, 1}))
			Expect(out.routes).To(HaveEach(HaveField("Outcome", router.RouteCancelled)))
		})
	})

	It("runs every unit exactly once whatever the targets do", func() {
		for seed := range uint64(300) {
			bubble(func() { randomRun(seed) })
			if CurrentSpecReport().Failed() {
				return
			}
		}
	})
})

// randomRun schedules random work over targets that turn it away, are lost or
// fail at random.
func randomRun(seed uint64) {
	rng := rand.New(rand.NewPCG(seed, 1))
	targets := []*fakeTarget{newFake(here, 1+rng.IntN(8), 0)}
	names := []string{here}
	for i := range rng.IntN(4) {
		target := newFake(fmt.Sprintf("runner%d", i), 1+rng.IntN(8), time.Duration(rng.IntN(20))*time.Second)
		targets, names = append(targets, target), append(names, target.name)
	}
	broken, takes := errors.New("broken"), map[string]time.Duration{}
	for _, target := range targets {
		target.others = rng.IntN(target.slots)
		target.takes = func(unit router.Unit) time.Duration { return takes[unit.Path] }
		target.onRun = func(_ context.Context, shard router.Shard) error {
			switch roll := rand.New(rand.NewPCG(seed, uint64(shard.ID))).IntN(100); {
			case roll < 15:
				return router.ErrBusy
			case roll < 25 && target.name != here:
				return &router.LostError{Target: target.name, Stage: "run", Err: errors.New("gone")}
			case roll < 28:
				return broken
			}
			return nil
		}
	}
	units := make([]router.Unit, 1+rng.IntN(60))
	estimates := fixed{}
	for i := range units {
		units[i] = goUnit(fmt.Sprintf("pkg%d", i), names...)
		units[i].Group = fmt.Sprint(rng.IntN(3))
		takes[units[i].Path] = time.Duration(rng.IntN(30_000)) * time.Millisecond
		if rng.IntN(5) == 0 {
			units[i].Candidates, units[i].Pinned = []string{names[rng.IntN(len(names))]}, true
		}
		for _, name := range names {
			if estimates[name] == nil {
				estimates[name] = map[string]router.Estimate{}
			}
			estimates[name][units[i].Path] = seconds(rng.Float64() * 30)
		}
	}
	checkRandomRun(seed, units, targets, run(context.Background(), estimates, units, targets...))
}

func checkRandomRun(seed uint64, units []router.Unit, targets []*fakeTarget, out outcome) {
	label := fmt.Sprintf("seed %d", seed)
	ran := map[string]int{}
	for _, target := range targets {
		for _, shard := range target.shards {
			Expect(shard.Units).To(HaveEach(HaveField("Group", shard.Units[0].Group)), label)
			for _, unit := range shard.Units {
				ran[unit.Key()]++
				Expect(unit.Candidates).To(ContainElement(target.name), label)
			}
		}
	}
	replayed := make([]router.Route, len(out.routes))
	for _, update := range out.live {
		replayed[update.ID-1] = update
	}
	Expect(replayed).To(Equal(out.routes), label)
	done, failed := map[string]int{}, 0
	for _, route := range out.routes {
		Expect(route.Outcome).NotTo(BeElementOf(router.RouteRunning, router.RouteCancelled), label)
		if route.Outcome == router.RouteFailed {
			failed++
		}
		if route.Outcome == router.RouteDone {
			for _, key := range route.Units {
				done[key]++
			}
		}
	}
	Expect(ran).To(Equal(done), label)
	Expect(settled(out.routes)).To(And(HaveLen(len(units)), HaveEach(1)), label)
	Expect(out.err != nil).To(Equal(failed > 0), label)
}
