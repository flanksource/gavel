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
	remote []remoteTests
}

// remoteTests are the latest tests of one part of a runner's work: a job or a
// shard. A runner's parts show under one node.
type remoteTests struct {
	runner, part string
	tests        []parsers.Test
	// settled says that tests are the part's result.
	settled bool
	// packages are what a routed shard was given of the run's own packages, which
	// are in the repository at root.
	packages map[packageRef]bool
	root     string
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

// setRemote replaces the tests of a part of a runner's work, or adds them. A
// part keeps the packages it was first given.
func (s *extraTestSlot) setRemote(part remoteTests) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := slices.IndexFunc(s.remote, func(t remoteTests) bool { return t.runner == part.runner && t.part == part.part }); i >= 0 {
		part.packages, part.root = s.remote[i].packages, s.remote[i].root
		s.remote[i] = part
		return
	}
	s.remote = append(s.remote, part)
}

// dropRemote forgets a part whose work goes elsewhere.
func (s *extraTestSlot) dropRemote(runner, part string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.remote = slices.DeleteFunc(s.remote, func(t remoteTests) bool { return t.runner == runner && t.part == part })
}

// remoteTestTrees are the parts as one remote:<runner> node per runner, in the
// order the runners first appear.
func remoteTestTrees(parts []remoteTests) []parsers.Test {
	var runners []string
	tests := map[string][]parsers.Test{}
	for _, part := range parts {
		runners = appendNew(runners, part.runner)
		tests[part.runner] = append(tests[part.runner], part.tests...)
	}
	var trees []parsers.Test
	for _, runner := range runners {
		trees = append(trees, remoteTestTree(runner, tests[runner]))
	}
	return trees
}

// merge returns a new slice with the hooks, then the remote nodes, before batch.
func (s *extraTestSlot) merge(batch []parsers.Test) []parsers.Test {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.hooks)+len(s.remote) == 0 {
		return batch
	}
	merged := make([]parsers.Test, 0, len(s.hooks)+len(s.remote)+len(batch))
	remote, batch := handedOut(s.remote, batch)
	merged = append(merged, s.hooks...)
	merged = append(merged, remoteTestTrees(remote)...)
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
