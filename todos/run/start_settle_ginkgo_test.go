package run

import (
	"errors"
	"fmt"

	"github.com/flanksource/captain/pkg/promptrun"

	"github.com/flanksource/gavel/lifecycle"
	"github.com/flanksource/gavel/todos"
	lifecycle1 "github.com/flanksource/gavel/todos/lifecycle"
	"github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The report a CLI prints is built from the run's own result and must survive the
// write that follows it — a triage run whose SaveAttempt failed used to print
// nothing but "failed".
var _ = ginkgo.Describe("settling a finished run", func() {
	var (
		steps     []string
		outcome   *lifecycle1.StepOutcome
		reported  string
		reportErr error
	)
	ginkgo.BeforeEach(func() {
		steps, reported, reportErr = nil, "", nil
		outcome = &lifecycle1.StepOutcome{
			Status:    string(lifecycle.OutcomeKeep),
			Execution: &todos.ExecutionResult{Summary: "Triaged it."},
		}
	})

	report := func(_ *lifecycle1.StepOutcome, status string, err error) {
		steps = append(steps, "report")
		reported, reportErr = status, err
	}

	ginkgo.It("reports before it persists", func() {
		Expect(settleOutcome(outcome, nil, report, func(*lifecycle1.StepOutcome, string) error {
			steps = append(steps, "persist")
			return nil
		})).To(Succeed())

		Expect(steps).To(Equal([]string{"report", "persist"}))
		Expect(reported).To(Equal(lifecycle.OutcomeKeep))
		Expect(reportErr).To(BeNil())
	})

	ginkgo.It("still reports when persistence fails, and joins the write's error", func() {
		writeFailed := errors.New("persist TODO attempt: connection reset")

		err := settleOutcome(outcome, nil, report, func(*lifecycle1.StepOutcome, string) error { return writeFailed })

		Expect(steps).To(Equal([]string{"report"}))
		Expect(err).To(MatchError(writeFailed))
	})

	ginkgo.It("reports the run's own error, and keeps an unclassified status", func() {
		outcome.Status = ""
		runFailed := errors.New("agent exited 1")

		err := settleOutcome(outcome, runFailed, report, func(*lifecycle1.StepOutcome, string) error { return nil })

		Expect(reported).To(Equal(lifecycle.OutcomeKeep), "an unclassified failure keeps the todo's status")
		Expect(reportErr).To(MatchError(runFailed))
		Expect(err).To(MatchError(runFailed))
	})

	ginkgo.It("neither reports nor persists a run its serve detached from, which runs on for the serve after it", func() {
		detached := fmt.Errorf("agent run 1 stopped: %w", promptrun.ErrDetached)

		err := settleOutcome(outcome, detached, report, func(*lifecycle1.StepOutcome, string) error {
			steps = append(steps, "persist")
			return nil
		})

		Expect(steps).To(BeEmpty())
		Expect(err).To(MatchError(detached))
	})

	ginkgo.It("persists a run with no reporter", func() {
		persisted := false

		Expect(settleOutcome(outcome, nil, nil, func(*lifecycle1.StepOutcome, string) error {
			persisted = true
			return nil
		})).To(Succeed())

		Expect(persisted).To(BeTrue())
	})
})
