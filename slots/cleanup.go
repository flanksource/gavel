package slots

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/sdk/status"
	"github.com/gofrs/flock"
)

const (
	missingGrace  = 24 * time.Hour
	idleExpiry    = 30 * missingGrace
	missingMarker = "missing-since"
)

type CleanupOptions struct {
	DryRun    bool `flag:"dry-run" json:"dryRun,omitempty" help:"Report eligible pools without changing the cache"`
	automatic bool
}

type Candidate struct {
	Pool    string `json:"pool"`
	Project string `json:"project"`
	Reason  string `json:"reason"`
}

func projectID(common string) string {
	sum := sha256.Sum256([]byte(common))
	return hex.EncodeToString(sum[:])
}

// A bounded set of locks outside the removable directories protects the
// entire interval from before mkdir through queueing and lease release.
func projectGuard(root, id string) string {
	return filepath.Join(root, "project-"+id[:2]+".lock")
}

func autoCleanup(cache string) {
	now := time.Now()
	// Avoid taking a lock on every compiler invocation. Check again under the lock.
	if last, err := os.Lstat(filepath.Join(cache, "slots", "last-cleanup")); err == nil && now.Sub(last.ModTime()) < time.Hour {
		return
	}
	removed, err := cleanup(cache, CleanupOptions{automatic: true}, now)
	if err != nil {
		logger.Warnf("Slot cleanup: %v", err)
	}
	if len(removed) > 0 {
		logger.Debugf("Removed %d stale project slot pools", len(removed))
	}
}

func Cleanup(cache string, opts CleanupOptions) ([]Candidate, error) {
	return cleanup(cache, opts, time.Now())
}

func cleanup(cache string, opts CleanupOptions, now time.Time) (result []Candidate, err error) {
	root := filepath.Join(cache, "slots")
	projects := filepath.Join(root, "projects")
	info, err := os.Lstat(projects)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("expected project cache directory at %s", projects)
	}
	stamp := filepath.Join(root, "last-cleanup")
	if !opts.DryRun {
		lock := flock.New(filepath.Join(root, "cleanup.lock"))
		defer func() { err = errors.Join(err, lock.Close()) }()
		if opts.automatic {
			ok, lockErr := lock.TryLock()
			if lockErr != nil || !ok {
				return nil, lockErr
			}
			last, statErr := os.Lstat(stamp)
			if statErr == nil && now.Sub(last.ModTime()) < time.Hour {
				return nil, nil
			}
			if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
				return nil, statErr
			}
		} else if err := lock.Lock(); err != nil {
			return nil, err
		}
	}
	if !opts.DryRun {
		if err := touchMarker(stamp, now); err != nil {
			return nil, err
		}
	}
	return sweepProjects(cache, opts, now)
}

func touchMarker(path string, now time.Time) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err == nil {
		if err := f.Close(); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrExist) {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != 0 {
		return fmt.Errorf("invalid cleanup marker %s", path)
	}
	return os.Chtimes(path, now, now)
}

func sweepProjects(cache string, opts CleanupOptions, now time.Time) ([]Candidate, error) {
	root := filepath.Join(cache, "slots")
	entries, err := os.ReadDir(filepath.Join(root, "projects"))
	if err != nil {
		return nil, err
	}
	statuses, err := status.List(cache)
	if err != nil {
		return nil, err
	}
	waiting := map[string]bool{}
	for _, s := range statuses {
		for _, l := range s.Slots {
			if l.State == status.LeaseWaiting {
				waiting[l.Pool] = true
			}
		}
	}
	var candidates []Candidate
	var failures error
	for _, entry := range entries {
		id := entry.Name()
		if !entry.IsDir() || len(id) != 64 || waiting["project/"+id] {
			continue
		}
		if _, err := hex.DecodeString(id); err != nil {
			continue
		}
		p := projectSweep{root: root, id: id, now: now, dry: opts.DryRun}
		candidate, err := p.check()
		if err != nil {
			failures = errors.Join(failures, fmt.Errorf("project pool %s: %w", id, err))
			continue
		}
		if candidate != nil {
			candidates = append(candidates, *candidate)
		}
	}
	return candidates, failures
}

