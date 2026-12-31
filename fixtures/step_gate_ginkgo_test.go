package fixtures

import (
	"context"
	"errors"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("status-aware if: gates", func() {
	var executed []string
	BeforeEach(func() {
		executed = nil
		useKind(fakeKind{name: "gate-pass", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			executed = append(executed, step.Spec.ID)
			return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}}, nil
		}})
		useKind(fakeKind{name: "gate-fail", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			executed = append(executed, step.Spec.ID)
			return StepOutcome{}, errors.New("boom")
		}})
	})

	It("runs always() and failure() steps after a failure and skips the rest", func() {
		results := runSteps(
			StepSpec{ID: "build", Kind: "gate-fail"},
			StepSpec{ID: "test", Kind: "gate-pass"},
			StepSpec{ID: "report", Kind: "gate-pass", If: "failure()"},
			StepSpec{ID: "cleanup", Kind: "gate-pass", If: "always()"},
			StepSpec{ID: "notify", Kind: "gate-pass", If: "success()"},
			StepSpec{ID: "plain", Kind: "gate-pass", If: "true"},
		)

		Expect(executed).To(Equal([]string{"build", "report", "cleanup"}))
		Expect(statuses(results)).To(Equal([]task.Status{task.StatusERR, task.StatusSKIP, task.StatusPASS, task.StatusPASS, task.StatusSKIP, task.StatusSKIP}))
		Expect(results[1].Error).To(Equal("skipped: step build failed"))
		Expect(results[4].Error).To(Equal("skipped (if: success() = false)"))
		Expect(results[5].Error).To(Equal("skipped: step build failed"))
	})

	It("skips failure() steps and runs success() steps while everything passes", func() {
		results := runSteps(
			StepSpec{ID: "build", Kind: "gate-pass"},
			StepSpec{ID: "report", Kind: "gate-pass", If: "failure()"},
			StepSpec{ID: "notify", Kind: "gate-pass", If: "success() && !cancelled()"},
		)

		Expect(executed).To(Equal([]string{"build", "notify"}))
		Expect(statuses(results)).To(Equal([]task.Status{task.StatusPASS, task.StatusSKIP, task.StatusPASS}))
	})

	It("keeps the first failure as the cause when a status-aware step fails too", func() {
		results := runSteps(
			StepSpec{ID: "build", Kind: "gate-fail"},
			StepSpec{ID: "cleanup", Kind: "gate-fail", If: "always()"},
			StepSpec{ID: "after", Kind: "gate-pass"},
		)

		Expect(executed).To(Equal([]string{"build", "cleanup"}))
		Expect(results[2].Error).To(Equal("skipped: step build failed"))
	})

	DescribeTable("reports whether an expression reads the run's status",
		func(expression string, aware bool) {
			Expect(statusAwareIf(expression)).To(Equal(aware))
		},
		Entry("always()", "always()", true),
		Entry("failure() inside a condition", "failure() && env.CI == 'true'", true),
		Entry("cancelled()", "!cancelled()", true),
		Entry("success()", "success()", true),
		Entry("a plain condition", "approval.approved", false),
		Entry("a status function name as a string", "'always()' == env.X", false),
		Entry("a member call of the same name", "x.always()", false),
		Entry("no expression", "", false),
	)
})

func statuses(results []FixtureResult) []task.Status {
	out := make([]task.Status, 0, len(results))
	for _, result := range results {
		out = append(out, result.Status)
	}
	return out
}
