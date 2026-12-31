package fixtures

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// dagStepConfig scripts a dag-step: the outputs it returns, whether it fails,
// and the barrier it waits at (every step naming one blocks until as many
// steps as `parties` reached it).
type dagStepConfig struct {
	Out     map[string]any `json:"out"`
	Fail    bool           `json:"fail"`
	Barrier string         `json:"barrier"`
	Parties int            `json:"parties"`
}

type dagRecorder struct {
	mu       sync.Mutex
	order    []string
	barriers map[string]chan struct{}
	arrived  map[string]int
}

func (r *dagRecorder) record(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.order = append(r.order, id)
}

func (r *dagRecorder) executed() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.order...)
}

// meet blocks until parties steps reached barrier, or fails after a second:
// steps that run one after the other never all arrive.
func (r *dagRecorder) meet(barrier string, parties int) error {
	r.mu.Lock()
	ch, ok := r.barriers[barrier]
	if !ok {
		ch = make(chan struct{})
		r.barriers[barrier] = ch
	}
	r.arrived[barrier]++
	if r.arrived[barrier] == parties {
		close(ch)
	}
	r.mu.Unlock()
	select {
	case <-ch:
		return nil
	case <-time.After(time.Second):
		return errors.New("barrier " + barrier + " not met: steps did not run concurrently")
	}
}

func useDAGKind() *dagRecorder {
	recorder := &dagRecorder{barriers: map[string]chan struct{}{}, arrived: map[string]int{}}
	useKind(fakeKind{name: "dag-step", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
		cfg, err := KindConfig[dagStepConfig](step)
		if err != nil {
			return StepOutcome{}, err
		}
		recorder.record(step.Spec.ID)
		if cfg.Barrier != "" {
			if err := recorder.meet(cfg.Barrier, cfg.Parties); err != nil {
				return StepOutcome{}, err
			}
		}
		if cfg.Fail {
			return StepOutcome{}, errors.New("scripted failure")
		}
		return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}, Outputs: cfg.Out}, nil
	}})
	return recorder
}

// runDAGFile runs one fixture file through Runner with four workers and
// returns every step's result by name.
func runDAGFile(body string) map[string]FixtureResult {
	GinkgoHelper()
	return resumeDAGFile(body, nil)
}

// resumeDAGFile is runDAGFile resumed from an earlier run, when resume is set.
func resumeDAGFile(body string, resume *Resume) map[string]FixtureResult {
	GinkgoHelper()
	path := writeDocument("dag.fixture.yaml", body)
	runner, err := NewRunner(RunnerOptions{Paths: []string{path}, WorkDir: filepath.Dir(path), MaxWorkers: 4, Resume: resume})
	Expect(err).NotTo(HaveOccurred())
	tree, _ := runner.Run()
	results := map[string]FixtureResult{}
	collectResults([]*FixtureNode{tree}, results)
	return results
}

// collectResults adds every result under nodes by name, including a document's
// own, which FixtureNode.Walk leaves out for having no Test.
func collectResults(nodes []*FixtureNode, results map[string]FixtureResult) {
	for _, node := range nodes {
		if node.Results != nil && node.Type == TestNode {
			results[node.Results.Name] = *node.Results
		}
		collectResults(node.Children, results)
	}
}

