//go:build linux

package slots

import (
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Adaptive slots Linux probes", func() {
	It("reads host stalls and swap counters and includes limits of the runner's ancestors", func() {
		const cpuPSI = "some avg10=0.00 avg60=0.00 avg300=0.00 total=140000\n"
		const memoryPSI = "some avg10=0.00 avg60=0.00 avg300=0.00 total=92000\nfull avg10=0.00 avg60=0.00 avg300=0.00 total=50000\n"
		root := fstest.MapFS{
			"proc/vmstat":                       {Data: []byte("pswpin 300\npswpout 400\n")},
			"proc/meminfo":                      {Data: []byte("MemTotal: 1000000 kB\nMemAvailable: 350000 kB\n")},
			"proc/sys/kernel/random/boot_id":    {Data: []byte("test-boot\n")},
			"proc/pressure/cpu":                 {Data: []byte(cpuPSI)},
			"proc/pressure/memory":              {Data: []byte(memoryPSI)},
			"proc/self/cgroup":                  {Data: []byte("0::/runner/job\n")},
			"proc/self/mountinfo":               {Data: []byte("30 29 0:25 /runner /sys/fs/cgroup rw - cgroup2 cgroup rw\n")},
			"sys/fs/cgroup/cpu.pressure":        {Data: []byte(cpuPSI)},
			"sys/fs/cgroup/memory.pressure":     {Data: []byte(memoryPSI)},
			"sys/fs/cgroup/memory.max":          {Data: []byte("1000\n")},
			"sys/fs/cgroup/memory.current":      {Data: []byte("980\n")},
			"sys/fs/cgroup/memory.stat":         {Data: []byte("inactive_file 30\n")},
			"sys/fs/cgroup/job/cpu.pressure":    {Data: []byte(cpuPSI)},
			"sys/fs/cgroup/job/cpu.stat":        {Data: []byte("usage_usec 999\nnr_periods 80\nnr_throttled 12\n")},
			"sys/fs/cgroup/job/memory.pressure": {Data: []byte(memoryPSI)},
		}
		sample, err := readLinuxPressure(root, 4096)
		Expect(err).NotTo(HaveOccurred())
		Expect([]uint64{sample.SwapIn, sample.SwapOut, sample.PageSize}).To(Equal([]uint64{300, 400, 4096}))
		Expect(sample.Stalls["sys/fs/cgroup/job"]).To(Equal(stallCounters{CPU: 140000, Memory: 92000, MemoryFull: 50000, Periods: 80, Throttled: 12}))
		Expect(*sample.Headroom).To(Equal(.05))
	})
})
