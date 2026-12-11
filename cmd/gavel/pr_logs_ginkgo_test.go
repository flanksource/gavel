package main

import (
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("gavel pr logs", func() {
	const prNumber = 7
	fullLog := "setup\ncompile\nFAIL: TestCache\nexit status 1"

	snapshot := func() map[int64]*model.WorkflowRun {
		return map[int64]*model.WorkflowRun{
			200: {DatabaseID: 200, Name: "Lint", Jobs: []model.Job{
				{DatabaseID: 21, Name: "golangci", Conclusion: "CANCELLED", URL: "https://example.test/job/21", Logs: "runner shutdown"},
			}},
			100: {DatabaseID: 100, Name: "CI", Jobs: []model.Job{
				{DatabaseID: 11, Name: "Test (linux/amd64)", Conclusion: "FAILURE", URL: "https://example.test/job/11", Logs: fullLog},
				{DatabaseID: 12, Name: "Build", Conclusion: "SUCCESS", Logs: "ok"},
			}},
		}
	}

	It("writes each failed or cancelled job's full log under <dir>/<pr>/ and tails it", func() {
		dir := GinkgoT().TempDir()

		jobs, err := writePRJobLogs(dir, prNumber, snapshot(), 2)
		Expect(err).ToNot(HaveOccurred())

		testLog := filepath.Join(dir, "7", "11-test-linux-amd64.log")
		lintLog := filepath.Join(dir, "7", "21-golangci.log")
		Expect(jobs).To(Equal([]PRJobLog{
			{Run: "CI", Name: "Test (linux/amd64)", Conclusion: "FAILURE", URL: "https://example.test/job/11", LogPath: testLog, Tail: "FAIL: TestCache\nexit status 1"},
			{Run: "Lint", Name: "golangci", Conclusion: "CANCELLED", URL: "https://example.test/job/21", LogPath: lintLog, Tail: "runner shutdown"},
		}))
		Expect(os.ReadFile(testLog)).To(BeEquivalentTo(fullLog))
		Expect(filepath.Join(dir, "7", "12-build.log")).ToNot(BeAnExistingFile())
	})

	It("makes the .gavel output directory ignore itself so saved logs never dirty the worktree", func() {
		gavelDir := filepath.Join(GinkgoT().TempDir(), ".gavel")

		_, err := writePRJobLogs(filepath.Join(gavelDir, "pr-logs"), prNumber, snapshot(), 2)
		Expect(err).ToNot(HaveOccurred())

		Expect(os.ReadFile(filepath.Join(gavelDir, ".gitignore"))).To(BeEquivalentTo("*\n"))
	})

	It("reports a failed job whose log could not be fetched instead of skipping it", func() {
		runs := map[int64]*model.WorkflowRun{1: {Name: "CI", Jobs: []model.Job{{DatabaseID: 5, Name: "Test", Conclusion: "TIMED_OUT"}}}}

		jobs, err := writePRJobLogs(GinkgoT().TempDir(), prNumber, runs, 10)
		Expect(err).ToNot(HaveOccurred())
		Expect(jobs).To(Equal([]PRJobLog{{Run: "CI", Name: "Test", Conclusion: "TIMED_OUT", Missing: true}}))
	})

	It("renders an explicit no-failed-jobs result when nothing failed", func() {
		runs := map[int64]*model.WorkflowRun{1: {Name: "CI", Jobs: []model.Job{{DatabaseID: 5, Name: "Test", Conclusion: "SUCCESS"}}}}

		jobs, err := writePRJobLogs(GinkgoT().TempDir(), prNumber, runs, 10)
		Expect(err).ToNot(HaveOccurred())
		Expect(jobs).To(BeEmpty())
		Expect(PRLogsResult{Number: prNumber}.Pretty().String()).To(ContainSubstring("No failed, timed out or cancelled jobs on PR #7"))
	})
})
