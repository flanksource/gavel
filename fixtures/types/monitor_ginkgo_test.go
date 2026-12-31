package types

import (
	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"time"
)

var _ = Describe("step monitor cancellation", func() {
	It("cancels a running process when a periodic assertion trips", func() {
		started := time.Now()
		result := runStdinDocument(`kind: Fixture
steps:
- exec: sleep
  args: ["12"]
  monitors:
  - id: pressure
    eval: "1"
    interval: 100ms
    cel: monitors.pressure.sampleCount == 0
`)
		Expect(result.Error).To(ContainSubstring("monitor pressure"))
		Expect(time.Since(started)).To(BeNumerically("<", 8*time.Second))
	})
	It("reads JSON from an exec monitor before each foreach item", func() {
		result := runStdinDocument(`kind: Fixture
steps:
- eval: item
  foreach: "[1,2,3]"
  cel: value == monitors.health.sampleCount
  monitors:
  - id: health
    exec: echo
    args: ['{"ok":true}']
    interval: 1m
    fresh: true
    records: {kind: health_metrics}
    cel: json.ok
`)
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
	})
})
