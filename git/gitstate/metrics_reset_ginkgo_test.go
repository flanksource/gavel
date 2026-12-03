package gitstate

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/prometheus/client_golang/prometheus"
)

func recordGitMetrics() {
	refsScanDuration.WithLabelValues(resultChanged).Observe(0.01)
	statusScanDuration.WithLabelValues(resultUnchanged, "false", "true", "false").Observe(0.02)
	gitCommandDuration.WithLabelValues("status", "false").Observe(0.03)
	scanQueueWait.WithLabelValues("status").Observe(0.04)
	readDuration.WithLabelValues("states").Observe(0.05)
	scansEnqueued.WithLabelValues("status", sourceCadence).Inc()
	rangesComputed.WithLabelValues().Inc()
}

var _ = Describe("ResetMetrics", func() {
	It("keeps the unlabelled range counter available at zero", func() {
		ResetMetrics()
		families, err := prometheus.DefaultGatherer.Gather()
		Expect(err).NotTo(HaveOccurred())
		for _, family := range families {
			if family.GetName() == "gavel_git_ranges_computed_total" {
				Expect(family.GetMetric()).To(HaveLen(1))
				Expect(family.GetMetric()[0].GetCounter().GetValue()).To(BeZero())
				return
			}
		}
		Fail("gavel_git_ranges_computed_total is missing after reset")
	})

	It("clears recorded activity while preserving the live tracker gauges and cache settings", func() {
		before, err := Metrics(prometheus.DefaultGatherer)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() {
			trackedRepos.Set(float64(before.TrackedRepos))
			trackedWorktrees.WithLabelValues(cadenceHot).Set(float64(before.HotWorktrees))
			trackedWorktrees.WithLabelValues(cadenceIdle).Set(float64(before.IdleWorktrees))
			trackedWorktrees.WithLabelValues(cadenceBackoff).Set(float64(before.BackoffWorktrees))
			watchedWorktrees.Set(float64(before.WatchedWorktrees))
			scansInFlight.Set(float64(before.ScansInFlight))
			ResetMetrics()
		})
		const repos, hot, idle, backedOff, watched, running = 3, 2, 5, 9, 7, 1
		trackedRepos.Set(repos)
		trackedWorktrees.WithLabelValues(cadenceHot).Set(hot)
		trackedWorktrees.WithLabelValues(cadenceIdle).Set(idle)
		trackedWorktrees.WithLabelValues(cadenceBackoff).Set(backedOff)
		watchedWorktrees.Set(watched)
		scansInFlight.Set(running)
		recordGitMetrics()

		ResetMetrics()
		ResetMetrics()

		snapshot, err := Metrics(prometheus.DefaultGatherer)
		Expect(err).NotTo(HaveOccurred())
		Expect(snapshot).To(Equal(MetricsSnapshot{
			FSMonitor: before.FSMonitor, UntrackedCache: before.UntrackedCache,
			TrackedRepos: repos, HotWorktrees: hot, IdleWorktrees: idle,
			BackoffWorktrees: backedOff, WatchedWorktrees: watched, ScansInFlight: running,
		}))
	})

	It("records new observations from zero after a reset", func() {
		DeferCleanup(ResetMetrics)
		recordGitMetrics()
		ResetMetrics()

		recordGitMetrics()

		snapshot, err := Metrics(prometheus.DefaultGatherer)
		Expect(err).NotTo(HaveOccurred())
		for _, stats := range [][]LatencyStat{snapshot.RefsScans, snapshot.StatusScans, snapshot.Commands, snapshot.QueueWait, snapshot.Reads} {
			Expect(stats).To(HaveLen(1))
			Expect(stats[0].Count).To(Equal(uint64(1)))
		}
		Expect(snapshot.ScanTriggers).To(Equal([]CountStat{{Labels: map[string]string{"kind": "status", "source": sourceCadence}, Count: 1}}))
		Expect(snapshot.RangesComputed).To(Equal(1))
	})

	It("still exports the ranges counter, at zero, before anything computes a range", func() {
		DeferCleanup(ResetMetrics)
		recordGitMetrics()
		ResetMetrics()

		families, err := prometheus.DefaultGatherer.Gather()
		Expect(err).NotTo(HaveOccurred())
		var values []float64
		for _, family := range families {
			if family.GetName() == "gavel_git_ranges_computed_total" {
				for _, metric := range family.GetMetric() {
					values = append(values, metric.GetCounter().GetValue())
				}
			}
		}
		Expect(values).To(Equal([]float64{0}), "a scrape must see the counter at 0, not miss it")
	})
})
