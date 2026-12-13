package testrunner

import (
	"slices"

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
				continue
			}
			marked = markSubtreeTimedOut(test, marker) || marked
		}
	}
	if marked {
		for si := range suites {
			suites[si].Tests = slices.DeleteFunc(suites[si].Tests, func(t parsers.Test) bool { return t.Name == parsers.PackageFailedTest })
		}
	}
	return marked
}
