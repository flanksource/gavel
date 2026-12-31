// Package router schedules one run's test packages and linters over this
// machine and remote runners. It holds the queue: it chooses each shard's
// target and slot count and pushes it there; targets never pull. Its only I/O
// is the history file: targets do the rest.
package router

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Unit is the smallest piece of work a target can be given: one test package
// of one framework, or one linter at one project root.
type Unit struct {
	Kind string // job.KindTest or job.KindLint
	Name string // the framework or linter
	// Path is the package directory or project root, slash-separated and
	// relative to the git root.
	Path string
	// Packages are the directories it covers, spelled as Path is, when Path is
	// not itself the one.
	Packages []string
	// WholeSuites runs every test of a Ginkgo package, not only its specs.
	WholeSuites bool
	// Group is equal for units that one process can run together; units of
	// different groups never share a shard.
	Group string
	// Candidates are the targets it may run on, by name.
	Candidates []string
	// Pinned is set when a rule or --remote chose Candidates: losing the only
	// one then fails the unit rather than running it here.
	Pinned bool
	// Fingerprint identifies the unit's inputs; "" when unknown. A target that
	// last ran the same fingerprint is likely to answer from its cache.
	Fingerprint string
}

// Key identifies the unit within a repository.
func (u Unit) Key() string { return u.Kind + "|" + u.Name + "|" + u.Path }

// Shard is one push: units of one group, run together on one target.
type Shard struct {
	ID     int
	Units  []Unit
	Target string
	// Slots is how many of the target's slots the shard may take.
	Slots int
	// Reason says why Target was chosen, for progress output.
	Reason string
}

// Load is a target's room for work.
type Load struct {
	// Slots is how many shards' worth of slots it has in all, Free how many
	// are free now.
	Slots, Free int
	// PerShard is how many slots every shard takes, whatever its size, on a
	// target that runs each as one job of a fixed size. 0 lets the router choose.
	PerShard int
	// OS and Arch are its GOOS and GOARCH.
	OS, Arch string
}

func (l Load) check() error {
	if l.Slots < 1 {
		return fmt.Errorf("reports %d slots", l.Slots)
	}
	return nil
}

// Target runs shards.
type Target interface {
	Name() string
	// Load reads the target's room. An error means the target is lost, except
	// ErrAway once it is open.
	Load(ctx context.Context) (Load, error)
	// Open prepares the target to run shards, such as by syncing the source. It
	// is called once, before the first Run. An error means the target is lost.
	Open(ctx context.Context) error
	// OpenCost estimates how long Open takes.
	OpenCost() time.Duration
	// Run runs a shard until it finishes, reporting its test failures and
	// violations elsewhere: a nil error means every unit ran, whatever its
	// outcome. ErrBusy and a *LostError put the units back in the queue, and a
	// *UnfitError those it names; any other error is final for them.
	Run(ctx context.Context, shard Shard) (Report, error)
}

// Report is what a finished shard took.
type Report struct {
	// Durations is each unit's own time by Unit.Key. Units answered from a
	// cache are left out.
	Durations map[string]time.Duration
	// Uncached are the Unit.Keys that no cache answers next time although they
	// ran, such as packages with failed tests.
	Uncached []string
}

// ErrAway is a Load that did not get through to a target that may answer again.
// An open target then keeps its last known room, without new work, until a
// later Load succeeds or fails with another error.
var ErrAway = errors.New("target does not answer")

// ErrBusy is a target that had no free slot when the shard arrived; nothing ran.
var ErrBusy = errors.New("target has no free slot")

// LostError is a target that can take no more work this run: it could not be
// reached or synced, or went away with a shard on it.
type LostError struct {
	Target string
	// Stage is what failed: connect, sync or run.
	Stage string
	Err   error
}

func (e *LostError) Error() string { return fmt.Sprintf("%s: %s: %v", e.Target, e.Stage, e.Err) }
func (e *LostError) Unwrap() error { return e.Err }

// UnfitError is a finished shard some of whose units the target cannot run at
// all, such as linters it does not have. Those go back in the queue for the
// unit's other candidates; the shard's other units are done.
type UnfitError struct {
	Units []string // by Unit.Key
	Err   error
}

func (e *UnfitError) Error() string { return e.Err.Error() }
func (e *UnfitError) Unwrap() error { return e.Err }
