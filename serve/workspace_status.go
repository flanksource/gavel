package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/slots"
	"github.com/shirou/gopsutil/v4/disk"
)

// RunnerStatus is how busy a runner is, as `gavel __workspace status` prints it.
type RunnerStatus struct {
	CPUs int `json:"cpus,omitempty"`
	// CPUPercent is the share of CPUs in use, 100 when all of them are.
	CPUPercent *float64  `json:"cpuPercent,omitempty"`
	Memory     *Capacity `json:"memory,omitempty"`
	// UsageError says why the CPU and memory fields are missing.
	UsageError string `json:"usageError,omitempty"`
	// Disk is the filesystem of the work root.
	Disk       Capacity        `json:"disk"`
	Workspaces []WorkspaceInfo `json:"workspaces"`
	Jobs       []RunnerJob     `json:"jobs"`
}

// Capacity is how much of a runner's memory or disk is in use.
type Capacity struct {
	Capacity  uint64 `json:"capacityBytes"`
	Used      uint64 `json:"usedBytes"`
	Available uint64 `json:"availableBytes"`
}

// RunnerJob is one job on a runner. One that is not Running has finished and waits for its release or GC.
type RunnerJob struct {
	ID   string `json:"id"`
	Repo string `json:"repo"`
	// Started is when its latest command did.
	Started time.Time `json:"started"`
	Running bool      `json:"running"`
}

func (w workspaces) status(ctx context.Context) (RunnerStatus, error) {
	status := usageStatus(slots.SampleUsage(ctx, slots.SampleInterval))
	space, err := disk.UsageWithContext(ctx, w.workRoot)
	if err != nil {
		return RunnerStatus{}, fmt.Errorf("disk usage of %s: %w", w.workRoot, err)
	}
	status.Disk = Capacity{Capacity: space.Total, Used: space.Used, Available: space.Free}
	if status.Workspaces, err = w.list(""); err != nil {
		return RunnerStatus{}, err
	}
	status.Jobs, err = w.jobs()
	return status, err
}

// usageStatus is a status with only CPU and memory, or why they could not be measured: a sandboxed runner may
// not see its own limits, and still has a disk and jobs to report.
func usageStatus(usage slots.Usage, err error) RunnerStatus {
	if err != nil {
		return RunnerStatus{UsageError: err.Error()}
	}
	return RunnerStatus{
		CPUs: usage.CPUs, CPUPercent: &usage.CPUPercent,
		Memory: &Capacity{Capacity: usage.Memory, Used: usage.MemoryUsed, Available: usage.Memory - usage.MemoryUsed},
	}
}

// jobs is every job on the runner, leaving out one released meanwhile.
func (w workspaces) jobs() ([]RunnerJob, error) {
	dirs, err := markedDirs(filepath.Join(w.workRoot, jobsDir), jobIDPattern, "")
	if err != nil {
		return nil, err
	}
	jobs := make([]RunnerJob, 0, len(dirs))
	for _, dir := range dirs {
		running, err := jobRunning(dir)
		if err != nil {
			return nil, err
		}
		marker, err := os.Stat(filepath.Join(dir, workspaceMarker))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		repo, _ := workspaceRepo(dir)
		jobs = append(jobs, RunnerJob{ID: filepath.Base(dir), Repo: repo, Started: marker.ModTime().UTC().Truncate(time.Second), Running: running})
	}
	return jobs, nil
}

// jobRunning reports whether a command holds the job in dir, without creating the lock of one that never ran any.
func jobRunning(dir string) (bool, error) {
	if _, err := os.Stat(workspaceLockPath(dir, execLock)); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return workspaceBusy(dir)
}
