// Tests the registry's view of the runs this process owns: it is idle once every run it
// registered has released its claim.
package run

import (
	"context"
	"sync"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/google/uuid"
	"github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = ginkgo.Describe("the run registry", func() {
	ginkgo.It("refuses new claims when hosted shutdown starts", func() {
		registry := NewRegistry()
		registry.StopAdmission()
		_, err := registry.Register(RegisterOptions{Concurrent: true, Cancel: func(error) {}})
		Expect(err).To(MatchError(ContainSubstring("shutting down")))
	})

	ginkgo.It("is idle only while no run holds a claim", func() {
		registry := NewRegistry()
		Expect(registry.Idle()).To(BeTrue(), "a registry no run has claimed")

		first, err := registry.Register(RegisterOptions{IssueIDs: []uuid.UUID{uuid.New()}, Cancel: func(error) {}})
		Expect(err).NotTo(HaveOccurred())
		second, err := registry.Register(RegisterOptions{IssueIDs: []uuid.UUID{uuid.New()}, Cancel: func(error) {}})
		Expect(err).NotTo(HaveOccurred())
		Expect(registry.Idle()).To(BeFalse())

		first.Release()
		Expect(registry.Idle()).To(BeFalse(), "a run still holds its claim")
		second.Release()
		Expect(registry.Idle()).To(BeTrue())
	})

	ginkgo.It("detaches every run, and returns once each has let go of it", func(ctx ginkgo.SpecContext) {
		registry := NewRegistry()
		var mu sync.Mutex
		var causes []error
		register := func() {
			var handle *Handle
			handle, err := registry.Register(RegisterOptions{IssueIDs: []uuid.UUID{uuid.New()}, Cancel: func(cause error) {
				mu.Lock()
				causes = append(causes, cause)
				mu.Unlock()
				// A run lets go a moment after it is told, as a relay winds down.
				time.AfterFunc(50*time.Millisecond, handle.Release)
			}})
			Expect(err).NotTo(HaveOccurred())
		}
		register()
		register()

		Expect(registry.Detach(ctx)).To(Succeed())
		Expect(registry.Idle()).To(BeTrue())
		mu.Lock()
		defer mu.Unlock()
		Expect(causes).To(Equal([]error{promptrun.ErrDetached, promptrun.ErrDetached}))
	})

	ginkgo.It("says how many runs still hold on when it can wait no longer", func(ctx ginkgo.SpecContext) {
		registry := NewRegistry()
		_, err := registry.Register(RegisterOptions{IssueIDs: []uuid.UUID{uuid.New()}, Cancel: func(error) {}})
		Expect(err).NotTo(HaveOccurred())
		waiting, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		defer cancel()

		Expect(registry.Detach(waiting)).To(MatchError("1 run still holds on after being detached: context deadline exceeded"))
	})
})
