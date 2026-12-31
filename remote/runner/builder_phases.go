package runner

import (
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/builder/client"
	builderapi "github.com/flanksource/gavel/builder/workspace"
	"github.com/flanksource/gavel/remote"
)

// queueNotice starts the line of a request's log in which a builder says that
// the request waits for a job slot. One that does not tell the place in line
// (builderapi.Queue) says so there alone.
const queueNotice = "Waiting for a free job slot"

// builderPhases turns what a builder says of a request into phases, each
// reported once.
type builderPhases struct {
	report func(remote.Phase)
	// running is the phase the request is in once its command runs.
	running string
	// patience is how long a wait must last that only a job's state tells of:
	// every job is queued for a moment.
	patience time.Duration

	mu      sync.Mutex
	last    remote.Phase
	pending *time.Timer // of later
}

func (b *builderPhases) enter(phase remote.Phase) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.enterLocked(phase)
}

func (b *builderPhases) enterLocked(phase remote.Phase) {
	b.dropPending()
	if reflect.DeepEqual(phase, b.last) {
		return
	}
	b.last = phase
	b.report(phase)
}

func (b *builderPhases) dropPending() {
	if b.pending != nil {
		b.pending.Stop()
		b.pending = nil
	}
}

// later enters phase after pause, unless something else is known of the request
// by then.
func (b *builderPhases) later(pause time.Duration, phase remote.Phase) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.last.Name == phase.Name {
		return
	}
	b.dropPending()
	var timer *time.Timer
	timer = time.AfterFunc(pause, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.pending == timer {
			b.enterLocked(phase)
		}
	})
	b.pending = timer
}

func (b *builderPhases) queue(place builderapi.Queue) {
	if place.Over {
		b.enter(remote.Phase{Name: remote.PhasePrepare})
		return
	}
	b.enter(remote.Phase{Name: remote.PhaseQueue, Queue: &place})
}

// notice reports whether a line of the log is the builder's word that the
// request waits, which is said as a phase instead.
func (b *builderPhases) notice(line string) bool {
	b.mu.Lock()
	runs := b.last.Name == remote.PhaseRunning
	b.mu.Unlock()
	if runs || !strings.HasPrefix(line, queueNotice) {
		return false
	}
	// A builder that tells the place in line does so at the same time.
	b.later(b.patience/6, remote.Phase{Name: remote.PhaseQueue})
	return true
}

// maxPhaseDetail is how many characters of a line of the log a phase shows.
const maxPhaseDetail = 120

// progress reads a line of the log of a workspace that is being made: any but
// the notice comes after the wait, and says what the builder does. It can come
// from the repository's own preparation.
func (b *builderPhases) progress(line string) {
	line = strings.TrimSpace(line)
	if line == "" || b.notice(line) {
		return
	}
	detail := []rune(logger.StripSecretsFromCommand(line))
	if len(detail) > maxPhaseDetail {
		detail = append(detail[:maxPhaseDetail], '…')
	}
	b.enter(remote.Phase{Name: remote.PhasePrepare, Detail: string(detail)})
}

func (b *builderPhases) state(job client.Job) {
	switch job.State {
	case client.StateQueued:
		if job.Queue != nil {
			b.queue(*job.Queue)
			return
		}
		b.later(b.patience, remote.Phase{Name: remote.PhaseQueue})
	case client.StatePreparing:
		b.enter(remote.Phase{Name: remote.PhasePrepare})
	case client.StateRunning:
		b.enter(remote.Phase{Name: b.running})
	}
}

func (b *builderPhases) end() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.dropPending()
}
