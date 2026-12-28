package testrunner

import (
	"fmt"
	"slices"

	"github.com/flanksource/clicky/exec"
	"github.com/flanksource/gavel/testrunner/parsers"
)

// goBatchStop is how a go test batch ended early: its supervisor killed it
// (the run's --timeout, or the run stopping), or a package past its
// --test-timeout had no test binary to kill and took the batch down with it.
type goBatchStop struct {
	Supervised   bool
	RunTimedOut  bool
	DeadlineKill bool
}

// notRunReason is why go test never started a package of the batch, "" for a
// batch that ran to its end, in which a package with no results failed.
func (s goBatchStop) notRunReason() string {
	switch {
	case s.Supervised && s.RunTimedOut:
		return "not run: the run timed out before go test started this package"
	case s.Supervised:
		return "not run: the run was stopped before go test started this package"
	case s.DeadlineKill:
		return "not run: go test was killed when a package exceeded its --test-timeout, before it started this package"
	default:
		return ""
	}
}

// notRunSuites are the results of a package go test never started: skipped,
// with the reason, and no output, since the batch's is not the package's.
func notRunSuites(importPath, reason string) parsers.TestSuiteResults {
	return parsers.TestSuiteResults{{Framework: parsers.GoTest, Tests: parsers.Tests{{
		Name: "Go test execution", Package: importPath, Skipped: true, Message: reason,
	}}}}
}

// batchFailure is the failure of a go test batch that exited non-zero with no
// failed test. A batch stopped before its packages started has only packages
// not run, which must not pass for a successful run.
func (s goBatchStop) batchFailure(result *exec.ExecResult) parsers.TestResults {
	test := parsers.Test{Name: "Go test execution", Failed: true, Message: fmt.Sprintf("go test exited %d without reporting a failure", result.ExitCode),
		Stdout: parsers.GoTestOutputText(result.Stdout)}
	if s.notRunReason() != "" {
		test.TimedOut = s.RunTimedOut || s.DeadlineKill
		test.Message = "go test was stopped before it ran every package"
	}
	return parsers.TestResults{Framework: parsers.GoTest, ExitCode: result.ExitCode, Stderr: result.Stderr, Tests: parsers.Tests{test}}
}

// cutShort marks a package of a stopped batch timed out if the stop reached
// it: go test sent no result for it, or its test binary (ran) was stopped. One
// stopped with no unfinished test, as in TestMain, gets a timeout of its own.
func cutShort(suites parsers.TestSuiteResults, importPath, marker string, ran bool) bool {
	incomplete := slices.ContainsFunc(suites, func(s parsers.TestResults) bool { return s.Incomplete })
	if !ran && !incomplete {
		return false
	}
	if markGoPackageTimedOut(suites, marker) {
		return true
	}
	return ran && addPackageTimeout(suites, importPath, marker)
}

// addPackageTimeout replaces the package failure go test reports for the test
// binary it killed with a timeout.
func addPackageTimeout(suites parsers.TestSuiteResults, importPath, message string) bool {
	if len(suites) == 0 {
		return false
	}
	dropPackageFailure(suites)
	suites[0].Tests = append(suites[0].Tests, parsers.Test{Name: "go test Timeout", Package: importPath, Failed: true, TimedOut: true,
		Message: message, Stdout: parsers.GoTestOutputText(suites[0].Stdout)})
	return true
}

// markGoPackageTimedOut marks what the kill cut short in a package of a
// killed batch: its tests with no result, and its missing pass or fail
// (parsers.PackageIncompleteTest). The package failure go test reports for a
// test binary it killed (parsers.PackageFailedTest) is that kill again, and is
// dropped once a test of the package is marked. A package that finished keeps
// its results and reports false: the kill did not touch it.
func markGoPackageTimedOut(suites parsers.TestSuiteResults, marker string) bool {
	marked := false
	for si := range suites {
		for ti := range suites[si].Tests {
			test := &suites[si].Tests[ti]
			if test.Name == parsers.PackageIncompleteTest {
				test.TimedOut, test.Message, marked = true, marker, true
				test.Stdout = parsers.GoTestOutputText(suites[si].Stdout)
				continue
			}
			marked = markSubtreeTimedOut(test, marker) || marked
		}
	}
	if marked {
		dropPackageFailure(suites)
	}
	return marked
}

func dropPackageFailure(suites parsers.TestSuiteResults) {
	for si := range suites {
		suites[si].Tests = slices.DeleteFunc(suites[si].Tests, func(t parsers.Test) bool { return t.Name == parsers.PackageFailedTest })
	}
}
