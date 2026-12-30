package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/gofrs/flock"
)

// A workspace's or job's locks live outside its directory, so removing the
// directory never strands one:
//
//	<WorkRoot>/locks/workspaces/<repo-dir>/<name>.{use,sync,exec}.lock
//	<WorkRoot>/locks/jobs/<repo-dir>/<job-id>.{use,exec}.lock
//	<WorkRoot>/locks/jobs/<repo-dir>/pool-<n>.{lease,use,exec}.lock
//	<WorkRoot>/locks/probe.lock
//
// The use lock is shared by every gavel-exec child and lease, for its
// lifetime, and by sync; it is exclusive to rm, release and GC, which remove
// the directory, and for an instant to a lease, which finds out with it
// whether a child of an earlier client still runs. The sync lock is exclusive
// among the syncs of one workspace. The exec lock is shared, blocking, by
// every gavel-exec child and lease for its lifetime; list and status probe it
// exclusively without waiting for its busy flag, so a probe only delays a
// starting child and never makes it fail. The one probe lock is exclusive
// among those probes, which would otherwise take each other for a child.
//
// The lease lock is exclusive to the `gavel __workspace lease` process a pool
// worktree is leased to. That process ends with its stdin or on a signal, and
// the kernel drops its locks however it dies, so a client that goes away
// frees the worktree. Its job then stops on its own time, holding the use
// lock until it has. Where no server runs the children (a container runner),
// `gavel __workspace hold` takes the use and exec locks for them.
//
// A stable workspace's and a pool worktree's locks stay when it is removed: a
// child still waiting on the old file would otherwise hold a lock a recreated
// one's rm, lease or GC cannot see. A job's go with it, as its id never recurs.
const (
	locksDir  = "locks"
	useLock   = "use"
	syncLock  = "sync"
	execLock  = "exec"
	leaseLock = "lease"
	// execHoldWait bounds how long a gavel-exec child waits for rm, release
	// or GC to let go of its workspace.
	execHoldWait = 10 * time.Second
	probeLock    = "probe.lock"
	// probeWait bounds how long a probe waits for the others.
	probeWait = 10 * time.Second
)

// lockMode is which of a workspace's locks to take, and how.
type lockMode struct {
	kind   string
	shared bool
}

var (
	useShared      = lockMode{kind: useLock, shared: true}
	useExclusive   = lockMode{kind: useLock}
	syncExclusive  = lockMode{kind: syncLock}
	leaseExclusive = lockMode{kind: leaseLock}
)

// workspaceLockPath is the kind lock of dir, a workspace or job directory
// <root>/<workspaces|jobs>/<owner>/<repo>/<name>.
func workspaceLockPath(dir, kind string) string {
	repoDir := filepath.Dir(dir)
	owner := filepath.Dir(repoDir)
	kindDir := filepath.Dir(owner)
	return filepath.Join(filepath.Dir(kindDir), locksDir, filepath.Base(kindDir), filepath.Base(owner), filepath.Base(repoDir),
		filepath.Base(dir)+"."+kind+".lock")
}

// lockWorkspace takes dir's lock in mode, waiting up to wait; held is false
// when another holder kept it that long.
func lockWorkspace(dir string, mode lockMode, wait time.Duration) (lock *flock.Flock, held bool, err error) {
	path := workspaceLockPath(dir, mode.kind)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, false, fmt.Errorf("create the locks of %s: %w", filepath.Base(dir), err)
	}
	lock = flock.New(path)
	try, tryContext := lock.TryLock, lock.TryLockContext
	if mode.shared {
		try, tryContext = lock.TryRLock, lock.TryRLockContext
	}
	if held, err = try(); err != nil || held || wait <= 0 {
		return lock, held, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	if held, err = tryContext(ctx, 50*time.Millisecond); errors.Is(err, context.DeadlineExceeded) {
		err = nil
	}
	return lock, held, err
}

// holdWorkspace holds dir for a gavel-exec child's or a lease's lifetime and
// marks it used at now, waiting up to wait for rm, release or GC to let go of it.
func holdWorkspace(dir string, now time.Time, wait time.Duration) (release func(), err error) {
	use, held, err := lockWorkspace(dir, useShared, wait)
	switch {
	case err != nil:
		return nil, fmt.Errorf("lock workspace %s: %w", filepath.Base(dir), err)
	case !held:
		return nil, fmt.Errorf("workspace %s is being removed by gavel %s rm, release or GC: still held after %s", filepath.Base(dir), WorkspaceCommand, wait)
	}
	exec := flock.New(workspaceLockPath(dir, execLock))
	if err := exec.RLock(); err != nil {
		unlockWorkspace(use)
		return nil, fmt.Errorf("lock workspace %s: %w", filepath.Base(dir), err)
	}
	release = func() {
		unlockWorkspace(exec)
		unlockWorkspace(use)
	}
	if err := os.Chtimes(filepath.Join(dir, workspaceMarker), now, now); err != nil {
		release()
		return nil, fmt.Errorf("workspace %s was removed: %w", filepath.Base(dir), err)
	}
	return release, nil
}

// workspaceBusy reports whether a gavel-exec child or a lease holds dir, probing its exec
// lock without waiting for the child and without creating the lock: one that
// is missing was never held, or went with its job.
func workspaceBusy(dir string) (bool, error) {
	path := workspaceLockPath(dir, execLock)
	probing, err := lockProbe(filepath.Join(filepath.Dir(path), "..", "..", ".."))
	if err != nil {
		return false, fmt.Errorf("probe workspace %s: %w", filepath.Base(dir), err)
	}
	defer unlockWorkspace(probing)
	lock := flock.New(path, flock.SetFlag(os.O_RDONLY))
	free, err := lock.TryLock()
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lock workspace %s: %w", filepath.Base(dir), err)
	}
	if free {
		unlockWorkspace(lock)
	}
	return !free, nil
}

// lockProbe takes the probe lock in the locks directory root, waiting up to
// probeWait for other probes, each of which holds it only for an instant.
func lockProbe(root string) (*flock.Flock, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), probeWait)
	defer cancel()
	lock := flock.New(filepath.Join(root, probeLock))
	if _, err := lock.TryLockContext(ctx, time.Millisecond); err != nil {
		return nil, fmt.Errorf("lock %s within %s: %w", lock.Path(), probeWait, err)
	}
	return lock, nil
}

// removeJobLocks removes the locks of a removed job, whose use lock the
// caller holds.
func removeJobLocks(dir string) error {
	var errs []error
	for _, kind := range []string{useLock, execLock} {
		if err := os.Remove(workspaceLockPath(dir, kind)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func unlockWorkspace(lock *flock.Flock) {
	if err := lock.Unlock(); err != nil {
		logger.Warnf("unlock %s: %v", lock.Path(), err)
	}
}
