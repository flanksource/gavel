package pullrequest

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/kinds/form"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPullRequest(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Pull request fixtures")
}

const prURL = "https://github.com/acme/example/pull/7"

var _ = Describe("pull_request", func() {
	It("grants authorization only to explicitly authorized local workers", func() {
		dir := GinkgoT().TempDir()
		path := filepath.Join(dir, "local.fixture.yaml")
		Expect(os.WriteFile(path, []byte("kind: Fixture\nsteps:\n  - kind: pull_request\n    action: commit\n    files: [README.md]\n"), 0600)).To(Succeed())
		input, err := json.Marshal(map[string]any{"options": fixtures.RunnerOptions{WorkDir: dir, Paths: []string{path}}})
		Expect(err).NotTo(HaveOccurred())
		run := func(stdio bool) string {
			var output bytes.Buffer
			Expect(fixtures.RunWorker(fixtures.WorkerIO{Input: bytes.NewReader(input), Output: &output, Stdio: stdio, AllowPRMutations: true})).To(Succeed())
			return output.String()
		}
		Expect(run(true)).To(ContainSubstring("requires host authorization"))
		Expect(run(false)).To(ContainSubstring("git rev-parse"))
	})
	It("accepts typed URL and thread parameters", func() {
		_, err := fixtures.ParseFixtureDocuments("example.yaml", []byte(`kind: Fixture
steps:
  - kind: pull_request
    action: resolve
    url: {$cel: params.pr.url}
    headSha: {$cel: params.git.sha}
    threads: {$cel: params.threads}
`), fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("rejects unsafe actions during parsing", func(spec string) {
		_, err := fixtures.ParseFixtureDocuments("example.yaml", []byte("kind: Fixture\nsteps:\n  - kind: pull_request\n    "+spec+"\n"), fixtures.ParseOptions{})
		Expect(err).To(HaveOccurred())
	}, Entry("missing lease", "action: push\n    url: "+prURL),
		Entry("empty scope", "action: commit\n    files: []"),
		Entry("retry", "action: commit\n    files: [a]\n    retry: {attempts: 2}"),
		Entry("poll", "action: commit\n    files: [a]\n    wait: {until: 'true'}"),
		Entry("mixed options", "action: status\n    url: "+prURL+"\n    files: [a]"))

	It("lowers a Markdown fence to a typed step", func() {
		file, err := fixtures.ParseMarkdownContentWithTree("test.md", "\x60\x60\x60yaml pull_request\nid: status\nurl: "+prURL+"\n\x60\x60\x60", "", nil, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(file.Children).To(HaveLen(1))
		Expect(file.Children[0].Test.Step.Kind).To(Equal("pull_request"))
	})

	It("keeps the preceding Markdown command ahead of a publication step", func() {
		file, err := fixtures.ParseMarkdownContentWithTree("test.md", "```bash\npwd\n```\n\n```yaml pull_request\naction: commit\nfiles: [README.md]\n```", "", nil, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(file.Children).To(HaveLen(2))
		Expect(file.Children[1].Test.Step).NotTo(BeNil())
		Expect(file.Children[1].Test.Step.Kind).To(Equal("pull_request"))
	})

	It("validates Markdown references and duplicate IDs against the params form", func() {
		parse := func(id string) error {
			fm := &fixtures.FrontMatter{Params: map[string]any{"type": "object"}}
			_, err := fixtures.ParseMarkdownContentWithTree("test.md", "```yaml pull_request\nid: "+id+"\nurl: {$cel: steps.params.values.url}\n```", "", fm, fixtures.ParseOptions{})
			return err
		}
		Expect(parse("status")).To(Succeed())
		Expect(parse("params")).To(MatchError(ContainSubstring("duplicate step id")))
	})

	It("distinguishes literal params metadata from executable references", func() {
		parse := func(description any) error {
			fm := &fixtures.FrontMatter{Params: map[string]any{"type": "object", "description": description}}
			_, err := fixtures.ParseMarkdownContentWithTree("steps.v2.md", "```yaml pull_request\nurl: {$cel: params.pr.url}\n```", "", fm, fixtures.ParseOptions{})
			return err
		}
		Expect(parse("Follow steps.status.pr.reasons")).To(Succeed())
		Expect(parse("{{.steps.missing.value}}")).To(MatchError(ContainSubstring("references steps.missing")))
		Expect(parse(map[string]any{"$cel": "steps.missing.value"})).To(MatchError(ContainSubstring("references steps.missing")))
	})
})
