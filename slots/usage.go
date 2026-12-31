package slots

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

// Usage is how busy this machine is, or the container gavel runs in where that has a limit.
type Usage struct {
	CPUs int
	// CPUPercent is the share of the CPU gavel may use that is in use, 100 when all of it is. CPUs rounds that
	// up to whole CPUs, so a full quota of half a CPU is 100% of 1.
	CPUPercent float64
	Memory     uint64
	MemoryUsed uint64
}

// container is the limited part of a machine gavel may use.
type container struct {
	// CPUGroup is the cgroup whose quota applies, empty without one, and CPUQuota that many CPUs, in fractions.
	CPUGroup string
	CPUQuota float64
	// MemoryLimited is set when Memory, which may be zero, is a limit below the machine's.
	MemoryLimited      bool
	Memory, MemoryUsed uint64
}

// SampleInterval is long enough for a CPU sample: macOS updates its counters about once a second.
const SampleInterval = 1500 * time.Millisecond

// SampleUsage measures CPU use over interval, and memory as it is now.
func SampleUsage(ctx context.Context, interval time.Duration) (Usage, error) {
	if err := ctx.Err(); err != nil {
		return Usage{}, err
	}
	cpus, err := EffectiveCPUs()
	if err != nil {
		return Usage{}, err
	}
	memory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return Usage{}, fmt.Errorf("host memory: %w", err)
	}
	usage := Usage{CPUs: cpus, Memory: memory.Total, MemoryUsed: memory.Total - min(memory.Total, memory.Available)}
	limits, err := hostContainerLimits(memory.Total)
	if err != nil {
		return Usage{}, err
	}
	if limits.MemoryLimited {
		usage.Memory, usage.MemoryUsed = limits.Memory, limits.MemoryUsed
	}
	before, err := limits.cpuTime(ctx, cpus)
	if err != nil {
		return Usage{}, err
	}
	select {
	case <-ctx.Done():
		return Usage{}, ctx.Err()
	case <-time.After(interval):
	}
	after, err := limits.cpuTime(ctx, cpus)
	if err != nil {
		return Usage{}, err
	}
	total := after.total - before.total
	if total <= 0 {
		return Usage{}, fmt.Errorf("CPU counters did not change in %s", interval)
	}
	usage.CPUPercent = 100 * (after.used - before.used) / total
	return usage, nil
}

// cpuTime is the CPU seconds used so far, of the total the CPUs had.
type cpuTime struct{ used, total float64 }

func (c container) cpuTime(ctx context.Context, cpus int) (cpuTime, error) {
	if c.CPUGroup != "" {
		used, err := cgroupCPUSeconds(os.DirFS("/"), c.CPUGroup)
		return cpuTime{used: used, total: time.Since(processStart).Seconds() * c.cpuCapacity(cpus)}, err
	}
	times, err := cpu.TimesWithContext(ctx, false)
	if err != nil {
		return cpuTime{}, fmt.Errorf("host CPU times: %w", err)
	}
	if len(times) != 1 {
		return cpuTime{}, fmt.Errorf("expected one aggregate CPU time, got %d", len(times))
	}
	t := times[0]
	busy := t.User + t.System + t.Nice + t.Irq + t.Softirq + t.Steal
	return cpuTime{used: busy, total: busy + t.Idle + t.Iowait}, nil
}

// cpuCapacity is how many CPUs CPUGroup can use at once: its quota, not rounded up as cpus is, unless the
// machine has fewer.
func (c container) cpuCapacity(cpus int) float64 {
	return min(c.CPUQuota, float64(cpus))
}

// processStart is a fixed point to measure elapsed time from.
var processStart = time.Now()
