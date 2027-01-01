package testrunner

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
)

func writeGoTestPackage(t *testing.T, repoRoot, pkgDir, modulePath string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(repoRoot, ".git"), 0o755); err != nil {
		t.Fatalf("create git dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoRoot, "go.mod"), []byte("module "+modulePath+"\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	fullPkgDir := filepath.Join(repoRoot, pkgDir)
	if err := os.MkdirAll(fullPkgDir, 0o755); err != nil {
		t.Fatalf("create package dir: %v", err)
	}
	testFile := filepath.Join(fullPkgDir, "sample_test.go")
	content := `package sample

import "testing"

func TestPass(t *testing.T) {}
`
	if err := os.WriteFile(testFile, []byte(content), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
}

func writePackageJSON(t *testing.T, dir, name string) {
	t.Helper()
	body := fmt.Sprintf("{\"name\":%q}\n", name)
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(body), 0o644); err != nil {
		t.Fatalf("write package.json: %v", err)
	}
}

func collectPackagePaths(tests []parsers.Test, seen map[string]bool) {
	for _, test := range tests {
		if test.PackagePath != "" {
			seen[test.PackagePath] = true
		}
		if len(test.Children) > 0 {
			collectPackagePaths(test.Children, seen)
		}
	}
}

// collectLeavesMatching returns every leaf node (no children) satisfying pred,
// mirroring cmd/gavel's collectLeaves so runner tests can assert on individual
// test identities rather than suite-level rollups.
func collectLeavesMatching(tests []parsers.Test, pred func(parsers.Test) bool) []parsers.Test {
	var out []parsers.Test
	for _, t := range tests {
		if len(t.Children) == 0 {
			if pred(t) {
				out = append(out, t)
			}
			continue
		}
		out = append(out, collectLeavesMatching(t.Children, pred)...)
	}
	return out
}

// writeGoTestPackageWithStdout writes a single-package Go module whose passing
// test prints a known marker to stdout, letting tests assert that the runner
// preserves captured stdout in the returned tree.
func writeGoTestPackageWithStdout(t *testing.T, repoRoot, pkgDir, modulePath, marker string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(repoRoot, ".git"), 0o755); err != nil {
		t.Fatalf("create git dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoRoot, "go.mod"), []byte("module "+modulePath+"\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	fullPkgDir := filepath.Join(repoRoot, pkgDir)
	if err := os.MkdirAll(fullPkgDir, 0o755); err != nil {
		t.Fatalf("create package dir: %v", err)
	}
	content := fmt.Sprintf("package sample\n\nimport (\n\t\"fmt\"\n\t\"testing\"\n)\n\nfunc TestPass(t *testing.T) {\n\tfmt.Println(%q)\n}\n", marker)
	if err := os.WriteFile(filepath.Join(fullPkgDir, "sample_test.go"), []byte(content), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
}

func TestPackageIgnored(t *testing.T) {
	cases := []struct {
		pkg     string
		ignore  []string
		ignored bool
	}{
		{pkg: "./bench", ignore: []string{"bench"}, ignored: true},
		{pkg: "./bench", ignore: []string{"bench/"}, ignored: true},
		{pkg: "./bench/foo", ignore: []string{"bench"}, ignored: true},
		{pkg: "./pkg/bench", ignore: []string{"bench"}, ignored: false},
		{pkg: "./pkg/bench", ignore: []string{"pkg/**"}, ignored: true},
		{pkg: "./connection", ignore: []string{"bench"}, ignored: false},
	}
	for _, tc := range cases {
		if got := packageIgnored(tc.pkg, tc.ignore); got != tc.ignored {
			t.Fatalf("packageIgnored(%q, %v) = %v, want %v", tc.pkg, tc.ignore, got, tc.ignored)
		}
	}
}

func TestPackageConcurrency(t *testing.T) {
	if got := (&TestOrchestrator{RunOptions: RunOptions{Concurrency: 2}}).packageConcurrency(); got != 2 {
		t.Fatalf("explicit concurrency = %d, want 2", got)
	}
	got := (&TestOrchestrator{}).packageConcurrency()
	if got < 1 || got > 4 {
		t.Fatalf("default concurrency = %d, want between 1 and 4", got)
	}
}

func TestGroupPathsByGitRoot(t *testing.T) {
	// Create two fake git repos in temp dirs
	repoA := t.TempDir()
	repoB := t.TempDir()
	os.MkdirAll(filepath.Join(repoA, ".git"), 0755)
	os.MkdirAll(filepath.Join(repoB, ".git"), 0755)
	os.MkdirAll(filepath.Join(repoA, "pkg"), 0755)
	os.MkdirAll(filepath.Join(repoB, "cmd"), 0755)

	testRepoPaths(t, repoA, repoB)
	testRelativeRepoPaths(t)
	testNestedModulePaths(t)
}

func testRepoPaths(t *testing.T, repoA, repoB string) {
	t.Run("single repo stays unchanged", func(t *testing.T) {
		groups, err := groupPathsByGitRoot(repoA, []string{"./pkg"})
		if err != nil {
			t.Fatalf("groupPathsByGitRoot returned error: %v", err)
		}
		if len(groups) != 1 {
			t.Fatalf("expected 1 group, got %d", len(groups))
		}
		if groups[0].workDir != repoA {
			t.Errorf("expected workDir=%s, got %s", repoA, groups[0].workDir)
		}
		if len(groups[0].paths) != 1 || groups[0].paths[0] != "./pkg" {
			t.Errorf("expected paths=[./pkg], got %v", groups[0].paths)
		}
	})

	t.Run("cross-repo subdir paths are split", func(t *testing.T) {
		// Simulate: cwd=repoA, paths=["./pkg", "<repoB>/cmd"]
		groups, err := groupPathsByGitRoot(repoA, []string{"./pkg", filepath.Join(repoB, "cmd")})
		if err != nil {
			t.Fatalf("groupPathsByGitRoot returned error: %v", err)
		}
		if len(groups) != 2 {
			t.Fatalf("expected 2 groups, got %d: %+v", len(groups), groups)
		}

		byRoot := make(map[string]testGroup)
		for _, g := range groups {
			byRoot[g.workDir] = g
		}

		groupA, ok := byRoot[repoA]
		if !ok {
			t.Fatalf("expected group for repoA=%s", repoA)
		}
		if len(groupA.paths) != 1 || groupA.paths[0] != "./pkg" {
			t.Errorf("repoA paths: expected [./pkg], got %v", groupA.paths)
		}

		groupB, ok := byRoot[repoB]
		if !ok {
			t.Fatalf("expected group for repoB=%s", repoB)
		}
		if len(groupB.paths) != 1 || groupB.paths[0] != "./cmd" {
			t.Errorf("repoB paths: expected [./cmd], got %v", groupB.paths)
		}
	})

	t.Run("cross-repo root path produces empty paths", func(t *testing.T) {
		// When the path IS the git root (e.g. "../otherrepo"), the runner
		// should get empty paths so it discovers from the root.
		groups, err := groupPathsByGitRoot(repoA, []string{repoB})
		if err != nil {
			t.Fatalf("groupPathsByGitRoot returned error: %v", err)
		}
		if len(groups) != 1 {
			t.Fatalf("expected 1 group, got %d: %+v", len(groups), groups)
		}
		if groups[0].workDir != repoB {
			t.Errorf("expected workDir=%s, got %s", repoB, groups[0].workDir)
		}
		if len(groups[0].paths) != 0 {
			t.Errorf("expected empty paths (discover from root), got %v", groups[0].paths)
		}
	})

	t.Run("empty paths returns single group with workdir", func(t *testing.T) {
		groups, err := groupPathsByGitRoot(repoA, nil)
		if err != nil {
			t.Fatalf("groupPathsByGitRoot returned error: %v", err)
		}
		if len(groups) != 1 {
			t.Fatalf("expected 1 group, got %d", len(groups))
		}
		if groups[0].workDir != repoA {
			t.Errorf("expected workDir=%s, got %s", repoA, groups[0].workDir)
		}
		if len(groups[0].paths) != 0 {
			t.Errorf("expected empty paths, got %v", groups[0].paths)
		}
	})
}

func testRelativeRepoPaths(t *testing.T) {
	t.Run("relative cross-repo path", func(t *testing.T) {
		// Simulate: cwd=repoA, paths=["../otherrepo/cmd"] where otherrepo is repoB
		// We need to actually use a relative path, so put both repos under a shared parent
		parent := t.TempDir()
		rA := filepath.Join(parent, "repoA")
		rB := filepath.Join(parent, "repoB")
		os.MkdirAll(filepath.Join(rA, ".git"), 0755)
		os.MkdirAll(filepath.Join(rB, ".git"), 0755)
		os.MkdirAll(filepath.Join(rA, "src"), 0755)
		os.MkdirAll(filepath.Join(rB, "lib"), 0755)

		groups, err := groupPathsByGitRoot(rA, []string{"./src", "../repoB/lib"})
		if err != nil {
			t.Fatalf("groupPathsByGitRoot returned error: %v", err)
		}
		if len(groups) != 2 {
			t.Fatalf("expected 2 groups, got %d: %+v", len(groups), groups)
		}

		byRoot := make(map[string]testGroup)
		for _, g := range groups {
			byRoot[g.workDir] = g
		}

		if g, ok := byRoot[rA]; !ok {
			t.Error("missing group for rA")
		} else if len(g.paths) != 1 || g.paths[0] != "./src" {
			t.Errorf("rA paths: expected [./src], got %v", g.paths)
		}

		if g, ok := byRoot[rB]; !ok {
			t.Error("missing group for rB")
		} else if len(g.paths) != 1 || g.paths[0] != "./lib" {
			t.Errorf("rB paths: expected [./lib], got %v", g.paths)
		}
	})
}

func testNestedModulePaths(t *testing.T) {
	t.Run("nested go module path gets its own workdir", func(t *testing.T) {
		repo := t.TempDir()
		if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
			t.Fatalf("create repo git dir: %v", err)
		}
		nestedModule := filepath.Join(repo, "submodule")
		if err := os.MkdirAll(filepath.Join(nestedModule, "pkg"), 0o755); err != nil {
			t.Fatalf("create nested module dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(nestedModule, "go.mod"), []byte("module example.com/sub\n"), 0o644); err != nil {
			t.Fatalf("write nested go.mod: %v", err)
		}

		groups, err := groupPathsByGitRoot(repo, []string{"./submodule/pkg"})
		if err != nil {
			t.Fatalf("groupPathsByGitRoot returned error: %v", err)
		}
		if len(groups) != 1 {
			t.Fatalf("expected 1 group, got %d: %+v", len(groups), groups)
		}
		if groups[0].workDir != nestedModule {
			t.Fatalf("expected workDir=%s, got %s", nestedModule, groups[0].workDir)
		}
		if len(groups[0].paths) != 1 || groups[0].paths[0] != "./pkg" {
			t.Fatalf("expected paths=[./pkg], got %v", groups[0].paths)
		}
	})

	t.Run("discover from root adds nested go modules as separate groups", func(t *testing.T) {
		repo := t.TempDir()
		if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
			t.Fatalf("create repo git dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module example.com/root\n"), 0o644); err != nil {
			t.Fatalf("write root go.mod: %v", err)
		}
		nestedModule := filepath.Join(repo, "submodule")
		if err := os.MkdirAll(filepath.Join(nestedModule, "pkg"), 0o755); err != nil {
			t.Fatalf("create nested module dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(nestedModule, "go.mod"), []byte("module example.com/sub\n"), 0o644); err != nil {
			t.Fatalf("write nested go.mod: %v", err)
		}
		nestedRepo := filepath.Join(repo, "subrepo")
		if err := os.MkdirAll(filepath.Join(nestedRepo, ".git"), 0o755); err != nil {
			t.Fatalf("create nested repo git dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(nestedRepo, "go.mod"), []byte("module example.com/subrepo\n"), 0o644); err != nil {
			t.Fatalf("write nested repo go.mod: %v", err)
		}

		groups, err := groupPathsByGitRoot(repo, nil)
		if err != nil {
			t.Fatalf("groupPathsByGitRoot returned error: %v", err)
		}
		if len(groups) != 2 {
			t.Fatalf("expected 2 groups (root + nested module), got %d: %+v", len(groups), groups)
		}
		if groups[0].workDir != repo || len(groups[0].paths) != 0 {
			t.Fatalf("expected root discover group first, got %+v", groups[0])
		}
		if groups[1].workDir != nestedModule || len(groups[1].paths) != 0 {
			t.Fatalf("expected nested module discover group second, got %+v", groups[1])
		}
	})
}

func TestStripExitStatus(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "empty", input: "", expected: ""},
		{name: "no exit status", input: "some error output", expected: "some error output"},
		{name: "only exit status", input: "exit status 1", expected: ""},
		{name: "exit status at end", input: "some error\nexit status 1", expected: "some error"},
		{name: "exit status 2", input: "error output\nexit status 2", expected: "error output"},
		{name: "exit status with trailing newline", input: "error\nexit status 1\n", expected: "error"},
		{name: "exit status in middle", input: "before\nexit status 1\nafter", expected: "before\n\nafter"},
		{name: "multiple exit statuses", input: "exit status 1\nexit status 2", expected: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := stripExitStatus(tc.input); got != tc.expected {
				t.Errorf("stripExitStatus(%q) = %q, want %q", tc.input, got, tc.expected)
			}
		})
	}
}

func TestRunnerDetectAndRun(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a simple test file
	testFile := filepath.Join(tmpDir, "simple_test.go")
	content := `package main

import "testing"

func TestPass(t *testing.T) {
	if 1+1 != 2 {
		t.Error("math broken")
	}
}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	runner := &TestOrchestrator{
		RunOptions: RunOptions{
			WorkDir:    tmpDir,
			Frameworks: []string{"go"},
		},
		registry: DefaultRegistry(tmpDir),
	}

	results, err := runner.Run()

	if err != nil {
		t.Logf("Got expected result (may have failures or errors): %v", err)
	}
	if len(results) > 0 {
		totalTests := 0
		totalPassed := 0
		for _, result := range results {
			summary := result.Sum()
			totalTests += len(result.Tests)
			totalPassed += summary.Passed
		}
		t.Logf("Got %d tests, %d passed", totalTests, totalPassed)
	}
}

func TestRunnerRun(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a simple test file
	testFile := filepath.Join(tmpDir, "simple_test.go")
	content := `package main

import "testing"

func TestPass(t *testing.T) {
	t.Skip("skipped")
}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	opts := RunOptions{
		WorkDir: tmpDir,
	}

	results, err := Run(opts)
	if err != nil {
		t.Logf("Run completed with error: %v", err)
	}

	// Type assert results to []parsers.Test
	if tests, ok := results.([]parsers.Test); ok && len(tests) > 0 {
		totalTests := len(tests)
		totalPassed := 0
		totalFailed := 0
		for _, test := range tests {
			if test.Passed {
				totalPassed++
			}
			if test.Failed {
				totalFailed++
			}
		}
		t.Logf("Run completed with %d total tests, %d passed, %d failed", totalTests, totalPassed, totalFailed)
	}
}

func TestRunMultiRootKeepsSharedUpdatesOpenUntilAllRootsComplete(t *testing.T) {
	parent := t.TempDir()
	repoA := filepath.Join(parent, "repoA")
	repoB := filepath.Join(parent, "repoB")
	writeGoTestPackage(t, repoA, "pkg1", "example.com/repoA")
	writeGoTestPackage(t, repoB, "pkg2", "example.com/repoB")

	updates := make(chan []parsers.Test, 32)
	_, err := Run(RunOptions{
		WorkDir:       parent,
		StartingPaths: []string{filepath.Join(repoA, "pkg1"), filepath.Join(repoB, "pkg2")},
		Updates:       updates,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	seenPackages := make(map[string]bool)
	var lastBatch []parsers.Test
	timeout := time.After(10 * time.Second)
	for {
		select {
		case batch, ok := <-updates:
			if !ok {
				if !seenPackages["./pkg1"] || !seenPackages["./pkg2"] {
					t.Fatalf("expected streamed updates for both multiroot packages, saw %v", seenPackages)
				}
				if len(lastBatch) != 2 {
					t.Fatalf("expected final multiroot snapshot with 2 execution roots, got %d: %+v", len(lastBatch), lastBatch)
				}
				if lastBatch[0].Name != "example.com/repoA" || lastBatch[1].Name != "example.com/repoB" {
					t.Fatalf("expected final execution root labels [example.com/repoA example.com/repoB], got [%s %s]", lastBatch[0].Name, lastBatch[1].Name)
				}
				return
			}
			lastBatch = batch
			collectPackagePaths(batch, seenPackages)
		case <-timeout:
			t.Fatal("timed out waiting for multiroot updates channel to close")
		}
	}
}

func TestRunMultiRootWrapsExecutionRootsInFinalTree(t *testing.T) {
	parent := t.TempDir()
	repoA := filepath.Join(parent, "repoA")
	repoB := filepath.Join(parent, "repoB")
	writeGoTestPackage(t, repoA, "pkg1", "example.com/repoA")
	writeGoTestPackage(t, repoB, "pkg2", "example.com/repoB")

	result, err := Run(RunOptions{
		WorkDir:       parent,
		StartingPaths: []string{filepath.Join(repoA, "pkg1"), filepath.Join(repoB, "pkg2")},
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	tests, ok := result.([]parsers.Test)
	if !ok {
		t.Fatalf("Run returned %T, want []parsers.Test", result)
	}
	if len(tests) != 2 {
		t.Fatalf("expected 2 execution-root nodes, got %d: %+v", len(tests), tests)
	}

	if tests[0].Name != "example.com/repoA" || tests[0].WorkDir != repoA {
		t.Fatalf("first root = %+v, want example.com/repoA rooted at %s", tests[0], repoA)
	}
	if !tests[0].Passed {
		t.Fatalf("expected example.com/repoA root to be marked passed, got %+v", tests[0])
	}
	if len(tests[0].Children) == 0 || tests[0].Children[0].WorkDir != repoA {
		t.Fatalf("expected example.com/repoA children to inherit workdir %s, got %+v", repoA, tests[0].Children)
	}

	if tests[1].Name != "example.com/repoB" || tests[1].WorkDir != repoB {
		t.Fatalf("second root = %+v, want example.com/repoB rooted at %s", tests[1], repoB)
	}
	if !tests[1].Passed {
		t.Fatalf("expected example.com/repoB root to be marked passed, got %+v", tests[1])
	}
	if len(tests[1].Children) == 0 || tests[1].Children[0].WorkDir != repoB {
		t.Fatalf("expected example.com/repoB children to inherit workdir %s, got %+v", repoB, tests[1].Children)
	}
}

func TestExecutionRootLabelPrefersProjectMetadata(t *testing.T) {
	t.Run("go module name", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/root\n"), 0o644); err != nil {
			t.Fatalf("write go.mod: %v", err)
		}
		if got := executionRootLabel(filepath.Dir(root), root); got != "example.com/root" {
			t.Fatalf("executionRootLabel() = %q, want example.com/root", got)
		}
	})

	t.Run("package.json name", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "frontend")
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatalf("mkdir frontend: %v", err)
		}
		writePackageJSON(t, root, "@flanksource/frontend")
		if got := executionRootLabel(base, root); got != "@flanksource/frontend" {
			t.Fatalf("executionRootLabel() = %q, want @flanksource/frontend", got)
		}
	})

	t.Run("path fallback", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "tools")
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatalf("mkdir tools: %v", err)
		}
		if got := executionRootLabel(base, root); got != "./tools/" {
			t.Fatalf("executionRootLabel() = %q, want ./tools/", got)
		}
	})
}

