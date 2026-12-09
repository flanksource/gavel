package parsers

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/logger"
)

// benchmarkResultRe matches Go benchmark result lines like:
// BenchmarkFoo-8   	 1000000	      1234 ns/op	     256 B/op	       3 allocs/op
var benchmarkResultRe = regexp.MustCompile(
	`^(Benchmark\S+)\s+(\d+)\s+([\d.]+)\s+ns/op` +
		`(?:\s+([\d.]+)\s+MB/s)?` +
		`(?:\s+(\d+)\s+B/op)?` +
		`(?:\s+(\d+)\s+allocs/op)?`,
)

// ansiRe strips SGR color/style escape sequences (e.g. those emitted by the
// commons logger) so captured package output renders cleanly in the UI.
var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// GoTestJSON parses go test -json output from Go test binaries.
type GoTestJSON struct {
	LocationMap map[string]TestLocation
}

// NewGoTestJSON creates a new Go test JSON parser.
// workDir is used to scan test files and build a location map for accurate file:line info.
func NewGoTestJSON(workDir string) *GoTestJSON {
	locations, _ := BuildTestLocationMap(workDir)
	return &GoTestJSON{LocationMap: locations}
}

// Name returns the parser name.
func (p *GoTestJSON) Name() string {
	return "go test json"
}

// goTestEvent represents a single event from go test -json output.
type goTestEvent struct {
	Time       string  `json:"Time"`
	Action     string  `json:"Action"`
	Package    string  `json:"Package"`
	ImportPath string  `json:"ImportPath"`
	Test       string  `json:"Test"`
	Elapsed    float64 `json:"Elapsed"`
	Output     string  `json:"Output"`
	// FailedBuild names the package whose build failure failed this one.
	FailedBuild string `json:"FailedBuild"`
}

// getPackage returns the package name from either Package or ImportPath field.
// Build events name the test variant ("p [p.test]", "p_test [p.test]"); they
// belong to the package under test, p.
func (e *goTestEvent) getPackage() string {
	if e.Package != "" {
		return e.Package
	}
	if _, variant, ok := strings.Cut(e.ImportPath, " ["); ok {
		if pkg, ok := strings.CutSuffix(variant, ".test]"); ok {
			return pkg
		}
	}
	return e.ImportPath
}

// truncateFailure converts multi-line error messages to single line and truncates to maxLen.
func truncateFailure(message string, maxLen int) string {
	singleLine := strings.ReplaceAll(message, "\n", " ")
	singleLine = regexp.MustCompile(`\s+`).ReplaceAllString(singleLine, " ")
	singleLine = strings.TrimSpace(singleLine)
	if len(singleLine) > maxLen {
		return singleLine[:maxLen-3] + "..."
	}
	return singleLine
}

// ParseStream reads test output line-by-line and updates task progress.
// Returns (passCount, failCount, error).
func (p *GoTestJSON) ParseStream(output io.Reader, stdout io.Writer, t *task.Task) (int, int, error) {
	failuresByTest := make(map[string]string)
	testCount := 0
	passCount := 0
	failureCount := 0

	scanner := bufio.NewScanner(output)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()

		// Write raw line to stdout buffer
		_, _ = stdout.Write([]byte(line + "\n"))

		// Try to parse as JSON
		var event goTestEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			// Log unparseable line for debugging with reason
			trimmed := strings.TrimSpace(line)
			if len(trimmed) > 0 {
				truncated := truncateFailure(trimmed, 200)
				if strings.Contains(strings.ToUpper(trimmed), "FAIL") ||
					strings.Contains(strings.ToLower(trimmed), "error") ||
					strings.Contains(strings.ToLower(trimmed), "panic") {
					if t != nil {
						t.Warnf("Non-JSON output: %s", truncated)
					}
				} else {
					logger.Debugf("JSON unmarshal failed (%v): %s", err, truncated)
				}
			}
			continue
		}

		// Update task progress based on action
		switch event.Action {
		case "run":
			if event.Test != "" {
				testCount++
			}
		case "pass":
			if event.Test != "" {
				passCount++
				// Only log passing tests at verbose level
				if t != nil && logger.V(2).Enabled() {
					t.Warnf("✓ %s", event.Test)
				}
			}
		case "skip":
			if event.Test != "" {
				// Only log skipped tests at verbose level
				if t != nil && logger.V(1).Enabled() {
					t.Warnf("⊝ %s", event.Test)
				}
			}
		case "fail":
			if event.Test != "" {
				failureCount++
				if event.Output != "" {
					failuresByTest[event.Test] = event.Output
				}
				// Always log failing tests
				if t != nil && logger.V(1).Enabled() {
					if event.Output != "" {
						truncated := truncateFailure(event.Output, 200)
						t.Warnf("✗ %s: %s", event.Test, truncated)
					} else {
						t.Warnf("✗ %s", event.Test)
					}
				}
			}
		}

		// Update task with pretty formatting
		if t != nil && (testCount > 0 || failureCount > 0) {
			p.updateTaskStatus(t, passCount, failureCount, testCount)
		}
	}

	if err := scanner.Err(); err != nil {
		return passCount, failureCount, err
	}

	return passCount, failureCount, nil
}

