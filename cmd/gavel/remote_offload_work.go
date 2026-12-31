package main

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/router"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// remoteStatus says what one piece of a run's remote work does, each change
// once: in its task, in a line of the log without progress display, and in the
// run's live page and saved snapshot.
type remoteStatus struct {
	offload *remoteOffload
	task    *clickytask.Task
	about   string // what the work is, for the line

	mu     sync.Mutex
	work   testui.RemoteWork
	waited time.Duration // for slots
	// measured is whether its job told what it used in all.
	measured bool
	meterID  string // of its AI use, in the run's meter
	// saidPreparing is when a line of the log last told what its machine prepares.
	saidPreparing time.Time
}

// sayPreparingEvery keeps the log short while a machine prepares for long, such
// as for an image that it downloads.
const sayPreparingEvery = 30 * time.Second

func (s *remoteStatus) phase(phase remote.Phase) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sentence := phase.Sentence(machineName(s.work.Runner))
	if sentence == s.work.Message {
		return
	}
	if state := phase.State(); state != s.work.State {
		if s.work.State == testui.RemoteQueued {
			s.waited += time.Since(s.work.Since)
			s.offload.noteWait(slotWait{target: s.work.Runner, length: s.waited})
		}
		s.work.State, s.work.Since = state, time.Now().UTC()
	}
	s.work.Message, s.work.Queue = sentence, phase.Queue
	if phase.Name == remote.PhaseDone {
		s.task.SetDescription("") // its name says how it ended
	} else {
		s.task.SetDescription(sentence)
	}
	if phase.Name != remote.PhasePrepare {
		s.saidPreparing = time.Time{}
		sayRemote(sentence, s.about)
	} else if time.Since(s.saidPreparing) >= sayPreparingEvery {
		s.saidPreparing = time.Now()
		sayRemote(sentence, s.about)
	}
	s.offload.setWork(s.work)
}

// machineName is a target of the router as people call it.
func machineName(target string) string {
	if target == verify.LocalRunner {
		return "this machine"
	}
	return target
}

// placed says which shard the work became.
func (s *remoteStatus) placed(route int, about string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.work.Route, s.about = route, about
}

// sayRemote logs what a task shows when progress display is off.
func sayRemote(sentence, about string) {
	if !clicky.Flags.NoProgress {
		return
	}
	if about != "" {
		sentence += " (" + about + ")"
	}
	logger.Infof("%s", sentence)
}

func (s *remoteStatus) startedJob(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.work.Job = id
	s.publish()
}

// end is the work's final state. Work a runner had no slot for did not start.
func (s *remoteStatus) end(err error) {
	var unfit *router.UnfitError
	switch {
	case errors.Is(err, router.ErrBusy):
		s.offload.dropWork(s.work.ID)
	case err != nil && !errors.As(err, &unfit):
		s.phase(remote.Phase{Name: remote.PhaseFailed})
	default:
		s.phase(remote.Phase{Name: remote.PhaseDone})
	}
}

// slotWait is how long one piece of work waited for slots of target.
type slotWait struct {
	target string
	length time.Duration
}

func (o *remoteOffload) noteWait(wait slotWait) {
	o.workMu.Lock()
	defer o.workMu.Unlock()
	if wait.length > o.longestWait.length {
		o.longestWait = wait
	}
}

// waitedFor says how much of the run's time went by in line for a slot, of the
// work that waited longest: pieces of work wait at the same time.
func (o *remoteOffload) waitedFor() string {
	if o == nil {
		return ""
	}
	o.workMu.Lock()
	defer o.workMu.Unlock()
	length := o.longestWait.length.Round(time.Second)
	if length < time.Second {
		return ""
	}
	return fmt.Sprintf("%s of it waiting for a free slot on %s", length, machineName(o.longestWait.target))
}

// setWork replaces the work with this ID, or adds it.
func (o *remoteOffload) setWork(work testui.RemoteWork) {
	o.workMu.Lock()
	defer o.workMu.Unlock()
	if i := slices.IndexFunc(o.work, func(w testui.RemoteWork) bool { return w.ID == work.ID }); i >= 0 {
		o.work[i] = work
	} else {
		o.work = append(o.work, work)
	}
	o.publishWork()
}

func (o *remoteOffload) dropWork(id string) {
	o.workMu.Lock()
	defer o.workMu.Unlock()
	o.work = slices.DeleteFunc(o.work, func(w testui.RemoteWork) bool { return w.ID == id })
	o.publishWork()
}

// publishWork needs workMu, or an older list could come last.
func (o *remoteOffload) publishWork() {
	if o.ui != nil {
		o.ui.SetRemoteWork(o.work)
	}
}

func (o *remoteOffload) remoteWork() []testui.RemoteWork {
	o.workMu.Lock()
	defer o.workMu.Unlock()
	return slices.Clone(o.work)
}
