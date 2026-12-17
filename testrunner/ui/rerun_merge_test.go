package testui

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/flanksource/gavel/testrunner/parsers"
)

func TestMergeRerunTestsAppendsAttemptsToMatchingLeaves(t *testing.T) {
	existing := []parsers.Test{{
		Framework:   parsers.GoTest,
		PackagePath: "./pkg/a",
		Name:        "TestFoo",
		Failed:      true,
		Message:     "assertion failed",
		Attempts: []parsers.TestAttempt{{
			Sequence: 1,
			RunKind:  "initial",
			Failed:   true,
			Message:  "assertion failed",
		}},
	}}
	incoming := []parsers.Test{{
		Framework:   parsers.GoTest,
		PackagePath: "./pkg/a",
		Name:        "TestFoo",
		Passed:      true,
		Attempts: []parsers.TestAttempt{{
			Sequence: 1,
			RunKind:  "rerun",
			Passed:   true,
		}},
	}}

	merged := MergeRerunTests(existing, incoming, RerunMergeOptions{})
	if len(merged) != 1 {
		t.Fatalf("want 1 merged test, got %d", len(merged))
	}
	got := merged[0]
	if !got.Passed || got.Failed {
		t.Error("top-level flags should reflect latest attempt (passed)")
	}
	if len(got.Attempts) != 2 {
		t.Fatalf("want 2 attempts after rerun merge, got %d", len(got.Attempts))
	}
	if got.Attempts[0].RunKind != "initial" || got.Attempts[1].RunKind != "rerun" {
		t.Errorf("attempt order wrong: got %+v", got.Attempts)
	}
	if got.Attempts[0].Sequence != 1 || got.Attempts[1].Sequence != 2 {
		t.Errorf("attempt sequence should be renumbered globally, got %d and %d",
			got.Attempts[0].Sequence, got.Attempts[1].Sequence)
	}
}

func TestMergeRerunTestsRenumbersAcrossMultipleReruns(t *testing.T) {
	// Simulate a 3-attempt history (initial + 2 reruns). Each rerun ships
	// an attempt with Sequence=1 because the runner stamps locally; the
	// merge must hand back a 1/2/3 monotonic sequence.
	history := []parsers.Test{{
		Framework: parsers.GoTest, PackagePath: "./pkg/a", Name: "Test",
		Passed:   false,
		Failed:   true,
		Attempts: []parsers.TestAttempt{{Sequence: 1, RunKind: "initial", Failed: true}},
	}}
	rerunOne := []parsers.Test{{
		Framework: parsers.GoTest, PackagePath: "./pkg/a", Name: "Test",
		Failed:   true,
		Attempts: []parsers.TestAttempt{{Sequence: 1, RunKind: "rerun", Failed: true}},
	}}
	rerunTwo := []parsers.Test{{
		Framework: parsers.GoTest, PackagePath: "./pkg/a", Name: "Test",
		Passed:   true,
		Attempts: []parsers.TestAttempt{{Sequence: 1, RunKind: "rerun", Passed: true}},
	}}

	afterOne := MergeRerunTests(history, rerunOne, RerunMergeOptions{})
	afterTwo := MergeRerunTests(afterOne, rerunTwo, RerunMergeOptions{})

	atts := afterTwo[0].Attempts
	if len(atts) != 3 {
		t.Fatalf("want 3 attempts after 2 reruns, got %d", len(atts))
	}
	for i, a := range atts {
		if a.Sequence != i+1 {
			t.Errorf("attempt %d: want Sequence %d, got %d", i, i+1, a.Sequence)
		}
	}
}

func TestMergeRerunTestsAppendsUnknownTests(t *testing.T) {
	existing := []parsers.Test{{Framework: parsers.GoTest, PackagePath: "./pkg/a", Name: "Keep", Passed: true}}
	incoming := []parsers.Test{{Framework: parsers.GoTest, PackagePath: "./pkg/a", Name: "Brand new", Failed: true}}

	merged := MergeRerunTests(existing, incoming, RerunMergeOptions{})
	if len(merged) != 2 {
		t.Fatalf("want 2 tests after merge (1 kept + 1 appended), got %d", len(merged))
	}
	if merged[0].Name != "Keep" || merged[1].Name != "Brand new" {
		t.Errorf("order wrong: %v, %v", merged[0].Name, merged[1].Name)
	}
}

func TestMergeRerunTestsRecursesIntoChildren(t *testing.T) {
	existing := []parsers.Test{{
		Framework:   parsers.Ginkgo,
		PackagePath: "./pkg/b",
		Name:        "Suite",
		Children: []parsers.Test{
			{Framework: parsers.Ginkgo, PackagePath: "./pkg/b", Name: "spec1", Failed: true,
				Attempts: []parsers.TestAttempt{{Sequence: 1, Failed: true}}},
		},
	}}
	incoming := []parsers.Test{{
		Framework:   parsers.Ginkgo,
		PackagePath: "./pkg/b",
		Name:        "Suite",
		Children: []parsers.Test{
			{Framework: parsers.Ginkgo, PackagePath: "./pkg/b", Name: "spec1", Passed: true,
				Attempts: []parsers.TestAttempt{{Sequence: 1, Passed: true}}},
		},
	}}

	merged := MergeRerunTests(existing, incoming, RerunMergeOptions{})
	if len(merged) != 1 || len(merged[0].Children) != 1 {
		t.Fatalf("expected one suite with one spec, got %+v", merged)
	}
	spec := merged[0].Children[0]
	if !spec.Passed || spec.Failed {
		t.Error("child spec should reflect latest attempt (passed)")
	}
	if len(spec.Attempts) != 2 {
		t.Errorf("want 2 attempts on child spec, got %d", len(spec.Attempts))
	}
}

