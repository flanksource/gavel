//go:build !linux && !darwin

package slots

import (
	"context"
	"fmt"
	"runtime"
)

func EffectiveCPUs() (int, error) {
	return 0, fmt.Errorf("slots.adaptive is unsupported on %s", runtime.GOOS)
}

func hostSampler(string) func(context.Context) (pressureSample, error) { return timedProbe }

func probeHost(context.Context) (pressureSample, error) {
	_, err := EffectiveCPUs()
	return pressureSample{}, err
}
