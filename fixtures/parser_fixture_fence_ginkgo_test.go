package fixtures

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func fenced(info, body string) string {
	return "```" + info + "\n" + body + "```\n"
}

var _ = Describe("yaml fixture fence", func() {
	It("lowers every step of the embedded fixture document into the enclosing section", func() {
		content := "## Verification\n\n" + fenced("yaml fixture", `kind: Fixture
env:
  GREETING: hi
steps:
  - name: says hi
    exec: echo $GREETING
  - kind: exec
    id: second
    exec: "true"
`)

		tree, err := ParseMarkdownContentWithTree("todo verification", content, GinkgoT().TempDir(), &FrontMatter{Env: map[string]any{"BASE": "1"}}, ParseOptions{})

		Expect(err).ToNot(HaveOccurred())
		var tests []*FixtureNode
		tree.Walk(func(node *FixtureNode) {
			if node.Type == TestNode {
				tests = append(tests, node)
			}
		})
		Expect(tests).To(HaveLen(2))
		type step struct{ Name, Kind, Section string }
		got := []step{}
		for _, node := range tests {
			got = append(got, step{node.Name, node.Test.Step.Kind, node.Origin.SectionPath})
		}
		Expect(got).To(Equal([]step{
			{"says hi", "exec", "Content > Verification"},
			{"second", "exec", "Content > Verification"},
		}))
		Expect(tests[0].Test.FrontMatter.Env).To(Equal(map[string]any{"BASE": "1", "GREETING": "hi"}))
		Expect(tests[0].Origin.Line).To(Equal(8), "step lines are counted in the markdown, not the fence")
	})

	It("reports an invalid embedded document with the fence's line", func() {
		content := "## Verification\n\n" + fenced("yaml fixture", "kind: Fixture\nsteps: []\n")

		_, err := ParseMarkdownContentWithTree("todo verification", content, GinkgoT().TempDir(), nil, ParseOptions{})

		Expect(err).To(MatchError(ContainSubstring("yaml fixture at line 3: declares no steps")))
	})

	It("rejects a fence holding more than one document", func() {
		content := fenced("yaml fixture", "kind: Fixture\nsteps:\n  - exec: \"true\"\n---\nkind: Fixture\nsteps:\n  - exec: \"true\"\n")

		_, err := ParseMarkdownContentWithTree("todo verification", content, GinkgoT().TempDir(), nil, ParseOptions{})

		Expect(err).To(MatchError(ContainSubstring("holds 2 fixture documents, want 1")))
	})
})
