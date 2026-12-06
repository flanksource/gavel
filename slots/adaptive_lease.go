package slots

import (
	"context"
	"errors"
	"time"
)

var ErrHostSwapping = errors.New("test stopped because the execution host is actively swapping memory")

// CanStart checks a reservation against the newest pressure state before its
// command starts. A caller whose reservation was blocked releases and queues
// again, so it never waits for pressure while holding capacity.
func (l *Lease) CanStart() (bool, error) {
	if l == nil || l.controller == nil {
		return true, nil
	}
	c := l.controller
	state, err := readPressureState(c.global.dir)
	if err != nil {
		return false, err
	}
	return state.fresh(c.now()) && state.admission() > 0, nil
}

// WatchTest registers the test after launch and waits for a revocation of
// this exact lease. The supervisor owns signals and keeps the lease alive
// until the command has been reaped.
func (l *Lease) WatchTest(ctx context.Context, running func() bool) error {
	if l == nil || l.controller == nil {
		return nil
	}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	registered := false
	for {
		if running() {
			if !registered {
				if err := l.registerTest(ctx); err != nil {
					return err
				}
				registered = true
			}
			if err := l.checkPressure(ctx); err != nil {
				return err
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (l *Lease) registerTest(ctx context.Context) error {
	c := l.controller
	return c.locked(ctx, func(state adaptiveState) error {
		if state.Running == nil {
			state.Running = make(map[string]time.Time)
		}
		state.Running[l.id] = c.now()
		return c.save(state)
	})
}

func (l *Lease) checkPressure(ctx context.Context) error {
	c := l.controller
	if err := c.refresh(ctx); err != nil {
		return err
	}
	state, err := readPressureState(c.global.dir)
	if err != nil {
		return err
	}
	if state.Stopping == l.id && !state.Revoked && state.fresh(c.now()) && state.SwapIntervals >= 2 {
		var claimed bool
		err := c.locked(ctx, func(state adaptiveState) error {
			if state.Stopping != l.id || state.Revoked || !state.fresh(c.now()) || state.SwapIntervals < 2 {
				return nil
			}
			state.Revoked, claimed = true, true
			return c.save(state)
		})
		if err != nil {
			return err
		}
		if claimed {
			updateLeaseReason(HostSwapping, l.tracked...)
			return ErrHostSwapping
		}
	}
	return nil
}
