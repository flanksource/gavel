package serve

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"syscall"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote/job"
	"golang.org/x/sys/unix"
)

// poolIDPattern is the id of a pooled job worktree. Its path is stable, so
// builds that key their cache on the directory (Go, without -trimpath) stay
// warm from one job to the next.
var poolIDPattern = regexp.MustCompile(`^pool-[1-9][0-9]{0,8}$`)

// workspaceLease asks for a pooled worktree of Repo at the offload ref Ref.
type workspaceLease struct {
	Repo, Ref string
	// Base, when set, is the snapshot's committed base, retained as an offload base.
	Base *job.SourceBase
	// Client is who leases it, "" on a runner that does not tell them apart.
	Client string
}

// lease checks req.Ref out into the lowest-numbered free pool worktree of repo
// and req.Client, adding a new one when every other is taken, and returns its
// src and the release that frees it, leaving it on disk for the next lease.
// Nothing but its node_modules directories is left of an earlier lease.
func (w workspaces) lease(ctx context.Context, req workspaceLease) (src string, release func(), err error) {
	repo, err := checkedRepo(req.Repo)
	if err != nil {
		return "", nil, err
	}
	if err := checkedOffloadRef(req.Ref); err != nil {
		return "", nil, err
	}
	err = w.withOffloadRef(ctx, repo, req.Ref, req.Base, func(bare, sha string) error {
		for n := 1; ; n++ {
			dir := w.jobDir(repo, fmt.Sprintf("pool-%d", n))
			claimed, err := w.claim(dir, repo, req.Client)
			if err != nil {
				return err
			}
			if claimed == nil {
				continue
			}
			src = filepath.Join(dir, "src")
			if err = refreshWorktree(ctx, bare, src, sha); err == nil {
				err = emptyPrepared(dir)
			}
			if err == nil {
				release = claimed
				return nil
			}
			claimed()
			if !errors.Is(err, errGitRunning) {
				return err
			}
			logger.Infof("job worktree %s: %v; trying the next", src, err)
		}
	})
	if err != nil && release != nil {
		release()
	}
	if err != nil {
		return "", nil, err
	}
	return src, release, nil
}

// clientMarker records, in a pool worktree's directory, the client it is leased
// to. The worktree of a client without a name has none.
const clientMarker = ".gavel-client"

// ownedBy reports whether client may lease the pool worktree in dir, which is
// recorded as its own from then on when it is a new one. The caller holds its
// lease lock.
func ownedBy(dir, client string) (bool, error) {
	owner, err := os.ReadFile(filepath.Join(dir, clientMarker))
	if err == nil {
		return string(owner) == client, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("client of workspace %s: %w", filepath.Base(dir), err)
	}
	if _, used := workspaceRepo(dir); used || client == "" {
		return client == "", nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, fmt.Errorf("create workspace %s: %w", filepath.Base(dir), err)
	}
	if err := os.WriteFile(filepath.Join(dir, clientMarker), []byte(client), 0o600); err != nil {
		return false, fmt.Errorf("record the client of workspace %s: %w", filepath.Base(dir), err)
	}
	return true, nil
}

// emptyPrepared gives the lease of dir the empty directory its jobs share their
// preparation in (prepare.LeaseEnv).
func emptyPrepared(dir string) error {
	prepared := filepath.Join(dir, prepare.LeaseDirName)
	if err := safefs.SafeRemove(prepared, safefs.RemoveContext{AllowedRoot: dir}); err != nil {
		return err
	}
	return os.Mkdir(prepared, 0o700)
}

// claim takes the pool worktree in dir for client, marked used, or returns a
// nil release when it is another client's, or another lease or a gavel-exec
// child of an earlier one holds it.
func (w workspaces) claim(dir, repo, client string) (release func(), err error) {
	leased, held, err := lockWorkspace(dir, leaseExclusive, 0)
	if err != nil || !held {
		return nil, err
	}
	defer func() {
		if release == nil {
			unlockWorkspace(leased)
		}
	}()
	use, held, err := lockWorkspace(dir, useExclusive, 0)
	if err != nil || !held {
		return nil, err
	}
	owned, err := ownedBy(dir, client)
	if owned {
		err = markWorkspace(dir, repo, time.Now())
	}
	unlockWorkspace(use)
	if err != nil || !owned {
		return nil, err
	}
	stopUsing, err := holdWorkspace(dir, time.Now(), w.wait)
	if err != nil {
		return nil, err
	}
	return func() {
		stopUsing()
		unlockWorkspace(leased)
	}, nil
}