func TestMergeRerunTestsKeepsPackageInterruptionAfterFocusedRerun(t *testing.T) {
	interruption := parsers.Test{
		Framework: parsers.GoTest, PackagePath: "./pkg/a", Name: "go Interrupted",
		Failed: true, PackageInterruption: true, Interruption: "host-swapping",
	}
	passed := parsers.Test{Framework: parsers.GoTest, PackagePath: interruption.PackagePath, Name: "TestOne", Passed: true}

	got := MergeRerunTests([]parsers.Test{interruption}, []parsers.Test{passed}, RerunMergeOptions{})
	if want := []parsers.Test{interruption, passed}; !reflect.DeepEqual(got, want) {
		t.Fatalf("focused rerun returned %#v, want %#v", got, want)
	}
}

func TestMergeRerunTestsClearsOnlyCompletedWholePackageInterruptions(t *testing.T) {
	const workDir = "/workspace"
	interruption := parsers.Test{
		Framework: parsers.Vitest, PackagePath: "./web", Name: "vitest Interrupted",
		Failed: true, PackageInterruption: true, Interruption: "host-swapping",
	}
	passed := parsers.Test{Framework: parsers.Vitest, PackagePath: "web", Name: "test one", Passed: true}
	failed := parsers.Test{Framework: parsers.Vitest, PackagePath: "web", Name: "test two", Failed: true}
	interrupted := failed
	interrupted.Interruption = interruption.Interruption
	timedOut := failed
	timedOut.TimedOut = true
	cached := passed
	cached.Cached = true
	otherRoot := passed
	otherRoot.WorkDir = "/other-workspace"

	for _, tc := range []struct {
		name      string
		leaves    []parsers.Test
		keepsMark bool
	}{
		{name: "nested completed package with an ordinary test failure", leaves: []parsers.Test{passed, failed}},
		{name: "a passed test alongside an interruption", leaves: []parsers.Test{passed, interrupted}, keepsMark: true},
		{name: "a passed test alongside a timeout", leaves: []parsers.Test{passed, timedOut}, keepsMark: true},
		{name: "only cached results", leaves: []parsers.Test{cached}, keepsMark: true},
		{name: "only results from another root", leaves: []parsers.Test{otherRoot}, keepsMark: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			incoming := []parsers.Test{{Name: "example.test.ts", Children: tc.leaves}}
			got := MergeRerunTests([]parsers.Test{interruption}, incoming, RerunMergeOptions{WholePackages: true, WorkDir: workDir})
			if kept := slices.ContainsFunc(got, func(test parsers.Test) bool { return test.PackageInterruption }); kept != tc.keepsMark {
				t.Fatalf("kept package marker = %v, want %v", kept, tc.keepsMark)
			}
		})
	}
}

// A retry from a fixture step reads the run on screen, so what the step last
// recorded must replace what it recorded before.
func TestMergeRerunTestsTakesTheLatestAttemptsStateAndDetail(t *testing.T) {
	started := time.Now()
	existing := []parsers.Test{{
		Framework: parsers.Fixture, Name: "summary", Failed: true, Aborted: true, Running: true, Waiting: true, Started: &started,
		Detail: map[string]any{"outputs": "old"}, Context: "old", FailureDetail: &parsers.FailureDetail{}, Progress: &parsers.TestProgress{},
	}}
	incoming := parsers.Test{Framework: parsers.Fixture, Name: "summary", Warned: true, Detail: map[string]any{"outputs": "new"}, Context: "new"}
	want := incoming
	want.Attempts = []parsers.TestAttempt{{Sequence: 1, Started: started, Framework: parsers.Fixture, Failed: true, Detail: map[string]any{"outputs": "old"}}}

	if got := MergeRerunTests(existing, []parsers.Test{incoming}, RerunMergeOptions{}); !reflect.DeepEqual(got, []parsers.Test{want}) {
		t.Fatalf("merged = %#v\nwant %#v", got, want)
	}
}

// A fixture step records no attempts of its own, so a retry keeps the state it
// replaces — verdict, output and detail — as an earlier attempt, once per
// rerun. A step the retry reused, or one that never ran, adds none.
func TestMergeRerunTestsKeepsAFixtureStepsReplacedStateAsAnAttempt(t *testing.T) {
	step := func(name string, detail any, failed, passed bool) parsers.Test {
		return parsers.Test{Framework: parsers.Fixture, Name: name, Failed: failed, Passed: passed, Message: name + " message", Log: name + " log", Detail: detail}
	}
	ran := step("ran", map[string]any{"outputs": "first"}, true, false)
	reused := step("reused", map[string]any{"outputs": "kept"}, false, true)
	notRun := step("not-run", nil, false, false)
	notRun.Pending = true
	existing := []parsers.Test{ran, reused, notRun}
	incoming := []parsers.Test{
		{Framework: parsers.Fixture, Name: "ran", Running: true, Detail: map[string]any{"outputs": "second"}},
		{Framework: parsers.Fixture, Name: "reused", Passed: true, Detail: json.RawMessage(`{"outputs":"kept","reused":{"step":"reused","from":"ran"}}`)},
		{Framework: parsers.Fixture, Name: "not-run", Running: true},
	}

	merged := MergeRerunTests(existing, incoming, RerunMergeOptions{})

	attempts := [][]parsers.TestAttempt{merged[0].Attempts, merged[1].Attempts, merged[2].Attempts}
	want := [][]parsers.TestAttempt{
		{{Sequence: 1, Framework: parsers.Fixture, Failed: true, Message: "ran message", Log: "ran log", Detail: map[string]any{"outputs": "first"}}},
		nil,
		nil,
	}
	if !reflect.DeepEqual(attempts, want) {
		t.Fatalf("attempts = %#v\nwant %#v", attempts, want)
	}
}