type projectSweep struct {
	root, id string
	now      time.Time
	dry      bool
}

func (p projectSweep) check() (candidate *Candidate, err error) {
	guard := flock.New(projectGuard(p.root, p.id))
	if p.dry {
		guard = flock.New(guard.Path(), flock.SetFlag(os.O_RDWR))
	}
	defer func() { err = errors.Join(err, guard.Close()) }()
	ok, err := guard.TryLock()
	if p.dry && errors.Is(err, os.ErrNotExist) {
		ok, err = true, nil
	}
	if err != nil || !ok {
		return nil, err
	}
	dir := filepath.Join(p.root, "projects", p.id)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var locks []*flock.Flock
	defer func() { err = errors.Join(err, closeLocks(locks)) }()
	var common string
	var last, missing time.Time
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, nil
		}
		if entry.Name() == missingMarker && info.Size() == 0 {
			missing = info.ModTime()
			continue
		}
		n, err := strconv.Atoi(strings.TrimSuffix(entry.Name(), ".lock"))
		if err != nil || n < 0 || entry.Name() != strconv.Itoa(n)+".lock" {
			return nil, nil
		}
		path := filepath.Join(dir, entry.Name())
		lock := flock.New(path, flock.SetFlag(os.O_RDWR))
		locks = append(locks, lock)
		if ok, err := lock.TryLock(); err != nil || !ok {
			return nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var owner Owner
		if json.Unmarshal(data, &owner) != nil || !filepath.IsAbs(owner.Project) || filepath.Clean(owner.Project) != owner.Project || projectID(owner.Project) != p.id {
			return nil, nil
		}
		common = owner.Project
		if info.ModTime().After(last) {
			last = info.ModTime()
		}
	}
	if common == "" {
		return nil, nil
	}
	reason, err := p.reason(common, last, missing)
	if err != nil || reason == "" {
		return nil, err
	}
	if !p.dry {
		for _, entry := range entries {
			if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
				return nil, err
			}
		}
		if err := os.Remove(dir); err != nil {
			return nil, err
		}
	}
	return &Candidate{Pool: "project/" + p.id, Project: common, Reason: reason}, nil
}

func (p projectSweep) reason(common string, last, missing time.Time) (string, error) {
	marker := filepath.Join(p.root, "projects", p.id, missingMarker)
	info, err := os.Stat(common)
	if err == nil && info.IsDir() {
		if !missing.IsZero() && !p.dry {
			if err := os.Remove(marker); err != nil {
				return "", err
			}
		}
		if p.now.Sub(last) >= idleExpiry {
			return "idle for 30 days", nil
		}
		return "", nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	parts := strings.Split(strings.TrimPrefix(common, "/"), "/")
	if len(parts) > 1 && (parts[0] == "Volumes" || parts[0] == "mnt" || parts[0] == "media") {
		if volume, err := os.Stat(filepath.Join("/", parts[0], parts[1])); err != nil || !volume.IsDir() {
			return "", nil
		}
	}
	if missing.IsZero() || last.After(missing) {
		if p.dry {
			return "", nil
		}
		return "", touchMarker(marker, p.now)
	}
	if p.now.Sub(missing) >= missingGrace {
		return "missing for 24 hours", nil
	}
	return "", nil
}

func protectProject(ctx context.Context, p pool) (*flock.Flock, error) {
	root := filepath.Dir(filepath.Dir(p.dir))
	lock := flock.New(projectGuard(root, filepath.Base(p.dir)))
	ok, err := lock.TryRLockContext(ctx, 10*time.Millisecond)
	if err != nil || !ok {
		return nil, errors.Join(err, ctx.Err(), lock.Close())
	}
	return lock, nil
}
