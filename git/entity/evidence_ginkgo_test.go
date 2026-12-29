package entity

import (
	"github.com/flanksource/gavel/git/changeset"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("run evidence detail", func() {
	It("resumes inside a single verification run after 30 iterations", func() {
		read := func(before string) History {
			page := History{Before: before}
			for i := 31; i > 0; i-- {
				if page.includeIteration("run", i) {
					page.Verifications = append(page.Verifications, Verification{ID: "run", Iteration: i})
				}
			}
			return page
		}
		first := read("")
		Expect(first.Verifications).To(HaveLen(30))
		Expect(first.Truncated).To(BeTrue())
		Expect(first.Before).To(Equal("run:2"))
		Expect(read(first.Before)).To(Equal(History{Verifications: []Verification{{ID: "run", Iteration: 1}}}))
	})

	It("finds suppressed violations by path and preserves the changeset", func() {
		v := models.Violation{File: "src/a.go", Line: 3}
		s := &testui.Snapshot{Metadata: &testui.SnapshotMetadata{Changes: []*changeset.ChangeSet{{Root: "project"}}}, Lint: []*linters.LinterResult{{
			Linter: "go", BaselineViolations: []models.Violation{v}, Ignored: []linters.IgnoredViolation{{Violation: v}}, Dismissed: []models.Violation{v},
		}}}
		var page History
		page.add(snapshots.RunInfo{}, s, "lint", HistoryOptions{Path: v.File}, "", "")
		Expect(page.Items).To(HaveLen(1))
		Expect(page.Items[0].Changes).To(Equal(s.Metadata.Changes))
		Expect(page.Items[0].Results).To(ConsistOf("go baseline src/a.go:3", "go ignored src/a.go:3", "go dismissed src/a.go:3"))
	})
	It("marks reused fixture steps as inherited", func() {
		var page History
		page.add(snapshots.RunInfo{}, &testui.Snapshot{Tests: []parsers.Test{{Name: "setup", Detail: map[string]any{"reused": map[string]any{"step": "setup"}}}}}, "verify", HistoryOptions{}, "", "")
		Expect(page.Items[0].Results).To(ContainElement(ContainSubstring("inherited=true")))
	})
})
