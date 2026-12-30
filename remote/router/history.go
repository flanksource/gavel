package router

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gofrs/flock"
)

const (
	defaultDuration = 10 * time.Second
	// warmDuration is what a unit its target answers from a cache takes.
	warmDuration = 100 * time.Millisecond
	keepUnused   = 30 * 24 * time.Hour
)

// Estimate is how long a unit is expected to take on a target.
type Estimate struct {
	Duration time.Duration
	// Warm is set when the target will probably answer from its cache.
	Warm bool
}

// Estimator predicts durations and learns from finished shards.
type Estimator interface {
	Estimate(target string, unit Unit) Estimate
	Record(target string, units []Unit, report Report)
}

// entry is a unit's last runs on one target.
type entry struct {
	// Duration is a moving average, 0 while every run came from a cache.
	Duration    time.Duration `json:"duration,omitempty"`
	Fingerprint string        `json:"fingerprint,omitempty"`
	LastRun     time.Time     `json:"lastRun"`
}

// entries are by target name, then Unit.Key.
type entries map[string]map[string]entry

type historyFile struct {
	Targets entries `json:"targets"`
}

// History is a project's Estimator, kept in a file its worktrees share.
type History struct {
	path string

	mu       sync.Mutex
	entries  entries
	recorded entries // this process's, to merge into the file
	medians  map[string]time.Duration
}

// OpenHistory reads the history at path. One that cannot be read is empty after
// a warning: it only makes estimates worse.
func OpenHistory(path string, warn func(message string)) *History {
	known, err := readHistory(path)
	if err != nil {
		warn(fmt.Sprintf("ignoring the routing history %s: %v", path, err))
		known = entries{}
	}
	return &History{path: path, entries: known, recorded: entries{}}
}

// errCorrupt is a history file that is not one; Save replaces it.
var errCorrupt = errors.New("not a routing history")

func readHistory(path string) (entries, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return entries{}, nil
	}
	if err != nil {
		return nil, err
	}
	var file historyFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%w: %w", errCorrupt, err)
	}
	if file.Targets == nil {
		return entries{}, nil
	}
	return file.Targets, nil
}

// Estimate uses the best evidence there is: the same inputs on that target,
// then the unit's average there, its average on other targets, the median of
// its framework or linter, and 10s.
func (h *History) Estimate(target string, unit Unit) Estimate {
	h.mu.Lock()
	defer h.mu.Unlock()
	key := unit.Key()
	known := h.entries[target][key]
	if unit.Fingerprint != "" && known.Fingerprint == unit.Fingerprint {
		return Estimate{Duration: warmDuration, Warm: true}
	}
	if known.Duration > 0 {
		return Estimate{Duration: known.Duration}
	}
	var sum time.Duration
	count := 0
	for _, units := range h.entries {
		if elsewhere := units[key].Duration; elsewhere > 0 {
			sum, count = sum+elsewhere, count+1
		}
	}
	if count > 0 {
		return Estimate{Duration: sum / time.Duration(count)}
	}
	if median, ok := h.median(tool(key)); ok {
		return Estimate{Duration: median}
	}
	return Estimate{Duration: defaultDuration}
}

// tool is the kind and name part of a Unit.Key.
func tool(key string) string {
	parts := strings.SplitN(key, "|", 3)
	return strings.Join(parts[:min(2, len(parts))], "|")
}

func (h *History) median(name string) (time.Duration, bool) {
	if h.medians == nil {
		durations := map[string][]time.Duration{}
		for _, units := range h.entries {
			for key, known := range units {
				if known.Duration > 0 {
					durations[tool(key)] = append(durations[tool(key)], known.Duration)
				}
			}
		}
		h.medians = map[string]time.Duration{}
		for name, all := range durations {
			slices.Sort(all)
			h.medians[name] = (all[(len(all)-1)/2] + all[len(all)/2]) / 2
		}
	}
	median, ok := h.medians[name]
	return median, ok
}

// Record learns from units that ran on target.
func (h *History) Record(target string, units []Unit, report Report) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.medians = nil
	for _, unit := range units {
		key := unit.Key()
		known := h.entries[target][key]
		if took := report.Durations[key]; took > 0 {
			if known.Duration > 0 {
				took = (known.Duration + took) / 2
			}
			known.Duration = took
		}
		known.Fingerprint, known.LastRun = unit.Fingerprint, time.Now()
		if slices.Contains(report.Uncached, key) {
			known.Fingerprint = ""
		}
		h.entries.set(target, key, known)
		h.recorded.set(target, key, known)
	}
}

func (e entries) set(target, key string, value entry) {
	if e[target] == nil {
		e[target] = map[string]entry{}
	}
	e[target][key] = value
}

// Save merges what this process recorded into the file, under its lock, and
// drops units that have not run for 30 days. A corrupt file is replaced.
func (h *History) Save() (err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.recorded) == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(h.path), 0o700); err != nil {
		return fmt.Errorf("create the routing history: %w", err)
	}
	lock := flock.New(h.path + ".lock")
	if err := lock.Lock(); err != nil {
		return fmt.Errorf("lock the routing history: %w", err)
	}
	defer func() { err = errors.Join(err, lock.Unlock()) }()
	merged, err := readHistory(h.path)
	switch {
	case errors.Is(err, errCorrupt):
		merged = entries{}
	case err != nil:
		return fmt.Errorf("read the routing history: %w", err)
	}
	for target, units := range h.recorded {
		for key, ours := range units {
			if !merged[target][key].LastRun.After(ours.LastRun) {
				merged.set(target, key, ours)
			}
		}
	}
	merged.prune(time.Now().Add(-keepUnused))
	if err := writeHistory(h.path, merged); err != nil {
		return fmt.Errorf("write the routing history %s: %w", h.path, err)
	}
	h.entries, h.recorded, h.medians = merged, entries{}, nil
	return nil
}

func (e entries) prune(before time.Time) {
	for target, units := range e {
		for key, known := range units {
			if known.LastRun.Before(before) {
				delete(units, key)
			}
		}
		if len(units) == 0 {
			delete(e, target)
		}
	}
}

func writeHistory(path string, all entries) error {
	data, err := json.Marshal(historyFile{Targets: all})
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".route-*")
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err = errors.Join(err, file.Close()); err == nil {
		err = os.Rename(file.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(file.Name()))
	}
	return nil
}
