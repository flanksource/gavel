package slots

import (
	"io/fs"
	"os"
	"path"
	"time"
)

func hostContainerLimits(hostMemory uint64) (container, error) {
	return containerLimits(os.DirFS("/"), hostMemory)
}

// containerLimits is the lowest CPU quota and the lowest memory limit among the cgroups gavel runs in. Of equal
// CPU quotas it is the outermost, which counts the use of every group sharing it.
func containerLimits(root fs.FS, hostMemory uint64) (container, error) {
	groups, err := runnerCgroups(root)
	if err != nil {
		return container{}, err
	}
	var limits container
	for _, group := range groups {
		quota, limited, err := readCPUQuota(root, group)
		if err != nil {
			return container{}, err
		}
		if limited && (limits.CPUGroup == "" || quota <= limits.CPUQuota) {
			limits.CPUGroup, limits.CPUQuota = group, quota
		}
		memory, err := readCgroupMemory(root, group)
		if err != nil {
			return container{}, err
		}
		if memory.limited && memory.limit < hostMemory && (!limits.MemoryLimited || memory.limit < limits.Memory) {
			limits.MemoryLimited, limits.Memory, limits.MemoryUsed = true, memory.limit, min(memory.used, memory.limit)
		}
	}
	return limits, nil
}

func cgroupCPUTime(group string) (time.Duration, error) {
	stat, err := readCounters(os.DirFS("/"), path.Join(group, "cpu.stat"), "usage_usec")
	return time.Duration(stat["usage_usec"]) * time.Microsecond, err
}
