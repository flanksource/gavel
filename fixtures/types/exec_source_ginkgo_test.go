package types

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/testrunner/parsers"
)

var _ = Describe("an exec step's resolved source and command", func() {
	const document = `kind: Fixture
steps:
  - id: greet
    kind: exec
    foreach: "['east coast', 'west']"
    exec: printf
    args: ["%s|%s", "{{.item}}", "it's {{.index}}"]
  - id: plain
    kind: exec
    exec: "true"
`
	const greetArgs = `args: ["%s|%s", "{{.item}}", "it's {{.index}}"]`

	run := func() fixtures.ExecutionSnapshot {
		GinkgoHelper()
		workDir := GinkgoT().TempDir()
		path := filepath.Join(workDir, "greet.fixture.yaml")
		Expect(os.WriteFile(path, []byte(document), 0o600)).To(Succeed())
		file, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		var last fixtures.ExecutionSnapshot
		sink := func(_ context.Context, snapshot fixtures.ExecutionSnapshot) error {
			last = snapshot
			return nil
		}
		_, _, err = fixtures.RunNodes(fixtures.WithProgressSink(context.Background(), sink), []*fixtures.FixtureNode{file}, fixtures.RunOptions{WorkDir: workDir})
		Expect(err).NotTo(HaveOccurred())
		return last
	}

	It("renders each foreach item's source over its item, and quotes its command for a shell", func() {
		steps := run().Root.Children[0].Children
		items := steps[0].Children
		Expect(items).To(HaveLen(2))
		for i, want := range []struct{ args, command string }{
			{`args: ["%s|%s", "east coast", "it's 0"]`, `printf '%s|%s' 'east coast' 'it'\''s 0'`},
			{`args: ["%s|%s", "west", "it's 1"]`, `printf '%s|%s' west 'it'\''s 1'`},
		} {
			result := items[i].Result
			Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
			Expect(result.Command).To(Equal(want.command))
			source := result.Metadata["source"].(parsers.SourceSnippet)
			Expect(source.Text).To(ContainSubstring(greetArgs))
			Expect(source.ResolvedError).To(BeEmpty())
			Expect(source.Resolved).To(Equal(strings.Replace(source.Text, greetArgs, want.args, 1)))
		}
	})

	It("leaves a foreach step's own source and a step without templates unresolved", func() {
		steps := run().Root.Children[0].Children
		for _, step := range steps {
			source := step.Result.Metadata["source"].(parsers.SourceSnippet)
			Expect(source.Text).NotTo(BeEmpty())
			Expect(source.Resolved).To(BeEmpty(), step.Name)
			Expect(source.ResolvedError).To(BeEmpty(), step.Name)
		}
	})
})
