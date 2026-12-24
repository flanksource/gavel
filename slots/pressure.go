package slots

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/load"
)

const (
	sampleInterval = 2 * time.Second
	sampleExpiry   = 3 * sampleInterval
	// growSamples consecutive readings below the CPU target precede each growth step.
	growSamples = 3
)

// DefaultCPUTarget is the busy share of host CPU time adaptive admission
// steers toward when slots.cpuTarget is unset.
const DefaultCPUTarget = .75

const (
	// targetBand is how far above the target busy CPU may run before capacity shrinks.
	targetBand = .10
	// kernelContention is the kernel share of CPU time that means the kernel
	// burns CPU on contention (paging, compression, locks) rather than work.
	kernelContention = .40
	// thrashSwapOut is the swap-out rate, in bytes per second, that counts as
	// active swapping rather than background paging.
	thrashSwapOut = 1 << 20
)

// macOS memory-pressure levels; Linux samples leave MemoryLevel empty and
// report Headroom and stall counters instead.
const (
	memoryNormal   = "normal"
	memoryWarning  = "warning"
	memoryCritical = "critical"
)

// HostSwapping is the interruption reason attached to a test stopped to give
// the execution host memory back.
const HostSwapping = "host-swapping"

type stallCounters struct {
	CPU, Memory, MemoryFull uint64
	Throttled, Periods      uint64
}

type pressureSample struct {
	At          time.Time
	Boot        string
	SwapIn      uint64
	SwapOut     uint64
	PageSize    uint64
	Stalls      map[string]stallCounters
	Headroom    *float64
	MemoryLevel string
	CPUUser     float64
	CPUKernel   float64
	CPUTotal    float64
	CPULoad     float64
}

type pressureVerdict string

const (
	verdictGrow      pressureVerdict = "grow"
	verdictHold      pressureVerdict = "hold"
	verdictShrink    pressureVerdict = "shrink"
	verdictThrashing pressureVerdict = "thrashing"
)

// pressure is one interval's reading: CPU shares are fractions of host CPU
// time, swap rates are bytes per second, and growth is the relative headroom
// below the CPU target.
type pressure struct {
	verdict            pressureVerdict
	reason             string
	user, kernel, busy float64
	swapIn, swapOut    float64
	growth             float64
	cpuStall, memStall bool
	stallCalm          bool
}

func timedProbe(ctx context.Context) (pressureSample, error) {
	ctx, cancel := context.WithTimeout(ctx, sampleInterval)
	defer cancel()
	return probeHost(ctx)
}

func (sample pressureSample) withCPU(ctx context.Context) (pressureSample, error) {
	times, err := hostCPU(ctx)
	if err != nil {
		return pressureSample{}, fmt.Errorf("host CPU times: %w", err)
	}
	average, err := load.AvgWithContext(ctx)
	if err != nil {
		return pressureSample{}, fmt.Errorf("host CPU load: %w", err)
	}
	sample.CPUUser = times.User + times.Nice
	sample.CPUKernel = times.System + times.Irq + times.Softirq
	sample.CPUTotal = sample.CPUUser + sample.CPUKernel + times.Idle + times.Iowait + times.Steal
	sample.CPULoad = average.Load1 / float64(runtime.NumCPU())
	return sample, nil
}

// since compares two samples and judges the interval against target, the
// busy share of CPU time to steer toward. It is false when the counters
// cannot be compared: a reboot, an expired or reordered sample, or a reset.
func (now pressureSample) since(last pressureSample, target float64) (pressure, bool) {
	elapsed := now.At.Sub(last.At)
	if last.Boot != now.Boot || elapsed <= 0 || elapsed > sampleExpiry ||
		now.SwapIn < last.SwapIn || now.SwapOut < last.SwapOut || len(now.Stalls) != len(last.Stalls) ||
		now.CPUUser < last.CPUUser || now.CPUKernel < last.CPUKernel || now.CPUTotal <= last.CPUTotal {
		return pressure{}, false
	}
	seconds := elapsed.Seconds()
	p := pressure{
		swapIn:  float64(now.SwapIn-last.SwapIn) * float64(now.PageSize) / seconds,
		swapOut: float64(now.SwapOut-last.SwapOut) * float64(now.PageSize) / seconds,
	}
	total := now.CPUTotal - last.CPUTotal
	p.user, p.kernel = (now.CPUUser-last.CPUUser)/total, (now.CPUKernel-last.CPUKernel)/total
	p.busy = p.user + p.kernel
	// A busy share above one means last predates the user/kernel split, as
	// when an older gavel wrote the shared state.
	if p.busy > 1 || !p.readStalls(now, last, seconds) {
		return pressure{}, false
	}
	p.judge(now, target)
	return p, true
}

