package slots

import (
	"context"
	"errors"
	"os"
	"path/filepath"
)

// Availability is the room a Request has: Limit slots at most, Free of them
// takeable now.
type Availability struct {
	Limit int `json:"limit"`
	Free  int `json:"free"`
}

// OrCPUs caps limits that have no global pool, and are not a dedicated
// pool's, at the CPUs this machine or container may use.
func (l Limits) OrCPUs() (Limits, error) {
	if l.Pool != "" || l.Global > 0 {
		return l, nil
	}
	var err error
	l.Global, err = EffectiveCPUs()
	return l, err
}

// Available is how many slots request could take now: the least any of its
// pools has free, counting a missing global limit as the CPU count. It never
// waits for a slot or for pressure to be sampled twice. Like Acquire, a
// process running under a shared lease has that lease's slots.
func Available(ctx context.Context, request Request) (Availability, error) {
	return available(ctx, request, newController)
}

func available(ctx context.Context, request Request, control func(pool) *controller) (Availability, error) {
	if err := request.validate(); err != nil {
		return Availability{}, err
	}
	var err error
	if request.Limits, err = request.Limits.OrCPUs(); err != nil {
		return Availability{}, err
	}
	marker := request.marker()
	if marker == sharedMarker && inherits(marker) {
		count, err := Inherited()
		if err == nil && count == 0 {
			count, err = EffectiveCPUs()
		}
		return Availability{Limit: count, Free: count}, err
	}
	request, pools, err := request.resolve(ctx)
	if err != nil {
		return Availability{}, err
	}
	result := Availability{Limit: pools[0].limit, Free: pools[0].limit}
	for _, p := range pools {
		held, err := p.held(ctx)
		if err != nil {
			return Availability{}, err
		}
		free := p.limit
		for _, slot := range held {
			// Slots above the limit, held from before it shrank, are not p's to give.
			if slot.Index < p.limit {
				free--
			}
		}
		if request.Limits.Adaptive && p.name == globalPool {
			admitted, err := control(p).steer(request.Limits.CPUTarget).admitted(ctx)
			if err != nil {
				return Availability{}, err
			}
			free = min(free, admitted-len(held))
		}
		result.Limit, result.Free = min(result.Limit, p.limit), max(0, min(result.Free, free))
	}
	return result, nil
}

// held is p's held slots, none when nothing has used it yet. A project's
// guard keeps cleanup from removing the pool while it is read.
func (p pool) held(ctx context.Context) (held []Slot, err error) {
	if _, err := os.Stat(p.dir); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if filepath.Base(filepath.Dir(p.dir)) == "projects" {
		guard, err := protectProject(ctx, p)
		if err != nil {
			return nil, err
		}
		defer func() { err = errors.Join(err, guard.Close()) }()
	}
	status, err := inspectPool(p.name, p.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return status.Held, err
}

// admitted is how many slots in all adaptive admission allows now. It samples
// once when a sample is due. Admission needs a second one to compare it with,
// so until then the last known capacity stands for what that one will allow.
func (c *controller) admitted(ctx context.Context) (int, error) {
	if err := os.MkdirAll(c.global.dir, 0o700); err != nil {
		return 0, err
	}
	if err := c.refresh(ctx); err != nil {
		return 0, err
	}
	state, err := readPressureState(c.global.dir)
	if err == nil {
		err = state.unavailable()
	}
	switch {
	case err != nil:
		return 0, err
	case state.fresh(c.now()):
		return min(state.admission(), c.global.limit), nil
	case state.ProbeError != "":
		return 0, nil
	case state.Ceiling == 0:
		return c.global.limit, nil
	case state.Swapping:
		return 1, nil // where admission resumes once swapping has stopped
	}
	return min(state.Capacity, c.global.limit), nil
}
