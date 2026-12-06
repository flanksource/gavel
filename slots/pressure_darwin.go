package slots

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/load"
	"golang.org/x/sys/unix"
)

func EffectiveCPUs() (int, error) { return runtime.NumCPU(), nil }

func sampleHost(ctx context.Context) (pressureSample, error) {
	boot, err := unix.Sysctl("kern.bootsessionuuid")
	if err != nil {
		return pressureSample{}, fmt.Errorf("kern.bootsessionuuid: %w", err)
	}
	level, err := unix.SysctlUint32("kern.memorystatus_vm_pressure_level")
	if err != nil {
		return pressureSample{}, fmt.Errorf("kern.memorystatus_vm_pressure_level: %w", err)
	}
	if level != 1 && level != 2 && level != 4 {
		return pressureSample{}, fmt.Errorf("unexpected memory pressure level %d", level)
	}
	data, err := exec.CommandContext(ctx, "/usr/bin/vm_stat").Output()
	if err != nil {
		return pressureSample{}, fmt.Errorf("vm_stat: %w", err)
	}
	in, out, err := parseDarwinSwap(string(data))
	if err != nil {
		return pressureSample{}, err
	}
	times, err := cpu.TimesWithContext(ctx, false)
	if err != nil {
		return pressureSample{}, fmt.Errorf("host CPU times: %w", err)
	}
	if len(times) != 1 {
		return pressureSample{}, fmt.Errorf("expected one aggregate CPU time, got %d", len(times))
	}
	average, err := load.AvgWithContext(ctx)
	if err != nil {
		return pressureSample{}, fmt.Errorf("host CPU load: %w", err)
	}
	total := times[0].User + times[0].System + times[0].Nice + times[0].Idle
	return pressureSample{
		Boot: boot, PageSize: uint64(os.Getpagesize()), SwapIn: in, SwapOut: out, MemoryWarning: level != 1,
		CPULoad: average.Load1 / float64(runtime.NumCPU()), CPUTotal: total, CPUUsed: total - times[0].Idle,
	}, nil
}

func parseDarwinSwap(data string) (uint64, uint64, error) {
	counters := make(map[string]uint64, 2)
	for line := range strings.SplitSeq(data, "\n") {
		name, value, ok := strings.Cut(line, ":")
		if !ok || name != "Swapins" && name != "Swapouts" {
			continue
		}
		n, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(value), "."), 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("vm_stat %s: %w", name, err)
		}
		counters[name] = n
	}
	if len(counters) != 2 {
		return 0, 0, fmt.Errorf("vm_stat: expected Swapins and Swapouts")
	}
	return counters["Swapins"], counters["Swapouts"], nil
}
