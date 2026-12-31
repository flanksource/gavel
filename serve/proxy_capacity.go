package serve

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/flanksource/gavel/builder/workspace"
	"github.com/flanksource/gavel/slots"
	"github.com/gliderlabs/ssh"
)

// BuilderStatus is a builder's room as gavel counts it. A builder limits how
// many jobs run, and all jobs of an organization share its CPUs, while gavel
// counts slots of one CPU each. So every job there is JobSlots slots wide, the
// CPUs that are left for each when all of its jobs run, and at least 1: a free
// slot is always part of a job that can start.
func BuilderStatus(c workspace.Capacity) (RunnerStatus, error) {
	if c.Slots.Limit < 1 {
		return RunnerStatus{}, fmt.Errorf("the builder runs no jobs of %s: its limit is %d", c.Org, c.Slots.Limit)
	}
	cpus := float64(c.Host.CPUs)
	if c.CPUs > 0 {
		cpus = min(cpus, c.CPUs)
	}
	share := max(1, int(cpus)/c.Slots.Limit)
	return RunnerStatus{
		OS: c.OS, Arch: c.Arch, Bases: c.Bases, CPUs: int(math.Ceil(cpus)), JobSlots: share,
		Slots:  &slots.Availability{Limit: c.Slots.Limit * share, Free: c.Slots.Free() * share},
		Memory: &Capacity{Capacity: c.Host.MemoryBytes, Used: c.Host.MemoryBytes - c.Host.MemoryAvailableBytes, Available: c.Host.MemoryAvailableBytes},
	}, nil
}

func (p *runnerProxy) handleCapacity(sess ssh.Session, req workspace.Request) int {
	capacity, err := workspace.Client{Socket: p.socket, Fingerprint: req.Fingerprint}.Capacity(sess.Context(), req.Repo)
	if err != nil {
		fmt.Fprintln(sess.Stderr(), capacityError(err))
		return 1
	}
	status, err := BuilderStatus(capacity)
	if err == nil {
		err = json.NewEncoder(sess).Encode(status)
	}
	if err != nil {
		fmt.Fprintln(sess.Stderr(), err)
		return 1
	}
	return 0
}

// capacityError says so when the broker behind this gavel predates capacity,
// which an update of gavel does not change.
func capacityError(err error) error {
	if errors.Is(err, workspace.ErrOutdated) {
		return fmt.Errorf("the gavel-proxy here cannot report its free job slots: update gavel-proxy, not gavel: %w", err)
	}
	return err
}