// readStalls reads Linux PSI and cgroup throttling, which already measure
// contention directly.
func (p *pressure) readStalls(now, last pressureSample, seconds float64) bool {
	p.stallCalm = true
	for scope, current := range now.Stalls {
		previous, ok := last.Stalls[scope]
		if !ok || current.CPU < previous.CPU || current.Memory < previous.Memory ||
			current.MemoryFull < previous.MemoryFull || current.Throttled < previous.Throttled || current.Periods < previous.Periods {
			return false
		}
		cpu := float64(current.CPU-previous.CPU) / (seconds * 1e6)
		mem := float64(current.Memory-previous.Memory) / (seconds * 1e6)
		full := float64(current.MemoryFull-previous.MemoryFull) / (seconds * 1e6)
		if current.Periods > previous.Periods {
			cpu = max(cpu, float64(current.Throttled-previous.Throttled)/float64(current.Periods-previous.Periods))
		}
		p.cpuStall = p.cpuStall || cpu >= .20
		p.memStall = p.memStall || mem >= .05 || full >= .01
		p.stallCalm = p.stallCalm && cpu < .10 && mem < .02 && full < .005
	}
	return true
}

// judge combines the signals. Swap-in alone never counts: it is the host
// paging back memory it already reclaimed. A macOS memory warning counts only
// when swap-out or kernel-dominated CPU confirms the kernel is fighting for memory.
func (p *pressure) judge(now pressureSample, target float64) {
	swapping := p.swapOut >= thrashSwapOut
	kernelBound := p.kernel >= p.user && p.busy >= .25
	strained := p.memStall || now.MemoryLevel == memoryCritical ||
		now.MemoryLevel == memoryWarning && (swapping || kernelBound) ||
		now.Headroom != nil && *now.Headroom < .10
	memoryCalm := now.Headroom == nil || *now.Headroom > .15
	switch {
	case strained && swapping && p.kernel >= p.user:
		p.verdict, p.reason = verdictThrashing, HostSwapping
	case p.cpuStall || p.busy >= target+targetBand:
		p.verdict, p.reason = verdictShrink, "cpu-pressure"
	case p.kernel >= kernelContention:
		p.verdict, p.reason = verdictShrink, "kernel-pressure"
	case strained:
		p.verdict, p.reason = verdictShrink, "memory-pressure"
	case p.busy < target && !swapping && p.stallCalm && memoryCalm:
		p.verdict = verdictGrow
		p.growth = (target - p.busy) / max(p.busy, .10)
	default:
		p.verdict = verdictHold
	}
}

type adaptiveState struct {
	Ceiling       int
	Capacity      int
	Target        float64
	Sample        pressureSample
	Checked       time.Time
	Ready         bool
	ProbeError    string
	Pressure      string
	SwapIn        float64
	SwapOut       float64
	Busy          float64
	Kernel        float64
	SwapIntervals int
	Swapping      bool
	Pressured     int
	Growing       int
	Changed       time.Time
	Running       map[string]time.Time
	Stopping      string
	Revoked       bool
	StoppedAt     time.Time
}

func (s adaptiveState) admission() int {
	if s.Swapping || s.SwapIntervals > 0 {
		return 0
	}
	return s.Capacity
}

func (s adaptiveState) fresh(now time.Time) bool {
	return s.Ready && !now.Before(s.Sample.At) && now.Sub(s.Sample.At) <= sampleExpiry
}

func (s *adaptiveState) apply(p pressure, now time.Time) {
	s.SwapIn, s.SwapOut, s.Busy, s.Kernel = p.swapIn, p.swapOut, p.busy, p.kernel
	if p.verdict == verdictThrashing {
		s.SwapIntervals = min(2, s.SwapIntervals+1)
		s.Swapping = s.Swapping || s.SwapIntervals == 2
		s.Growing, s.Pressured = 0, 0
		s.Pressure = HostSwapping
		return
	}
	if s.Swapping {
		s.Capacity, s.Changed = 1, now
		s.Growing = 0
	}
	s.Swapping, s.SwapIntervals = false, 0
	s.adjust(p, now)
}

func (s *adaptiveState) adjust(p pressure, now time.Time) {
	switch p.verdict {
	case verdictShrink:
		s.Pressure = p.reason
		s.Growing = 0
		s.Pressured++
		intervals := 3
		if p.reason == "memory-pressure" {
			intervals = 6
		}
		if s.Pressured >= intervals && now.Sub(s.Changed) >= time.Duration(intervals)*sampleInterval {
			s.Capacity, s.Changed = max(1, s.Capacity-max(1, s.Capacity/4)), now
		}
	case verdictGrow:
		s.Pressured = 0
		s.Growing = min(growSamples, s.Growing+1)
		s.Pressure = ""
		if s.Capacity < s.Ceiling {
			s.Pressure = "recovering"
			if s.Growing >= growSamples && now.Sub(s.Changed) >= growSamples*sampleInterval {
				step := max(1, int(math.Floor(float64(s.Capacity)*p.growth)))
				s.Capacity, s.Changed = min(s.Ceiling, s.Capacity+step), now
			}
		}
	default:
		s.Pressured, s.Growing = 0, 0
		s.Pressure = ""
		if s.Capacity < s.Ceiling {
			s.Pressure = "on-target"
		}
	}
}
