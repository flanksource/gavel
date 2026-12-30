package slots

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/sdk/status"
	"github.com/gofrs/flock"
	"github.com/google/uuid"
)

// globalPool is the pool every project shares.
const globalPool = "global"

// ErrNoFreeSlot is TryAcquire finding none of a pool's slots free.
var ErrNoFreeSlot = errors.New("no free slot")

// firstSampleWait bounds TryAcquire's wait for a comparable pressure sample,
// which takes one sampleInterval on a machine that has been idle.
const firstSampleWait = 2 * sampleInterval

// Acquire waits until request can be granted at least one slot.
func Acquire(ctx context.Context, request Request) (*Lease, error) {
	return acquire(ctx, request, newController)
}

func acquire(ctx context.Context, request Request, control func(pool) *controller) (*Lease, error) {
	logged := map[string]string{}
	queued := &queue{command: request.Command}
	defer queued.leave()
	return admit(ctx, request, control, func(waiting pool, holders []string) error {
		queued.wait(waiting)
		if previous, ok := logged[waiting.name]; !ok || previous != waiting.waitReason {
			logger.Infof("Waiting for slots pool %s; holders: %s", waiting.name, strings.Join(holders, "; "))
			logged[waiting.name] = waiting.waitReason
		}
		return nil
	})
}

// TryAcquire is Acquire without waiting for a slot: it fails with
// ErrNoFreeSlot when none is free. Only adaptive admission without a
// comparable pressure sample is waited for, and only briefly.
func TryAcquire(ctx context.Context, request Request) (*Lease, error) {
	return tryAcquire(ctx, request, newController)
}

func tryAcquire(ctx context.Context, request Request, control func(pool) *controller) (*Lease, error) {
	deadline := time.Now().Add(firstSampleWait)
	return admit(ctx, request, control, func(waiting pool, _ []string) error {
		if waiting.waitReason == waitingForSample && time.Now().Before(deadline) {
			return nil
		}
		if waiting.waitReason != "" {
			return fmt.Errorf("%w in pool %s: %s", ErrNoFreeSlot, waiting.name, waiting.waitReason)
		}
		return fmt.Errorf("%w in pool %s", ErrNoFreeSlot, waiting.name)
	})
}

// admit tries for request's slots until it is granted some. Each time none is
// free it calls blocked, whose error ends the attempt.
func admit(ctx context.Context, request Request, control func(pool) *controller, blocked func(pool, []string) error) (result *Lease, err error) {
	if err := request.validate(); err != nil {
		return nil, err
	}
	if request.Limits.Pool == "" && request.Limits.Project == 0 && request.Limits.Global == 0 {
		return &Lease{}, nil
	}
	shared, err := Inherited()
	if err != nil {
		return nil, err
	}
	heldEnv, marker := os.Getenv(HeldEnv), request.marker()
	if inherits(marker) {
		return &Lease{heldEnv: heldEnv, shared: shared}, nil
	}
	request, pools, err := request.resolve(ctx)
	if err != nil {
		return nil, err
	}
	guard, err := request.openPools(ctx, pools)
	defer func() {
		if result == nil && guard != nil {
			err = errors.Join(err, guard.Close())
		}
	}()
	if err != nil {
		return nil, err
	}
	resume := pauseTimeouts(ctx)
	defer resume()
	lease, err := request.poll(ctx, pools, control, blocked)
	if err != nil {
		return nil, err
	}
	lease.guard, lease.shared = guard, shared
	if marker == sharedMarker {
		lease.shared = lease.count
	}
	lease.heldEnv = strings.TrimPrefix(heldEnv+","+marker, ",")
	return lease, nil
}

func (r Request) poll(ctx context.Context, pools []pool, control func(pool) *controller, blocked func(pool, []string) error) (*Lease, error) {
	owner, count := Owner{PID: os.Getpid(), Command: r.Command, LeaseID: uuid.NewString(), WorkDir: r.WorkDir}, max(r.Count, 1)
	try := func() (*Lease, *pool, []string, error) { return tryPools(pools, owner, count) }
	if r.Limits.Adaptive {
		adaptive := control(pools[len(pools)-1]).steer(r.Limits.CPUTarget)
		try = func() (*Lease, *pool, []string, error) { return adaptive.try(ctx, pools, owner, count) }
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		owner.Started = time.Now().UTC()
		lease, waiting, holders, err := try()
		if err != nil || waiting == nil {
			return lease, err
		}
		if err := blocked(*waiting, holders); err != nil {
			return nil, err
		}
		timer := time.NewTimer(50 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

func (r Request) validate() error {
	if r.Limits.Global < 0 || r.Limits.Project < 0 {
		return fmt.Errorf("slots: negative limits")
	}
	if r.Count < 0 {
		return fmt.Errorf("slots: negative count %d", r.Count)
	}
	if r.Limits.Adaptive && r.Limits.Global == 0 {
		return fmt.Errorf("slots.adaptive: global ceiling must be positive")
	}
	if key := r.Limits.Pool; key != "" {
		kind, name, _ := strings.Cut(key, "/")
		if (kind != "tools" && kind != "linters") || !validName.MatchString(name) || r.Limits.Named[key] < 1 || r.Limits.Global != 0 || r.Limits.Project != 0 {
			return fmt.Errorf("slots: invalid dedicated pool %q", key)
		}
	}
	return nil
}

// marker is what a lease for r adds to HeldEnv.
func (r Request) marker() string {
	return cmp.Or(r.Limits.Pool, sharedMarker)
}

// resolve fills in r's directories and names the pools it takes slots from.
func (r Request) resolve(ctx context.Context) (Request, []pool, error) {
	var err error
	if r.CacheDir == "" {
		if r.CacheDir, err = status.CacheDir(); err != nil {
			return r, nil, err
		}
	}
	if r.WorkDir, err = filepath.Abs(cmp.Or(r.WorkDir, ".")); err != nil {
		return r, nil, err
	}
	pools, err := r.pools(ctx)
	return r, pools, err
}

// openPools makes the pools' directories. The guard, taken for a project
// pool, keeps cleanup away from it and is the caller's to close, even on error.
func (r Request) openPools(ctx context.Context, pools []pool) (guard *flock.Flock, err error) {
	autoCleanup(r.CacheDir)
	if r.Limits.Project > 0 {
		if err := os.MkdirAll(filepath.Join(r.CacheDir, "slots"), 0700); err != nil {
			return nil, err
		}
		if guard, err = protectProject(ctx, pools[0]); err != nil {
			return nil, err
		}
	}
	for _, p := range pools {
		if err := os.MkdirAll(p.dir, 0700); err != nil {
			return guard, fmt.Errorf("slots %s: %w", p.name, err)
		}
	}
	return guard, nil
}
