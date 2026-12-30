package router_test

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/flanksource/gavel/remote/router"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// unfitFor cannot run the units at paths, which it finds out by trying.
func unfitFor(paths ...string) func(context.Context, router.Shard) error {
	return func(_ context.Context, shard router.Shard) error {
		var keys []string
		for _, unit := range shard.Units {
			if slices.Contains(paths, unit.Path) {
				keys = append(keys, unit.Key())
			}
		}
		if keys == nil {
			return nil
		}
		return &router.UnfitError{Units: keys, Err: errors.New("golangci-lint is not installed")}
	}
}

var _ = Describe("a target that cannot run a unit", func() {
	It("sends the unit to another candidate and does not try it there again", func() {
		bubble(func() {
			builder, mac := newFake("builder", 1, 0), newFake("mac", 1, time.Second)
			builder.onRun = unfitFor("a")
			out := run(context.Background(), fixed{}, []router.Unit{goUnit("a", "builder", "mac")}, builder, mac)
			Expect(out.err).NotTo(HaveOccurred())
			Expect(out.warnings).To(BeEmpty(), "the runner itself is not lost")
			Expect(builder.pushes).To(Equal(1))
			Expect(mac.ran).To(HaveKeyWithValue("a", 1))
			Expect(out.routes).To(HaveExactElements(
				And(HaveField("Target", "builder"), HaveField("Units", BeEmpty()), HaveField("Error", ContainSubstring("not installed"))),
				And(HaveField("Target", "mac"), HaveField("Units", []string{"test|go|a"}), HaveField("Error", BeEmpty())),
			))
		})
	})

	It("fails a unit no candidate can run, saying why", func() {
		bubble(func() {
			builder := newFake("builder", 1, 0)
			builder.onRun = unfitFor("a")
			out := run(context.Background(), fixed{}, []router.Unit{goUnit("a", "builder")}, builder)
			Expect(out.err).To(MatchError(And(ContainSubstring("go a did not run"), ContainSubstring("golangci-lint is not installed"))))
		})
	})
})

var _ = Describe("Suits", func() {
	options := func(pinned bool, targets ...router.Target) router.Options {
		unit := goUnit("a", here, "builder")
		if pinned {
			unit = goUnit("a", "builder")
			unit.Pinned = true
		}
		return router.Options{Units: []router.Unit{unit}, Targets: targets, Local: here, Estimator: fixed{},
			Warn: func(string) {}, Suits: func(router.Unit, router.Load) bool { return false }}
	}
	It("keeps an unsuitable unit here, however busy this machine is", func() {
		bubble(func() {
			local, builder := newFake(here, 1, 0), newFake("builder", 8, 0)
			local.others = 1
			local.onLoad = func(context.Context) error {
				if time.Since(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) > time.Minute {
					local.others = 0
				}
				return nil
			}
			_, err := router.Run(context.Background(), options(false, local, builder))
			Expect(err).NotTo(HaveOccurred())
			Expect(local.ran).To(HaveKey("a"))
			Expect(builder.ran).To(BeEmpty())
		})
	})
	It("leaves a pinned unit where its rule put it", func() {
		bubble(func() {
			builder := newFake("builder", 1, 0)
			_, err := router.Run(context.Background(), options(true, builder))
			Expect(err).NotTo(HaveOccurred())
			Expect(builder.ran).To(HaveKey("a"))
		})
	})
})

var _ = Describe("Preview", func() {
	preview := func(units []router.Unit, targets ...router.Target) ([]router.Placement, []*router.LostError, error) {
		return router.Preview(context.Background(), router.Options{Units: units, Targets: targets, Local: here, MinGain: 5 * time.Second,
			Estimator: fixed{}, Warn: func(string) {}})
	}
	It("places units by the room there is now, opening and running nothing", func() {
		bubble(func() {
			local, builder, mac := newFake(here, 2, 0), newFake("builder", 4, time.Second), newFake("mac", 4, time.Second)
			local.others = 2
			mac.onLoad = func(context.Context) error { return errors.New("connection refused") }
			placements, losses, err := preview(goUnits(3, here, "builder", "mac"), local, builder, mac)
			Expect(err).NotTo(HaveOccurred())
			Expect(placements).To(HaveLen(3))
			Expect(placements).To(HaveEach(And(HaveField("Target", "builder"), HaveField("Estimate", 10*time.Second), HaveField("Reason", ContainSubstring("4 free slots")))))
			Expect(losses).To(HaveExactElements(MatchError("mac: connect: connection refused")))
			Expect(builder.opens + builder.pushes + local.pushes).To(BeZero())
		})
	})
	It("fails units pinned to a runner it cannot reach", func() {
		bubble(func() {
			builder := newFake("builder", 4, 0)
			builder.onLoad = func(context.Context) error { return errors.New("connection refused") }
			_, _, err := preview(goUnits(1, "builder"), builder)
			Expect(err).To(MatchError(ContainSubstring("connection refused")))
		})
	})
})
