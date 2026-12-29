package slots

import (
	"io/fs"
	"os"
	"path"
)

func hostContainerLimits(hostMemory uint64) (container, error) {
	return containerLimits(os.DirFS("/"), hostMemory)
}

// containerLimits is the lowest CPU quota and the memory limit with the least left among the cgroups gavel runs in.
// Of equals it is the outermost, which counts the use of every group sharing it.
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
		used := min(memory.used, memory.limit)
		if memory.limited && memory.limit < hostMemory && (!limits.MemoryLimited || memory.limit-used <= limits.Memory-limits.MemoryUsed) {
			limits.MemoryLimited, limits.Memory, limits.MemoryUsed = true, memory.limit, used
		}
	}
	return limits, nil
}

// ContainerMemory is the memory limit of the container gavel runs in, in bytes, or 0 without one.
func ContainerMemory() (uint64, error) { return lowestMemoryLimit(os.DirFS("/")) }

func lowestMemoryLimit(root fs.FS) (uint64, error) {
	groups, err := runnerCgroups(root)
	if err != nil {
		return 0, err
	}
	var lowest uint64
	for _, group := range groups {
		memory, err := readCgroupMemory(root, group)
		if err != nil {
			return 0, err
		}
		if memory.limited && (lowest == 0 || memory.limit < lowest) {
			lowest = memory.limit
		}
	}
	return lowest, nil
}

// cgroupCPUSeconds is the CPU time group used so far, a float as its counter can exceed a time.Duration.
func cgroupCPUSeconds(root fs.FS, group string) (float64, error) {
	stat, err := readCounters(root, path.Join(group, "cpu.stat"), "usage_usec")
	return float64(stat["usage_usec"]) / 1e6, err
}
