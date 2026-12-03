package main

import (
	"slices"
	"sync"
	"time"

	"github.com/flanksource/gavel/testrunner/parsers"
)

// extraTestSlot holds the tests a run shows beside the testrunner's own:
// pre/post hook pseudo-tests, and one `remote:<runner>` node per offloaded
// job. The recorder tee prepends them to every testrunner update, so hooks
// and remote results stay visible once real tests start streaming.
type extraTestSlot struct {
	mu     sync.Mutex
	hooks  []parsers.Test
	remote []parsers.Test
}

var extraTests extraTestSlot

// appendRunningHook adds a hook pseudo-test in the running (Pending) state and
// returns its index so finishHook can flip it to passed or failed.
func (s *extraTestSlot) appendRunningHook(phase, name, run string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hooks = append(s.hooks, parsers.Test{
		Name:      name,
		Package:   "hook:" + phase,
		Framework: parsers.Framework("hook"),
		Command:   run,
		Pending:   true,
	})
	return len(s.hooks) - 1
}

// finishHook flips the hook at idx from Pending to Passed or Failed, recording
// its duration and captured output.
func (s *extraTestSlot) finishHook(idx int, dur time.Duration, output string, runErr error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if idx < 0 || idx >= len(s.hooks) {
		return
	}
	t := &s.hooks[idx]
	t.Pending = false
	t.Duration = dur
	t.Stdout = output
	if runErr != nil {
		t.Failed = true
		t.Message = runErr.Error()
	} else {
		t.Passed = true
	}
}

// setRemote replaces the remote node with node's name, or appends it.
func (s *extraTestSlot) setRemote(node parsers.Test) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := slices.IndexFunc(s.remote, func(t parsers.Test) bool { return t.Name == node.Name }); i >= 0 {
		s.remote[i] = node
		return
	}
	s.remote = append(s.remote, node)
}

// merge returns a new slice with the hooks, then the remote nodes, before batch.
func (s *extraTestSlot) merge(batch []parsers.Test) []parsers.Test {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.hooks)+len(s.remote) == 0 {
		return batch
	}
	merged := make([]parsers.Test, 0, len(s.hooks)+len(s.remote)+len(batch))
	merged = append(merged, s.hooks...)
	merged = append(merged, s.remote...)
	return append(merged, batch...)
}

func (s *extraTestSlot) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hooks, s.remote = nil, nil
}

// publishHookSnapshotToUI flushes the extra tests to the UI directly via
// SetResults. Used before testrunner.Run starts streaming (when no real tests
// have arrived yet) and as a last-ditch flush on hook failure.
func publishHookSnapshotToUI() {
	if uiServer == nil {
		return
	}
	uiServer.SetResults(extraTests.merge(nil))
}
