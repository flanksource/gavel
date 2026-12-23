package todos

import (
	"github.com/flanksource/gavel/todos/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("YAML verification fixtures", func() {
	const doc = "kind: Fixture\nsteps:\n  - exec: \"true\"\n"

	It("round-trips a document through its yaml fixture fence", func() {
		wrapped := WrapVerificationYAML(doc)

		Expect(wrapped).To(Equal("```yaml fixture\n" + doc + "```"))
		unwrapped, ok := UnwrapVerificationYAML(wrapped)
		Expect(ok).To(BeTrue())
		Expect(unwrapped).To(Equal(doc))
	})

	It("fences a document holding backticks with a longer fence", func() {
		withTicks := "kind: Fixture\nsteps:\n  - exec: |\n      echo '```'\n"

		unwrapped, ok := UnwrapVerificationYAML(WrapVerificationYAML(withTicks))

		Expect(ok).To(BeTrue())
		Expect(unwrapped).To(Equal(withTicks))
	})

	It("keeps an empty document empty", func() {
		Expect(WrapVerificationYAML("  \n")).To(BeEmpty())
	})

	DescribeTable("treats anything but a lone yaml fixture fence as markdown",
		func(markdown string) {
			_, ok := UnwrapVerificationYAML(markdown)
			Expect(ok).To(BeFalse())
		},
		Entry("empty", ""),
		Entry("a test fence", "```yaml test\npaths: [./...]\n```"),
		Entry("prose around the fence", "Run it:\n\n```yaml fixture\n"+doc+"```"),
		Entry("two fences", "```yaml fixture\n"+doc+"```\n\n```yaml fixture\n"+doc+"```"),
	)

	It("parses a wrapped document as the todo's verification steps", func() {
		nodes, err := ParseVerificationMarkdown(VerificationMarkdownOptions{
			Name: "todo", Markdown: WrapVerificationYAML(doc), SourceDir: GinkgoT().TempDir(),
		})

		Expect(err).ToNot(HaveOccurred())
		Expect(nodes).To(HaveLen(1))
		Expect(nodes[0].Test.Step.Kind).To(Equal("exec"))
	})

	It("declares a definition of done from a YAML verification", func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())

		dod, err := BuildDefinitionOfDone(DefinitionOfDoneOptions{
			WorkDir: GinkgoT().TempDir(),
			Todos:   []*types.TODO{{VerificationMarkdown: WrapVerificationYAML(doc)}},
		})

		Expect(err).ToNot(HaveOccurred())
		Expect(dod.Declared()).To(BeTrue())
		Expect(dod.Fixture).To(ContainSubstring("```yaml fixture\n" + doc + "```"))
	})
})
