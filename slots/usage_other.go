//go:build !linux

package slots

import (
	"fmt"
	"runtime"
	"time"
)

func hostContainerLimits(uint64) (container, error) { return container{}, nil }

func cgroupCPUTime(group string) (time.Duration, error) {
	return 0, fmt.Errorf("cgroup %s: unsupported on %s", group, runtime.GOOS)
}
