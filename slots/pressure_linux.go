package slots

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"runtime"
	"strconv"
	"strings"
)

func EffectiveCPUs() (int, error) {
	root := os.DirFS("/")
	groups, err := runnerCgroups(root)
	if err != nil {
		return 0, err
	}
	cores := runtime.NumCPU()
	for _, group := range groups {
		quota, limited, err := readCPUQuota(root, group)
		if err != nil {
			return 0, err
		}
		if limited {
			cores = int(math.Ceil(min(float64(cores), quota)))
		}
	}
	return cores, nil
}

// readCPUQuota is how many CPUs, in fractions, a cgroup may use; limited is false without a quota.
func readCPUQuota(root fs.FS, group string) (cpus float64, limited bool, err error) {
	name := path.Join(group, "cpu.max")
	data, err := fs.ReadFile(root, name)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	values := strings.Fields(string(data))
	if len(values) != 2 {
		return 0, false, fmt.Errorf("%s: expected CPU quota and period", name)
	}
	if values[0] == "max" {
		return 0, false, nil
	}
	quota, quotaErr := strconv.ParseUint(values[0], 10, 64)
	period, periodErr := strconv.ParseUint(values[1], 10, 64)
	if quotaErr != nil || periodErr != nil || quota == 0 || period == 0 {
		return 0, false, fmt.Errorf("%s: invalid CPU quota %q", name, strings.TrimSpace(string(data)))
	}
	return float64(quota) / float64(period), true, nil
}

func hostSampler(string) func(context.Context) (pressureSample, error) { return timedProbe }

func probeHost(ctx context.Context) (pressureSample, error) {
	if err := ctx.Err(); err != nil {
		return pressureSample{}, err
	}
	sample, err := readLinuxPressure(os.DirFS("/"), uint64(os.Getpagesize()))
	if err != nil {
		return pressureSample{}, err
	}
	return sample.withCPU(ctx)
}

func readLinuxPressure(root fs.FS, pageSize uint64) (pressureSample, error) {
	boot, err := fs.ReadFile(root, "proc/sys/kernel/random/boot_id")
	if err != nil {
		return pressureSample{}, err
	}
	sample := pressureSample{
		Boot: strings.TrimSpace(string(boot)), PageSize: pageSize,
		Stalls: make(map[string]stallCounters),
	}
	swap, err := readCounters(root, "proc/vmstat", "pswpin", "pswpout")
	if err != nil {
		return pressureSample{}, err
	}
	sample.SwapIn, sample.SwapOut = swap["pswpin"], swap["pswpout"]
	mem, err := readCounters(root, "proc/meminfo", "MemTotal", "MemAvailable")
	if err != nil {
		return pressureSample{}, err
	}
	if mem["MemTotal"] == 0 || sample.Boot == "" {
		return pressureSample{}, fmt.Errorf("invalid host memory total or boot identity")
	}
	headroom := float64(mem["MemAvailable"]) / float64(mem["MemTotal"])
	sample.Headroom = &headroom
	host, err := readStalls(root, "proc/pressure/cpu", "proc/pressure/memory")
	if err != nil {
		return pressureSample{}, err
	}
	sample.Stalls["host"] = host
	if err := sample.readCgroups(root); err != nil {
		return pressureSample{}, err
	}
	return sample, nil
}

func (sample *pressureSample) readCgroups(root fs.FS) error {
	groups, err := runnerCgroups(root)
	if err != nil {
		return err
	}
	for _, group := range groups {
		stalls, err := readStalls(root, path.Join(group, "cpu.pressure"), path.Join(group, "memory.pressure"))
		if err != nil {
			return err
		}
		cpuStat := path.Join(group, "cpu.stat")
		data, err := fs.ReadFile(root, cpuStat)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if strings.Contains(string(data), "\nnr_periods ") || strings.HasPrefix(string(data), "nr_periods ") {
			stat, err := parseCounters(string(data), cpuStat, "nr_periods", "nr_throttled")
			if err != nil {
				return err
			}
			stalls.Periods, stalls.Throttled = stat["nr_periods"], stat["nr_throttled"]
		}
		sample.Stalls[group] = stalls
		headroom, err := cgroupHeadroom(root, group)
		if err != nil {
			return err
		}
		*sample.Headroom = min(*sample.Headroom, headroom)
	}
	return nil
}

