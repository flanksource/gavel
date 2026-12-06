package testrunner

import (
	"errors"
	"fmt"
	"slices"

	"github.com/flanksource/clicky/exec"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/testrunner/parsers"
)

type interruptedPackage struct {
	framework  Framework
	path       string
	importPath string
	result     *exec.ExecResult
	cause      error
}

func (p interruptedPackage) apply(suites parsers.TestSuiteResults) parsers.TestSuiteResults {
	suites = slices.DeleteFunc(suites, func(suite parsers.TestResults) bool { return suite.Incomplete })
	marked := false
	for _, suite := range suites {
		for i := range suite.Tests {
			marked = p.markSubtree(&suite.Tests[i]) || marked
		}
	}
	if marked {
		return suites
	}
	return append(suites, parsers.TestResults{
		Framework: p.framework, ExitCode: p.result.ExitCode, Command: p.result.Command,
		Tests: parsers.Tests{{
			Name:      fmt.Sprintf("%s Interrupted", p.framework),
			Framework: p.framework, PackagePath: p.path, Package: p.importPath,
			Failed: true, PackageInterruption: true, Interruption: interruptionReason(p.cause),
			Message: p.cause.Error(), Stdout: p.result.Stdout, Stderr: p.result.Stderr,
		}},
	})
}

func (p interruptedPackage) markSubtree(test *parsers.Test) bool {
	if len(test.Children) != 0 {
		marked := false
		for i := range test.Children {
			marked = p.markSubtree(&test.Children[i]) || marked
		}
		return marked
	}
	if test.Passed || test.Skipped || test.Failed || test.Warned {
		return false
	}
	test.Interruption = interruptionReason(p.cause)
	if test.Framework == "" {
		test.Framework = p.framework
	}
	if test.PackagePath == "" {
		test.PackagePath = p.path
	}
	test.Message = p.cause.Error()
	test.Pending, test.Running, test.Aborted, test.Waiting = false, false, false, false
	test.Failed = true
	return true
}

func interruptionReason(cause error) string {
	if errors.Is(cause, slots.ErrHostSwapping) {
		return slots.HostSwapping
	}
	return "slot-monitor-error"
}
