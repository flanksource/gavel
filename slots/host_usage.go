package slots

import (
	"context"
	"errors"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

type MemoryUsage struct {
	Used, Total uint64
	Err         error
}

type HostUsage struct {
	User, Kernel, Idle float64
	CPUErr             error
	Memory, Swap       MemoryUsage
}

// ReadHostUsage measures utilization for display independently of adaptive admission.
func ReadHostUsage(ctx context.Context) HostUsage {
	var h HostUsage
	before, err := hostCPU(ctx)
	timer := time.NewTimer(100 * time.Millisecond)
	defer timer.Stop()
	if m, e := mem.VirtualMemoryWithContext(ctx); e != nil {
		h.Memory.Err = e
	} else if m.Total == 0 {
		h.Memory.Err = errors.New("no memory total")
	} else {
		h.Memory.Used, h.Memory.Total = m.Used, m.Total
	}
	if s, e := mem.SwapMemoryWithContext(ctx); e != nil {
		h.Swap.Err = e
	} else {
		h.Swap.Used, h.Swap.Total = s.Used, s.Total
	}
	if err != nil {
		h.CPUErr = err
		return h
	}
	select {
	case <-ctx.Done():
		h.CPUErr = ctx.Err()
	case <-timer.C:
		after, err := hostCPU(ctx)
		if err != nil {
			h.CPUErr = err
			return h
		}
		h.cpuShares(before, after)
	}
	return h
}

func hostCPU(ctx context.Context) (cpu.TimesStat, error) {
	// Darwin caches aggregate host_statistics readings across short samples.
	times, err := cpu.TimesWithContext(ctx, runtime.GOOS == "darwin")
	if err != nil {
		return cpu.TimesStat{}, err
	}
	if len(times) == 0 {
		return cpu.TimesStat{}, errors.New("no CPU readings")
	}
	return sumCPUTimes(times), nil
}

func sumCPUTimes(times []cpu.TimesStat) cpu.TimesStat {
	var total cpu.TimesStat
	for _, core := range times {
		total.User += core.User
		total.Nice += core.Nice
		total.System += core.System
		total.Irq += core.Irq
		total.Softirq += core.Softirq
		total.Idle += core.Idle
		total.Iowait += core.Iowait
		total.Steal += core.Steal
	}
	return total
}

func (h *HostUsage) cpuShares(before, after cpu.TimesStat) {
	user := after.User + after.Nice - (before.User + before.Nice)
	kernel := after.System + after.Irq + after.Softirq - (before.System + before.Irq + before.Softirq)
	idle := after.Idle + after.Iowait - (before.Idle + before.Iowait)
	steal := after.Steal - before.Steal
	total := user + kernel + idle + steal
	if total <= 0 || min(user, kernel, idle, steal) < 0 {
		h.CPUErr = errors.New("counters did not advance consistently")
		return
	}
	h.User, h.Kernel, h.Idle = 100*user/total, 100*kernel/total, 100*idle/total
}
