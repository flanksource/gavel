package gitstate_test

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/flanksource/gavel/git/gitstate"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

var _ = Describe("Tracker snapshots", func() {
	var (
		r  *trackedRepo
		id uuid.UUID
	)

	batch := func(ctx context.Context) gitstate.State {
		GinkgoHelper()
		states, errs := r.tracker.States(ctx, []string{r.root})
		Expect(errs).To(BeEmpty())
		return states[r.root]
	}
	fail := func(ctx context.Context, message string) {
		GinkgoHelper()
		Expect(r.tracker.Store().RecordError(ctx, id, errors.New(message))).To(Succeed())
	}

	BeforeEach(func(ctx SpecContext) {
		r = newTrackedRepo(ctx, gitstate.Options{})
		var err error
		id, err = r.tracker.Track(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
	})

	It("reads the store every time until a change feed starts, and again once it stopped", func(ctx SpecContext) {
		Expect(batch(ctx).Error).To(BeEmpty())
		fail(ctx, "before the feed")
		Expect(batch(ctx).Error).To(Equal("before the feed"))

		r.tracker.StartSnapshots()
		batch(ctx)
		r.tracker.StopSnapshots()
		fail(ctx, "after the feed")
		Expect(batch(ctx).Error).To(Equal("after the feed"))
	})

	It("reuses a repository's snapshot until that repository changes or the feed restarts", func(ctx SpecContext) {
		r.tracker.StartSnapshots()
		Expect(batch(ctx).Error).To(BeEmpty())
		fail(ctx, "scan failed")

		state, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Error).To(Equal("scan failed"), "a single read always sees the latest scan")
		Expect(batch(ctx).Error).To(BeEmpty())
		r.tracker.InvalidateSnapshot(uuid.New())
		Expect(batch(ctx).Error).To(BeEmpty(), "another repository's change keeps this snapshot")
		r.tracker.InvalidateSnapshot(id)
		Expect(batch(ctx).Error).To(Equal("scan failed"))

		fail(ctx, "missed while disconnected")
		r.tracker.StartSnapshots()
		Expect(batch(ctx).Error).To(Equal("missed while disconnected"))
	})

	It("does not keep what a read loaded before a change that arrived meanwhile", func(ctx SpecContext) {
		r.tracker.StartSnapshots()
		callback := r.db.Callback().Row()
		changed := false
		Expect(callback.After("gorm:row").Register("test:change-mid-load", func(tx *gorm.DB) {
			if changed || !strings.Contains(tx.Statement.SQL.String(), "FROM git_repos r") {
				return
			}
			changed = true
			fail(ctx, "changed mid-load")
			r.tracker.InvalidateSnapshot(id)
		})).To(Succeed())
		DeferCleanup(func() { Expect(callback.Remove("test:change-mid-load")).To(Succeed()) })

		Expect(batch(ctx).Error).To(BeEmpty())
		Expect(changed).To(BeTrue())
		Expect(batch(ctx).Error).To(Equal("changed mid-load"))
	})

	It("does not reuse a snapshot older than a generation it reported", func(ctx SpecContext) {
		r.tracker.StartSnapshots()
		Expect(batch(ctx).Error).To(BeEmpty())
		fail(ctx, "not announced yet")

		generations, err := r.tracker.Generations(ctx)
		Expect(err).NotTo(HaveOccurred())
		state := batch(ctx)
		Expect(state.Error).To(Equal("not announced yet"))
		Expect(state.Generation).To(Equal(generations[id]))
	})

	It("hands every reader its own copy", func(ctx SpecContext) {
		write(r.feature, "a.txt", "a1\na2\na3\n")
		r.tracker.Touch(r.feature)
		Eventually(func() int { return batch(ctx).Worktrees[1].Changes.Files() }).WithTimeout(10 * time.Second).Should(Equal(1))
		r.tracker.StartSnapshots()
		loaded := batch(ctx)
		want := batch(ctx)
		for _, state := range []gitstate.State{loaded, batch(ctx)} {
			state.Worktrees[1].Path = "changed"
			*state.Worktrees[1].TouchedAt = time.Time{}
			state.Branches[0].Name = "changed"
		}
		Expect(batch(ctx)).To(Equal(want))
	})
})
