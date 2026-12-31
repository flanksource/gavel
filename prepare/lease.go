package prepare

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/internal/safefs"
	"github.com/gofrs/flock"
)

const (
	// LeaseEnv is the directory in which the jobs sharing one leased worktree
	// record what they have prepared, made empty for every lease: a LeaseDirName
	// beside the worktree's src, or a HomeLease. The runner alone sets it, and
	// with it LeaseSourceEnv.
	LeaseEnv = "GAVEL_PREPARE_LEASE"
	// LeaseSourceEnv is the leased worktree.
	LeaseSourceEnv = "GAVEL_PREPARE_SOURCE"
	// LeaseDirName is the name of a lease's directory beside src.
	LeaseDirName = "prepared"
)

// HomeLease is the lease directory of a workspace that is copied for each of
// its jobs together with the home directory, so that every copy says what was
// prepared before it was made.
func HomeLease() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find the workspace's preparation: %w", err)
	}
	return filepath.Join(home, ".gavel-"+LeaseDirName), nil
}

// NewHomeLease makes HomeLease, empty.
func NewHomeLease() (string, error) {
	dir, err := HomeLease()
	if err != nil {
		return "", err
	}
	if err := safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: filepath.Dir(dir)}); err != nil {
		return "", err
	}
	return dir, os.Mkdir(dir, 0o700)
}

// lease is a worktree that several jobs prepare at the same time. One of them
// prepares at any moment, whatever the step, as within one Session: a step may
// write what another step, or the plan, reads.
type lease struct {
	dir string
	// project is the resolved directory the lease was asked for.
	project string
}

// leaseOf is the lease of the worktree dir lies in, or nil when it has none: a
// job's tests may prepare projects of their own elsewhere.
func leaseOf(dir string) (*lease, error) {
	leased := os.Getenv(LeaseEnv)
	if leased == "" {
		return nil, nil
	}
	source := os.Getenv(LeaseSourceEnv)
	if source == "" {
		return nil, fmt.Errorf("%s is set without %s", LeaseEnv, LeaseSourceEnv)
	}
	src, err := filepath.EvalSymlinks(source)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", LeaseSourceEnv, err)
	}
	project, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	if !within(src, project) {
		return nil, nil
	}
	return &lease{dir: leased, project: project}, nil
}

// exclusive runs fn while no other job of the lease prepares.
func (l *lease) exclusive(ctx context.Context, fn func() error) (err error) {
	if l == nil {
		return fn()
	}
	lock := flock.New(filepath.Join(l.dir, "lock"))
	if _, err := lock.TryLockContext(ctx, 100*time.Millisecond); err != nil {
		return fmt.Errorf("wait for the worktree's other jobs to prepare: %w", err)
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	return fn()
}

// once is run's result, or the one a job of the lease has recorded for the
// lease's project under key. Only a run that succeeds is recorded.
func once[T any](ctx context.Context, l *lease, key string, run func() (T, string, error)) (result T, status string, err error) {
	if l == nil {
		return run()
	}
	err = l.exclusive(ctx, func() error {
		sum := sha256.Sum256([]byte(l.project + "\x00" + key))
		stamp := filepath.Join(l.dir, hex.EncodeToString(sum[:])+".done")
		data, err := os.ReadFile(stamp)
		if err == nil {
			status = "reused"
			return json.Unmarshal(data, &result)
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if result, status, err = run(); err != nil {
			return err
		}
		if data, err = json.Marshal(result); err != nil {
			return err
		}
		if err := os.WriteFile(stamp+".tmp", data, 0o600); err != nil {
			return err
		}
		return os.Rename(stamp+".tmp", stamp)
	})
	return result, status, err
}
