package slots

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"
)

func hostContainerLimits(hostMemory uint64) (container, error) {
	return containerLimits(os.DirFS("/"), hostMemory)
}

// containerLimits is the innermost CPU quota and the lowest memory limit among the cgroups gavel runs in.
func containerLimits(root fs.FS, hostMemory uint64) (container, error) {
	groups, err := runnerCgroups(root)
	if err != nil {
		return container{}, err
	}
	var limits container
	for _, group := range groups {
		if limits.CPUGroup == "" {
			quota, err := fs.ReadFile(root, path.Join(group, "cpu.max"))
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return container{}, err
			}
			if err == nil && !strings.HasPrefix(string(quota), "max") {
				limits.CPUGroup = group
			}
		}
		memory, err := readCgroupMemory(root, group)
		if err != nil {
			return container{}, err
		}
		if memory.limited && memory.limit < hostMemory && (limits.Memory == 0 || memory.limit < limits.Memory) {
			limits.Memory, limits.MemoryUsed = memory.limit, min(memory.used, memory.limit)
		}
	}
	return limits, nil
}

func cgroupCPUTime(group string) (time.Duration, error) {
	stat, err := readCounters(os.DirFS("/"), path.Join(group, "cpu.stat"), "usage_usec")
	return time.Duration(stat["usage_usec"]) * time.Microsecond, err
}
