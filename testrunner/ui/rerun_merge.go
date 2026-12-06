package testui

import (
	"encoding/json"
	"slices"

	"github.com/flanksource/gavel/testrunner/parsers"
)

// MergeRerunTests overlays rerun results on top of the existing tree.
// Identity is (framework, package_path, suite path, name). Matching tests
// have their top-level flags refreshed to reflect the new attempt, and the
// incoming Attempts slice is appended onto the preserved tree's Attempts.
// Tests that only exist in the incoming snapshot are appended; tests only
// in the preserved tree keep their prior state.
func MergeRerunTests(existing, incoming []parsers.Test) []parsers.Test {
	if len(existing) == 0 {
		return incoming
	}
	if len(incoming) == 0 {
		return existing
	}

	byKey := make(map[string]int, len(existing))
	merged := make([]parsers.Test, 0, len(existing))
	for _, t := range existing {
		if t.PackageInterruption && slices.ContainsFunc(incoming, func(next parsers.Test) bool {
			return next.Framework == t.Framework && next.PackagePath == t.PackagePath && next.Interruption == "" &&
				(next.Passed || next.Failed || next.Skipped || next.Warned)
		}) {
			continue
		}
		byKey[testMergeKey(t)] = len(merged)
		merged = append(merged, t)
	}
	for _, in := range incoming {
		key := testMergeKey(in)
		if idx, ok := byKey[key]; ok {
			merged[idx] = mergeTestNode(merged[idx], in)
		} else {
			merged = append(merged, in)
			byKey[key] = len(merged) - 1
		}
	}
	return merged
}

// mergeTestNode merges a single incoming test into an existing one.
// Top-level state (status flags, duration, output, detail) adopts the most
// recent attempt's values, so existing filters keep working and a retry from a
// fixture step reuses what its steps last recorded.
// Attempts from the incoming test are appended to the existing Attempts so
// history survives.
func mergeTestNode(existing, incoming parsers.Test) parsers.Test {
	merged := existing
	merged.Attempts = append(append(append([]parsers.TestAttempt(nil), existing.Attempts...), replacedFixtureAttempt(existing, incoming)...), incoming.Attempts...)
	// Renumber so Sequence is globally monotonic across the merged history.
	// The runner stamps each attempt with len(existing.Attempts)+1 locally,
	// but a rerun ships a fresh Test whose local count starts from 0, so
	// without this every rerun would re-land as "Attempt 1".
	for i := range merged.Attempts {
		merged.Attempts[i].Sequence = i + 1
	}

	// Reset terminal flags before copying so a passing rerun of a previously
	// failing test is not reported as both passed+failed.
	merged.Passed = false
	merged.Failed = false
	merged.Skipped = false
	merged.Pending = false
	merged.TimedOut = false

	merged.Passed = incoming.Passed
	merged.Failed = incoming.Failed
	merged.Skipped = incoming.Skipped
	merged.Pending = incoming.Pending
	merged.TimedOut = incoming.TimedOut
	merged.Warned = incoming.Warned
	merged.Aborted = incoming.Aborted
	merged.Interruption = incoming.Interruption
	merged.PackageInterruption = incoming.PackageInterruption
	merged.Running = incoming.Running
	merged.Waiting = incoming.Waiting
	merged.Started = incoming.Started
	merged.Progress = incoming.Progress
	merged.Context = incoming.Context
	merged.Detail = incoming.Detail
	merged.FailureDetail = incoming.FailureDetail
	merged.Duration = incoming.Duration
	merged.Message = incoming.Message
	merged.Stdout = incoming.Stdout
	merged.Stderr = incoming.Stderr
	merged.Log = incoming.Log
	merged.Command = incoming.Command
	merged.Summary = incoming.Summary

	// Children: recurse with the same key-based merge.
	merged.Children = MergeRerunTests(existing.Children, incoming.Children)
	return merged
}

// replacedFixtureAttempt is the state a rerun replaces on a fixture node, as
// an attempt: fixture steps stamp no attempts of their own, so without it a
// retry would lose the run it replaced. A node that never ran, or one the
// retry reused instead of running, replaces nothing.
func replacedFixtureAttempt(existing, incoming parsers.Test) []parsers.TestAttempt {
	ran := existing.Passed || existing.Failed || existing.Skipped || existing.TimedOut
	if existing.Framework != parsers.Fixture || !ran || reusedFixtureStep(incoming.Detail) {
		return nil
	}
	attempt := parsers.TestAttempt{
		Duration: existing.Duration, Command: existing.Command, Framework: existing.Framework,
		Passed: existing.Passed, Failed: existing.Failed, Skipped: existing.Skipped, TimedOut: existing.TimedOut,
		Message: existing.Message, Stdout: existing.Stdout, Stderr: existing.Stderr, Log: existing.Log, Detail: existing.Detail,
	}
	if existing.Started != nil {
		attempt.Started = *existing.Started
	}
	return []parsers.TestAttempt{attempt}
}

// reusedFixtureStep reports whether detail, a fixture step's, records that a
// resumed run reused the step instead of running it.
func reusedFixtureStep(detail any) bool {
	if detail == nil {
		return false
	}
	raw, err := json.Marshal(detail)
	if err != nil {
		return false
	}
	var step struct {
		Reused json.RawMessage `json:"reused"`
	}
	return json.Unmarshal(raw, &step) == nil && len(step.Reused) > 0 && string(step.Reused) != "null"
}

func testMergeKey(t parsers.Test) string {
	// Framework + package path + name uniquely identifies a leaf in practice.
	// Children get their own merge via recursive MergeRerunTests, so suite
	// path is not needed here.
	return string(t.Framework) + "\x00" + t.PackagePath + "\x00" + t.Name
}
