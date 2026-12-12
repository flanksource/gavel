package remote

import (
	"github.com/flanksource/gavel/remote/job"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ParsePushOptions", func() {
	It("runs tests then lint, ungated and unsteered, when the push carries no gavel option", func() {
		req, err := ParsePushOptions([]string{"ci.skip"}, BuiltinPushKinds)
		Expect(err).NotTo(HaveOccurred())
		Expect(req.Kinds).To(Equal([]string{job.KindTest, job.KindLint}))
		Expect(req.Gate).To(BeFalse())
		Expect(req.Steered).To(BeFalse())
		Expect(req.Jobs()).To(Equal([]job.Job{{Kind: job.KindTest}, {Kind: job.KindLint}}))
	})

	It("splits the selectors between the test and lint jobs by the kind that reads them", func() {
		req, err := ParsePushOptions([]string{
			"gavel.frameworks=go", "gavel.linters=golangci-lint", "gavel.tags=smoke", "gavel.tags=gl",
			"gavel.paths=pkg/a", "gavel.focus=TestA", "gavel.timeout=5m", "gavel.gate=true",
		}, BuiltinPushKinds)
		Expect(err).NotTo(HaveOccurred())
		Expect(req.Gate).To(BeTrue())
		Expect(req.Steered).To(BeTrue())
		shared := job.Job{Tags: []string{"smoke", "gl"}, Paths: []string{"pkg/a"}, Timeout: "5m"}
		test, lint := shared, shared
		test.Kind, test.Frameworks, test.Focus = job.KindTest, []string{"go"}, "TestA"
		lint.Kind, lint.Linters = job.KindLint, []string{"golangci-lint"}
		Expect(req.Jobs()).To(Equal([]job.Job{test, lint}))
	})

	It("runs only the kinds the push names, once each, in the order named", func() {
		req, err := ParsePushOptions([]string{"gavel.kind=lint", "gavel.kind=test", "gavel.kind=lint"}, BuiltinPushKinds)
		Expect(err).NotTo(HaveOccurred())
		Expect(req.Kinds).To(Equal([]string{job.KindLint, job.KindTest}))
		Expect(req.Steered).To(BeTrue())
	})

	DescribeTable("refuses options that would run something other than what was asked",
		func(reason string, options ...string) {
			_, err := ParsePushOptions(options, BuiltinPushKinds)
			Expect(err).To(MatchError(ContainSubstring(reason)))
		},
		Entry("a misspelt option", "unknown push option gavel.tag", "gavel.tag=smoke"),
		Entry("an environment, which a job carries itself now", "unknown push option gavel.env", `gavel.env={"A":"1"}`),
		Entry("a gavel option without a value", "want gavel.kind=<value>", "gavel.kind"),
		Entry("an unknown kind", "this server runs test, lint", "gavel.kind=exec"),
		Entry("linters on a test-only push", "add -o gavel.kind=lint", "gavel.kind=test", "gavel.linters=ruff"),
		Entry("a focus on a lint-only push", "add -o gavel.kind=test", "gavel.kind=lint", "gavel.focus=TestA"),
		Entry("two timeouts", "gavel.timeout is given more than once", "gavel.timeout=1m", "gavel.timeout=2m"),
		Entry("a gate that is not a bool", "must be true or false", "gavel.gate=yes"),
		Entry("a flag-like framework", "frameworks value", "gavel.frameworks=--exec=rm"),
		Entry("a path leaving the checkout", "may not leave the checkout", "gavel.paths=../other"),
		Entry("an unparseable timeout", "job timeout", "gavel.timeout=soon"),
	)

	Describe("server-defined kinds", func() {
		server := PushKinds{Known: []string{"deploy", "test"}}

		It("requires the push to name a kind when the server sets no default", func() {
			_, err := ParsePushOptions([]string{"gavel.paths=rules"}, server)
			Expect(err).To(MatchError(ContainSubstring("push option gavel.kind is required: this server runs deploy, test")))
		})

		It("refuses a kind the server does not run, the built-in ones included", func() {
			_, err := ParsePushOptions([]string{"gavel.kind=lint"}, server)
			Expect(err).To(MatchError(ContainSubstring("this server runs deploy, test")))
		})

		It("hands a server-defined kind every selector, validated as a job's values", func() {
			req, err := ParsePushOptions([]string{"gavel.kind=deploy", "gavel.paths=rules/fee.xml", "gavel.focus=Fee", "gavel.linters=oipa"}, server)
			Expect(err).NotTo(HaveOccurred())
			Expect(req.Jobs()).To(Equal([]job.Job{{Kind: "deploy", Paths: []string{"rules/fee.xml"}, Focus: "Fee", Linters: []string{"oipa"}}}))
			_, err = ParsePushOptions([]string{"gavel.kind=deploy", "gavel.paths=../etc"}, server)
			Expect(err).To(MatchError(ContainSubstring("may not leave the checkout")))
		})
	})
})