// cleanIgnored removes the files and nested repositories git does not track in
// the worktree src, ignored ones too, but for node_modules directories.
func cleanIgnored(ctx context.Context, src string) error {
	args := []string{"clean", "-ffdxq", "-e", "node_modules/"}
	_, err := worktreeGit(ctx, src, args...)
	if err == nil || ctx.Err() != nil {
		return err
	}
	// Go writes its module cache read-only, which keeps git from emptying it.
	if err := makeWritable(src); err != nil {
		return err
	}
	_, err = worktreeGit(ctx, src, args...)
	return err
}

// makeWritable lets the owner change every directory cleanIgnored may empty.
func makeWritable(src string) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		if entry.Name() == "node_modules" {
			return fs.SkipDir
		}
		info, err := entry.Info()
		if err != nil || info.Mode().Perm()&0o700 == 0o700 {
			return err
		}
		return os.Chmod(path, info.Mode().Perm()|0o700)
	})
}

// refreshWorktree checks sha out in src, updating a worktree already there in
// place and cleaning it (cleanIgnored). One a killed git left unusable is added
// afresh: a pool worktree is leased again and again, so it would otherwise fail
// every job that gets it.
func refreshWorktree(ctx context.Context, bare, src, sha string) error {
	if isWorktree(src) {
		err := syncWorktree(ctx, bare, src, sha)
		if err == nil {
			err = cleanIgnored(ctx, src)
		}
		if err == nil || errors.Is(err, errGitRunning) || ctx.Err() != nil {
			return err
		}
		logger.Warnf("job worktree %s: %v; adding it afresh", src, err)
	}
	if err := safefs.SafeRemove(src, safefs.RemoveContext{AllowedRoot: filepath.Dir(src)}); err != nil {
		return err
	}
	// Forced twice: a killed add leaves a locked record of src, which one --force does not replace.
	_, err := offloadRepoGit(ctx, bare, "worktree", "add", "--force", "--force", "--detach", src, sha)
	return err
}

// serveLease leases a worktree, prints its src and holds it until stdin ends
// or a signal arrives. Its locks go with the process however that dies.
func (w workspaces) serveLease(ctx context.Context, req workspaceLease, stdin io.Reader, stdout io.Writer) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	src, release, err := w.lease(ctx, req)
	if err != nil {
		return err
	}
	defer release()
	if _, err := fmt.Fprintln(stdout, src); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() {
		_, err := io.Copy(io.Discard, stdin)
		ended <- err
	}()
	select {
	case err := <-ended:
		return err
	case <-ctx.Done():
		return nil
	}
}

// hold replaces this process with argv while the workspace or job of src
// stays held, as gavel-exec holds one for its child: a container runner has
// no server to. The locks are inherited, so they last until every process
// argv leaves behind has ended.
func (w workspaces) hold(src string, argv []string) error {
	dir, _, err := resolveInWorkspace(w.workRoot, src)
	if err != nil {
		return err
	}
	release, err := holdWorkspace(dir, time.Now(), execHoldWait)
	if err != nil {
		return err
	}
	defer release()
	for _, kind := range []string{useLock, execLock} {
		if err := inheritShared(workspaceLockPath(dir, kind)); err != nil {
			return fmt.Errorf("hold %s: %w", dir, err)
		}
	}
	binary, err := exec.LookPath(argv[0])
	if err != nil {
		return err
	}
	return fmt.Errorf("run %s: %w", binary, unix.Exec(binary, argv, os.Environ()))
}

// inheritShared takes the lock at path shared on a descriptor that survives
// exec, which flock.Flock's does not. The caller already holds it shared.
func inheritShared(path string) error {
	fd, err := unix.Open(path, unix.O_RDONLY, 0)
	if err != nil {
		return err
	}
	return unix.Flock(fd, unix.LOCK_SH)
}
