package baseline

import (
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/testrunner/parsers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR gate baseline", func() {
	It("retains original failures while filtering", func() {
		tests := []parsers.Test{{Name: "retry", Failed: true}}
		lint := []*linters.LinterResult{{Linter: "example", Violations: []models.Violation{{File: "feature.go"}}}}
		FilterNewTestFailures(tests, ExtractFailedTestKeys(tests))
		FilterNewViolations(lint, ExtractViolationKeys(lint))
		Expect(tests[0].BaselineFailed).To(BeTrue())
		Expect(lint[0].BaselineViolations).To(HaveLen(1))
		Expect(lint[0].Violations).To(BeEmpty())
	})
})
