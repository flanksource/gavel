//go:build linux || darwin

package slots

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("SampleUsage", func() {
	It("measures this machine while it works", func(ctx SpecContext) {
		if _, err := EffectiveCPUs(); err != nil {
			Skip("this sandbox hides its limits: " + err.Error())
		}
		done := make(chan struct{})
		defer close(done)
		go func() {
			for {
				select {
				case <-done:
					return
				default:
				}
			}
		}()
		usage, err := SampleUsage(ctx, SampleInterval)
		Expect(err).NotTo(HaveOccurred())
		Expect(usage.CPUs).To(BeNumerically(">", 0))
		Expect(usage.CPUPercent).To(And(BeNumerically(">", 0), BeNumerically("<=", 110)))
		Expect(usage.MemoryUsed).To(And(BeNumerically(">", 0), BeNumerically("<=", usage.Memory)))
	})

	DescribeTable("takes a container's CPU use as a share of", func(quota float64, cpus int, want float64) {
		Expect(container{CPUGroup: "runner", CPUQuota: quota}.cpuCapacity(cpus)).To(Equal(want))
	},
		Entry("half a CPU", 0.5, 1, 0.5),
		Entry("one and a half CPUs", 1.5, 2, 1.5),
		Entry("the machine when the quota is above it", 8.0, 4, 4.0),
	)

	It("stops when its caller does", func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := SampleUsage(ctx, time.Hour)
		Expect(err).To(MatchError(context.Canceled))
	})
})
