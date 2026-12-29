//go:build linux

package slots

import (
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Usage of a limited container", func() {
	const membership, mounts = "0::/pod/runner\n", "30 29 0:25 /pod /sys/fs/cgroup rw - cgroup2 cgroup rw\n"
	files := func(extra map[string]string) fstest.MapFS {
		root := fstest.MapFS{"proc/self/cgroup": {Data: []byte(membership)}, "proc/self/mountinfo": {Data: []byte(mounts)}}
		for name, data := range extra {
			root[name] = &fstest.MapFile{Data: []byte(data)}
		}
		return root
	}

	It("measures the group whose limit applies, leaving out reclaimable file cache", func() {
		limits, err := containerLimits(files(map[string]string{
			"sys/fs/cgroup/cpu.max":               "400000 100000\n",
			"sys/fs/cgroup/memory.max":            "8000\n",
			"sys/fs/cgroup/memory.current":        "5000\n",
			"sys/fs/cgroup/memory.stat":           "inactive_file 1500\n",
			"sys/fs/cgroup/runner/cpu.max":        "max 100000\n",
			"sys/fs/cgroup/runner/memory.max":     "max\n",
			"sys/fs/cgroup/runner/memory.current": "10\n",
		}), 64000)
		Expect(err).NotTo(HaveOccurred())
		Expect(limits).To(Equal(container{CPUGroup: "sys/fs/cgroup", CPUQuota: 4, MemoryLimited: true, Memory: 8000, MemoryUsed: 3500}))
	})

	DescribeTable("measures CPU in the group with the least quota", func(runner, pod string, want container) {
		limits, err := containerLimits(files(map[string]string{
			"sys/fs/cgroup/runner/cpu.max": runner, "sys/fs/cgroup/cpu.max": pod,
		}), 64000)
		Expect(err).NotTo(HaveOccurred())
		Expect(limits).To(Equal(want))
	},
		Entry("the parent's", "400000 100000\n", "200000 100000\n", container{CPUGroup: "sys/fs/cgroup", CPUQuota: 2}),
		Entry("the child's", "50000 100000\n", "200000 100000\n", container{CPUGroup: "sys/fs/cgroup/runner", CPUQuota: 0.5}),
		Entry("the parent's, by less than a CPU", "180000 100000\n", "120000 100000\n", container{CPUGroup: "sys/fs/cgroup", CPUQuota: 1.2}),
		Entry("the parent's when equal, as it counts siblings too", "200000 100000\n", "100000 50000\n", container{CPUGroup: "sys/fs/cgroup", CPUQuota: 2}),
	)

	DescribeTable("measures memory in the group with the least left", func(runnerMax, runnerUsed, podMax, podUsed string, want container) {
		limits, err := containerLimits(files(map[string]string{
			"sys/fs/cgroup/runner/memory.max": runnerMax, "sys/fs/cgroup/runner/memory.current": runnerUsed, "sys/fs/cgroup/runner/memory.stat": "inactive_file 0\n",
			"sys/fs/cgroup/memory.max": podMax, "sys/fs/cgroup/memory.current": podUsed, "sys/fs/cgroup/memory.stat": "inactive_file 0\n",
		}), 64000)
		Expect(err).NotTo(HaveOccurred())
		Expect(limits).To(Equal(want))
	},
		Entry("the parent's, whose equal limit siblings use too", "8000", "1000", "8000", "7500", container{MemoryLimited: true, Memory: 8000, MemoryUsed: 7500}),
		Entry("the parent's, though its limit is higher", "8000", "1000", "10000", "9500", container{MemoryLimited: true, Memory: 10000, MemoryUsed: 9500}),
		Entry("the child's", "2000", "1500", "8000", "3000", container{MemoryLimited: true, Memory: 2000, MemoryUsed: 1500}),
		Entry("the parent's when equal", "2000", "1000", "8000", "7000", container{MemoryLimited: true, Memory: 8000, MemoryUsed: 7000}),
	)

	It("keeps a memory limit of zero, which is not the same as none", func() {
		limits, err := containerLimits(files(map[string]string{
			"sys/fs/cgroup/runner/memory.high": "0\n", "sys/fs/cgroup/runner/memory.max": "max\n",
			"sys/fs/cgroup/memory.max": "8000\n", "sys/fs/cgroup/memory.current": "5000\n", "sys/fs/cgroup/memory.stat": "inactive_file 0\n",
		}), 64000)
		Expect(err).NotTo(HaveOccurred())
		Expect(limits).To(Equal(container{MemoryLimited: true}))
	})

	DescribeTable("finds the lowest memory limit, whichever group has the least left", func(runner, pod string, want uint64) {
		limit, err := lowestMemoryLimit(files(map[string]string{
			"sys/fs/cgroup/runner/memory.max": runner, "sys/fs/cgroup/runner/memory.current": "10\n", "sys/fs/cgroup/runner/memory.stat": "inactive_file 0\n",
			"sys/fs/cgroup/memory.max": pod, "sys/fs/cgroup/memory.current": "9900\n", "sys/fs/cgroup/memory.stat": "inactive_file 0\n",
		}))
		Expect(err).NotTo(HaveOccurred())
		Expect(limit).To(Equal(want))
	},
		Entry("the child's", "8000\n", "10000\n", uint64(8000)),
		Entry("the parent's", "max\n", "10000\n", uint64(10000)),
		Entry("none", "max\n", "max\n", uint64(0)),
	)

	It("leaves an unlimited machine to its host counters, also with a limit above its memory", func() {
		limits, err := containerLimits(files(map[string]string{
			"sys/fs/cgroup/runner/cpu.max": "max 100000\n", "sys/fs/cgroup/runner/memory.max": "90000\n",
			"sys/fs/cgroup/runner/memory.current": "10\n", "sys/fs/cgroup/runner/memory.stat": "inactive_file 0\n",
		}), 64000)
		Expect(err).NotTo(HaveOccurred())
		Expect(limits).To(Equal(container{}))
	})

	DescribeTable("reads a group's CPU time in seconds", func(usec string, want float64) {
		used, err := cgroupCPUSeconds(files(map[string]string{"sys/fs/cgroup/cpu.stat": "usage_usec " + usec + "\n"}), "sys/fs/cgroup")
		Expect(err).NotTo(HaveOccurred())
		Expect(used).To(Equal(want))
	},
		Entry("in fractions", "1500000", 1.5),
		Entry("above what a signed counter holds", "18446744073709551615", 18446744073709.551615),
	)

	It("refuses a malformed limit", func() {
		_, err := containerLimits(files(map[string]string{"sys/fs/cgroup/runner/memory.max": "lots\n"}), 64000)
		Expect(err).To(MatchError(ContainSubstring("sys/fs/cgroup/runner/memory.max")))
	})
})