// updateTaskStatus updates the task name with pretty-formatted pass/fail counts.
func (p *GoTestJSON) updateTaskStatus(t *task.Task, passed, failed, total int) {
	var status string
	switch {
	case failed > 0:
		status = fmt.Sprintf("tests (%d passed, %d failed, %d total)", passed, failed, total)
	case total > 0:
		status = fmt.Sprintf("tests (%d passed, %d total)", passed, total)
	default:
		status = "tests"
	}
	t.SetName(status)
}

// Parse reads test output and returns all test results (pass, fail, skip).
func (p *GoTestJSON) Parse(output io.Reader) ([]Test, error) {
	run := goTestJSONRun{
		parser:            p,
		tests:             make(map[string]*Test),
		testOutputs:       make(map[string]*strings.Builder),
		buildErrors:       make(map[string]*strings.Builder),
		packageOutputs:    make(map[string]*strings.Builder),
		packagesWithTests: make(map[string]bool),
		timeoutPanics:     make(map[string]string),
	}
	scanner := bufio.NewScanner(output)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		var event goTestEvent
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, fmt.Errorf("failed to parse go test json line: %w", err)
		}
		if event.Action == "output" && strings.HasPrefix(event.Output, goTimeoutPanicPrefix) {
			run.timeoutPanics[event.getPackage()] = strings.TrimSpace(event.Output)
		}
		if event.Test == "" {
			run.packageEvent(event)
		} else {
			run.testEvent(event)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return run.results(), nil
}

type goTestJSONRun struct {
	parser            *GoTestJSON
	tests             map[string]*Test
	testOutputs       map[string]*strings.Builder
	buildErrors       map[string]*strings.Builder
	packageOutputs    map[string]*strings.Builder
	packagesWithTests map[string]bool
	timeoutPanics     map[string]string
}

func (run *goTestJSONRun) packageEvent(event goTestEvent) {
	pkg := event.getPackage()
	switch event.Action {
	case "build-output":
		if _, exists := run.buildErrors[pkg]; !exists {
			run.buildErrors[pkg] = &strings.Builder{}
		}
		run.buildErrors[pkg].WriteString(event.Output)
	case "build-fail":
		testKey := pkg + "::build-failed"
		buildMsg := ""
		if builder, exists := run.buildErrors[pkg]; exists {
			buildMsg = builder.String()
			delete(run.buildErrors, pkg)
		}
		run.tests[testKey] = &Test{
			Name:      "Build Failed",
			Package:   pkg,
			Framework: GoTest,
			Failed:    true,
			Message:   buildMsg,
		}
	case "output":
		// Collect package-level output for benchmark parsing
		if _, exists := run.packageOutputs[pkg]; !exists {
			run.packageOutputs[pkg] = &strings.Builder{}
		}
		run.packageOutputs[pkg].WriteString(event.Output)
	case "pass":
		run.packagePassed(pkg, time.Duration(event.Elapsed*float64(time.Second)))
	case "skip":
		testKey := pkg + "::package-skipped"
		run.tests[testKey] = &Test{
			Name:      "No test files",
			Package:   pkg,
			Framework: GoTest,
			Skipped:   true,
			Message:   "[no test files]",
		}
	}
}

func (run *goTestJSONRun) packagePassed(pkg string, duration time.Duration) {
	// Package-level pass — check for benchmark results in collected output
	benchmarksFound := false
	if builder, exists := run.packageOutputs[pkg]; exists {
		for _, outputLine := range strings.Split(builder.String(), "\n") {
			if name, br := parseBenchmarkLine(outputLine); br != nil {
				benchmarksFound = true
				testKey := pkg + "::" + name
				if existing, ok := run.tests[testKey]; ok && existing.Benchmark != nil {
					existing.Benchmark.Samples = append(existing.Benchmark.Samples, br.NsPerOp)
					existing.Benchmark.Iterations = br.Iterations
					existing.Benchmark.NsPerOp = br.NsPerOp
					continue
				}
				br.Samples = []float64{br.NsPerOp}
				run.tests[testKey] = &Test{
					Name:      name,
					Package:   pkg,
					Framework: GoTest,
					Passed:    true,
					Duration:  duration,
					Benchmark: br,
				}
			}
		}
	}
	// Nothing ran in this package: no per-test events and no
	// benchmark lines. Surface a wrapper entry so the captured
	// setup/teardown logs aren't silently lost.
	if !benchmarksFound && !run.packagesWithTests[pkg] {
		if builder, exists := run.packageOutputs[pkg]; exists && strings.TrimSpace(builder.String()) != "" {
			testKey := pkg + "::package-output"
			run.tests[testKey] = &Test{
				Name:      "No tests to run",
				Package:   pkg,
				Framework: GoTest,
				Skipped:   true,
				Message:   "[no tests to run]",
			}
			cleaned := ansiRe.ReplaceAllString(builder.String(), "")
			b := &strings.Builder{}
			b.WriteString(cleaned)
			run.testOutputs[testKey] = b
		}
	}
}

