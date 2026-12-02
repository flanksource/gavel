package git_test

import (
	gavelgit "github.com/flanksource/gavel/git"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ValidateRefName", func() {
	DescribeTable("accepts full refs git check-ref-format accepts",
		func(ref string) {
			Expect(gavelgit.ValidateRefName(ref)).To(Succeed())
		},
		Entry("a branch ref", "refs/heads/main"),
		Entry("a proposal ref", "refs/gavel/comments/c-1/r-2"),
	)

	DescribeTable("rejects refs git check-ref-format rejects",
		func(ref, reason string) {
			Expect(gavelgit.ValidateRefName(ref)).To(MatchError(ContainSubstring(reason)))
		},
		Entry("an option", "--upload-pack=touch /tmp/pwned", "must start with refs/"),
		Entry("a short name", "main", "must start with refs/"),
		Entry("a newline", "refs/heads/a\n--all", badBranchChars),
		Entry("a NUL", "refs/heads/a\x00", badBranchChars),
		Entry("a refspec separator", "refs/heads/a:b", badBranchChars),
		Entry("a double dot", "refs/heads/a..b", `must not contain ".."`),
		Entry("an empty component", "refs/gavel//r", "empty path component"),
		Entry("a .lock component", "refs/heads/a.lock", `must not end with ".lock"`),
	)
})
