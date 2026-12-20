package slots

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/gofrs/flock"
)

const stateFile = "pressure.json"

type controller struct {
	quiet  bool
	global pool
	sample func(context.Context) (pressureSample, error)
	now    func() time.Time
}

func newController(global pool) *controller {
	return &controller{global: global, sample: sampleHost, now: time.Now}
}

func readPressureState(dir string) (adaptiveState, error) {
	var state adaptiveState
	data, err := os.ReadFile(filepath.Join(dir, stateFile))
	if errors.Is(err, os.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return state, fmt.Errorf("decode slot pressure state: %w", err)
	}
	return state, nil
}

func (c *controller) locked(ctx context.Context, fn func(adaptiveState) error) (err error) {
	lock := flock.New(filepath.Join(c.global.dir, "controller.lock"))
	defer func() { err = errors.Join(err, lock.Close()) }()
	acquired, err := lock.TryLockContext(ctx, 10*time.Millisecond)
	if err != nil {
		return fmt.Errorf("lock adaptive slots controller: %w", err)
	}
	if !acquired {
		return ctx.Err()
	}
	state, err := readPressureState(c.global.dir)
	if err != nil {
		return err
	}
	return fn(state)
}

func (c *controller) save(state adaptiveState) (err error) {
	f, err := os.CreateTemp(c.global.dir, ".pressure-*")
	if err != nil {
		return err
	}
	defer func() {
		if removeErr := os.Remove(f.Name()); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, removeErr)
		}
	}()
	if err := errors.Join(json.NewEncoder(f).Encode(state), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(c.global.dir, stateFile))
}

func (c *controller) refresh(ctx context.Context) (err error) {
	state, err := readPressureState(c.global.dir)
	if err != nil || !sampleDue(state, c.now()) {
		return err
	}
	lock := flock.New(filepath.Join(c.global.dir, "sampler.lock"))
	defer func() { err = errors.Join(err, lock.Close()) }()
	acquired, err := lock.TryLock()
	if err != nil || !acquired {
		return err
	}
	state, err = readPressureState(c.global.dir)
	if err != nil || !sampleDue(state, c.now()) {
		return err
	}
	probeCtx, cancel := context.WithTimeout(ctx, sampleInterval)
	sample, probeErr := c.sample(probeCtx)
	cancel()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	sample.At = c.now()
	return c.locked(ctx, func(state adaptiveState) error {
		return c.update(state, sample, probeErr)
	})
}

func sampleDue(state adaptiveState, now time.Time) bool {
	return now.Before(state.Checked) || now.Sub(state.Checked) >= sampleInterval
}

func (c *controller) update(state adaptiveState, sample pressureSample, probeErr error) error {
	before := state
	state.Checked = sample.At
	if state.Ceiling != c.global.limit {
		state.Capacity = c.global.limit
		if state.Ceiling > 0 {
			state.Capacity = min(before.Capacity, c.global.limit)
		}
		state.Ceiling = c.global.limit
	}
	if probeErr != nil {
		state.ProbeError = probeErr.Error()
		if !c.quiet && before.ProbeError != state.ProbeError {
			logger.Warnf("Adaptive slots could not sample host pressure: %v", probeErr)
		}
		return c.save(state)
	}
	state.ProbeError = ""
	if reading, ok := sample.since(state.Sample); ok {
		state.Ready = true
		state.apply(reading, sample.At)
	} else {
		state.Ready = false
		state.SwapIntervals, state.Pressured, state.Healthy = 0, 0, 0
		if state.Sample.Boot != sample.Boot {
			state.Running, state.Stopping, state.Swapping, state.Revoked = nil, "", false, false
		}
	}
	state.Sample = sample
	if err := c.selectVictim(&state, sample.At); err != nil {
		return err
	}
	if !c.quiet && (state.Pressure != before.Pressure || state.admission() != before.admission() || state.Stopping != "" && state.Stopping != before.Stopping) {
		logger.Infof("Adaptive slots: admission %d/%d, pressure %s, swap in %.0f B/s, swap out %.0f B/s",
			state.admission(), state.Ceiling, state.Pressure, state.SwapIn, state.SwapOut)
	}
	return c.save(state)
}

func (c *controller) selectVictim(state *adaptiveState, now time.Time) error {
	if len(state.Running) == 0 && state.Stopping == "" {
		return nil
	}
	pool, err := inspectPool(c.global.name, c.global.dir)
	if err != nil {
		return err
	}
	weights := make(map[string]int, len(state.Running))
	for _, held := range pool.Held {
		weights[held.Owner.LeaseID]++
	}
	for id := range state.Running {
		if weights[id] == 0 {
			delete(state.Running, id)
		}
	}
	if state.Stopping != "" && weights[state.Stopping] == 0 {
		state.Stopping, state.Revoked, state.StoppedAt = "", false, now
	}
	if !state.Revoked && state.SwapIntervals < 2 {
		state.Stopping = ""
	}
	if !state.fresh(now) || state.SwapIntervals < 2 || state.Stopping != "" || now.Sub(state.StoppedAt) < sampleInterval {
		return nil
	}
	var newest time.Time
	for id, started := range state.Running {
		if weights[id] > weights[state.Stopping] ||
			weights[id] == weights[state.Stopping] && (started.After(newest) || started.Equal(newest) && id < state.Stopping) {
			state.Stopping, newest = id, started
		}
	}
	return nil
}

func (c *controller) try(ctx context.Context, pools []pool, owner Owner, count int) (lease *Lease, waiting *pool, holders []string, err error) {
	if err := c.refresh(ctx); err != nil {
		return nil, nil, nil, err
	}
	err = c.locked(ctx, func(state adaptiveState) error {
		if state.Sample.At.IsZero() && state.ProbeError != "" {
			return fmt.Errorf("slots.adaptive: %s", state.ProbeError)
		}
		if !state.fresh(c.now()) || state.admission() == 0 {
			blocked := c.global
			blocked.waitReason = state.reason(c.now())
			waiting, holders = &blocked, []string{blocked.waitReason}
			return nil
		}
		occupied, err := inspectPool(c.global.name, c.global.dir)
		if err != nil {
			return err
		}
		available := min(state.admission(), c.global.limit) - len(occupied.Held)
		if available <= 0 {
			waiting = &c.global
			for _, slot := range occupied.Held {
				holders = append(holders, slot.Owner.Command)
			}
			return nil
		}
		lease, waiting, holders, err = tryPools(pools, owner, min(count, available))
		if lease != nil {
			lease.controller, lease.id = c, owner.LeaseID
		}
		return err
	})
	if err != nil && lease != nil {
		err = errors.Join(err, lease.Close())
		lease = nil
	}
	return lease, waiting, holders, err
}

func (s adaptiveState) reason(now time.Time) string {
	if !s.fresh(now) {
		if s.ProbeError != "" {
			return "probe-unavailable"
		}
		return "waiting-for-sample"
	}
	return s.Pressure
}
