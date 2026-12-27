package slots

import (
	"context"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

// Usage is how busy this machine is, or the container gavel runs in where that has a limit.
type Usage struct {
	CPUs int
	// CPUPercent is the share of CPUs in use, 100 when all of them are.
	CPUPercent float64
	Memory     uint64
	MemoryUsed uint64
}

// container is the limited part of a machine gavel may use; zero fields have no limit below the machine's.
type container struct {
	// CPUGroup is the cgroup whose quota applies.
	CPUGroup           string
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
	if limits.Memory != 0 {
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
		used, err := cgroupCPUTime(c.CPUGroup)
		return cpuTime{used: used.Seconds(), total: time.Since(processStart).Seconds() * float64(cpus)}, err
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

// processStart is a fixed point to measure elapsed time from.
var processStart = time.Now()