var _ = Describe("fixture documents as a DAG", func() {
	const serial = "group: { name: matrix, failFast: true, maxParallel: 1 }\n"
	It("initializes every sibling before an immediate failure", func() {
		recorder := useDAGKind()
		body := "kind: Fixture\nid: first\n" + serial + "steps: [{id: fail, kind: dag-step, fail: true}]\n"
		for i := range 100 {
			body += fmt.Sprintf("---\nkind: Fixture\nid: cell%d\n%ssteps: [{id: step%d, kind: dag-step}]\n", i, serial, i)
		}
		Expect(runDAGFile(body)["step99"].Status).To(Equal(task.StatusSKIP))
		Expect(recorder.executed()).To(Equal([]string{"fail"}))
	})

	DescribeTable("fails a document before releasing the next member", func(extra string) {
		useDAGKind()
		results := runDAGFile("kind: Fixture\nid: first\n" + serial + extra + "steps: [{id: one, kind: dag-step}]\n---\nkind: Fixture\nid: second\n" + serial + `steps: [{id: two, kind: dag-step}]
---
kind: Fixture
id: report
needs: [first]
if: failure()
steps: [{id: notify, kind: dag-step}]
`)
		Expect(results["two"].Status).To(Equal(task.StatusSKIP))
		Expect(results["notify"].Status).To(Equal(task.StatusPASS))
	}, Entry("invalid gate", "if: 'invalid('\n"), Entry("invalid output", "outputs: {bad: '{{'}\n"))

	It("preserves completed results and distinguishes cancelled and skipped needs", func() {
		recorder := useDAGKind()
		runDAGFile(`kind: Fixture
id: a
` + serial + `steps: [{id: one, kind: dag-step}]
---
kind: Fixture
id: b
` + serial + `steps: [{id: two, kind: dag-step, fail: true}]
---
kind: Fixture
id: c
` + serial + `steps: [{id: three, kind: dag-step}]
---
kind: Fixture
id: report
needs: [a,b]
if: always()
steps: [{id: check, kind: dag-step, if: "needs.a.result == 'success' && needs.b.result == 'failure'"}]
---
kind: Fixture
id: cleanup
needs: [c]
if: cancelled()
steps: [{id: tidy, kind: dag-step}]
---
kind: Fixture
id: blocked
needs: [b]
steps: [{id: skip, kind: dag-step}]
---
kind: Fixture
id: alert
needs: [blocked]
if: failure()
steps: [{id: notify, kind: dag-step}]
---
kind: Fixture
id: celebrate
needs: [blocked]
if: success()
steps: [{id: publish, kind: dag-step}]
`)
		Expect(recorder.executed()).To(ConsistOf("one", "two", "check", "tidy"))
	})

	It("reruns transitive dependents on resume", func() {
		recorder := useDAGKind()
		path := writeDocument("dag.fixture.yaml", `kind: Fixture
id: build
steps: [{id: compile, kind: dag-step}]
---
kind: Fixture
id: test
needs: [build]
steps: [{id: unit, kind: dag-step}]
---
kind: Fixture
id: deploy
needs: [test]
steps: [{id: ship, kind: dag-step}]
`)
		runner, err := NewRunner(RunnerOptions{Paths: []string{path}, WorkDir: filepath.Dir(path), MaxWorkers: 4,
			Resume: &Resume{FromStep: "compile", Prior: map[string]PriorStep{"unit": {}, "ship": {}}}})
		Expect(err).NotTo(HaveOccurred())
		_, err = runner.Run()
		Expect(err).NotTo(HaveOccurred())
		Expect(recorder.executed()).To(Equal([]string{"compile", "unit", "ship"}))
	})

	It("runs a document after the ones it needs, reading their result and outputs", func() {
		recorder := useDAGKind()
		results := runDAGFile(`kind: Fixture
id: test
needs: [build]
steps:
  - id: check
    kind: dag-step
    if: needs.build.result == 'success' && needs.build.outputs.version == '1.2' && needs.build.outputs.label == 'v1.2'
---
kind: Fixture
id: build
outputs:
  version: "{{ .steps.compile.version }}"
  label: "v{{ .compile.version }}"
steps:
  - id: compile
    kind: dag-step
    out: { version: "1.2" }
`)

		Expect(recorder.executed()).To(Equal([]string{"compile", "check"}))
		Expect(results["check"].Status).To(Equal(task.StatusPASS), results["check"].Error)
	})

	It("skips a document whose need failed, unless its if: is status-aware", func() {
		recorder := useDAGKind()
		results := runDAGFile(`kind: Fixture
id: build
steps:
  - { id: compile, kind: dag-step, fail: true }
---
kind: Fixture
id: test
needs: [build]
steps:
  - { id: unit, kind: dag-step }
---
kind: Fixture
id: report
needs: [build]
if: failure() && needs.build.result == 'failure'
steps:
  - { id: notify, kind: dag-step }
---
kind: Fixture
id: cleanup
needs: [test]
if: always()
steps:
  - { id: tidy, kind: dag-step, if: "needs.test.result == 'skipped'" }
`)

		Expect(recorder.executed()).To(ConsistOf("compile", "notify", "tidy"))
		Expect(results["unit"].Status).To(Equal(task.StatusSKIP))
		Expect(results["unit"].Error).To(Equal("skipped: needs build: failure"))
		Expect(results["notify"].Status).To(Equal(task.StatusPASS), results["notify"].Error)
		Expect(results["tidy"].Status).To(Equal(task.StatusPASS), results["tidy"].Error)
	})

	It("skips every step of a document whose if: is false, status-aware steps included", func() {
		recorder := useDAGKind()
		results := runDAGFile(`kind: Fixture
id: deploy
if: env.NEVER_SET_FOR_THIS_SPEC == 'yes'
steps:
  - { id: ship, kind: dag-step }
  - { id: always-tidy, kind: dag-step, if: always() }
`)

		Expect(recorder.executed()).To(BeEmpty())
		Expect(results["ship"].Error).To(Equal("skipped: document if: env.NEVER_SET_FOR_THIS_SPEC == 'yes' = false"))
		Expect(results["always-tidy"].Status).To(Equal(task.StatusSKIP))
	})

	It("runs documents that need nothing at the same time, each in its own scope", func() {
		recorder := useDAGKind()
		results := runDAGFile(`kind: Fixture
id: lint
env: { WHO: lint }
steps:
  - { id: a, kind: dag-step, barrier: start, parties: 2, if: "env.WHO == 'lint'" }
---
kind: Fixture
id: unit
env: { WHO: unit }
steps:
  - { id: b, kind: dag-step, barrier: start, parties: 2, if: "env.WHO == 'unit'" }
`)

		Expect(recorder.executed()).To(ConsistOf("a", "b"))
		for name, result := range results {
			Expect(result.Status).To(Equal(task.StatusPASS), name+": "+result.Error)
		}
	})

	It("cancels the rest of a failFast group once one member fails, and runs no more than maxParallel at once", func() {
		recorder := useDAGKind()
		results := runDAGFile(`kind: Fixture
id: cell-1
group: { name: matrix, failFast: true, maxParallel: 1 }
steps:
  - { id: one, kind: dag-step, fail: true }
---
kind: Fixture
id: cell-2
group: { name: matrix, failFast: true, maxParallel: 1 }
steps:
  - { id: two, kind: dag-step }
  - { id: two-always, kind: dag-step, if: "cancelled()" }
`)

		Expect(recorder.executed()).To(Equal([]string{"one", "two-always"}))
		Expect(results["two"].Status).To(Equal(task.StatusSKIP))
		Expect(results["two"].Error).To(Equal("skipped: cancelled: cell-1 failed"))
		Expect(results["two-always"].Status).To(Equal(task.StatusPASS), results["two-always"].Error)
	})

	It("keeps running the rest of a group without failFast", func() {
		recorder := useDAGKind()
		runDAGFile(`kind: Fixture
id: cell-1
group: { name: matrix, maxParallel: 1 }
steps:
  - { id: one, kind: dag-step, fail: true }
---
kind: Fixture
id: cell-2
group: { name: matrix, maxParallel: 1 }
steps:
  - { id: two, kind: dag-step }
`)

		Expect(recorder.executed()).To(Equal([]string{"one", "two"}))
	})

	DescribeTable("refuses a DAG it cannot run at load",
		func(document, message string) {
			useDAGKind()
			_, err := ParseFixtureFile(writeDocument("dag.fixture.yaml", document), ParseOptions{})
			Expect(err).To(MatchError(ContainSubstring(message)))
		},
		Entry("a need no document declares", "kind: Fixture\nid: a\nneeds: [missing]\nsteps: [{ kind: dag-step }]\n",
			`document "a" needs "missing", which no document of the file declares`),
		Entry("two documents with one id", "kind: Fixture\nid: a\nsteps: [{ kind: dag-step }]\n---\nkind: Fixture\nid: a\nsteps: [{ kind: dag-step }]\n",
			`two documents declare id "a"`),
		Entry("a cycle", "kind: Fixture\nid: a\nneeds: [b]\nsteps: [{ kind: dag-step }]\n---\nkind: Fixture\nid: b\nneeds: [a]\nsteps: [{ kind: dag-step }]\n",
			"documents need each other in a cycle: a → b → a"),
		Entry("needs without an id", "kind: Fixture\nneeds: [a]\nsteps: [{ kind: dag-step }]\n---\nkind: Fixture\nid: a\nsteps: [{ kind: dag-step }]\n",
			"document 1 declares needs: but no id"),
		Entry("a group member needing another", "kind: Fixture\nid: a\ngroup: { name: g }\nsteps: [{ kind: dag-step }]\n---\nkind: Fixture\nid: b\nneeds: [a]\ngroup: { name: g }\nsteps: [{ kind: dag-step }]\n",
			`document "b" needs "a" of its own group "g"`),
		Entry("a group declared two ways", "kind: Fixture\nid: a\ngroup: { name: g, maxParallel: 1 }\nsteps: [{ kind: dag-step }]\n---\nkind: Fixture\nid: b\ngroup: { name: g, maxParallel: 2 }\nsteps: [{ kind: dag-step }]\n",
			`group "g" is declared with different failFast/maxParallel by documents "a" and "b"`),
	)

	It("is refused by RunNodes, which runs one scope in tree order", func() {
		useDAGKind()
		tree, err := ParseFixtureFile(writeDocument("dag.fixture.yaml", "kind: Fixture\nid: a\nsteps: [{ kind: dag-step }]\n---\nkind: Fixture\nid: b\nneeds: [a]\nsteps: [{ kind: dag-step }]\n"), ParseOptions{})
		Expect(err).NotTo(HaveOccurred())

		_, _, err = RunNodes(context.Background(), []*FixtureNode{tree}, RunOptions{WorkDir: GinkgoT().TempDir()})

		Expect(err).To(MatchError(ContainSubstring("declares a document DAG (id/needs/if/outputs/group), which only `gavel fixtures <file>` schedules")))
	})
})