func (run *goTestJSONRun) testEvent(event goTestEvent) {
	run.packagesWithTests[event.Package] = true
	testKey := event.Package + "::" + event.Test

	if event.Action == "output" && event.Output != "" {
		run.testOutput(event, testKey)
	}
	switch event.Action {
	case "run":
		// Initialize test entry on first run
		if _, exists := run.tests[testKey]; !exists {
			run.tests[testKey] = &Test{
				Name:      event.Test,
				Package:   event.Package,
				Framework: GoTest,
			}
		}

	case "pass", "bench":
		duration := time.Duration(event.Elapsed * float64(time.Second))
		if test, exists := run.tests[testKey]; exists {
			test.Passed = true
			test.Failed = false
			test.Skipped = false
			test.Duration = duration
		} else {
			run.tests[testKey] = &Test{
				Name:      event.Test,
				Package:   event.Package,
				Framework: GoTest,
				Passed:    true,
				Duration:  duration,
			}
		}

	case "fail":
		// Parse failure details and mark as failed
		test := run.parser.parseTestOutput(event.Test, event.Package, event.Output)
		test.Duration = time.Duration(event.Elapsed * float64(time.Second))
		run.tests[testKey] = test

	case "skip":
		// Mark test as skipped
		duration := time.Duration(event.Elapsed * float64(time.Second))
		if test, exists := run.tests[testKey]; exists {
			test.Skipped = true
			test.Failed = false
			test.Duration = duration
		} else {
			run.tests[testKey] = &Test{
				Name:      event.Test,
				Package:   event.Package,
				Framework: GoTest,
				Skipped:   true,
				Duration:  duration,
			}
		}
	}
}

func (run *goTestJSONRun) testOutput(event goTestEvent, testKey string) {
	// Skip test header/footer lines
	trimmed := strings.TrimSpace(event.Output)
	if strings.HasPrefix(trimmed, "=== RUN") || strings.HasPrefix(trimmed, "--- PASS") ||
		strings.HasPrefix(trimmed, "--- FAIL") || strings.HasPrefix(trimmed, "--- SKIP") ||
		strings.HasPrefix(trimmed, "=== PAUSE") || strings.HasPrefix(trimmed, "=== CONT") {
		return
	}

	// Parse benchmark result lines from test-level output
	if name, br := parseBenchmarkLine(trimmed); br != nil {
		benchKey := event.Package + "::" + name
		if t, exists := run.tests[benchKey]; exists && t.Benchmark != nil {
			t.Benchmark.Samples = append(t.Benchmark.Samples, br.NsPerOp)
			t.Benchmark.Iterations = br.Iterations
			t.Benchmark.NsPerOp = br.NsPerOp
		} else if exists {
			br.Samples = []float64{br.NsPerOp}
			t.Benchmark = br
		} else {
			br.Samples = []float64{br.NsPerOp}
			run.tests[benchKey] = &Test{
				Name:      name,
				Package:   event.Package,
				Framework: GoTest,
				Benchmark: br,
			}
		}
	}

	if _, exists := run.testOutputs[testKey]; !exists {
		run.testOutputs[testKey] = &strings.Builder{}
	}
	run.testOutputs[testKey].WriteString(event.Output)
}

func (run *goTestJSONRun) results() []Test {
	markGoTimeoutPanics(run.tests, run.timeoutPanics)

	// Convert map to slice and attach individual test output and locations.
	// Ginkgo bootstrap tests (functions whose body calls RunSpecs) are kept here
	// and tagged via IsGinkgoBootstrap; dedupe against real Ginkgo specs happens
	// in runner.parseTestResults where both sources are known.
	results := make([]Test, 0, len(run.tests))
	for testKey, test := range run.tests {
		if run.parser.isGinkgoBootstrap(test.Name) {
			test.IsGinkgoBootstrap = true
			// Fold package-level output (log lines emitted before any test
			// `run` event, plus the trailing `ok pkg 0.xs` summary) into the
			// wrapper test's stdout so it actually surfaces in the UI.
			if pkgOut, exists := run.packageOutputs[test.Package]; exists {
				if existing, ok := run.testOutputs[testKey]; ok {
					merged := existing.String() + pkgOut.String()
					run.testOutputs[testKey] = &strings.Builder{}
					run.testOutputs[testKey].WriteString(merged)
				} else {
					run.testOutputs[testKey] = pkgOut
				}
			}
		}
		if output, exists := run.testOutputs[testKey]; exists {
			test.Stdout = strings.TrimSpace(output.String())
		}
		run.parser.applyLocationFromMap(test)
		run.parser.applyContext(test)
		results = append(results, *test)
	}

	return results
}

