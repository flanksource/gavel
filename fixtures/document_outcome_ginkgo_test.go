package fixtures

import (
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a DAG document's outcome", func() {
	It("cancels the unfinished members of a large failFast group whose first member fails at once", func() {
		useDAGKind()
		const siblings = 200
		var body strings.Builder
		body.WriteString("kind: Fixture\nid: first\ngroup: { name: matrix, failFast: true }\nsteps:\n  - { id: fail-fast, kind: dag-step, fail: true }\n")
		for i := range siblings {
			fmt.Fprintf(&body, "---\nkind: Fixture\nid: cell-%d\ngroup: { name: matrix, failFast: true }\nsteps:\n  - { id: step-%d, kind: dag-step }\n", i, i)
		}

		results := runDAGFile(body.String())

		Expect(results).To(HaveLen(siblings + 1))
		Expect(results["fail-fast"].Error).To(Equal("scripted failure"))
		last := results[fmt.Sprintf("step-%d", siblings-1)]
		Expect(last.Status).To(Equal(task.StatusSKIP))
		Expect(last.Error).To(Equal("skipped: cancelled: first failed"))
	})

	It("stays what it was when the document ended, whatever a sibling does later", func() {
		recorder := useDAGKind()
		results := runDAGFile(`kind: Fixture
id: a
group: { name: matrix, failFast: true, maxParallel: 1 }
outputs: { version: "{{ .steps.one.version }}" }
steps:
  - { id: one, kind: dag-step, out: { version: "1.2" } }
---
kind: Fixture
id: b
group: { name: matrix, failFast: true, maxParallel: 1 }
steps:
  - { id: two, kind: dag-step, fail: true }
---
kind: Fixture
id: c
needs: [a, b]
if: always()
steps:
  - { id: report, kind: dag-step, if: "needs.a.result == 'success' && needs.a.outputs.version == '1.2' && needs.b.result == 'failure'" }
`)

		Expect(recorder.executed()).To(Equal([]string{"one", "two", "report"}))
		Expect(results["report"].Status).To(Equal(task.StatusPASS), results["report"].Error)
	})

	DescribeTable("is a failure when the document itself errs, cancelling the queued members of its failFast group",
		func(document, message string, ran ...string) {
			recorder := useDAGKind()
			results := runDAGFile(document + `---
kind: Fixture
id: next
group: { name: matrix, failFast: true, maxParallel: 1 }
steps:
  - { id: queued, kind: dag-step }
---
kind: Fixture
id: report
needs: [broken, next]
if: always()
steps:
  - { id: verdict, kind: dag-step, if: "needs.broken.result == 'failure' && needs.next.result == 'cancelled'" }
`)

			Expect(recorder.executed()).To(Equal(append(ran, "verdict")))
			Expect(results["queued"].Error).To(Equal("skipped: cancelled: broken failed"))
			Expect(results["broken (document)"].Status).To(Equal(task.StatusERR))
			Expect(results["broken (document)"].Error).To(ContainSubstring(message))
		},
		Entry("on a gate that does not evaluate", `kind: Fixture
id: broken
if: env.HOME.nonsense()
group: { name: matrix, failFast: true, maxParallel: 1 }
steps:
  - { id: gated, kind: dag-step }
`, "document if: env.HOME.nonsense()"),
		Entry("on an output that does not render", `kind: Fixture
id: broken
group: { name: matrix, failFast: true, maxParallel: 1 }
outputs: { version: "{{ .steps.compile.missing }}" }
steps:
  - { id: compile, kind: dag-step }
`, "outputs.version: ", "compile"),
	)

	It("leaves an output of a cancelled document unset when the step it reads never ran", func() {
		useDAGKind()
		results := runDAGFile(`kind: Fixture
id: a
group: { name: matrix, failFast: true, maxParallel: 1 }
steps:
  - { id: one, kind: dag-step, fail: true }
---
kind: Fixture
id: b
group: { name: matrix, failFast: true, maxParallel: 1 }
outputs: { version: "{{ .steps.two.version }}" }
steps:
  - { id: two, kind: dag-step, out: { version: "1.2" } }
---
kind: Fixture
id: c
needs: [b]
if: always()
steps:
  - { id: report, kind: dag-step, if: "needs.b.result == 'cancelled' && !has(needs.b.outputs.version)" }
`)

		Expect(results["report"].Status).To(Equal(task.StatusPASS), results["report"].Error)
		Expect(results).NotTo(HaveKey("b (document)"))
	})

	It("is a failure when its last step was cut off at its deadline", func() {
		useDAGKind()
		_, verdicts, _ := runBackstopDocuments(2, map[string]string{"dag.fixture.yaml": `kind: Fixture
id: slow
steps:
  - { id: hang, kind: backstop-hang, timeout: 50ms }
---
kind: Fixture
id: report
needs: [slow]
if: failure()
steps:
  - { id: notify, kind: backstop-pass }
`})

		Expect(verdicts).To(Equal([]fixtureVerdict{
			{Name: "hang", Status: task.StatusFAIL, TimedOut: true, Error: cutOffError},
			{Name: "notify", Status: task.StatusPASS},
		}))
	})

	It("is a failure when a cut-off step returns before its verdict is collected", func() {
		useDAGKind()
		DeferCleanup(DefaultKinds.Replace(stubbornKind{name: "backstop-hold", hold: 1500 * time.Millisecond}))
		_, verdicts, _ := runBackstopDocuments(2, map[string]string{"dag.fixture.yaml": `kind: Fixture
id: hold
steps:
  - { id: hold, kind: backstop-hold, timeout: 10s }
---
kind: Fixture
id: slow
steps:
  - { id: hang, kind: backstop-hang, timeout: 50ms }
`})

		Expect(verdicts).To(Equal([]fixtureVerdict{
			{Name: "hold", Status: task.StatusPASS},
			{Name: "hang", Status: task.StatusFAIL, TimedOut: true, Error: cutOffError},
		}))
	})
})

