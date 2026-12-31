package router_test

import (
	"context"
	"fmt"
	"time"

	"github.com/flanksource/gavel/remote/router"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func goUnits(count int, candidates ...string) []router.Unit {
	units := make([]router.Unit, count)
	for i := range units {
		units[i] = goUnit(fmt.Sprintf("pkg%03d", i), candidates...)
	}
	return units
}

func seconds(n float64) router.Estimate {
	return router.Estimate{Duration: time.Duration(n * float64(time.Second))}
}

var _ = Describe("placement", func() {
	DescribeTable("a lone unit goes where it finishes first, local winning close calls",
		func(local, away float64, openCost time.Duration, want string) {
			bubble(func() {
				estimates := fixed{here: {"a": seconds(local)}, "builder": {"a": seconds(away)}}
				out := run(context.Background(), estimates, []router.Unit{goUnit("a", here, "builder")},
					newFake(here, 2, 0), newFake("builder", 2, openCost))
				Expect(out.err).NotTo(HaveOccurred())
				Expect(out.routes).To(HaveLen(1))
				Expect(out.routes[0]).To(HaveField("Target", want))
			})
		},
		Entry("much faster away", 60.0, 10.0, 2*time.Second, "builder"),
		Entry("faster away, but not by minGain", 14.0, 10.0, time.Duration(0), here),
		Entry("faster away by exactly minGain", 15.0, 10.0, time.Duration(0), "builder"),
		Entry("faster away, but slow to open", 60.0, 10.0, 50*time.Second, here),
	)

	It("contacts no runner when this machine finishes first", func() {
		bubble(func() {
			builder := newFake("builder", 16, 6*time.Second)
			out := run(context.Background(), fixed{}, goUnits(4, here, "builder"), newFake(here, 4, 0), builder)
			Expect(out.err).NotTo(HaveOccurred())
			Expect([]int{builder.loads, builder.opens, builder.pushes}).To(Equal([]int{0, 0, 0}))
			Expect(out.took).To(Equal(10 * time.Second))
		})
	})

	It("starts here at once and shares a long run with runners once they open", func() {
		bubble(func() {
			local, builder, mac := newFake(here, 2, 0), newFake("builder", 4, 5*time.Second), newFake("mac", 2, 20*time.Second)
			started := time.Now()
			out := run(context.Background(), fixed{}, goUnits(48, here, "builder", "mac"), local, builder, mac)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(out.routes[0]).To(And(HaveField("Target", here), HaveField("Started", started)))
			Expect([]int{builder.opens, mac.opens}).To(Equal([]int{1, 1}))
			Expect(len(local.ran) + len(builder.ran) + len(mac.ran)).To(Equal(48))
			Expect(len(builder.ran)).To(BeNumerically(">", len(local.ran)))
			// 480s of work over 8 slots, against 240s here alone.
			Expect(out.took).To(BeNumerically("<", 100*time.Second))
		})
	})

	It("sends work away when other processes hold this machine's slots", func() {
		bubble(func() {
			local, builder := newFake(here, 4, 0), newFake("builder", 4, time.Second)
			local.others = 4
			out := run(context.Background(), fixed{}, goUnits(4, here, "builder"), local, builder)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(builder.ran).To(HaveLen(4))
			Expect(local.pushes).To(BeZero())
		})
	})

	It("does not wait for a machine that others keep busy, though its runner is slow to open", func() {
		bubble(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			local, builder := newFake(here, 4, 0), newFake("builder", 4, 47*time.Second)
			local.others = 4
			out := run(ctx, fixed{}, goUnits(4, here, "builder"), local, builder)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(builder.ran).To(HaveLen(4))
			// Up to as long as opening takes is spent waiting, then it opens and runs.
			Expect(out.took).To(BeNumerically("<=", (47+47+10)*time.Second))
		})
	})

	It("keeps units on the target that has them warm", func() {
		bubble(func() {
			warm := router.Estimate{Duration: 100 * time.Millisecond, Warm: true}
			local, builder := newFake(here, 2, 0), newFake("builder", 2, 0)
			out := run(context.Background(), fixed{"builder": {"pkg001": warm, "pkg003": warm}},
				goUnits(4, here, "builder"), local, builder)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(builder.ran).To(And(HaveKey("pkg001"), HaveKey("pkg003")))
			Expect(local.ran).To(And(HaveKey("pkg000"), HaveKey("pkg002")))
			Expect(out.routes).To(ContainElement(And(HaveField("Target", "builder"), HaveField("Reason", ContainSubstring("warm")))))
		})
	})

	It("shrinks shards towards the end", func() {
		bubble(func() {
			local := newFake(here, 4, 0)
			out := run(context.Background(), fixed{}, goUnits(64, here), local)
			Expect(out.err).NotTo(HaveOccurred())
			sizes := make([]int, len(out.routes))
			for i, route := range out.routes {
				sizes[i] = len(route.Units)
				if i > 0 {
					Expect(sizes[i]).To(BeNumerically("<=", sizes[i-1]), "%v", sizes)
				}
			}
			Expect(sizes[0]).To(Equal(32), "half of 64 units on all 4 slots")
			Expect(sizes[len(sizes)-1]).To(Equal(1))
		})
	})

	It("spreads a large uneven suite in few shards, close to the best possible time", func() {
		bubble(func() {
			durations := map[string]router.Estimate{}
			units := goUnits(200, here, "builder")
			var work time.Duration
			for i, unit := range units {
				took := time.Duration(1+i*7%11) * time.Second
				durations[unit.Path] = router.Estimate{Duration: took}
				work += took
			}
			takes := func(unit router.Unit) time.Duration { return durations[unit.Path].Duration }
			local, builder := newFake(here, 4, 0), newFake("builder", 16, 8*time.Second)
			local.takes, builder.takes = takes, takes
			out := run(context.Background(), fixed{here: durations, "builder": durations}, units, local, builder)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(len(local.ran) + len(builder.ran)).To(Equal(200))
			Expect(len(out.routes)).To(BeNumerically("<", 60), "shards")
			best := 8*time.Second + (work-4*8*time.Second)/20
			Expect(out.took).To(BeNumerically("<", best*3/2), "best possible is %s", best)
		})
	})

	It("gives a unit much longer than the rest no more slots than its shard can use", func() {
		bubble(func() {
			long := router.Estimate{Duration: 60 * time.Second}
			short := router.Estimate{Duration: time.Second}
			estimates := map[string]router.Estimate{"pkg000": long, "pkg001": short, "pkg002": short, "pkg003": short}
			local := newFake(here, 4, 0)
			local.takes = func(unit router.Unit) time.Duration { return estimates[unit.Path].Duration }
			out := run(context.Background(), fixed{here: estimates}, goUnits(4, here), local)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(out.routes[0]).To(And(HaveField("Units", ContainElement("test|go|pkg000")), HaveField("Slots", BeNumerically("<=", 2))))
			Expect(out.took).To(BeNumerically("<=", 60*time.Second))
		})
	})

	It("never mixes groups, and gives lint one slot", func() {
		bubble(func() {
			var units []router.Unit
			for i := range 40 {
				unit := goUnit(fmt.Sprintf("pkg%d", i), here)
				unit.Group = []string{"go", "race"}[i%2]
				if i%4 == 0 {
					unit.Kind, unit.Name, unit.Group = "lint", "golangci-lint", "lint"
				}
				units = append(units, unit)
			}
			local := newFake(here, 4, 0)
			Expect(run(context.Background(), fixed{}, units, local).err).NotTo(HaveOccurred())
			Expect(local.ran).To(HaveLen(40))
			for _, shard := range local.shards {
				Expect(shard.Units).To(HaveEach(HaveField("Group", shard.Units[0].Group)))
				if shard.Units[0].Kind == "lint" {
					Expect(shard.Slots).To(Equal(1))
				}
			}
		})
	})

	It("gives every shard the same slots on a target that runs each as one job", func() {
		bubble(func() {
			// Two jobs of 4 CPUs each, one of which another run has.
			builder := newFake("builder", 8, 0)
			builder.perShard, builder.others = 4, 4
			// No shard ends in the instant its room is read again.
			builder.takes = func(router.Unit) time.Duration { return 10*time.Second + 7*time.Millisecond }
			units := goUnits(24, "builder")
			units[0].Kind, units[0].Name, units[0].Group = "lint", "golangci-lint", "lint"
			out := run(context.Background(), fixed{}, units, newFake(here, 1, 0), builder)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(builder.shards).To(HaveEach(HaveField("Slots", 4)))
			Expect(builder.pushes).To(Equal(len(builder.shards)), "the free job is never given two shards at once")
			// 23 packages 4 at a time and one linter, with a shard now and then not full.
			Expect(out.took).To(BeNumerically("<=", 100*time.Second))
			for _, shard := range builder.shards {
				if shard.Units[0].Kind == "test" {
					Expect(len(shard.Units)).To(BeNumerically("<=", 12), "half of the work")
				}
			}
		})
	})

	It("starts nothing on a target with room for less than one job", func() {
		bubble(func() {
			builder := newFake("builder", 8, 0)
			builder.perShard, builder.others = 4, 5
			out := run(context.Background(), fixed{}, goUnits(2, here, "builder"), newFake(here, 1, 0), builder)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(builder.pushes).To(BeZero())
		})
	})

	It("refuses units and targets that cannot be scheduled", func() {
		_, err := router.Run(context.Background(), router.Options{Local: here, Estimator: fixed{}, Warn: func(string) {},
			Targets: []router.Target{newFake(here, 1, 0)},
			Units:   []router.Unit{goUnit("a", here), goUnit("a", here), goUnit("b"), goUnit("c", "nowhere")}})
		Expect(err).To(MatchError(And(
			ContainSubstring("test|go|a: listed twice"),
			ContainSubstring("test|go|b: no candidates"),
			ContainSubstring(`test|go|c: unknown target "nowhere"`),
		)))
	})
})
