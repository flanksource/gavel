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
		Expect(limits).To(Equal(container{CPUGroup: "sys/fs/cgroup", Memory: 8000, MemoryUsed: 3500}))
	})

	It("leaves an unlimited machine to its host counters, also with a limit above its memory", func() {
		limits, err := containerLimits(files(map[string]string{
			"sys/fs/cgroup/runner/cpu.max": "max 100000\n", "sys/fs/cgroup/runner/memory.max": "90000\n",
			"sys/fs/cgroup/runner/memory.current": "10\n", "sys/fs/cgroup/runner/memory.stat": "inactive_file 0\n",
		}), 64000)
		Expect(err).NotTo(HaveOccurred())
		Expect(limits).To(Equal(container{}))
	})

	It("refuses a malformed limit", func() {
		_, err := containerLimits(files(map[string]string{"sys/fs/cgroup/runner/memory.max": "lots\n"}), 64000)
		Expect(err).To(MatchError(ContainSubstring("sys/fs/cgroup/runner/memory.max")))
	})
})
