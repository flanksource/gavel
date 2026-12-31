// Package fixturerun runs a whole fixture on a remote runner detached from the
// host: `gavel __fixture-run start` launches a supervisor in its own session
// that runs `gavel fixtures --ui` on the runner's loopback and keeps a run
// record under the runner workspace, so the run outlives the exec session and
// the host process that started it. The host reaches its UI through the
// runner's Dial (runner.ForwardUI).
package fixturerun

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Command is the hidden gavel command that starts, supervises, lists and
// stops detached fixture runs on a runner.
const Command = "__fixture-run"

// RecordsDir is where a workspace's run records live, below its source dir.
func RecordsDir(sourceDir string) string { return path.Join(sourceDir, ".gavel", "remote-runs") }

// Run states, derived when a record is read.
const (
	// StateStarting is a live supervisor whose UI has not announced its port.
	StateStarting = "starting"
	// StateRunning is a live supervisor serving the fixture's UI; the fixture
	// may have finished and still be serving its result.
	StateRunning = "running"
	// StateExited is a run whose fixture process exited (ExitCode).
	StateExited = "exited"
	// StateLost is a run whose supervisor is gone without recording an exit
	// (the container or pod restarted, or it was killed).
	StateLost = "lost"
)

// Record is one detached fixture run: its supervisor's pid, the port its UI
// serves on the runner's loopback, its log and private dir.
type Record struct {
	ID       string     `json:"id"`
	Fixture  string     `json:"fixture,omitempty"`
	Dir      string     `json:"dir,omitempty"`
	PID      int        `json:"pid"`
	Port     int        `json:"port,omitempty"`
	Log      string     `json:"log,omitempty"`
	Private  string     `json:"private,omitempty"`
	Started  time.Time  `json:"started"`
	Exited   *time.Time `json:"exited,omitempty"`
	ExitCode *int       `json:"exitCode,omitempty"`
	Error    string     `json:"error,omitempty"`
	State    string     `json:"state,omitempty"`
}

// state is the record's state given whether its supervisor is alive.
func (r Record) state(alive func(Record) bool) string {
	switch {
	case r.ExitCode != nil || r.Error != "":
		return StateExited
	case r.PID <= 0 || !alive(r):
		return StateLost
	case r.Port > 0:
		return StateRunning
	}
	return StateStarting
}

func validID(id string) error {
	if id == "" || id != filepath.Base(id) || strings.HasPrefix(id, ".") {
		return fmt.Errorf("run id %q must be a plain file name that does not start with a dot", id)
	}
	return nil
}

func recordPath(dir, id string) string { return filepath.Join(dir, id+".json") }

// WriteRecord replaces the run's record in dir atomically.
func WriteRecord(dir string, r Record) error {
	if err := validID(r.ID); err != nil {
		return err
	}
	r.State = ""
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("encode run record %s: %w", r.ID, err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create run records dir: %w", err)
	}
	tmp := recordPath(dir, "."+r.ID+".tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write run record %s: %w", r.ID, err)
	}
	return os.Rename(tmp, recordPath(dir, r.ID))
}

// ReadRecord reads one run's record with its state.
func ReadRecord(dir, id string, alive func(Record) bool) (Record, error) {
	if err := validID(id); err != nil {
		return Record{}, err
	}
	data, err := os.ReadFile(recordPath(dir, id))
	if err != nil {
		return Record{}, fmt.Errorf("read run record %s: %w", id, err)
	}
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return Record{}, fmt.Errorf("decode run record %s: %w", id, err)
	}
	r.State = r.state(alive)
	return r, nil
}

// ReadRecords reads every run record in dir, newest first; a dir that does
// not exist holds none.
func ReadRecords(dir string, alive func(Record) bool) ([]Record, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read run records: %w", err)
	}
	var records []Record
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if entry.IsDir() || !ok || strings.HasPrefix(id, ".") {
			continue
		}
		r, err := ReadRecord(dir, id, alive)
		if err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	slices.SortFunc(records, func(a, b Record) int { return b.Started.Compare(a.Started) })
	return records, nil
}

// Select is the run id names among records, the newest without one.
func Select(records []Record, id string) (Record, error) {
	if len(records) == 0 {
		return Record{}, fmt.Errorf("no detached fixture runs on this runner workspace")
	}
	if id == "" {
		newest := slices.MaxFunc(records, func(a, b Record) int { return a.Started.Compare(b.Started) })
		return newest, nil
	}
	ids := make([]string, len(records))
	for i, r := range records {
		if r.ID == id {
			return r, nil
		}
		ids[i] = r.ID
	}
	return Record{}, fmt.Errorf("no detached fixture run %q (runs: %s)", id, strings.Join(ids, ", "))
}
