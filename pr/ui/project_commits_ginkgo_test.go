package ui

import (
	"github.com/flanksource/gavel/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("project commits", func() {
	DescribeTable("commitHeader rejoins the parsed conventional header",
		func(commit models.Commit, want string) {
			Expect(commitHeader(commit)).To(Equal(want))
		},
		Entry("a plain subject", models.Commit{Subject: "bump deps"}, "bump deps"),
		Entry("a type", models.Commit{CommitType: "fix", Subject: "retry the fetch"}, "fix: retry the fetch"),
		Entry("a type and scope", models.Commit{CommitType: "feat", Scope: "ui", Subject: "add commits"}, "feat(ui): add commits"),
		Entry("a reference", models.Commit{CommitType: "fix", Subject: "retry", Reference: "42"}, "fix: retry #42"),
	)

	DescribeTable("projectCommitLimit",
		func(raw string, want int, valid bool) {
			got, err := projectCommitLimit(raw)
			Expect([]any{got, err == nil}).To(Equal([]any{want, valid}))
		},
		Entry("defaults when unset", "", defaultProjectCommitLimit, true),
		Entry("takes a value in range", "120", 120, true),
		Entry("takes the cap", "500", maxProjectCommitLimit, true),
		Entry("refuses zero", "0", 0, false),
		Entry("refuses over the cap", "501", 0, false),
		Entry("refuses a non-number", "ten", 0, false),
	)
})
