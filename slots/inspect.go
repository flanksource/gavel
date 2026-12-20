package slots

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/gavel/sdk/status"
	"github.com/gofrs/flock"
)

// PoolStatus is one pool as every gavel process on the machine uses it.
type PoolStatus struct {
	// Name is "global", "go/<tool>" or "project/<id>".
	Name    string `json:"name"`
	Project string `json:"project,omitempty"`
	// Limit is the largest limit a current holder or waiter took the pool
	// with, else the number of slot files it has.
	Limit    int             `json:"limit"`
	Held     []Slot          `json:"held"`
	Waiting  []Waiter        `json:"waiting"`
	Pressure *PressureStatus `json:"pressure,omitempty"`
}

type PressureStatus struct {
	Ceiling   int     `json:"ceiling"`
	Effective int     `json:"effective"`
	Reason    string  `json:"reason,omitempty"`
	SampleAge string  `json:"sample_age,omitempty"`
	SwapIn    float64 `json:"swap_in_bytes_per_second"`
	SwapOut   float64 `json:"swap_out_bytes_per_second"`
	Error     string  `json:"error,omitempty"`
	Stopping  string  `json:"stopping_lease,omitempty"`
}

type Slot struct {
	Index int `json:"index"`
	// Owner is zero for the instant between a holder locking the slot and
	// recording itself.
	Owner Owner `json:"owner"`
}

type Waiter struct {
	PID   int          `json:"pid"`
	Lease status.Lease `json:"lease"`
}

// Inspect reads every pool under cache. A slot counts as held only while its
// lock is: the probe takes a shared lock for an instant, so an Acquire racing
// it may skip that slot for one retry.
func Inspect(cache string, tools ToolLimits) (result []PoolStatus, err error) {
	autoCleanup(cache)
	if _, statErr := os.Stat(filepath.Join(cache, "slots", "projects")); statErr == nil {
		lock := flock.New(filepath.Join(cache, "slots", "cleanup.lock"))
		if err := lock.RLock(); err != nil {
			return nil, err
		}
		defer func() { err = errors.Join(err, lock.Close()) }()
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return nil, statErr
	}
	dirs, err := poolDirs(cache)
	if err != nil {
		return nil, err
	}
	statuses, err := status.List(cache)
	if err != nil {
		return nil, err
	}
	pools := map[string]*PoolStatus{}
	for name, dir := range dirs {
		pool, err := inspectPool(name, dir)
		if err != nil {
			return nil, err
		}
		pools[name] = &pool
	}
	if global, ok := pools["global"]; ok {
		pressure, err := readPressureState(dirs["global"])
		if err != nil {
			return nil, err
		}
		if !pressure.Checked.IsZero() {
			global.Pressure = pressure.status(time.Now())
		}
	}
	for _, s := range statuses {
		if global := pools["global"]; global != nil {
			for i := range global.Held {
				owner := &global.Held[i].Owner
				if owner.PID == s.PID {
					owner.Project = cmp.Or(owner.Project, s.WorkDir)
				}
			}
		}
		for _, lease := range s.Slots {
			if lease.State != status.LeaseWaiting {
				continue
			}
			pool, ok := pools[lease.Pool]
			if !ok {
				pool = &PoolStatus{Name: lease.Pool}
				pools[lease.Pool] = pool
			}
			lease.Project = cmp.Or(lease.Project, s.WorkDir)
			if strings.HasPrefix(pool.Name, "project/") {
				pool.Project = cmp.Or(pool.Project, lease.Project)
				lease.Project = cmp.Or(s.WorkDir, lease.Project)
			}
			pool.Waiting = append(pool.Waiting, Waiter{PID: s.PID, Lease: lease})
			pool.Limit = max(pool.Limit, lease.Limit)
		}
	}
	for _, tool := range []string{"compile", "link"} {
		name := "go/" + tool
		p := pools[name]
		limit := tools.Limit(tool)
		if limit == 0 {
			if p != nil && len(p.Held)+len(p.Waiting) == 0 {
				delete(pools, name)
			}
			continue
		}
		if p == nil {
			p = &PoolStatus{Name: name}
			pools[name] = p
		}
		p.Limit = limit
		if global := pools["global"]; tools.Adaptive && global != nil && global.Pressure != nil {
			p.Pressure = global.Pressure.ForTool(limit)
		}
	}
	return sortPools(pools), nil
}

