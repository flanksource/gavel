package fixtures

import (
	"context"
	"encoding/json"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("fixture monitors", func() {
	run := func(body string) []FixtureResult {
		GinkgoHelper()
		dir := GinkgoT().TempDir()
		node, err := ParseFixtureDocuments(filepath.Join(dir, "test.fixture.yaml"), []byte("kind: Fixture\n"+body), ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		results, _, err := RunNodes(context.Background(), []*FixtureNode{node}, RunOptions{WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		return results
	}
	It("keeps monitor definitions when sending parsed fixtures to a worker", func() {
		node, err := ParseFixtureDocuments("worker.fixture.yaml", []byte(`kind: Fixture
monitors:
- id: db
  eval: "1"
  interval: 2s
steps:
- eval: monitors.db.value
  monitors:
  - id: local
    eval: "2"`), ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		raw, err := json.Marshal(node.Children[0].Test.Step)
		Expect(err).NotTo(HaveOccurred())
		var received StepSpec
		Expect(json.Unmarshal(raw, &received)).To(Succeed())
		Expect(received.FixtureMonitors).To(HaveLen(1))
		Expect(received.Monitors).To(HaveLen(1))
		Expect(received.FixtureMonitors[0].Config).To(MatchJSON(`{"eval":"1"}`))
	})
	It("honors failWhen before readiness and finish", func() {
		results := run(`monitors:
- id: db
  eval: "99"
  wait: {until: value > 0, failWhen: value > 90}
  finishWhen: value > 0
steps:
- eval: "1"`)
		Expect(results[0].Error).To(ContainSubstring("wait.failWhen"))
	})
	It("waits for recovery without counting a busy sample as an execution failure", func() {
		results := run(`monitors:
- id: db
  eval: "1"
  wait: {until: monitors.db.sampleCount > 0, interval: 1ms, attempts: 2}
steps:
- eval: monitors.db.sampleCount
  cel: value == 2 && monitors.db.failureCount == 0`)
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
	})
	It("allows advisory failures and ignores disabled monitors", func() {
		results := run(`monitors:
- id: disabled
  if: "false"
  eval: "0"
  cel: "false"
- id: advisory
  eval: "1"
  cel: value == 0
  continueOnError: true
steps:
- eval: monitors.advisory.failureCount
  cel: value == 1 && !has(monitors.disabled)`)
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
	})
	It("rejects a local override of a fixture guard", func() {
		_, err := ParseFixtureDocuments("invalid.fixture.yaml", []byte(`kind: Fixture
monitors:
- id: db
  eval: "0"
steps:
- eval: "2"
  monitors:
  - id: db
    eval: "1"`), ParseOptions{})
		Expect(err).To(MatchError(ContainSubstring("duplicate monitor id")))
	})
	It("exposes fixture and step observations to CEL", func() {
		results := run(`monitors:
- id: db
  eval: "4"
  cel: value < 10
steps:
- eval: monitors.db.samples[0].value + monitors.queue.value
  monitors:
  - id: queue
    eval: "3"
  cel: value == 7
- eval: monitors.db.value
  cel: value == 4`)
		for _, result := range results {
			Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		}
	})
	It("bounds admission and prevents later work", func() {
		results := run(`monitors:
- id: db
  eval: "80"
  wait: {until: value < 60, attempts: 2, interval: 1ms}
steps:
- eval: "1"
- eval: "2"`)
		Expect(results[0].Error).To(ContainSubstring("db"))
		Expect(results[1].Status).To(Equal(task.StatusSKIP))
	})
	It("stops successfully when a completion condition holds", func() {
		results := run(`monitors:
- id: pending
  eval: "0"
  finishWhen: value == 0
steps:
- eval: "1"
- eval: "2"`)
		Expect(results[1].Status).To(Equal(task.StatusSKIP))
	})
})