var _ = Describe("a document gate over the outcomes of its needs", func() {
	// need is a document ending with the outcome its id names; cancelled takes a
	// sibling failing first.
	needs := map[string]string{
		"success": "kind: Fixture\nid: success\nsteps:\n  - { id: pass, kind: dag-step }\n",
		"failure": "kind: Fixture\nid: failure\nsteps:\n  - { id: fail, kind: dag-step, fail: true }\n",
		"skipped": "kind: Fixture\nid: skipped\nif: \"false\"\nsteps:\n  - { id: skip, kind: dag-step }\n",
		"cancelled": "kind: Fixture\nid: sibling\ngroup: { name: g, failFast: true, maxParallel: 1 }\nsteps:\n  - { id: sibling-step, kind: dag-step, fail: true }\n---\n" +
			"kind: Fixture\nid: cancelled\ngroup: { name: g, failFast: true, maxParallel: 1 }\nsteps:\n  - { id: cancel, kind: dag-step }\n",
	}
	gates := []string{"success()", "failure()", "cancelled()", "always()", ""}

	DescribeTable("runs the documents whose status function holds",
		func(outcomes []string, runs ...string) {
			recorder := useDAGKind()
			documents := make([]string, 0, len(outcomes)+len(gates))
			for _, outcome := range outcomes {
				documents = append(documents, needs[outcome])
			}
			for i, gate := range gates {
				documents = append(documents, fmt.Sprintf("kind: Fixture\nid: gate-%d\nneeds: [%s]\nif: %q\nsteps:\n  - { id: \"gate:%s\", kind: dag-step }\n",
					i, strings.Join(outcomes, ", "), gate, gate))
			}

			runDAGFile(strings.Join(documents, "---\n"))

			var ran []string
			for _, step := range recorder.executed() {
				if gate, ok := strings.CutPrefix(step, "gate:"); ok {
					ran = append(ran, gate)
				}
			}
			Expect(ran).To(ConsistOf(runs))
		},
		Entry("a need that succeeded", []string{"success"}, "success()", "always()", ""),
		Entry("a need that failed", []string{"failure"}, "failure()", "always()"),
		Entry("a need that was cancelled", []string{"cancelled"}, "cancelled()", "always()"),
		Entry("a need that was skipped", []string{"skipped"}, "always()"),
		Entry("a failed and a cancelled need", []string{"failure", "cancelled"}, "cancelled()", "always()"),
		Entry("a successful and a skipped need", []string{"success", "skipped"}, "always()"),
	)

})

var _ = Describe("a DAG file resumed from a step", func() {
	const pipeline = `kind: Fixture
id: build
outputs: { version: "{{ .steps.compile.version }}" }
steps:
  - { id: prepare, kind: dag-step }
  - { id: compile, kind: dag-step, out: { version: "new" } }
---
kind: Fixture
id: test
needs: [build]
steps:
  - { id: unit, kind: dag-step, if: "needs.build.outputs.version == 'new'" }
---
kind: Fixture
id: deploy
needs: [test]
steps:
  - { id: ship, kind: dag-step }
---
kind: Fixture
id: docs
outputs: { site: "{{ .steps.publish.site }}" }
steps:
  - { id: publish, kind: dag-step }
`
	prior := map[string]PriorStep{
		"prepare": {}, "compile": {Outputs: map[string]any{"version": "old"}}, "unit": {}, "ship": {}, "publish": {Skipped: true},
	}

	It("runs every document downstream of it again, reusing the rest", func() {
		recorder := useDAGKind()
		results := resumeDAGFile(pipeline, &Resume{FromStep: "compile", Prior: prior})

		Expect(recorder.executed()).To(Equal([]string{"compile", "unit", "ship"}))
		for _, reused := range []string{"prepare", "publish"} {
			Expect(results[reused].Metadata).To(HaveKeyWithValue("reused", ReusedStep{Step: reused, From: "compile"}))
		}
		Expect(results).NotTo(HaveKey("docs (document)"))
	})

	It("reuses the documents it needs, seeding their outputs", func() {
		recorder := useDAGKind()
		seeded := map[string]PriorStep{"prepare": {}, "compile": {Outputs: map[string]any{"version": "new"}}, "unit": {Failed: true}, "ship": {Skipped: true}, "publish": {}}
		results := resumeDAGFile(pipeline, &Resume{FromStep: "unit", Prior: seeded})

		Expect(recorder.executed()).To(Equal([]string{"unit", "ship"}))
		Expect(results["compile"].Metadata).To(HaveKey("reused"))
	})
})