func (s adaptiveState) status(now time.Time) *PressureStatus {
	report := &PressureStatus{Ceiling: s.Ceiling, Reason: s.reason(now), Error: s.ProbeError, Stopping: s.Stopping}
	if !s.Sample.At.IsZero() {
		report.SampleAge = now.Sub(s.Sample.At).Round(time.Second).String()
	}
	if s.fresh(now) {
		report.Effective, report.SwapIn, report.SwapOut = s.admission(), s.SwapIn, s.SwapOut
	}
	return report
}

func poolDirs(cache string) (map[string]string, error) {
	root := filepath.Join(cache, "slots")
	dirs := map[string]string{}
	for _, name := range []string{"global", "go/compile", "go/link"} {
		if _, err := os.Stat(filepath.Join(root, name)); err == nil {
			dirs[name] = filepath.Join(root, name)
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	projects, err := os.ReadDir(filepath.Join(root, "projects"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	for _, project := range projects {
		if project.IsDir() {
			dirs["project/"+project.Name()] = filepath.Join(root, "projects", project.Name())
		}
	}
	return dirs, nil
}

func inspectPool(name, dir string) (PoolStatus, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return PoolStatus{}, err
	}
	pool := PoolStatus{Name: name}
	heldLimit := 0
	for _, entry := range entries {
		stem, ok := strings.CutSuffix(entry.Name(), ".lock")
		index, err := strconv.Atoi(stem)
		if !ok || err != nil {
			continue
		}
		pool.Limit = max(pool.Limit, index+1)
		path := filepath.Join(dir, entry.Name())
		projectPool := strings.HasPrefix(name, "project/")
		owner, held, err := probe(path, projectPool && pool.Project == "")
		if err != nil {
			return PoolStatus{}, err
		}
		if projectPool {
			pool.Project = cmp.Or(pool.Project, owner.Project)
		}
		if held {
			pool.Held = append(pool.Held, Slot{Index: index, Owner: owner})
			heldLimit = max(heldLimit, owner.Limit)
		}
	}
	slices.SortFunc(pool.Held, func(a, b Slot) int { return a.Index - b.Index })
	pool.Limit = cmp.Or(heldLimit, pool.Limit)
	return pool, nil
}

// probe reports whether another process holds the slot file, and its owner record.
func probe(path string, readIdleProject bool) (Owner, bool, error) {
	lock := flock.New(path)
	free, err := lock.TryRLock()
	if err != nil {
		return Owner{}, false, errors.Join(fmt.Errorf("probe slot %s: %w", path, err), lock.Close())
	}
	if free && !readIdleProject {
		return Owner{}, false, lock.Close()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Owner{}, false, errors.Join(err, lock.Close())
	}
	var owner Owner
	if len(data) > 0 {
		if err := json.Unmarshal(data, &owner); err != nil {
			return Owner{}, false, errors.Join(fmt.Errorf("decode slot owner %s: %w", path, err), lock.Close())
		}
	}
	return owner, !free, lock.Close()
}

func sortPools(pools map[string]*PoolStatus) []PoolStatus {
	sorted := make([]PoolStatus, 0, len(pools))
	for _, pool := range pools {
		sorted = append(sorted, *pool)
	}
	rank := func(p PoolStatus) int {
		if p.Name == "global" {
			return 0
		}
		return 1
	}
	slices.SortFunc(sorted, func(a, b PoolStatus) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a.Project, b.Project), cmp.Compare(a.Name, b.Name))
	})
	return sorted
}
