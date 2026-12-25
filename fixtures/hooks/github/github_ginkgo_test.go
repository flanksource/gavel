package github

import (
	"context"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/types"
)

var _ = Describe("github-file-commands hook", func() {
	runFile := func(path string, opts fixtures.ParseOptions) []fixtures.FixtureResult {
		GinkgoHelper()
		file, err := fixtures.ParseFixtureFile(path, opts)
		Expect(err).ToNot(HaveOccurred())
		results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{file}, fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})
		Expect(err).ToNot(HaveOccurred())
		return results
	}
	run := func(body string) []fixtures.FixtureResult {
		GinkgoHelper()
		path := filepath.Join(GinkgoT().TempDir(), "steps.fixture.yaml")
		Expect(os.WriteFile(path, []byte(body), 0o600)).To(Succeed())
		return runFile(path, fixtures.ParseOptions{})
	}
	expectPassing := func(results []fixtures.FixtureResult) {
		GinkgoHelper()
		Expect(results).ToNot(BeEmpty())
		for _, result := range results {
			Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace+result.Stdout)
		}
	}

	It("reads every file command, in both line forms, and lands each", func() {
		results := run(`
kind: Fixture
include: [gavel:github-actions]
steps:
  - id: write
    kind: exec
    script: |
      echo "FOO=bar" >> "$GITHUB_ENV"
      printf 'MULTI<<EOT\nline1\nline2\nEOT\n' >> "$GITHUB_ENV"
      echo "answer=42" >> "$GITHUB_OUTPUT"
      printf 'doc<<X\na=b\nX\n' >> "$GITHUB_OUTPUT"
      echo "/opt/first" >> "$GITHUB_PATH"
      echo "/opt/second" >> "$GITHUB_PATH"
      echo "s=1" >> "$GITHUB_STATE"
      echo "# Summary" >> "$GITHUB_STEP_SUMMARY"
    cel: outputs.outputs.answer == '42' && outputs.outputs.doc == 'a=b' && outputs.state.s == '1'
  - id: read
    kind: exec
    script: 'printf "%s|%s|%s" "$FOO" "$MULTI" "$PATH"'
    cel: stdout.startsWith("bar|line1\nline2|/opt/second:/opt/first:") && steps.write.outputs.answer == '42'
`)
		expectPassing(results)
		Expect(results[0].Metadata["summary"]).To(Equal("# Summary\n"))
	})

	It("keeps ::set-output values beside the files' outputs", func() {
		results := run(`
kind: Fixture
include: [gavel:github-actions]
steps:
  - id: both
    kind: exec
    script: |
      echo "file=1" >> "$GITHUB_OUTPUT"
      echo '::set-output name=legacy::2'
    cel: outputs.outputs.file == '1' && outputs.outputs.legacy == '2'
`)
		Expect(results[0].Status).To(Equal(task.StatusWarning), results[0].Error+results[0].CELTrace)
	})

	It("gives each attempt of a retried step fresh files", func() {
		expectPassing(run(`
kind: Fixture
include: [gavel:github-actions]
steps:
  - id: flaky
    kind: exec
    retry: {attempts: 2, when: "exitCode != 0"}
    script: |
      echo "n=1" >> "$GITHUB_OUTPUT"
      test "$(wc -l < "$GITHUB_OUTPUT")" -eq 1 || exit 2
      marker="$(dirname "$(dirname "$GITHUB_OUTPUT")")/attempted"
      if [ ! -e "$marker" ]; then touch "$marker"; exit 1; fi
    cel: outputs.outputs.n == '1'
`))
	})

	Describe("never writing the runner's own files", func() {
		var real string
		BeforeEach(func() {
			real = filepath.Join(GinkgoT().TempDir(), "runner-output")
			Expect(os.WriteFile(real, nil, 0o600)).To(Succeed())
			GinkgoT().Setenv("GITHUB_OUTPUT", real)
		})
		expectUntouched := func() {
			GinkgoHelper()
			content, err := os.ReadFile(real)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(BeEmpty())
		}

		It("gives a markdown row the hook's files", func() {
			path := filepath.Join(GinkgoT().TempDir(), "rows.fixture.md")
			Expect(os.WriteFile(path, []byte(`---
include: [gavel:github-actions]
---
| Name | Command | CEL |
| --- | --- | --- |
| write | echo "answer=42" >> "$GITHUB_OUTPUT" && echo "FOO=bar" >> "$GITHUB_ENV" && echo "# Rows" >> "$GITHUB_STEP_SUMMARY" | true |
| read | printenv FOO | stdout == 'bar\n' |
`), 0o600)).To(Succeed())
			results := runFile(path, fixtures.ParseOptions{})
			expectPassing(results)
			Expect(results[0].Metadata["summary"]).To(Equal("# Rows\n"))
			expectUntouched()
		})

		It("keeps the attempt's files for the wait's observations and its outputs past the wait", func() {
			expectPassing(run(`
kind: Fixture
include: [gavel:github-actions]
steps:
  - id: polled
    kind: exec
    script: |
      echo "answer=42" >> "$GITHUB_OUTPUT"
      echo observed
    wait: {until: "stdout.contains('observed')", interval: 10ms, timeout: 10s}
    cel: outputs.outputs.answer == '42'
`))
			expectUntouched()
		})
	})

	It("refuses GITHUB_ENV from a foreach item, as foreach refuses export:", func() {
		results := run(`
kind: Fixture
include: [gavel:github-actions]
steps:
  - id: each
    kind: exec
    foreach: "['a', 'b']"
    script: 'echo "N={{.item}}" >> "$GITHUB_ENV"'
`)
		Expect(results[0].Status).To(Equal(task.StatusFAIL))
		Expect(results[0].Error).To(ContainSubstring("a foreach step cannot export: write GITHUB_OUTPUT and read each.items in a later step"))
	})

	It("prepends a GITHUB_PATH entry once, across retries", func() {
		expectPassing(run(`
kind: Fixture
include: [gavel:github-actions]
steps:
  - id: flaky
    kind: exec
    retry: {attempts: 2, when: "exitCode != 0"}
    script: |
      echo "/opt/once" >> "$GITHUB_PATH"
      marker="$(dirname "$(dirname "$GITHUB_PATH")")/attempted"
      if [ ! -e "$marker" ]; then touch "$marker"; exit 1; fi
  - id: read
    kind: exec
    script: 'printf "%s" "$PATH"'
    cel: stdout.startsWith("/opt/once:") && !stdout.contains("/opt/once:/opt/once")
`))
	})

	DescribeTable("fails a malformed file command naming the file and line",
		func(script, want string) {
			results := run(`
kind: Fixture
include: [gavel:github-actions]
steps:
  - id: bad
    kind: exec
    script: ` + script + `
`)
			Expect(results[0].Status).To(Equal(task.StatusFAIL))
			Expect(results[0].Error).To(ContainSubstring(want))
		},
		Entry("no equals sign", `'printf "ok=1\nnonsense\n" >> "$GITHUB_OUTPUT"'`, `GITHUB_OUTPUT line 2: "nonsense" is neither NAME=value nor NAME<<DELIMITER`),
		Entry("unterminated heredoc", `'printf "A<<EOF\nbody\n" >> "$GITHUB_ENV"'`, `GITHUB_ENV line 1: heredoc A<<EOF is not terminated by "EOF"`),
	)

	Describe("the shipped fixtures", func() {
		const dir = "../../testdata/hooks/"

		It("passes the file-commands fixture through gavel:github-actions", func() {
			expectPassing(runFile(dir+"github-file-commands.fixture.yaml", fixtures.ParseOptions{}))
		})

		It("narrows a local partial's hook to one step by name", func() {
			expectPassing(runFile(dir+"partial-merge.fixture.yaml", fixtures.ParseOptions{}))
		})

		It("takes the include from the caller, and only then sees GITHUB_OUTPUT", func() {
			expectPassing(runFile(dir+"api-include.yaml", fixtures.ParseOptions{Includes: []string{"gavel:github-actions"}}))

			bare := runFile(dir+"api-include.yaml", fixtures.ParseOptions{})
			Expect(bare).To(HaveLen(1))
			Expect(bare[0].Status).ToNot(Equal(task.StatusPASS), bare[0].Stdout+bare[0].Error)
		})
	})
})
