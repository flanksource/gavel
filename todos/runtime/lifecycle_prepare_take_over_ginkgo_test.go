// Specs for taking over a running run a serve before this one detached from: it is the run, resumed
// in place under this process, though its former driver's heartbeat still looks fresh.
package runtime

import (
	"errors"
	"time"

	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/runtime/runtimetest"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("taking over a run another serve detached from", func() {
	var (
		provider *Provider
		todo     *types.TODO
		running  todos.RunPreparationResult
	)
	BeforeEach(func(ctx SpecContext) {
		provider = outcomeProvider(ctx, "take_over_run", GinkgoT().TempDir())
		var err error
		todo, err = provider.Create(ctx, todos.CreateRequest{Title: "Fix the build", Body: "It fails", Status: types.StatusPending})
		Expect(err).NotTo(HaveOccurred())
		running, err = runtimetest.Admit(ctx, provider, todo, todos.RunPreparation{Mode: types.ModeRun, Prompt: "run", ExecutorName: "headless-claude"}, runtimetest.Started("sess-run"))
		Expect(err).NotTo(HaveOccurred())
		// The serve that started the run stopped a moment ago, on another host: its heartbeat is fresh.
		Expect(provider.Repository().ClaimPromptRunOwner(ctx, running.PromptRunID, native.RunOwner{
			HostID: "serve-before", PID: 1, StartedAt: time.Now(), Token: uuid.New(),
		})).To(Succeed())
	})

	It("refuses a dispatch that doesn't take it over", func(ctx SpecContext) {
		_, err := provider.PrepareRun(ctx, todo, todos.RunPreparation{Mode: types.ModeRun, Prompt: "run", ExecutorName: "headless-claude"})

		var owned *todos.ErrRunOwnedElsewhere
		Expect(errors.As(err, &owned)).To(BeTrue(), "%v", err)
	})

	It("resumes the run in place under this process", func(ctx SpecContext) {
		admission, err := provider.PrepareRun(ctx, todo, todos.RunPreparation{
			Mode: types.ModeRun, Prompt: "run", ExecutorName: "headless-claude", TakeOver: running.PromptRunID,
		})
		Expect(err).NotTo(HaveOccurred())

		Expect(admission.PromptRunID).To(Equal(running.PromptRunID), "the run taken over is the run")
		Expect(admission.Record.PromptRunID).To(Equal(running.PromptRunID))
		local, err := native.LocalOwner()
		Expect(err).NotTo(HaveOccurred())
		links, err := provider.Repository().ListPromptRuns(ctx, uuid.MustParse(todo.ID))
		Expect(err).NotTo(HaveOccurred())
		Expect(links).To(HaveLen(1), "no second run is linked")
		Expect(links[0].Owner().Token).To(Equal(local.Token), "this process drives it now")
	})

	It("refuses to take over a run that isn't the todo's active one", func(ctx SpecContext) {
		other := uuid.New()
		_, err := provider.PrepareRun(ctx, todo, todos.RunPreparation{
			Mode: types.ModeRun, Prompt: "run", ExecutorName: "headless-claude", TakeOver: other,
		})

		Expect(err).To(MatchError(ContainSubstring("take over prompt run " + other.String() + ": the todo's active run is " + running.PromptRunID.String())))
	})
})
