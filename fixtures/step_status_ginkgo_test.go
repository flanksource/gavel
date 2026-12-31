package fixtures

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a step that runs after a failure", func() {
	var executed []string
	BeforeEach(func() {
		executed = nil
		useKind(fakeKind{name: "act", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			executed = append(executed, step.Spec.ID)
			return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}}, nil
		}})
		useKind(fakeKind{name: "broken", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			executed = append(executed, step.Spec.ID)
			return StepOutcome{}, errors.New("disk full")
		}})
	})
	It("combines with the outputs of the steps before", func() {
		runSteps(
			StepSpec{ID: "deploy", Kind: "broken"},
			StepSpec{ID: "verify", Kind: "act"},
			StepSpec{ID: "alert", Kind: "act", If: "failure() && verify.skipped"},
			StepSpec{ID: "quiet", Kind: "act", If: "always() && !verify.skipped"},
		)

		Expect(executed).To(Equal([]string{"deploy", "alert"}))
	})

	It("does not count a continueOnError failure", func() {
		runSteps(StepSpec{ID: "optional", Kind: "broken", ContinueOnError: true},
			StepSpec{ID: "alert", Kind: "act", If: "failure()"}, StepSpec{ID: "next", Kind: "act", If: "success()"})

		Expect(executed).To(Equal([]string{"optional", "next"}))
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

	It("is not a function of a step's cel:", func() {
		results := runSteps(StepSpec{ID: "deploy", Kind: "act", CEL: "always()"})

		Expect(results[0].Status).To(Equal(task.StatusERR))
		Expect(results[0].Error).To(ContainSubstring("always"))
	})

	It("runs a handler that a fixture monitor stopped the work before", func() {
		dir := GinkgoT().TempDir()
		node, err := ParseFixtureDocuments(filepath.Join(dir, "test.fixture.yaml"), []byte(`kind: Fixture
monitors:
- id: db
  eval: "80"
  cel: value < 60
steps:
- {id: load, kind: act}
- {id: alert, kind: act, if: failure()}
- {id: after, kind: act}
`), ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		_, _, err = RunNodes(context.Background(), []*FixtureNode{node}, RunOptions{WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())

		Expect(executed).To(Equal([]string{"alert"}))
	})

	It("runs no handler when the file's setup failed: it would run without it", func() {
		dir := GinkgoT().TempDir()
		node, err := ParseFixtureDocuments(filepath.Join(dir, "test.fixture.yaml"), []byte("kind: Fixture\nsetup:\n  connections: {kubernetes: \"connection://no-such-cluster\"}\nsteps:\n- {id: first, kind: act}\n- {id: alert, kind: act, if: always()}\n"), ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		results, _, err := RunNodes(context.Background(), []*FixtureNode{node}, RunOptions{WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())

		Expect(results[0].Error).To(ContainSubstring("prepare setup"))
		Expect(executed).To(BeEmpty())
		Expect(results[1].Error).To(Equal("skipped: step first failed"))
	})

	It("is seeded into a remote step's worker", func() {
		scope := NewStepScope(nil)
		scope.MarkFailed(StepFailure{Step: "deploy", Error: "disk full"})

		remote, err := seededScope(captureScopeSeed(scope, nil), nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(remote.Failure()).To(Equal(&StepFailure{Step: "deploy", Error: "disk full"}))
	})

	It("runs in a file whose step hung without declaring a timeout", func() {
		useKind(fakeKind{name: "hang", execute: func(ctx context.Context, _ *StepContext) (StepOutcome, error) {
			<-ctx.Done()
			return StepOutcome{}, ctx.Err()
		}})
		dir := GinkgoT().TempDir()
		path := filepath.Join(dir, "hang.fixture.yaml")
		Expect(os.WriteFile(path, []byte("kind: Fixture\nsteps:\n- {id: hang, kind: hang}\n- {id: alert, kind: act, if: failure()}\n"), 0o600)).To(Succeed())
		runner, err := NewRunner(RunnerOptions{Paths: []string{path}, WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		runner.undeclaredTimeout = func(StepSpec) time.Duration { return 100 * time.Millisecond }

		tree, err := runner.Run()

		Expect(err).To(MatchError("fixture tests failed"))
		Expect(executed).To(Equal([]string{"alert"}))
		var first *FixtureResult
		tree.Walk(func(node *FixtureNode) {
			if first == nil {
				first = node.Results
			}
		})
		Expect(first.TimedOut).To(BeTrue(), first.Error)
	})
})
