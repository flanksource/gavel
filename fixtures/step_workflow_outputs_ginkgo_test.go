package fixtures

import (
	"context"
	"fmt"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("workflow command outputs for every kind", func() {
	It("lands ::set-output and ::save-state as outputs.<name> and state.<name> of a non-exec kind", func() {
		useKind(fakeKind{name: "chatty", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			_, err := fmt.Fprint(step.Stdout(), "::set-output name=version::1.2\n::save-state name=pid::77\n")
			return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}, Outputs: map[string]any{"own": "kept"}}, err
		}})
		results := runSteps(StepSpec{ID: "chat", Kind: "chatty", CEL: "outputs.outputs.version == '1.2' && outputs.state.pid == '77' && outputs.own == 'kept'"})
		Expect(results).To(HaveLen(1))
		Expect(results[0].Status).To(Equal(task.StatusWarning), results[0].Error+results[0].CELTrace)
	})
})
