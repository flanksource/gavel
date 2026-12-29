package types

import (
	"context"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/models"
)

var _ = Describe("exec step findings", func() {
	const checks = `
    findings: >-
      json.checks.filter(c, c.status != "ok").map(c, {"severity": c.status == "blocked" ? "error" : "warning", "rule": c.name, "message": c.detail})
`
	run := func(step string) fixtures.FixtureResult {
		GinkgoHelper()
		results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument("kind: Fixture\nsteps:\n  - id: doctor\n    kind: exec\n"+step), fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})
		Expect(err).ToNot(HaveOccurred())
		Expect(results).To(HaveLen(1))
		return results[0]
	}
	children := func(result fixtures.FixtureResult) []string {
		out := []string{}
		for _, child := range result.Children {
			out = append(out, string(child.Results.Status)+" "+child.Name)
		}
		return out
	}

	It("passes a command whose output maps to no findings, and judges its cel", func() {
		result := run(`
    script: echo '{"checks":[{"name":"Storage","status":"ok"}]}'
    cel: findingCount == 0 && json.checks.size() == 1` + checks)
		Expect(result.Error).To(BeEmpty())
		Expect(result.Status).To(Equal(task.StatusPASS))
		Expect(children(result)).To(BeEmpty())
	})

	It("fails a command that exits 0 with an error finding", func() {
		result := run(`
    script: echo '{"checks":[{"name":"Storage","status":"blocked","detail":"no Btrfs"},{"name":"k3s","status":"warning","detail":"old"}]}'` + checks)
		Expect(result.Status).To(Equal(task.StatusFAIL))
		Expect(result.Error).To(Equal("1 error finding(s), 1 other"))
		Expect(children(result)).To(Equal([]string{string(task.StatusFAIL) + " Storage: no Btrfs", string(task.StatusWarning) + " k3s: old"}))
		violation := result.Children[0].Results.Metadata[fixtures.ViolationMetadataKey].(models.Violation)
		Expect(violation.Source).To(Equal("exec"))
		Expect(violation.Fingerprint).NotTo(BeEmpty())
	})

	It("warns a command with only warnings, and still judges its cel", func() {
		result := run(`
    script: echo '{"checks":[{"name":"k3s","status":"warning","detail":"old"}]}'
    cel: findings[0].severity == "warning"` + checks)
		Expect(result.Status).To(Equal(task.StatusWarning))
		Expect(result.CELResult).To(BeTrue())
	})

	It("explains a non-zero exit with the findings", func() {
		result := run(`
    script: echo '{"checks":[{"name":"Storage","status":"blocked","detail":"no Btrfs"}]}'; exit 1` + checks)
		Expect(result.Status).To(Equal(task.StatusFAIL))
		Expect(result.Error).To(And(HavePrefix("1 error finding(s), 0 other; "), ContainSubstring("exit code")))
		Expect(children(result)).To(Equal([]string{string(task.StatusFAIL) + " Storage: no Btrfs"}))
	})

	DescribeTable("never hides a failed command", func(script string) {
		result := run("    script: " + script + checks)
		Expect(result.Status).To(Equal(task.StatusFAIL))
		Expect(result.Error).To(ContainSubstring("exit code"))
		Expect(children(result)).To(BeEmpty())
	},
		Entry("without findings", `echo '{"checks":[]}'; exit 1`),
		Entry("that printed no JSON", `echo crashed; exit 2`),
	)

	It("errors when the expression cannot read a successful command's output", func() {
		result := run("    script: echo hello" + checks)
		Expect(result.Status).To(Equal(task.StatusERR))
		Expect(result.Error).To(ContainSubstring("findings"))
	})

	It("refuses wait, whose later runs the findings would not judge", func() {
		result := run(`
    script: echo '{"checks":[]}'
    wait: {until: "true"}` + checks)
		Expect(result.Status).To(Equal(task.StatusERR))
		Expect(result.Error).To(ContainSubstring("findings cannot be combined with wait"))
	})
})