// goTimeoutPanicPrefix starts the output line the testing package's alarm
// emits when `go test -timeout` fires: "panic: test timed out after 1s".
const goTimeoutPanicPrefix = "panic: test timed out after "

// markGoTimeoutPanics flags every test still running in a package whose
// binary hit its own -timeout as Failed + TimedOut. go test -json emits no
// terminal event for those tests: the panic arrives as output on the last
// running test, followed only by the package-level fail.
func markGoTimeoutPanics(tests map[string]*Test, timeoutPanics map[string]string) {
	for _, test := range tests {
		panicLine, timedOut := timeoutPanics[test.Package]
		if !timedOut || test.Passed || test.Failed || test.Skipped {
			continue
		}
		test.Failed = true
		test.TimedOut = true
		test.Message = panicLine
	}
}

// isGinkgoBootstrap checks if the test is a Ginkgo bootstrap function.
func (p *GoTestJSON) isGinkgoBootstrap(testName string) bool {
	if p.LocationMap == nil {
		return false
	}
	if loc, ok := p.LocationMap[testName]; ok {
		return loc.IsGinkgoBootstrap
	}
	return false
}

// applyLocationFromMap sets File and Line from the location map if available.
// For subtests like "TestFoo/subtest", it looks up the parent test "TestFoo".
func (p *GoTestJSON) applyLocationFromMap(test *Test) {
	if p.LocationMap == nil {
		return
	}

	// Try exact match first
	testName := test.Name
	if loc, ok := p.LocationMap[testName]; ok {
		test.File = loc.File
		test.Line = loc.Line
		return
	}

	// For subtests, extract parent test name (before first /)
	if idx := strings.Index(testName, "/"); idx > 0 {
		parentName := testName[:idx]
		if loc, ok := p.LocationMap[parentName]; ok {
			test.File = loc.File
			test.Line = loc.Line
		}
	}
}

func (p *GoTestJSON) applyContext(test *Test) {
	ctx := GoTestContext{}
	if idx := strings.LastIndex(test.Name, "/"); idx > 0 {
		ctx.ParentTest = test.Name[:idx]
	}
	if ctx != (GoTestContext{}) {
		test.Context = ctx
	}
}

// parseBenchmarkLine parses a benchmark result line and returns a BenchmarkResult.
// Returns nil if the line is not a benchmark result.
func parseBenchmarkLine(line string) (name string, result *BenchmarkResult) {
	m := benchmarkResultRe.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return "", nil
	}
	iterations, _ := strconv.Atoi(m[2])
	nsPerOp, _ := strconv.ParseFloat(m[3], 64)
	br := &BenchmarkResult{
		Iterations: iterations,
		NsPerOp:    nsPerOp,
	}
	if m[4] != "" {
		br.MBPerSec, _ = strconv.ParseFloat(m[4], 64)
	}
	if m[5] != "" {
		br.BytesPerOp, _ = strconv.ParseInt(m[5], 10, 64)
	}
	if m[6] != "" {
		br.AllocsPerOp, _ = strconv.ParseInt(m[6], 10, 64)
	}
	// Strip the -N GOMAXPROCS suffix from the name
	name = m[1]
	if idx := strings.LastIndex(name, "-"); idx > 0 {
		if _, err := strconv.Atoi(name[idx+1:]); err == nil {
			name = name[:idx]
		}
	}
	return name, br
}

// parseTestOutput extracts failure message from go test output.
// File and Line are set later via applyLocationFromMap using AST data.
func (p *GoTestJSON) parseTestOutput(testName, pkgName, output string) *Test {
	lines := strings.Split(output, "\n")
	var message string

	for _, logLine := range lines {
		if strings.TrimSpace(logLine) != "" && !strings.HasPrefix(logLine, "---") {
			message += logLine + "\n"
		}
	}

	cleanMessage := strings.TrimSpace(message)
	return &Test{
		Name:          testName,
		Package:       pkgName,
		Message:       cleanMessage,
		FailureDetail: ParseFailureDetail(cleanMessage),
		Framework:     GoTest,
		Failed:        true,
	}
}
