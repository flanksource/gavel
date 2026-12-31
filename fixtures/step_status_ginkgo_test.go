package fixtures

import (
	"context"
	"errors"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("fixture.failed", func() {
	BeforeEach(func() {
		useKind(fakeKind{name: "broken", execute: func(context.Context, *StepContext) (StepOutcome, error) {
			return StepOutcome{}, errors.New("disk full")
		}})
	})

	It("tells templates what failed first, and nothing when nothing did", func() {
		var seen []string
		useKind(fakeKind{name: "tell", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			text, err := step.Template("{{if .fixture.failed}}{{.fixture.failed.step}}: {{.fixture.failed.error}}{{else}}ok{{end}}")
			seen = append(seen, text)
			return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}}, err
		}})

		runSteps(
			StepSpec{ID: "before", Kind: "tell"},
			StepSpec{ID: "optional", Kind: "broken", ContinueOnError: true},
			StepSpec{ID: "still", Kind: "tell"},
			StepSpec{ID: "deploy", Kind: "broken"},
			StepSpec{ID: "rollback", Kind: "broken", If: "failure()"},
			StepSpec{ID: "alert", Kind: "tell", If: "always()"},
		)

		Expect(seen).To(Equal([]string{"ok", "ok", "deploy: disk full"}))
	})

	It("is seeded into a remote step's worker", func() {
		scope := NewStepScope(nil)
		scope.MarkFailed(StepFailure{Step: "deploy", Error: "disk full"})

		remote, err := seededScope(captureScopeSeed(scope, nil), nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(remote.Failure()).To(Equal(&StepFailure{Step: "deploy", Error: "disk full"}))
	})
})

var _ = Describe("a credential in a workflow command", func() {
	It("is redacted from the log, and real in the output later steps read", func() {
		scope := NewStepScope(nil)
		scope.AddSecrets("hunter2-hunter2")
		step := &StepContext{Scope: scope}

		_, err := step.Stdout().Write([]byte("login hunter2-\n::set-output name=token::hunter2-hun"))
		Expect(err).NotTo(HaveOccurred())
		_, err = step.Stdout().Write([]byte("ter2\ndone hunter2-hunter2\n"))
		Expect(err).NotTo(HaveOccurred())

		outputs, _ := step.WorkflowOutputs()
		Expect(outputs).To(Equal(map[string]string{"token": "hunter2-hunter2"}))
		result := step.recorder().fill(FixtureResult{Status: task.StatusPASS})
		Expect(result.Stdout).To(Equal("login hunter2-\ndone [REDACTED]\n"))
		Expect(result.Log).To(ContainSubstring("::set-output name=token::[REDACTED]"))
		Expect(result.Log).NotTo(ContainSubstring("hunter2-hunter2"))
	})
})
