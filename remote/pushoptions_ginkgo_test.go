package remote

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ParsePushOptions", func() {
	It("runs tests then lint, ungated and unsteered, when the push carries no gavel option", func() {
		req, err := ParsePushOptions([]string{"ci.skip", "gavel.env={}"})
		Expect(err).NotTo(HaveOccurred())
		Expect(req.Kinds).To(Equal([]string{KindTest, KindLint}))
		Expect(req.Gate).To(BeFalse())
		Expect(req.Steered).To(BeFalse())
		Expect(req.Jobs()).To(Equal([]Job{{Kind: KindTest}, {Kind: KindLint}}))
	})

	It("splits the selectors between the test and lint jobs by the kind that reads them", func() {
		req, err := ParsePushOptions([]string{
			"gavel.frameworks=go", "gavel.linters=golangci-lint", "gavel.tags=smoke", "gavel.tags=gl",
			"gavel.paths=pkg/a", "gavel.focus=TestA", "gavel.timeout=5m", "gavel.gate=true",
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(req.Gate).To(BeTrue())
		Expect(req.Steered).To(BeTrue())
		shared := Job{Tags: []string{"smoke", "gl"}, Paths: []string{"pkg/a"}, Timeout: "5m"}
		test, lint := shared, shared
		test.Kind, test.Frameworks, test.Focus = KindTest, []string{"go"}, "TestA"
		lint.Kind, lint.Linters = KindLint, []string{"golangci-lint"}
		Expect(req.Jobs()).To(Equal([]Job{test, lint}))
	})

	It("runs only the kinds the push names, once each, in the order named", func() {
		req, err := ParsePushOptions([]string{"gavel.kind=lint", "gavel.kind=test", "gavel.kind=lint"})
		Expect(err).NotTo(HaveOccurred())
		Expect(req.Kinds).To(Equal([]string{KindLint, KindTest}))
		Expect(req.Steered).To(BeTrue())
	})

	DescribeTable("refuses options that would run something other than what was asked",
		func(reason string, options ...string) {
			_, err := ParsePushOptions(options)
			Expect(err).To(MatchError(ContainSubstring(reason)))
		},
		Entry("a misspelt option", "unknown push option gavel.tag", "gavel.tag=smoke"),
		Entry("a gavel option without a value", "want gavel.kind=<value>", "gavel.kind"),
		Entry("an unknown kind", `must be "test" or "lint"`, "gavel.kind=exec"),
		Entry("linters on a test-only push", "add -o gavel.kind=lint", "gavel.kind=test", "gavel.linters=ruff"),
		Entry("a focus on a lint-only push", "add -o gavel.kind=test", "gavel.kind=lint", "gavel.focus=TestA"),
		Entry("two timeouts", "gavel.timeout is given more than once", "gavel.timeout=1m", "gavel.timeout=2m"),
		Entry("a gate that is not a bool", "must be true or false", "gavel.gate=yes"),
		Entry("a flag-like framework", "frameworks value", "gavel.frameworks=--exec=rm"),
		Entry("a path leaving the checkout", "may not leave the checkout", "gavel.paths=../other"),
		Entry("an unparseable timeout", "job timeout", "gavel.timeout=soon"),
	)
})
