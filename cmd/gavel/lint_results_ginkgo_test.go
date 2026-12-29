package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/report"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/workspace"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Standalone lint output", func() {
	It("keeps the trace store location in the snapshot saved by a lint UI rerun", func() {
		stateRoot := GinkgoT().TempDir()
		trace, err := startRunTrace(runTraceOptions{StateRoot: stateRoot}, time.Now())
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(trace.host.Close, context.Background())
		srv := testui.NewServer()
		Expect(trace.serveOn(srv)).To(Succeed())
		srv.BeginRun("lint")
		var saved *testui.Snapshot
		Expect(finishLintUIRun(srv, func(snap *testui.Snapshot) error {
			saved = snap
			return nil
		}, lintAttempt{})).To(Succeed())
		run, err := testui.TraceRunOf(saved.Metadata)
		Expect(err).NotTo(HaveOccurred())
		Expect(run).To(Equal(&testui.TraceRun{RunID: trace.runID(), WorkDir: stateRoot}))
	})

	It("returns a persistence error when the history directory cannot be created", func() {
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, ".gavel"), []byte("blocked"), 0o600)).To(Succeed())
		_, err := finishLint(lintResultOptions{Options: LintOptions{WorkDir: dir, Dirs: workspace.Dirs{Invocation: dir, StateRoot: dir}}, Started: time.Now()})
		Expect(err).To(MatchError(ContainSubstring("persist per-run lint snapshot")))
	})

	DescribeTable("reports lint failures through the exit status without a redundant command error", func(result *linters.LinterResult, wantExit int) {
		previousExit := exitCode
		DeferCleanup(func() { exitCode = previousExit })
		exitCode = 0
		withFormat("json", func() {
			dir := GinkgoT().TempDir()
			value, err := finishLint(lintResultOptions{Options: LintOptions{WorkDir: dir, Dirs: workspace.Dirs{Invocation: dir, StateRoot: dir}}, Results: []*linters.LinterResult{result}, Started: time.Now()})
			Expect(err).NotTo(HaveOccurred())
			Expect(value).To(BeAssignableToTypeOf(&testui.Snapshot{}))
			Expect(exitCode).To(Equal(wantExit))
		})
	},
		Entry("error finding", &linters.LinterResult{Linter: "uir", Success: true, Violations: []models.Violation{{Severity: models.SeverityError}}}, 1),
		Entry("execution failure", &linters.LinterResult{Linter: "uir", Error: "analysis failed"}, 1),
		Entry("clean", &linters.LinterResult{Linter: "uir", Success: true}, 0),
		Entry("warnings only", &linters.LinterResult{Linter: "react-doctor", Success: true,
			Violations: []models.Violation{{Severity: models.SeverityWarning}, {Severity: models.SeverityInfo}}}, 0),
		Entry("an error among warnings", &linters.LinterResult{Linter: "react-doctor", Success: true,
			Violations: []models.Violation{{Severity: models.SeverityWarning}, {Severity: models.SeverityError}}}, 1),
		Entry("linter not installed", &linters.LinterResult{Linter: "tsc", Skipped: true, Error: "not found on PATH"}, 0),
	)
	DescribeTable("serializes complete lint snapshots for artifact consumers",
		func(format string, summary bool) {
			snap := &testui.Snapshot{
				Metadata: &testui.SnapshotMetadata{Kind: "lint"},
				Status:   testui.SnapshotStatus{LintRun: true},
				Lint:     []*linters.LinterResult{{Linter: "tsc", Success: true}, {Linter: "ruff", Skipped: true}},
			}
			withFormat(format, func() {
				payload, err := json.Marshal(lintRunReturnValue(snap, LintOptions{Summary: summary}))
				Expect(err).NotTo(HaveOccurred())
				var decoded testui.Snapshot
				Expect(json.Unmarshal(payload, &decoded)).To(Succeed())
				Expect(decoded.Metadata.Kind).To(Equal("lint"))
				Expect(decoded.Status.LintRun).To(BeTrue())
				Expect(decoded.Lint).To(Equal(snap.Lint))
				var file report.ResultFile
				Expect(json.Unmarshal(payload, &file)).To(Succeed())
				Expect(file.Tests).To(BeEmpty())
				Expect(file.Lint).To(Equal(snap.Lint))
			})
		},
		Entry("JSON", "json", false),
		Entry("CI formats", "json=results.json,markdown=results.md", false),
		Entry("summary option preserves serialized results", "json", true),
	)
	It("preserves terminal rendering and summary limits", func() {
		snap := &testui.Snapshot{Lint: []*linters.LinterResult{{Linter: "tsc", Success: true}}}
		withFormat("pretty", func() {
			Expect(lintRunReturnValue(snap, LintOptions{})).To(Equal(snap.Lint))
			Expect(lintRunReturnValue(snap, LintOptions{Summary: true, SummaryLimit: 3})).To(Equal(linters.NewSummaryView(snap.Lint, 3)))
		})
	})
	It("labels lint-only snapshot reports with the lint summary", func() {
		snap := testui.Snapshot{
			Status: testui.SnapshotStatus{LintRun: true},
			Lint:   []*linters.LinterResult{{Linter: "tsc", Success: true}},
		}
		Expect(snap.Pretty().String()).To(ContainSubstring("Lint summary"))
		Expect(snap.Pretty().String()).NotTo(ContainSubstring("Test summary"))
	})
})
