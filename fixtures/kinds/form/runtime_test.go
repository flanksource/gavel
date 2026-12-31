package form_test

import (
	"context"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/prompt"
	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/form"
)

const (
	pageSource   = "export default function Approve() { return null }"
	widgetSource = "export default { formats: {} }"
)

// runPageDocument writes the fixture and its page sources into one directory
// and runs it, returning the first result.
func runPageDocument(document string, sources map[string]string, opts fixtures.RunOptions) fixtures.FixtureResult {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	for name, content := range sources {
		Expect(os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600)).To(Succeed())
	}
	path := filepath.Join(dir, "page.fixture.yaml")
	Expect(os.WriteFile(path, []byte(document), 0o600)).To(Succeed())
	file, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})
	Expect(err).ToNot(HaveOccurred())
	opts.WorkDir = dir
	results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{file}, opts)
	Expect(err).ToNot(HaveOccurred())
	return results[0]
}

func pageDocument(extra string) string {
	return `kind: Fixture
steps:
  - id: approval
    kind: form
` + extra + `
    schema:
      type: object
      required: [ok]
      properties:
        ok: {type: boolean}
        nested:
          type: object
          x-clicky-extensions: [{ref: widgets/toggle.tsx}]
`
}

var _ = Describe("form kind page runtimes", func() {
	It("ships the page and every x-clicky-extensions ref, keyed relative to the fixture dir", func() {
		prompter := answering(map[string]any{"ok": true}, false)
		result := runPageDocument(pageDocument("    page: pages/approve.tsx"),
			map[string]string{"pages/approve.tsx": pageSource, "widgets/toggle.tsx": widgetSource},
			fixtures.RunOptions{Prompter: prompter})

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(prompter.asked).To(HaveLen(1))
		Expect(prompter.asked[0]).To(And(
			HaveField("Runtime", "clicky-ui"),
			HaveField("Page", "pages/approve.tsx"),
			HaveField("Files", map[string]string{"pages/approve.tsx": pageSource, "widgets/toggle.tsx": widgetSource}),
		))
	})

	It("lets --facet-runtime override the step's runtime", func() {
		prompter := answering(map[string]any{"ok": true}, false)
		runPageDocument(pageDocument("    runtime: facet"), map[string]string{"widgets/toggle.tsx": widgetSource},
			fixtures.RunOptions{Prompter: prompter, FacetRuntime: "facet@1.2.0"})

		Expect(prompter.asked).To(HaveLen(1))
		Expect(prompter.asked[0].Runtime).To(Equal("facet@1.2.0"))
		Expect(prompter.asked[0].Page).To(BeEmpty())
	})

	It("still validates a page's answer against the schema", func() {
		result := runPageDocument(pageDocument("    page: pages/approve.tsx"),
			map[string]string{"pages/approve.tsx": pageSource, "widgets/toggle.tsx": widgetSource},
			fixtures.RunOptions{Prompter: answering(map[string]any{"ok": "yes"}, false)})

		Expect(result.Status).To(Equal(task.StatusFAIL))
		Expect(result.Error).To(ContainSubstring("answer does not match its schema"))
	})

	DescribeTable("refuses a page source outside the fixture dir",
		func(page, expected string) {
			prompter := answering(map[string]any{"ok": true}, false)
			result := runPageDocument(pageDocument("    page: "+page), map[string]string{"widgets/toggle.tsx": widgetSource},
				fixtures.RunOptions{Prompter: prompter})

			Expect(result.Status).To(Equal(task.StatusFAIL))
			Expect(result.Error).To(ContainSubstring(expected))
			Expect(prompter.asked).To(BeEmpty())
		},
		Entry("a parent escape", "../outside.tsx", `page "../outside.tsx" escapes the fixture directory`),
		Entry("an absolute path", "/etc/passwd", `page "/etc/passwd" must be relative to the fixture directory`),
	)

	It("fails a page form on the terminal, which cannot render it", func() {
		_, err := form.TTYPrompter{By: "operator"}.Ask(context.Background(), prompt.Prompt{Title: "Approve", Page: "pages/approve.tsx"})

		Expect(err).To(MatchError(`form "Approve" has a custom page, which needs the UI: run with --ui`))
	})
})
