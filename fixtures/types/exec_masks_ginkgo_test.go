package types

import (
	"context"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

var _ = Describe("exec step masks and legacy workflow commands", func() {
	run := func(body string) []fixtures.FixtureResult {
		GinkgoHelper()
		results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(body), fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})
		Expect(err).ToNot(HaveOccurred())
		return results
	}

	It("masks an ::add-mask:: value from that step on, in output, log, cel and later steps", func() {
		results := run(`
kind: Fixture
steps:
  - id: first
    kind: exec
    script: |
      echo '::add-mask::s3cret'
      echo "token=s3cret"
      echo "::notice::saw s3cret"
    cel: stdout == "token=***\n"
  - id: second
    kind: exec
    script: echo "again s3cret" >&2
    cel: stderr == "again ***\n"
`)
		Expect(results).To(HaveLen(2))
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error+results[0].CELTrace)
		Expect(results[0].Stdout).To(Equal("token=***\n"))
		Expect(results[0].Log).To(Equal("::add-mask::***\ntoken=***\n::notice::saw ***\n"))
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error+results[1].CELTrace)
		Expect(results[1].Stderr).To(Equal("again ***\n"))
	})

	It("reports an empty ::add-mask:: as an invalid command", func() {
		results := run(`
kind: Fixture
steps:
  - {id: bad, kind: exec, script: "echo '::add-mask::'"}
`)
		Expect(results[0].Status).To(Equal(task.StatusFAIL))
		Expect(results[0].Error).To(ContainSubstring("::add-mask needs a value"))
	})

	It("honours ::set-output and ::save-state with a deprecation warning, and ::echo::on keeps command lines", func() {
		results := run(`
kind: Fixture
steps:
  - id: legacy
    kind: exec
    script: |
      echo '::set-output name=version::1.2'
      echo '::save-state name=pid::77'
      echo '::echo::on'
      echo '::notice::kept'
    cel: outputs.outputs.version == '1.2' && outputs.state.pid == '77'
  - id: use
    kind: exec
    script: echo "{{.steps.legacy.outputs.version}}"
    cel: stdout == "1.2\n"
`)
		Expect(results[0].Status).To(Equal(task.StatusWarning), results[0].Error+results[0].CELTrace)
		Expect(results[0].Error).To(Equal("2 warning finding(s)"))
		Expect(results[0].Stdout).To(Equal("::notice::kept\n"))
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error+results[1].CELTrace)
	})
})
