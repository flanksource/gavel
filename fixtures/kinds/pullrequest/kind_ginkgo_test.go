package pullrequest

import (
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
	It("accepts typed URL and thread parameters", func() {
		_, err := fixtures.ParseFixtureDocuments("example.yaml", []byte(`kind: Fixture
steps:
  - kind: pull_request
    action: resolve
    url: {$cel: params.pr.url}
    headSha: {$cel: params.git.sha}
    threads: {$cel: params.threads}
`))
		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("rejects unsafe actions during parsing", func(spec string) {
		_, err := fixtures.ParseFixtureDocuments("example.yaml", []byte("kind: Fixture\nsteps:\n  - kind: pull_request\n    "+spec+"\n"))
		Expect(err).To(HaveOccurred())
	}, Entry("missing lease", "action: push\n    url: "+prURL),
		Entry("empty scope", "action: commit\n    files: []"),
		Entry("retry", "action: commit\n    files: [a]\n    retry: {attempts: 2}"),
		Entry("poll", "action: commit\n    files: [a]\n    wait: {until: 'true'}"),
		Entry("mixed options", "action: status\n    url: "+prURL+"\n    files: [a]"))

	It("lowers a Markdown fence to a typed step", func() {
		file, err := fixtures.ParseMarkdownContentWithTree("test.md", "\x60\x60\x60yaml pull_request\nid: status\nurl: "+prURL+"\n\x60\x60\x60", "", nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(file.Children).To(HaveLen(1))
		Expect(file.Children[0].Test.Step.Kind).To(Equal("pull_request"))
	})
})
