package readiness

import (
	"testing"

	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestReadiness(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "PR readiness")
}

func green() *model.PRInfo {
	return &model.PRInfo{State: "OPEN", HeadRefOID: "head", BaseRefOID: "base", Mergeable: "MERGEABLE", MergeState: "CLEAN",
		StatusCheckRollup: model.StatusChecks{{Name: "test", Status: "COMPLETED", Conclusion: "SUCCESS"}}}
}

var _ = Describe("readiness", func() {
	It("blocks a successful rollup only for failed jobs on the current run", func() {
		p := green()
		p.StatusCheckRollup[0].RunID = 2
		in := Input{Snapshot: &model.StatusSnapshot{PR: p, Runs: map[int64]*model.WorkflowRun{
			1: {WorkflowID: 8, HeadSHA: "head", Status: "completed", Jobs: []model.Job{{Name: "old", Conclusion: "failure"}}},
			2: {WorkflowID: 8, HeadSHA: "head", Status: "completed", Jobs: []model.Job{{Name: "test", Conclusion: "success"}}},
		}}}
		Expect(Evaluate(in).PR.Ready).To(BeTrue())
		in.Snapshot.Runs[2].Jobs[0].Conclusion = "failure"
		got := Evaluate(in)
		Expect(got.PR.Ready).To(BeFalse())
		Expect(got.Checks.Failed).To(Equal([]string{"test"}))
		Expect(got.Checks.Passing).To(BeEmpty())
	})

	It("separates required job results from optional failures in the same workflow", func() {
		p := green()
		p.StatusCheckRollup[0].RunID = 7
		p.StatusCheckRollup = append(p.StatusCheckRollup, model.StatusCheck{RunID: 7, Name: "optional", Status: "COMPLETED", Conclusion: "FAILURE"})
		in := Input{Snapshot: &model.StatusSnapshot{PR: p, Runs: map[int64]*model.WorkflowRun{
			7: {HeadSHA: p.HeadRefOID, Status: "completed", Conclusion: "failure"},
		}}, Policy: Policy{Checks: "required", RequiredChecks: []string{"test"}}}
		Expect(Evaluate(in).PR.Ready).To(BeTrue())
		in.Policy.Checks = "all"
		Expect(Evaluate(in).Checks.Failed).To(Equal([]string{"optional"}))
	})

	It("selects the latest run, rejecting stale evidence and missing required jobs", func() {
		p := green()
		p.StatusCheckRollup[0].RunID = 1
		p.StatusCheckRollup[0].Conclusion = "FAILURE"
		p.StatusCheckRollup = append(p.StatusCheckRollup, model.StatusCheck{RunID: 2, Name: "test", Status: "COMPLETED", Conclusion: "SUCCESS"})
		s := &model.StatusSnapshot{PR: p, Runs: map[int64]*model.WorkflowRun{
			1: {WorkflowID: 8, HeadSHA: "head", Status: "completed"},
			2: {WorkflowID: 8, HeadSHA: "head", Status: "completed"},
		}}
		in := Input{Snapshot: s, Policy: Policy{RequiredChecks: []string{"test"}}}
		Expect(Evaluate(in).PR.Ready).To(BeTrue())
		s.Runs[2].Stale = "unavailable"
		Expect(Evaluate(in).PR.Readiness).To(Equal("pending"))
		s.Runs[2].Stale = ""
		p.StatusCheckRollup = p.StatusCheckRollup[:1]
		Expect(Evaluate(in).Checks.Missing).To(Equal([]string{"test"}))
	})

	It("never weakens provider policy through check or thread selectors", func() {
		p := green()
		p.ReviewThreads = []model.PRComment{{ThreadID: "selected", IsResolved: true}, {ThreadID: "other"}}
		p.StatusCheckRollup[0].Conclusion = "FAILURE"
		in := Input{Snapshot: &model.StatusSnapshot{PR: p}, Threads: []string{"selected"}, Policy: Policy{Checks: "required"}}
		Expect(Evaluate(in).PR.Ready).To(BeTrue())
		p.BranchProtection = &model.BranchProtectionInfo{RequiredContexts: []string{"test"}, RequiresConversationResolution: true}
		result := Evaluate(in)
		Expect(result.Checks.Failed).To(Equal([]string{"test"}))
		Expect(result.PR.Reasons).To(ContainElement("provider requires thread resolution"))
	})

	DescribeTable("evaluates current evidence", func(change func(*model.PRInfo), want string) {
		p := green()
		change(p)
		got := Evaluate(Input{Snapshot: &model.StatusSnapshot{PR: p}, Expected: "head"})
		Expect(got.PR.Readiness).To(Equal(want))
		Expect(got.PR.Ready).To(Equal(want == "ready"))
		if !got.PR.Ready {
			Expect(got.PR.Reasons).NotTo(BeEmpty())
		}
	}, Entry("green", func(*model.PRInfo) {}, "ready"),
		Entry("missing check", func(p *model.PRInfo) {
			p.BranchProtection = &model.BranchProtectionInfo{RequiredContexts: []string{"lint"}}
		}, "pending"),
		Entry("pending", func(p *model.PRInfo) { p.StatusCheckRollup[0].Status = "QUEUED"; p.MergeState = "BLOCKED" }, "pending"),
		Entry("failure", func(p *model.PRInfo) { p.StatusCheckRollup[0].Conclusion = "FAILURE" }, "actionable"),
		Entry("stale", func(p *model.PRInfo) { p.HeadRefOID = "other" }, "blocked"),
		Entry("review", func(p *model.PRInfo) { p.ReviewDecision = "REVIEW_REQUIRED" }, "blocked"),
		Entry("unknown", func(p *model.PRInfo) { p.Mergeable = "UNKNOWN" }, "pending"),
		Entry("unresolved", func(p *model.PRInfo) { p.ReviewThreads = []model.PRComment{{ThreadID: "a"}} }, "actionable"),
		Entry("conflict", func(p *model.PRInfo) { p.Mergeable = "CONFLICTING" }, "actionable"),
		Entry("draft", func(p *model.PRInfo) { p.IsDraft = true }, "blocked"),
		Entry("closed", func(p *model.PRInfo) { p.State = "CLOSED" }, "closed"),
		Entry("merged", func(p *model.PRInfo) { p.State = "MERGED" }, "merged"),
		Entry("azure", func(p *model.PRInfo) {
			p.Mergeable = "UNKNOWN"
			p.MergeReadiness = &model.MergeReadiness{State: "ready"}
		}, "ready"),
		Entry("gitlab", func(p *model.PRInfo) {
			p.MergeReadiness = &model.MergeReadiness{State: "blocked", Reasons: []string{"approval"}}
		}, "blocked"))
})
