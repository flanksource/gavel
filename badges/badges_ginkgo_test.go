package badges_test

import (
	"testing"

	"github.com/flanksource/clicky/api"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/badges"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/testrunner/parsers"
)

func TestBadges(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Badges Suite")
}

func status(label, value string, tone api.Tone) api.LabelBadge {
	return api.Status{Label: value, Tone: tone}.LabelBadge(label)
}

var _ = DescribeTable("a test badge",
	func(summary parsers.TestSummary, value string, tone api.Tone) {
		Expect(badges.Tests(summary)).To(Equal(status("tests", value, tone)))
	},
	Entry("no tests", parsers.TestSummary{}, "none", api.ToneNeutral),
	Entry("all passed", parsers.TestSummary{Total: 42, Passed: 42}, "42 passed", api.ToneSuccess),
	Entry("some skipped", parsers.TestSummary{Total: 5, Passed: 3, Skipped: 2}, "3 passed, 2 skipped", api.ToneSuccess),
	Entry("all skipped", parsers.TestSummary{Total: 2, Skipped: 2}, "2 skipped", api.ToneNeutral),
	Entry("warned", parsers.TestSummary{Total: 5, Passed: 4, Warned: 1}, "1 warned, 4 passed", api.ToneWarning),
	Entry("failed", parsers.TestSummary{Total: 42, Failed: 2, Passed: 40}, "2 failed, 40 passed", api.ToneDanger),
	Entry("aborted", parsers.TestSummary{Total: 3, Aborted: 1, Passed: 2}, "1 aborted, 2 passed", api.ToneDanger),
	Entry("not started", parsers.TestSummary{Total: 3, Pending: 3}, "pending", api.ToneNeutral),
	Entry("running", parsers.TestSummary{Total: 3, Running: 1, Pending: 1, Passed: 1}, "running, 1 passed", api.ToneInfo),
	Entry("running with a failure", parsers.TestSummary{Total: 3, Running: 1, Failed: 1, Passed: 1}, "running, 1 failed, 1 passed", api.ToneDanger),
)

var _ = DescribeTable("a lint badge",
	func(summary badges.LintSummary, value string, tone api.Tone) {
		Expect(badges.Lint(summary)).To(Equal(status("lint", value, tone)))
	},
	Entry("clean", badges.LintSummary{}, "clean", api.ToneSuccess),
	Entry("one error", badges.LintSummary{Errors: 1}, "1 error", api.ToneDanger),
	Entry("errors and a warning", badges.LintSummary{Errors: 3, Warnings: 1}, "3 errors, 1 warning", api.ToneDanger),
	Entry("warnings", badges.LintSummary{Warnings: 2}, "2 warnings", api.ToneWarning),
	Entry("running", badges.LintSummary{Running: true}, "running", api.ToneInfo),
	Entry("a linter that could not run", badges.LintSummary{Failed: true}, "could not run", api.ToneDanger),
	Entry("a linter that could not run beside findings", badges.LintSummary{Failed: true, Errors: 2}, "could not run, 2 errors", api.ToneDanger),
)

var _ = Describe("SummarizeLint", func() {
	violations := func(severities ...models.ViolationSeverity) []models.Violation {
		out := make([]models.Violation, len(severities))
		for i, severity := range severities {
			out[i].Severity = severity
		}
		return out
	}

	It("counts violations by severity as gavel does, leaving out info and skipped linters", func() {
		Expect(badges.SummarizeLint([]*linters.LinterResult{
			nil,
			{Linter: "eslint", Success: true, Violations: violations(models.SeverityError, "", models.SeverityWarning, models.SeverityInfo)},
			{Linter: "ruff", Skipped: true, Error: "not installed", Violations: violations(models.SeverityError)},
		})).To(Equal(badges.LintSummary{Errors: 2, Warnings: 1}))
	})

	It("reports linters still in flight, that failed, or that timed out", func() {
		Expect(badges.SummarizeLint([]*linters.LinterResult{{Linter: "eslint", Status: linters.LinterStatusRunning}})).To(Equal(badges.LintSummary{Running: true}))
		Expect(badges.SummarizeLint([]*linters.LinterResult{{Linter: "eslint", Error: "bad config"}})).To(Equal(badges.LintSummary{Failed: true}))
		Expect(badges.SummarizeLint([]*linters.LinterResult{{Linter: "eslint", TimedOut: true}})).To(Equal(badges.LintSummary{Failed: true}))
	})
})
