package fixtures

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a connection param in an expression", func() {
	vars := func() map[string]any {
		return map[string]any{"params": map[string]any{"db": ConnectionParam{Ref: "lab", Children: map[string]any{"database": "example_db"}}}}
	}

	DescribeTable("reads its reference and children",
		func(expression string, expected any) {
			Expect(EvalCELValue(expression, vars())).To(Equal(expected))
		},
		Entry("compared with its reference", "params.db == 'lab'", true),
		Entry("a child", "params.db.database", "example_db"),
		Entry("has a child", "has(params.db.database)", true),
		Entry("lacks a secret", "has(params.db.password)", false),
		Entry("as a result, its reference", "params.db", "lab"),
	)

	It("names the children it has when an expression reads one it lacks", func() {
		_, err := EvalCELValue("params.db.host", vars())
		Expect(err).To(MatchError(ContainSubstring("connection lab has no host; it has database")))
	})
})
