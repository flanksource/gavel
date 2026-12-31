package slots

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func EffectiveCPUs() (int, error) { return runtime.NumCPU(), nil }

// macOS reserves the memory-pressure sysctls for unsandboxed processes, so
// every client samples through one persistent daemon and starts it on first use.
func hostSampler(slotsDir string) func(context.Context) (pressureSample, error) {
	return daemonClient{cache: filepath.Dir(slotsDir), command: selfCommand}.sample
}

func (c daemonClient) sample(ctx context.Context) (pressureSample, error) {
	sample, err := c.ask(ctx)
	if errors.Is(err, errDaemonProtocol) {
		if _, err := StopDaemon(ctx, c.cache); err != nil {
			return pressureSample{}, fmt.Errorf("replace slots daemon: %w", err)
		}
		sample, err = c.ask(ctx)
	}
	return sample, err
}

func (c daemonClient) ask(ctx context.Context) (pressureSample, error) {
	conn, err := c.connect(ctx)
	if err != nil {
		return pressureSample{}, err
	}
	response, err := request(ctx, conn)
	if err = errors.Join(err, conn.Close()); err != nil {
		return pressureSample{}, err
	}
	return *response.Sample, nil
}

func probeHost(ctx context.Context) (pressureSample, error) {
	boot, err := unix.Sysctl("kern.bootsessionuuid")
	if err != nil {
		return pressureSample{}, fmt.Errorf("kern.bootsessionuuid: %w", err)
	}
	level, err := unix.SysctlUint32("kern.memorystatus_vm_pressure_level")
	if err != nil {
		return pressureSample{}, fmt.Errorf("kern.memorystatus_vm_pressure_level: %w", err)
	}
	levels := map[uint32]string{1: memoryNormal, 2: memoryWarning, 4: memoryCritical}
	if levels[level] == "" {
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
	return pressureSample{
		Boot: boot, PageSize: uint64(os.Getpagesize()), SwapIn: in, SwapOut: out, MemoryLevel: levels[level],
	}.withCPU(ctx)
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
