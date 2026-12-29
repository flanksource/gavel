//go:build !linux

package slots

import (
	"fmt"
	"io/fs"
	"runtime"
)

func hostContainerLimits(uint64) (container, error) { return container{}, nil }

// ContainerMemory is 0, as only Linux limits a container's memory through cgroups.
func ContainerMemory() (uint64, error) { return 0, nil }

func cgroupCPUSeconds(_ fs.FS, group string) (float64, error) {
	return 0, fmt.Errorf("cgroup %s: unsupported on %s", group, runtime.GOOS)
}
