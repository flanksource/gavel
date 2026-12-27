package prwatch

import (
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("current check artifacts", func() {
	It("prefers newer uploads over an old comment without losing an unrelated shard", func() {
		runs := map[int64]*model.WorkflowRun{1: {WorkflowID: 9, HeadSHA: "head"}, 2: {WorkflowID: 9, HeadSHA: "head"}, 3: {WorkflowID: 9, HeadSHA: "old"}}
		uploaded := []github.GavelArtifact{{StickyID: "a", ArtifactID: 21, RunID: 2}, {StickyID: "a", ArtifactID: 11, RunID: 1}, {StickyID: "b", ArtifactID: 12, RunID: 1}, {StickyID: "b", ArtifactID: 31, RunID: 3}}
		got := SelectArtifacts("head", runs, uploaded[1:2], uploaded)
		Expect(got).To(ConsistOf(uploaded[0], uploaded[2]))
	})
})