// The runner always returns the complete tree — passing tests included —
// regardless of any --show-* flag. Those flags are presentation concerns
// applied at pretty-print time, so they must never prune the runner's output
// (which also feeds the JSON and UI snapshots). This is the regression guard
// for "--show-* fields should not affect --json output".
func TestRunSingleRootKeepsPassingTests(t *testing.T) {
	repo := t.TempDir()
	writeGoTestPackage(t, repo, "pkg1", "example.com/repo")

	result, err := Run(RunOptions{
		WorkDir:       repo,
		StartingPaths: []string{filepath.Join(repo, "pkg1")},
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	tests, ok := result.([]parsers.Test)
	if !ok {
		t.Fatalf("Run returned %T, want []parsers.Test", result)
	}

	passing := collectLeavesMatching(tests, func(tt parsers.Test) bool { return tt.Passed })
	if len(passing) == 0 {
		t.Fatalf("runner must keep passing tests in the returned tree with no --show-* flags, got none: %+v", tests)
	}
}

// With the default --show-stdout=OnFailure, a passing test's stdout must still
// survive in the runner's returned tree: --show-stdout governs terminal
// rendering only and must not strip stdout from the JSON/UI snapshot.
func TestRunSingleRootPreservesPassingStdout(t *testing.T) {
	repo := t.TempDir()
	const marker = "gavel-stdout-marker-7f3a"
	writeGoTestPackageWithStdout(t, repo, "pkg1", "example.com/repo", marker)

	result, err := Run(RunOptions{
		WorkDir:       repo,
		StartingPaths: []string{filepath.Join(repo, "pkg1")},
		ShowStdout:    OutputOnFailure,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	tests, ok := result.([]parsers.Test)
	if !ok {
		t.Fatalf("Run returned %T, want []parsers.Test", result)
	}

	passing := collectLeavesMatching(tests, func(tt parsers.Test) bool {
		return tt.Passed && strings.Contains(tt.Stdout, marker)
	})
	if len(passing) == 0 {
		t.Fatalf("passing test stdout must be preserved with --show-stdout=OnFailure; no leaf contained %q: %+v", marker, tests)
	}
}

func TestRunnerNoTests(t *testing.T) {
	tmpDir := t.TempDir()

	result, err := Run(RunOptions{WorkDir: tmpDir})
	if !errors.Is(err, ErrNoTestsExecuted) {
		t.Fatalf("expected no-tests error, got %v", err)
	}
	tests, ok := result.([]parsers.Test)
	if !ok || len(tests) != 0 {
		t.Fatalf("expected empty test results with the error, got %T %+v", result, result)
	}
}

func TestRunnerDryRunAllowsNoTests(t *testing.T) {
	if _, err := Run(RunOptions{WorkDir: t.TempDir(), DryRun: true}); err != nil {
		t.Fatalf("dry-run should not require executed tests, got %v", err)
	}
}

func TestRunMultiRootAllowsAnEmptyRootWhenAnotherRootExecutesTests(t *testing.T) {
	parent := t.TempDir()
	emptyRepo := filepath.Join(parent, "empty")
	testedRepo := filepath.Join(parent, "tested")
	if err := os.MkdirAll(filepath.Join(emptyRepo, ".git"), 0o755); err != nil {
		t.Fatalf("create empty repo: %v", err)
	}
	writeGoTestPackage(t, testedRepo, "pkg", "example.com/tested")

	result, err := Run(RunOptions{
		WorkDir:       parent,
		StartingPaths: []string{emptyRepo, filepath.Join(testedRepo, "pkg")},
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	tests, ok := result.([]parsers.Test)
	if !ok {
		t.Fatalf("Run returned %T, want []parsers.Test", result)
	}
	if summary := parsers.Tests(tests).Sum(); summary.Total == 0 || summary.Passed == 0 {
		t.Fatalf("expected executed tests from non-empty root, got %+v", summary)
	}
}

func TestDiscoverFixtures(t *testing.T) {
	tmpDir := t.TempDir()

	mustWrite := func(rel, body string) {
		full := filepath.Join(tmpDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("cli.fixture.md", "# cli")
	mustWrite("sub/nested.fixture.md", "# nested")
	mustWrite("fixtures/old.md", "# old style, should be ignored")
	mustWrite("readme.md", "# readme")

	found, err := discoverFixtures(tmpDir, nil, []string{"**/*.fixture.md"})
	if err != nil {
		t.Fatal(err)
	}

	foundMap := make(map[string]bool)
	for _, f := range found {
		foundMap[filepath.Base(f)] = true
	}

	if !foundMap["cli.fixture.md"] {
		t.Error("expected cli.fixture.md to be discovered")
	}
	if !foundMap["nested.fixture.md"] {
		t.Error("expected sub/nested.fixture.md to be discovered")
	}
	if foundMap["old.md"] {
		t.Error("fixtures/old.md should NOT be discovered under new glob")
	}
	if foundMap["readme.md"] {
		t.Error("readme.md should NOT be discovered")
	}
}

func TestDiscoverFixturesEmptyGlobs(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "x.fixture.md"), []byte("# x"), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := discoverFixtures(tmpDir, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("expected no discovery with empty globs, got %v", got)
	}
}

func TestDiscoverFixturesWithStartingPaths(t *testing.T) {
	tmpDir := t.TempDir()

	// Layout:
	//   root.fixture.md                (top-level fixture)
	//   sub/sub.fixture.md             (fixture under sub/)
	//   other/other.fixture.md         (sibling fixture, excluded when path=sub)
	mustWrite := func(rel, body string) {
		full := filepath.Join(tmpDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("root.fixture.md", "# root")
	mustWrite("sub/sub.fixture.md", "# sub")
	mustWrite("other/other.fixture.md", "# other")

	globs := []string{"**/*.fixture.md"}
	bases := func(t *testing.T, startingPaths []string) map[string]bool {
		t.Helper()
		paths, err := discoverFixtures(tmpDir, startingPaths, globs)
		if err != nil {
			t.Fatal(err)
		}
		m := make(map[string]bool)
		for _, p := range paths {
			m[filepath.Base(p)] = true
		}
		return m
	}

	t.Run("subdir path excludes siblings", func(t *testing.T) {
		got := bases(t, []string{"sub"})
		if !got["sub.fixture.md"] {
			t.Error("expected sub/sub.fixture.md to be discovered")
		}
		if got["other.fixture.md"] {
			t.Error("other/other.fixture.md should NOT be discovered for path=sub")
		}
		if got["root.fixture.md"] {
			t.Error("root.fixture.md should NOT be discovered for path=sub")
		}
	})

	t.Run("absolute starting path", func(t *testing.T) {
		got := bases(t, []string{filepath.Join(tmpDir, "sub")})
		if !got["sub.fixture.md"] || got["other.fixture.md"] {
			t.Errorf("absolute path filter wrong: %v", got)
		}
	})

	t.Run("multiple starting paths union", func(t *testing.T) {
		got := bases(t, []string{"sub", "other"})
		if !got["sub.fixture.md"] || !got["other.fixture.md"] {
			t.Errorf("expected union of sub and other fixtures, got %v", got)
		}
	})

	t.Run("empty starting paths falls back to workdir", func(t *testing.T) {
		got := bases(t, nil)
		if !got["root.fixture.md"] {
			t.Error("expected root.fixture.md under no-arg discovery")
		}
	})
}

func TestDiscoverFixturesResolvesGlobsFromWorkDirBeforeFilteringStartingPaths(t *testing.T) {
	tmpDir := t.TempDir()
	fixture := filepath.Join(tmpDir, "pkg", "formula", "rates-fixture.md")
	if err := os.MkdirAll(filepath.Dir(fixture), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fixture, []byte("# rates"), 0644); err != nil {
		t.Fatal(err)
	}

	found, err := discoverFixtures(tmpDir, []string{"pkg/formula"}, []string{"./pkg/formula/**/*.md"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(found, []string{fixture}) {
		t.Errorf("discoverFixtures = %v, want %v", found, []string{fixture})
	}
}

// Scratch agent worktrees under .runtime/ hold a full copy of the repo, so a
// blind glob discovers — and the runner then executes — every fixture twice.
func TestDiscoverFixturesSkipsNestedCheckoutsAndIgnoredDirs(t *testing.T) {
	tmpDir := t.TempDir()
	mustWrite := func(rel, body string) {
		full := filepath.Join(tmpDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("git", "-C", tmpDir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	mustWrite(".gitignore", "node_modules/\n")
	mustWrite("examples/a.fixture.md", "# a")
	mustWrite("node_modules/pkg/a.fixture.md", "# vendored")
	mustWrite(".runtime/worktrees/copy/examples/a.fixture.md", "# worktree copy")
	// A linked worktree records .git as a file, not a directory.
	mustWrite(".runtime/worktrees/copy/.git", "gitdir: /elsewhere/.git/worktrees/copy\n")

	found, err := discoverFixtures(tmpDir, nil, []string{"**/*.fixture.md"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(tmpDir, "examples", "a.fixture.md")}
	if !reflect.DeepEqual(found, want) {
		t.Errorf("discoverFixtures = %v, want %v", found, want)
	}
}

// Hand-written .gavel.yaml globs use "./pkg/x/*.md" as often as "pkg/x/*.md".
func TestDiscoverFixturesNormalizesRelativeGlobs(t *testing.T) {
	tmpDir := t.TempDir()
	full := filepath.Join(tmpDir, "pkg", "formula", "rates.md")
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("# rates"), 0644); err != nil {
		t.Fatal(err)
	}

	for _, glob := range []string{"pkg/formula/**/*.md", "./pkg/formula/**/*.md"} {
		found, err := discoverFixtures(tmpDir, nil, []string{glob})
		if err != nil {
			t.Fatalf("%s: %v", glob, err)
		}
		if !reflect.DeepEqual(found, []string{full}) {
			t.Errorf("%s: discoverFixtures = %v, want %v", glob, found, []string{full})
		}
	}
}

// A silently-skipped bad glob turns a .gavel.yaml typo into "no tests found".
func TestDiscoverFixturesFailsOnInvalidGlob(t *testing.T) {
	if _, err := discoverFixtures(t.TempDir(), nil, []string{"pkg/[unclosed"}); err == nil {
		t.Error("expected an error for an unparseable glob")
	}
}

func TestResolveFixtureGlobs(t *testing.T) {
	// LoadGavelConfig layers ~/.gavel.yaml under the work dir's config; isolate
	// HOME so a developer's global fixtures settings cannot leak into the result.
	t.Setenv("HOME", t.TempDir())
	tmpDir := t.TempDir()

	t.Run("disabled by default", func(t *testing.T) {
		if got := resolveFixtureGlobs(RunOptions{WorkDir: tmpDir}); got != nil {
			t.Errorf("expected nil (disabled), got %v", got)
		}
	})

	t.Run("flag enables default glob", func(t *testing.T) {
		got := resolveFixtureGlobs(RunOptions{WorkDir: tmpDir, Fixtures: true})
		if len(got) != 1 || got[0] != verify.DefaultFixturesGlob {
			t.Errorf("expected [%s], got %v", verify.DefaultFixturesGlob, got)
		}
	})

	t.Run("flag-supplied globs win", func(t *testing.T) {
		custom := []string{"tests/**/*.md"}
		got := resolveFixtureGlobs(RunOptions{WorkDir: tmpDir, Fixtures: true, FixtureFiles: custom})
		if len(got) != 1 || got[0] != "tests/**/*.md" {
			t.Errorf("expected flag globs, got %v", got)
		}
	})

	t.Run("config enables and supplies globs", func(t *testing.T) {
		cfgDir := t.TempDir()
		cfgYAML := "fixtures:\n  enabled: true\n  files:\n    - specs/*.fixture.md\n"
		if err := os.WriteFile(filepath.Join(cfgDir, ".gavel.yaml"), []byte(cfgYAML), 0644); err != nil {
			t.Fatal(err)
		}
		got := resolveFixtureGlobs(RunOptions{WorkDir: cfgDir})
		if len(got) != 1 || got[0] != "specs/*.fixture.md" {
			t.Errorf("expected [specs/*.fixture.md] from config, got %v", got)
		}
	})
}

type fixtureNodeCase struct {
	name     string
	node     *fixtures.FixtureNode
	expected []parsers.Test
}

func fixtureLeafCases() []fixtureNodeCase {
	return []fixtureNodeCase{
		{
			name: "leaf node with passed result",
			node: &fixtures.FixtureNode{
				Name: "echo test",
				Type: fixtures.TestNode,
				Results: &fixtures.FixtureResult{
					Name:     "echo test",
					Status:   task.StatusPASS,
					Duration: 100 * time.Millisecond,
					Stdout:   "hello\n",
					Stderr:   "warn\n",
					Error:    "",
				},
			},
			expected: []parsers.Test{{
				Name:      "echo test",
				Framework: "fixture",
				Duration:  100 * time.Millisecond,
				Stdout:    "hello\n",
				Stderr:    "warn\n",
				Passed:    true,
				Failed:    false,
			}},
		},
		{
			name: "leaf node with failed result",
			node: &fixtures.FixtureNode{
				Name: "bad test",
				Type: fixtures.TestNode,
				Results: &fixtures.FixtureResult{
					Name:     "bad test",
					Status:   task.StatusFAIL,
					Duration: 50 * time.Millisecond,
					Stdout:   "out",
					Stderr:   "err",
					Error:    "exit code 1",
				},
			},
			expected: []parsers.Test{{
				Name:      "bad test",
				Framework: "fixture",
				Duration:  50 * time.Millisecond,
				Stdout:    "out",
				Stderr:    "err",
				Failed:    true,
				Passed:    false,
				Message:   "exit code 1",
			}},
		},
		{
			name: "ERR status maps to failed",
			node: &fixtures.FixtureNode{
				Name: "err test",
				Type: fixtures.TestNode,
				Results: &fixtures.FixtureResult{
					Name:   "err test",
					Status: task.StatusERR,
					Error:  "timeout",
				},
			},
			expected: []parsers.Test{{
				Name:      "err test",
				Framework: "fixture",
				Failed:    true,
				Message:   "timeout",
			}},
		},
	}
}

func fixtureFindingCases() []fixtureNodeCase {
	return []fixtureNodeCase{
		{
			name: "a step's result children (query findings) become its warned and failed children",
			node: &fixtures.FixtureNode{
				Name: "inspect",
				Type: fixtures.TestNode,
				Results: &fixtures.FixtureResult{
					Name:   "inspect",
					Status: task.StatusWarning,
					Error:  "1 warning/info finding(s)",
					Children: []*fixtures.FixtureNode{{
						Name:    "inspect: a3 holds 30 KB",
						Type:    fixtures.TestNode,
						Results: &fixtures.FixtureResult{Name: "inspect: a3 holds 30 KB", Status: task.StatusWarning, Error: "a3 holds 30 KB"},
					}},
				},
			},
			expected: []parsers.Test{{
				Name:      "inspect",
				Framework: "fixture",
				Warned:    true,
				Message:   "1 warning/info finding(s)",
				Children: []parsers.Test{{
					Name:      "inspect: a3 holds 30 KB",
					Framework: "fixture",
					Warned:    true,
					Message:   "a3 holds 30 KB",
				}},
			}},
		},
		{
			name: "findings the Runner moved onto the step's node stay its children",
			node: &fixtures.FixtureNode{
				Name:    "inspect",
				Type:    fixtures.TestNode,
				Results: &fixtures.FixtureResult{Name: "inspect", Status: task.StatusFAIL, Error: "1 error finding(s), 0 other"},
				Children: []*fixtures.FixtureNode{{
					Name:    "looping-spawn: P1 x120",
					Type:    fixtures.TestNode,
					Results: &fixtures.FixtureResult{Name: "looping-spawn: P1 x120", Status: task.StatusFAIL, Error: "P1 x120"},
				}},
			},
			expected: []parsers.Test{{
				Name:      "inspect",
				Framework: "fixture",
				Failed:    true,
				Message:   "1 error finding(s), 0 other",
				Children: []parsers.Test{{
					Name:      "looping-spawn: P1 x120",
					Framework: "fixture",
					Failed:    true,
					Message:   "P1 x120",
				}},
			}},
		},
	}
}

func fixtureContainerCases() []fixtureNodeCase {
	return []fixtureNodeCase{
		{
			name: "section node wraps children",
			node: &fixtures.FixtureNode{
				Name: "section",
				Type: fixtures.SectionNode,
				Children: []*fixtures.FixtureNode{
					{
						Name: "child test",
						Type: fixtures.TestNode,
						Results: &fixtures.FixtureResult{
							Name:   "child test",
							Status: task.StatusPASS,
						},
					},
				},
			},
			expected: []parsers.Test{{
				Name:      "section",
				Framework: "fixture",
				Children: parsers.Tests{{
					Name:      "child test",
					Framework: "fixture",
					Passed:    true,
				}},
			}},
		},
		{
			name: "node without results or section type returns children directly",
			node: &fixtures.FixtureNode{
				Name: "root",
				Type: fixtures.NodeType(99), // unknown type
				Children: []*fixtures.FixtureNode{
					{
						Name: "test1",
						Type: fixtures.TestNode,
						Results: &fixtures.FixtureResult{
							Name:   "test1",
							Status: task.StatusPASS,
						},
					},
				},
			},
			expected: []parsers.Test{{
				Name:      "test1",
				Framework: "fixture",
				Passed:    true,
			}},
		},
	}
}

func TestFixtureNodeToTests(t *testing.T) {
	tests := append(fixtureLeafCases(), fixtureFindingCases()...)
	tests = append(tests, fixtureContainerCases()...)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := fixtureNodeToTests(tc.node)
			if len(got) != len(tc.expected) {
				t.Fatalf("expected %d tests, got %d: %+v", len(tc.expected), len(got), got)
			}
			for i, exp := range tc.expected {
				if got[i].Name != exp.Name {
					t.Errorf("test[%d].Name = %q, want %q", i, got[i].Name, exp.Name)
				}
				if got[i].Framework != exp.Framework {
					t.Errorf("test[%d].Framework = %q, want %q", i, got[i].Framework, exp.Framework)
				}
				if got[i].Failed != exp.Failed {
					t.Errorf("test[%d].Failed = %v, want %v", i, got[i].Failed, exp.Failed)
				}
				if got[i].Passed != exp.Passed {
					t.Errorf("test[%d].Passed = %v, want %v", i, got[i].Passed, exp.Passed)
				}
				if got[i].Message != exp.Message {
					t.Errorf("test[%d].Message = %q, want %q", i, got[i].Message, exp.Message)
				}
				if got[i].Stdout != exp.Stdout {
					t.Errorf("test[%d].Stdout = %q, want %q", i, got[i].Stdout, exp.Stdout)
				}
				if got[i].Stderr != exp.Stderr {
					t.Errorf("test[%d].Stderr = %q, want %q", i, got[i].Stderr, exp.Stderr)
				}
				if got[i].Duration != exp.Duration {
					t.Errorf("test[%d].Duration = %v, want %v", i, got[i].Duration, exp.Duration)
				}
				if len(exp.Children) > 0 && len(got[i].Children) != len(exp.Children) {
					t.Errorf("test[%d].Children length = %d, want %d", i, len(got[i].Children), len(exp.Children))
				}
			}
		})
	}
}
