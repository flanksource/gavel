package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/verify"
	"github.com/shirou/gopsutil/v4/disk"
)

// RunnerStatus is how busy a runner is, as `gavel __workspace status` prints it.
type RunnerStatus struct {
	CPUs int `json:"cpus,omitempty"`
	// CPUPercent is the share in use of the CPU the runner may use, 100 when all of it is. CPUs rounds a
	// fractional quota up.
	CPUPercent *float64  `json:"cpuPercent,omitempty"`
	Memory     *Capacity `json:"memory,omitempty"`
	// UsageError says why the CPU and memory fields are missing.
	UsageError string `json:"usageError,omitempty"`
	// Disk is the filesystem of the work root.
	Disk       Capacity        `json:"disk"`
	Workspaces []WorkspaceInfo `json:"workspaces"`
	Jobs       []RunnerJob     `json:"jobs"`
	OS         string          `json:"os"`
	Arch       string          `json:"arch"`
	// Slots is the room for one more job: of the repository asked about, else of any without a project limit.
	Slots *slots.Availability `json:"slots,omitempty"`
	// JobSlots is how many of Slots every job takes on a builder, which limits its jobs (BuilderStatus). 0 is a
	// runner whose jobs take as many as they ask for.
	JobSlots int `json:"jobSlots,omitempty"`
	// SlotsError says why Slots is missing.
	SlotsError string `json:"slotsError,omitempty"`
	// Bases are the commits of the repository asked about whose objects the runner retains, so a push on top of
	// one is small.
	Bases []string `json:"bases,omitempty"`
}

// Capacity is how much of a runner's memory or disk is in use.
type Capacity struct {
	Capacity  uint64 `json:"capacityBytes"`
	Used      uint64 `json:"usedBytes"`
	Available uint64 `json:"availableBytes"`
}

// RunnerJob is one job or pool worktree (its ID is pool-<n>) on a runner, as seen when asked: it is no evidence
// that the job ran or how it ended.
type RunnerJob struct {
	ID   string `json:"id"`
	Repo string `json:"repo"`
	// Started is when its latest command did, or when its worktree was added while none has.
	Started time.Time `json:"started"`
	// Running is whether a command runs in it or it is leased now. A job without has yet to start or awaits its
	// release or GC; a pool worktree without is free for the next lease.
	Running bool `json:"running"`
}

// statusRequest asks for a runner's status, with what it holds of Repo when
// that is set. SlotsOnly leaves out the disk, the workspaces, the jobs and the
// CPU and memory use, whose sample takes slots.SampleInterval.
type statusRequest struct {
	Repo      string
	SlotsOnly bool
}

func (w workspaces) status(ctx context.Context, req statusRequest) (status RunnerStatus, err error) {
	repo := req.Repo
	if repo != "" {
		if repo, err = checkedRepo(repo); err != nil {
			return RunnerStatus{}, err
		}
	}
	if req.SlotsOnly {
		status.CPUs, err = slots.EffectiveCPUs()
	} else {
		status, err = w.usage(ctx)
	}
	if err != nil {
		return RunnerStatus{}, err
	}
	status.OS, status.Arch = runtime.GOOS, runtime.GOARCH
	bare := ""
	if repo != "" {
		// A repository never pushed here has no bases, and no project pool yet.
		if _, err = os.Stat(filepath.Join(w.bareRepo(repo), "HEAD")); err == nil {
			bare = w.bareRepo(repo)
			status.Bases, err = offloadBases(ctx, bare)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return RunnerStatus{}, err
		}
	}
	free, err := freeSlots(ctx, bare)
	if err != nil {
		status.SlotsError = err.Error()
		return status, nil
	}
	status.Slots = &free
	return status, nil
}

// usage is a status with only what is in use: CPU, memory, disk, workspaces
// and jobs.
func (w workspaces) usage(ctx context.Context) (RunnerStatus, error) {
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

// freeSlots are what a job could take under this user's ~/.gavel.yaml, in the
// project pool of the bare repository too, which all its worktrees share,
// when bare is set.
func freeSlots(ctx context.Context, bare string) (slots.Availability, error) {
	config, err := verify.LoadGlobalGavelConfig()
	if err != nil {
		return slots.Availability{}, err
	}
	limits, err := config.SlotLimits()
	if err != nil {
		return slots.Availability{}, err
	}
	if bare == "" {
		limits.Project = 0
	}
	return slots.Available(ctx, slots.Request{Limits: limits, WorkDir: bare})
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
		running, err := workspaceBusy(dir)
		if err != nil {
			return nil, err
		}
		repo, started, err := readMarker(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, RunnerJob{ID: filepath.Base(dir), Repo: repo, Started: started, Running: running})
	}
	return jobs, nil
}
