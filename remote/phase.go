package remote

import (
	"fmt"

	"github.com/flanksource/gavel/builder/workspace"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// Phase is one phase of an offloaded run.
type Phase struct {
	Name   string
	Detail string
	// Queue is the place in line during PhaseQueue, nil on a builder that does not tell it.
	Queue *workspace.Queue
}

// The phases of an offloaded run, in order. PhaseQueue can come before
// PhasePrepare and before PhaseRunning.
const (
	PhaseConnect   = "connect"   // dial the runner and handshake; Detail is host:port
	PhaseHandshake = "handshake" // the runner answered; Detail is its gavel version
	PhasePush      = "push"      // push the job's commit to its offload ref
	PhaseSync      = "sync"      // sync the workspace to a runner; Detail is its syncer
	PhaseQueue     = "queue"     // wait for a job slot
	PhasePrepare   = "prepare"   // prepare the workspace on the runner; Detail is what it does, if it says so
	PhaseRunning   = "running"   // the job runs on the runner
	PhaseResult    = "result"    // the result arrived; Detail is its compressed size
	PhaseShutdown  = "shutdown"  // the runner was told to stop the job
	PhaseDone      = "done"
	PhaseFailed    = "failed"
)

func (p Phase) String() string {
	if p.Detail == "" {
		return p.Name
	}
	return p.Name + " " + p.Detail
}

// Sentence says for people what runner does.
func (p Phase) Sentence(runner string) string {
	_, sentence := p.describe(runner)
	return sentence
}

// State is the phase as a testui.RemoteWork's State.
func (p Phase) State() string {
	state, _ := p.describe("")
	return state
}

func (p Phase) describe(runner string) (state, sentence string) {
	switch p.Name {
	case PhaseConnect, PhaseHandshake:
		return testui.RemotePreparing, "Connecting to " + runner
	case PhasePush, PhaseSync:
		return testui.RemotePreparing, "Sending your changes to " + runner
	case PhaseQueue:
		return testui.RemoteQueued, p.waiting(runner)
	case PhasePrepare:
		sentence = "Preparing the workspace on " + runner
		if p.Detail != "" {
			sentence += ": " + p.Detail
		}
		return testui.RemotePreparing, sentence
	case PhaseRunning, PhaseResult, PhaseShutdown:
		return testui.RemoteRunning, "Running on " + runner
	case PhaseDone:
		return testui.RemoteDone, "Finished on " + runner
	case PhaseFailed:
		return testui.RemoteFailed, "Failed on " + runner
	}
	panic(fmt.Sprintf("remote: unknown phase %q", p.Name))
}

func (p Phase) waiting(runner string) string {
	if p.Queue == nil {
		return "Waiting for a free slot on " + runner
	}
	place := "you're next"
	if p.Queue.Ahead > 0 {
		place = fmt.Sprintf("%d ahead of you", p.Queue.Ahead)
	}
	return fmt.Sprintf("Waiting for %s: %d of %d slots busy, %s", runner, p.Queue.Limit, p.Queue.Limit, place)
}
