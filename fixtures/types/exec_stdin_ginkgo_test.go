package types

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

func runStdinDocument(body string) fixtures.FixtureResult {
	GinkgoHelper()
	results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(body), fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})
	Expect(err).ToNot(HaveOccurred())
	Expect(results).To(HaveLen(1))
	return results[0]
}

var _ = Describe("exec step arguments", func() {
	It("passes a file and CEL output as separate literal arguments", func() {
		path := filepath.Join(GinkgoT().TempDir(), "example.sql")
		Expect(os.WriteFile(path, []byte("SELECT {{.params.id}}"), 0600)).To(Succeed())
		result := runStdinDocument(`
kind: Fixture
steps:
  - exec: printf
    args: ['%s|%s', {$file: '` + path + `'}, {$cel: "'two words'"}]
    cel: stdout == 'SELECT {{.params.id}}|two words'
`)
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
	})
})

var _ = Describe("exec step stdin", func() {
	It("pipes literal file contents to stdin", func() {
		path := filepath.Join(GinkgoT().TempDir(), "input.txt")
		Expect(os.WriteFile(path, []byte("query"), 0600)).To(Succeed())
		result := runStdinDocument(`
kind: Fixture
steps:
  - exec: cat
    stdin: {$file: '` + path + `'}
    cel: stdout == 'query'
`)
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
	})

	It("pipes a $cel-built JSON document to a script's stdin", func() {
		result := runStdinDocument(`
kind: Fixture
steps:
  - id: send
    kind: exec
    script: cat
    stdin: {$cel: "{'a': [1, 2]}.toJSON()"}
    cel: stdout == '{"a":[1,2]}'
`)

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
	})

	It("pipes megabytes of stdin to exec+args without touching argv or env", func() {
		const size = 3 << 20
		result := runStdinDocument(`
kind: Fixture
steps:
  - id: count
    kind: exec
    exec: wc
    args: ['-c']
    stdin: "` + strings.Repeat("x", size) + `"
    cel: stdout.contains('` + strconv.Itoa(size) + `')
`)

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
	})

	DescribeTable("fails the step instead of guessing what to send",
		func(step, message string) {
			result := runStdinDocument("kind: Fixture\nsteps:\n  - " + step + "\n")

			Expect(result.Status).ToNot(Equal(task.StatusPASS))
			Expect(result.Error).To(ContainSubstring(message))
		},
		Entry("a pty, which has no separate stdin", `{ id: x, kind: exec, terminal: pty, script: cat, stdin: hello }`, "stdin cannot be combined with terminal: pty"),
		Entry("a $cel that is not a string", `{ id: x, kind: exec, script: cat, stdin: {$cel: "{'a': 1}"} }`, "cannot unmarshal object into Go struct field execStepConfig.stdin of type string"),
	)
})
