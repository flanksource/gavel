package slots

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/load"
)

const (
	sampleInterval = 2 * time.Second
	sampleExpiry   = 3 * sampleInterval
	healthySamples = 10
)

// HostSwapping is the interruption reason attached to a test stopped to give
// the execution host memory back.
const HostSwapping = "host-swapping"

type stallCounters struct {
	CPU, Memory, MemoryFull uint64
	Throttled, Periods      uint64
}

type pressureSample struct {
	At            time.Time
	Boot          string
	SwapIn        uint64
	SwapOut       uint64
	PageSize      uint64
	Stalls        map[string]stallCounters
	Headroom      *float64
	MemoryWarning bool
	CPUUsed       float64
	CPUTotal      float64
	CPULoad       float64
}

type pressure struct {
	cpu, memory, healthy bool
	swapIn, swapOut      float64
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
	sample.CPUUsed = times.User + times.Nice + times.System + times.Irq + times.Softirq
	sample.CPUTotal = sample.CPUUsed + times.Idle + times.Iowait + times.Steal
	sample.CPULoad = average.Load1 / float64(runtime.NumCPU())
	return sample, nil
}

func (now pressureSample) since(last pressureSample) (pressure, bool) {
	elapsed := now.At.Sub(last.At)
	if last.Boot != now.Boot || elapsed <= 0 || elapsed > sampleExpiry ||
		now.SwapIn < last.SwapIn || now.SwapOut < last.SwapOut || len(now.Stalls) != len(last.Stalls) {
		return pressure{}, false
	}
	seconds := elapsed.Seconds()
	p := pressure{
		swapIn:  float64(now.SwapIn-last.SwapIn) * float64(now.PageSize) / seconds,
		swapOut: float64(now.SwapOut-last.SwapOut) * float64(now.PageSize) / seconds,
		healthy: true,
	}
	for scope, current := range now.Stalls {
		previous, ok := last.Stalls[scope]
		if !ok || current.CPU < previous.CPU || current.Memory < previous.Memory ||
			current.MemoryFull < previous.MemoryFull || current.Throttled < previous.Throttled || current.Periods < previous.Periods {
			return pressure{}, false
		}
		cpu := float64(current.CPU-previous.CPU) / (seconds * 1e6)
		mem := float64(current.Memory-previous.Memory) / (seconds * 1e6)
		full := float64(current.MemoryFull-previous.MemoryFull) / (seconds * 1e6)
		if current.Periods > previous.Periods {
			cpu = max(cpu, float64(current.Throttled-previous.Throttled)/float64(current.Periods-previous.Periods))
		}
		p.cpu = p.cpu || cpu >= .20
		p.memory = p.memory || mem >= .05 || full >= .01
		p.healthy = p.healthy && cpu < .10 && mem < .02 && full < .005
	}
	if now.CPUTotal < last.CPUTotal || now.CPUUsed < last.CPUUsed {
		return pressure{}, false
	}
	if total := now.CPUTotal - last.CPUTotal; total > 0 {
		busy := (now.CPUUsed - last.CPUUsed) / total
		p.cpu = p.cpu || busy >= .90 && now.CPULoad >= 1
		p.healthy = p.healthy && (busy < .80 || now.CPULoad < .90)
	}
	if now.Headroom != nil {
		p.memory = p.memory || *now.Headroom < .10
		p.healthy = p.healthy && *now.Headroom > .15
	}
	p.memory = p.memory || now.MemoryWarning
	p.healthy = p.healthy && !now.MemoryWarning
	return p, true
}

type adaptiveState struct {
	Ceiling       int
	Capacity      int
	Sample        pressureSample
	Checked       time.Time
	Ready         bool
	ProbeError    string
	Pressure      string
	SwapIn        float64
	SwapOut       float64
	SwapIntervals int
	Swapping      bool
	Pressured     int
	Healthy       int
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
	s.SwapIn, s.SwapOut = p.swapIn, p.swapOut
	if p.swapOut > 0 && p.memory {
		s.SwapIntervals = min(2, s.SwapIntervals+1)
		s.Swapping = s.Swapping || s.SwapIntervals == 2
		s.Healthy, s.Pressured = 0, 0
		s.Pressure = HostSwapping
		return
	}
	if s.Swapping {
		s.Capacity, s.Changed = 1, now
		s.Healthy = 0
	}
	if s.Swapping || s.SwapIntervals > 0 {
		s.Pressure = "recovering"
	}
	s.Swapping, s.SwapIntervals = false, 0
	s.adjust(p, now)
}

func (s *adaptiveState) adjust(p pressure, now time.Time) {
	switch {
	case p.cpu || p.memory:
		s.Pressure = "cpu-pressure"
		if !p.cpu {
			s.Pressure = "memory-pressure"
		}
		s.Healthy = 0
		s.Pressured++
		intervals := 3
		if !p.cpu {
			intervals = 6
		}
		if s.Pressured >= intervals && now.Sub(s.Changed) >= time.Duration(intervals)*sampleInterval {
			s.Capacity, s.Changed = max(1, s.Capacity-max(1, s.Capacity/4)), now
		}
	case p.healthy:
		s.Pressured = 0
		s.Healthy = min(healthySamples, s.Healthy+1)
		s.Pressure = ""
		if s.Capacity < s.Ceiling {
			s.Pressure = "recovering"
			if s.Healthy >= healthySamples && now.Sub(s.Changed) >= 5*sampleInterval {
				s.Capacity++
				s.Changed = now
			}
		}
	default:
		s.Pressured, s.Healthy = 0, 0
	}
}
