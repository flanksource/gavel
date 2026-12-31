package entity

import (
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/prwatch"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("whole PR evidence", func() {
	It("includes failed tests and unreadable artifacts on a green rollup", func() {
		result := &prwatch.PRWatchResult{PR: &model.PRInfo{State: "OPEN", HeadRefOID: "head", BaseRefOID: "base", Mergeable: "MERGEABLE", MergeState: "CLEAN", StatusCheckRollup: model.StatusChecks{{Name: "test", Status: "COMPLETED", Conclusion: "SUCCESS"}}}}
		Expect(assessStatus(result, "head").PR.Ready).To(BeTrue())
		result.GavelResults = []*prwatch.GavelResultsSummary{{TestsFailed: 1, TestsTotal: 1}, {TestsFailed: 2, Outdated: true}}
		got := assessStatus(result, "head")
		Expect(got.PR.Ready).To(BeFalse())
		Expect(got.Tests.Failed).To(Equal(1))
		result.GavelResults = []*prwatch.GavelResultsSummary{{ArtifactID: 7, Error: "cannot read"}}
		got = assessStatus(result, "head")
		Expect(got.PR.Ready).To(BeFalse())
		Expect(got.Errors).To(ContainElement("artifact 7: cannot read"))
	})
})
