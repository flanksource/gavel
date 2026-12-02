package fixtures

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("step cel over an absent top-level output", func() {
	vars := map[string]any{"outputs": map[string]any{"exitCode": 0}}

	DescribeTable("reads the absent root as null instead of failing to compile",
		func(expression string) {
			ok, _, err := evalStepCEL(expression, vars)
			Expect(err).NotTo(HaveOccurred())
			Expect(ok).To(BeTrue())
		},
		Entry("null comparison", "records == null"),
		Entry("field chain through the absent root", "records.truncated != true"),
	)

	It("propagates null through ! and reports a non-boolean, not an undeclared reference", func() {
		_, _, err := evalStepCEL("!records.truncated", vars)
		Expect(err).To(MatchError(ContainSubstring("did not return a boolean: got <nil>")))
		Expect(err.Error()).NotTo(ContainSubstring("undeclared reference"))
	})
})
