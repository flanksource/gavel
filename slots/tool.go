//go:build darwin || linux

package slots

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/gavel/sdk/status"
	"github.com/gofrs/flock"
	"golang.org/x/sys/unix"
)

type ToolRequest struct {
	Cache, Tool, ImportPath, Directory string
	Limits                             ToolLimits
}

// Acquire returns a locked descriptor that the tool inherits across exec.
// Test leases are deliberately independent, including GAVEL_SLOT_HELD.
func (r ToolRequest) Acquire(ctx context.Context) (*os.File, error) {
	return r.acquire(ctx, newController)
}

func (r ToolRequest) acquire(ctx context.Context, control func(pool) *controller) (file *os.File, err error) {
	p := pool{name: "go/" + r.Tool, dir: filepath.Join(r.Cache, "slots", "go", r.Tool), limit: r.Limits.Limit(r.Tool), project: r.Directory}
	if p.limit < 1 {
		return nil, fmt.Errorf("no limit for %s", p.name)
	}
	autoCleanup(r.Cache)
	if err := os.MkdirAll(p.dir, 0700); err != nil {
		return nil, err
	}
	c, err := r.adaptiveController(control)
	if err != nil {
		return nil, err
	}
	command := strings.TrimSpace(r.Tool + " " + r.ImportPath)
	waiter := p.lease(status.LeaseWaiting, -1, command)
	published := false
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		file, err = p.tryTool(ctx, c, command)
		var unavailable adaptiveUnavailable
		if errors.As(err, &unavailable) {
			if err := r.fallBackToStatic(unavailable); err != nil {
				return nil, err
			}
			c = nil
			continue
		}
		if err != nil || file != nil {
			return file, err
		}
		if !published {
			path, err := publishToolWaiter(r.Cache, waiter)
			if err != nil {
				return nil, err
			}
			defer func() { err = errors.Join(err, os.Remove(path)) }()
			published = true
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// adaptiveUnavailable is a probe failure: the slots daemon could not start or
// could not read host pressure, for example inside an agent sandbox.
type adaptiveUnavailable string

func (a adaptiveUnavailable) Error() string { return "slots.go.adaptive: " + string(a) }

// adaptiveController is nil while a recorded probe failure is backing off.
func (r ToolRequest) adaptiveController(control func(pool) *controller) (*controller, error) {
	if !r.Limits.Adaptive {
		return nil, nil
	}
	backoff, err := readDaemonBackoff(r.Cache)
	if err != nil || backoff.Until.After(time.Now()) {
		return nil, err
	}
	c := control(pool{name: "global", dir: filepath.Join(r.Cache, "slots", "global"), limit: r.Limits.Ceiling}).steer(r.Limits.CPUTarget)
	c.quiet = true
	return c, os.MkdirAll(c.global.dir, 0700)
}

// Go tools keep building at their static limits when adaptation is
// unavailable, rather than failing the build. They stay silent: the build
// cache stores and replays a compile's stderr, so a one-off warning would
// repeat on every cached build. `gavel slots daemon status` shows the backoff.
func (r ToolRequest) fallBackToStatic(reason adaptiveUnavailable) error {
	if err := recordDaemonFailure(r.Cache, string(reason), time.Now()); err != nil {
		return errors.Join(reason, err)
	}
	return nil
}

func (p pool) tryTool(ctx context.Context, c *controller, command string) (file *os.File, err error) {
	if c != nil {
		if err := c.refresh(ctx); err != nil {
			return nil, err
		}
	}
	lock := flock.New(filepath.Join(p.dir, "admission.lock"))
	defer func() { err = errors.Join(err, lock.Close()) }()
	ok, err := lock.TryLockContext(ctx, 10*time.Millisecond)
	if err != nil || !ok {
		return nil, err
	}
	limit := p.limit
	if c != nil {
		state, err := readPressureState(c.global.dir)
		if err != nil {
			return nil, err
		}
		if state.ProbeError != "" && !state.fresh(c.now()) {
			return nil, adaptiveUnavailable(state.ProbeError)
		}
		if state.ProbeError == "" {
			if err := clearDaemonBackoff(filepath.Dir(filepath.Dir(c.global.dir))); err != nil {
				return nil, err
			}
		}
		limit = state.status(c.now()).ForTool(p.limit).Effective
		if limit == 0 {
			return nil, nil
		}
	}
	current, err := inspectPool(p.name, p.dir)
	if err != nil || len(current.Held) >= limit {
		return nil, err
	}
	index := 0
	for _, held := range current.Held {
		if held.Index != index {
			break
		}
		index++
	}
	owner := Owner{PID: os.Getpid(), Project: p.project, Limit: p.limit, Command: command, Started: time.Now().UTC()}
	return lockTool(filepath.Join(p.dir, strconv.Itoa(index)+".lock"), owner)
}

func lockTool(path string, owner Owner) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return nil, err
	}
	if err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, f.Close()
		}
		return nil, errors.Join(err, f.Close())
	}
	if err = f.Truncate(0); err == nil {
		err = json.NewEncoder(f).Encode(owner)
	}
	if err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return f, nil
}

func publishToolWaiter(cache string, lease status.Lease) (string, error) {
	if err := os.MkdirAll(status.Dir(cache), 0700); err != nil {
		return "", err
	}
	path := status.Path(cache, os.Getpid())
	tmp, err := os.CreateTemp(status.Dir(cache), ".tool-*")
	if err != nil {
		return "", err
	}
	s := status.Status{PID: os.Getpid(), Command: lease.Command, WorkDir: lease.Project, Started: lease.Since, Updated: lease.Since, Slots: []status.Lease{lease}}
	err = errors.Join(json.NewEncoder(tmp).Encode(s), tmp.Close())
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		return "", errors.Join(err, os.Remove(tmp.Name()))
	}
	return path, nil
}