func cgroupHeadroom(root fs.FS, group string) (float64, error) {
	memory, err := readCgroupMemory(root, group)
	switch {
	case err != nil:
		return 0, err
	case !memory.limited:
		return 1, nil
	case memory.limit == 0:
		return 0, nil
	}
	return float64(memory.limit-min(memory.limit, memory.used)) / float64(memory.limit), nil
}

// cgroupMemory is a cgroup's lowest memory limit and what it uses, leaving out reclaimable file cache.
type cgroupMemory struct {
	limited     bool
	limit, used uint64
}

func readCgroupMemory(root fs.FS, group string) (cgroupMemory, error) {
	var memory cgroupMemory
	for _, key := range []string{"memory.high", "memory.max"} {
		name := path.Join(group, key)
		data, err := fs.ReadFile(root, name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return memory, err
		}
		if raw := strings.TrimSpace(string(data)); raw != "max" {
			limit, err := strconv.ParseUint(raw, 10, 64)
			if err != nil {
				return memory, fmt.Errorf("%s: %w", name, err)
			}
			if !memory.limited || limit < memory.limit {
				memory.limited, memory.limit = true, limit
			}
		}
	}
	if memory.limit == 0 {
		return memory, nil
	}
	data, err := fs.ReadFile(root, path.Join(group, "memory.current"))
	if err != nil {
		return memory, err
	}
	current, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return memory, fmt.Errorf("%s/memory.current: %w", group, err)
	}
	reclaimable, err := readCounters(root, path.Join(group, "memory.stat"), "inactive_file")
	if err != nil {
		return memory, err
	}
	memory.used = current - min(current, reclaimable["inactive_file"])
	return memory, nil
}

func readCounters(root fs.FS, file string, keys ...string) (map[string]uint64, error) {
	data, err := fs.ReadFile(root, file)
	if err != nil {
		return nil, err
	}
	return parseCounters(string(data), file, keys...)
}

func parseCounters(data, source string, keys ...string) (map[string]uint64, error) {
	values := make(map[string]uint64, len(keys))
	for _, key := range keys {
		for line := range strings.SplitSeq(data, "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 || strings.TrimSuffix(fields[0], ":") != key {
				continue
			}
			n, err := strconv.ParseUint(fields[1], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", source, key, err)
			}
			values[key] = n
			break
		}
		if _, ok := values[key]; !ok {
			return nil, fmt.Errorf("%s: missing %s", source, key)
		}
	}
	return values, nil
}

func readStalls(root fs.FS, cpuFile, memFile string) (stallCounters, error) {
	cpu, err := readPSI(root, cpuFile, "some")
	if err != nil {
		return stallCounters{}, err
	}
	memory, err := readPSI(root, memFile, "some", "full")
	if err != nil {
		return stallCounters{}, err
	}
	return stallCounters{CPU: cpu["some"], Memory: memory["some"], MemoryFull: memory["full"]}, nil
}

func readPSI(root fs.FS, file string, keys ...string) (map[string]uint64, error) {
	data, err := fs.ReadFile(root, file)
	if err != nil {
		return nil, err
	}
	var normalized strings.Builder
	for line := range strings.SplitSeq(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		for _, field := range fields[1:] {
			if counter, ok := strings.CutPrefix(field, "total="); ok {
				fmt.Fprintln(&normalized, fields[0], counter)
			}
		}
	}
	return parseCounters(normalized.String(), file, keys...)
}
