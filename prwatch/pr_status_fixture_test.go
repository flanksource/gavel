package prwatch

import (
	"strings"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/readiness"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/types"
	"github.com/flanksource/gomplate/v4"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR signal verification", func() {
	pr := &types.PR{Number: 17, URL: "https://github.com/acme/widget/pull/17"}
	parse := func(v PRStatusVerification) *fixtures.StepSpec {
		GinkgoHelper()
		v.PRNumber, v.Repo = pr.Number, "acme/widget"
		body, err := UpsertPRStatusVerification("Task body.", v)
		Expect(err).NotTo(HaveOccurred())
		Expect(UpsertPRStatusVerification(body, v)).To(Equal(body))
		todo, err := todos.ParseTODOContent("verify pr", body, GinkgoT().TempDir(), types.TODOFrontmatter{})
		Expect(err).NotTo(HaveOccurred())
		document, isYAML := todos.UnwrapVerificationYAML(todo.VerificationMarkdown)
		Expect(isYAML).To(BeTrue(), todo.VerificationMarkdown)
		Expect(document).To(HavePrefix("kind: Fixture\nsteps:\n  - id: " + todos.PRSignalStepID + "\n"))
		combined, err := todos.PRVerificationFixture(pr, todo.VerificationMarkdown)
		Expect(err).NotTo(HaveOccurred())
		Expect(combined).To(ContainSubstring("--whole-pr --head-sha HEAD"))
		Expect(strings.Index(combined, "--whole-pr")).To(BeNumerically("<", strings.Index(combined, "```yaml fixture")))
		Expect(todos.PRVerificationFixture(pr, combined)).To(Equal(combined))
		Expect(strings.Count(combined, "kind: pull_request")).To(Equal(1))
		root, err := fixtures.ParseMarkdownDocument("signals", combined, GinkgoT().TempDir(), fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		var steps []*fixtures.StepSpec
		root.Walk(func(node *fixtures.FixtureNode) {
			if node.Test != nil && node.Test.Step != nil && node.Test.Step.Kind == "pull_request" {
				steps = append(steps, node.Test.Step)
			}
		})
		Expect(steps).To(HaveLen(1))
		Expect(string(steps[0].Config)).To(ContainSubstring(pr.URL))
		return steps[0]
	}

	evaluate := func(step *fixtures.StepSpec, p *model.PRInfo) bool {
		GinkgoHelper()
		status := readiness.Evaluate(readiness.Input{Snapshot: &model.StatusSnapshot{PR: p}})
		vars, err := fixtures.PlainValue(status)
		Expect(err).NotTo(HaveOccurred())
		result, err := gomplate.RunExpression(vars.(map[string]any), gomplate.Template{Expression: step.CEL})
		Expect(err).NotTo(HaveOccurred())
		return result.(bool)
	}

	It("requires affirmative mergeability and no reported conflicts", func() {
		step := parse(PRStatusVerification{Conflicts: true})
		p := &model.PRInfo{State: "OPEN", Mergeable: "CONFLICTING"}
		Expect(evaluate(step, p)).To(BeFalse())
		p.Mergeable = "UNKNOWN"
		Expect(evaluate(step, p)).To(BeFalse())
		p.Mergeable = "MERGEABLE"
		Expect(evaluate(step, p)).To(BeTrue())
		p.MergeState = "DIRTY"
		Expect(evaluate(step, p)).To(BeFalse())
	})

	It("requires every selected comment and check without gating unrelated feedback", func() {
		name := "Go Test / pg 15, \"linux\""
		step := parse(PRStatusVerification{CommentIDs: []int64{3, 1, 3}, Actions: []string{name}})
		p := &model.PRInfo{ReviewThreads: []model.PRComment{{ID: 1, ThreadID: "a"}, {ID: 2, ThreadID: "b"}}}
		Expect(evaluate(step, p)).To(BeFalse())
		p.StatusCheckRollup = model.StatusChecks{{Name: name, Status: "COMPLETED", Conclusion: "SUCCESS"}, {Name: "other", Status: "COMPLETED", Conclusion: "FAILURE"}}
		p.ReviewThreads[0].IsResolved = true
		Expect(evaluate(step, p)).To(BeFalse())
		p.ReviewThreads = append(p.ReviewThreads, model.PRComment{ID: 3, ThreadID: "c", IsOutdated: true})
		Expect(evaluate(step, p)).To(BeTrue())
		p.ReviewThreads[0].IsResolved = false
		Expect(evaluate(step, p)).To(BeFalse())
	})

	It("requires current passing checks for the wildcard", func() {
		step := parse(PRStatusVerification{Actions: []string{"*"}})
		p := &model.PRInfo{}
		Expect(evaluate(step, p)).To(BeFalse())
		p.StatusCheckRollup = model.StatusChecks{{Name: "test", Status: "COMPLETED", Conclusion: "SUCCESS"}}
		Expect(evaluate(step, p)).To(BeTrue())
		p.StatusCheckRollup[0].Conclusion = "FAILURE"
		Expect(evaluate(step, p)).To(BeFalse())
	})

	It("omits an empty selection", func() {
		Expect(UpsertPRStatusVerification("Task body.", PRStatusVerification{PRNumber: 1})).To(Equal("Task body."))
	})

	It("replaces its own step in a YAML verification and keeps the authored steps", func() {
		body := "Task body.\n\n## Verification\n\n```yaml fixture\nkind: Fixture\nsteps:\n  - name: local\n    exec: \"true\"\n```\n"
		body, err := UpsertPRStatusVerification(body, PRStatusVerification{PRNumber: 17, Repo: "acme/widget", Actions: []string{"build"}})
		Expect(err).NotTo(HaveOccurred())
		body, err = UpsertPRStatusVerification(body, PRStatusVerification{PRNumber: 17, Repo: "acme/widget", Actions: []string{"lint"}})
		Expect(err).NotTo(HaveOccurred())
		document, isYAML := todos.UnwrapVerificationYAML(todos.ExtractVerificationFixture(body))
		Expect(isYAML).To(BeTrue(), body)
		Expect(document).To(Equal("kind: Fixture\nsteps:\n  - name: local\n    exec: \"true\"\n" +
			"  - id: pr-signals\n    name: Verify selected PR feedback\n    kind: pull_request\n    url: https://github.com/acme/widget/pull/17\n" +
			`    cel: "[\"lint\"].all(name, name in checks.passing && !(name in checks.failed) && !(name in checks.pending))"` + "\n"))
	})

	It("keeps a markdown verification in markdown", func() {
		body := "Task body.\n\n## Verification\n\n```bash\ntrue\n```\n"
		body, err := UpsertPRStatusVerification(body, PRStatusVerification{PRNumber: 17, Repo: "acme/widget", Conflicts: true})
		Expect(err).NotTo(HaveOccurred())
		verification := todos.ExtractVerificationFixture(body)
		Expect(verification).To(And(HavePrefix("```bash\ntrue\n```"), ContainSubstring("<!-- "+todos.PRSignalVerificationMarker+" -->"), ContainSubstring("```yaml pull_request")))
		Expect(UpsertPRStatusVerification(body, PRStatusVerification{PRNumber: 17, Repo: "acme/widget", Conflicts: true})).To(Equal(body))
	})

	It("rejects a YAML verification it cannot parse", func() {
		_, err := UpsertPRStatusVerification("## Verification\n\n```yaml fixture\nkind: [\n```\n", PRStatusVerification{PRNumber: 17, Repo: "acme/widget", Conflicts: true})
		Expect(err).To(MatchError(ContainSubstring("verification YAML")))
	})
})
