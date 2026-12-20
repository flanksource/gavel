package todos

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("TODO front-matter hooks", func() {
	It("keeps a hook's inline config when the front matter is written back", func() {
		parsed, err := ParseFrontmatter("---\ntitle: hooked\nhooks:\n  - name: files\n    kind: github-file-commands\n    on: {kinds: [exec]}\n    root: out\n    limits: {lines: 3}\n---\nbody\n")
		Expect(err).NotTo(HaveOccurred())
		Expect(string(parsed.Frontmatter.Hooks[0].Config)).To(MatchJSON(`{"root":"out","limits":{"lines":3}}`), "parsed")

		written, err := WriteFrontmatter(&parsed.Frontmatter, parsed.MarkdownContent)
		Expect(err).NotTo(HaveOccurred())
		reparsed, err := ParseFrontmatter(written)
		Expect(err).NotTo(HaveOccurred())
		Expect(reparsed.Frontmatter.Hooks).To(HaveLen(1))
		hook := reparsed.Frontmatter.Hooks[0]
		Expect([]string{hook.Name, hook.Kind, hook.On.Kinds[0]}).To(Equal([]string{"files", "github-file-commands", "exec"}))
		Expect(string(hook.Config)).To(MatchJSON(`{"root":"out","limits":{"lines":3}}`), written)
	})
})
