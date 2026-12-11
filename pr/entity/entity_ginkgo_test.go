package entity

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const repoURL = "https://gitlab.example.com/acme/api/-/merge_requests/"

func failing(name string) model.StatusChecks {
	return model.StatusChecks{{Name: name, Status: "COMPLETED", Conclusion: "FAILURE"}}
}

var _ = Describe("pr entity", func() {
	var (
		stub  *stubPRs
		deps  Deps
		trees checkouts
		mcp   context.Context
	)

	BeforeEach(func() {
		trees = newCheckouts()
		stub = &stubPRs{
			prs: map[int]*model.PRInfo{
				1: {Number: 1, Title: "Feature A", State: "OPEN", HeadRefName: "feature-a", URL: repoURL + "1", Author: model.PRAuthor{Login: "ana"}},
				2: {Number: 2, Title: "Feature B", State: "OPEN", HeadRefName: "feature-b", URL: repoURL + "2", Author: model.PRAuthor{Login: "bo"}, StatusCheckRollup: failing("test")},
				3: {Number: 3, Title: "Abandoned", State: "CLOSED", HeadRefName: "old", URL: repoURL + "3"},
				4: {Number: 4, Title: "Landed", State: "MERGED", HeadRefName: "done", URL: repoURL + "4"},
			},
			threads: map[int][]string{1: {"thread-1"}},
		}
		deps = stub.deps().withDefaults()
		mcp = entity.ContextWithOperationSurface(context.Background(), "mcp")
	})

	It("lists a worktree's repository's open PRs filtered by author, each identified by its URL", func() {
		page, err := deps.list(mcp, ListOptions{Selector: Selector{Worktree: trees.worktree}, State: "open", Author: "bo", Limit: 10})
		Expect(err).NotTo(HaveOccurred())
		Expect(page.Data).To(Equal([]Summary{{ID: repoURL + "2", Number: 2, Title: "Feature B", State: "OPEN", Author: "bo", Branch: "feature-b", URL: repoURL + "2"}}))
	})

	It("gets a PR's status snapshot by URL", func() {
		snapshot, err := deps.get(mcp, repoURL+"1")
		Expect(err).NotTo(HaveOccurred())
		Expect(snapshot.PR.Title).To(Equal("Feature A"))
	})

	Describe("status", func() {
		It("resolves the PR of the branch a worktree has checked out when called without an id", func() {
			status, err := deps.status(mcp, "", StatusOptions{Selector: Selector{Worktree: trees.worktree}, Interval: "30s"})
			Expect(err).NotTo(HaveOccurred())
			Expect(status.PR.Number).To(Equal(2))
			Expect(status.ExitCode).To(Equal(1), "PR #2's test check failed")
			Expect(status.Failure()).To(MatchError("PR #2 is not green"))
		})

		It("is green, with no failure to exit on, when every check passed", func() {
			status, err := deps.status(mcp, "", StatusOptions{Selector: Selector{Worktree: trees.main}, Interval: "30s"})
			Expect(err).NotTo(HaveOccurred())
			Expect(status.PR.Number).To(Equal(1))
			Expect(status.Failure()).NotTo(HaveOccurred())
		})

		It("acts on the CLI's working directory when the CLI names neither a PR nor a worktree", func() {
			cli, err := clicky.ContextWithWorkingDir(entity.ContextWithOperationSurface(context.Background(), "cli"), trees.worktree, trees.worktree)
			Expect(err).NotTo(HaveOccurred())
			status, err := deps.status(cli, "", StatusOptions{Interval: "30s"})
			Expect(err).NotTo(HaveOccurred())
			Expect(status.PR.Number).To(Equal(2))
		})

		It("refuses a worktree that is not a registered project's", func() {
			_, err := deps.status(mcp, "", StatusOptions{Selector: Selector{Worktree: trees.unregistered}, Interval: "30s"})
			Expect(err).To(MatchError(ContainSubstring(trees.unregistered + " is not a registered project checkout or one of its worktrees")))
			Expect(stub.recorded()).To(BeEmpty())
		})

		It("refuses an MCP call that names neither a PR nor a worktree instead of using the server's directory", func() {
			_, err := deps.status(mcp, "", StatusOptions{Interval: "30s"})
			Expect(err).To(MatchError(ContainSubstring("name the PR")))
		})

		It("answers 16 concurrent calls on two worktrees each with its own worktree's PR", func() {
			const calls = 16
			worktrees, want := []string{trees.main, trees.worktree}, []int{1, 2}
			got := make([]int, calls)
			var wg sync.WaitGroup
			for i := range calls {
				wg.Add(1)
				go func(i int) {
					defer GinkgoRecover()
					defer wg.Done()
					status, err := deps.status(mcp, "", StatusOptions{Selector: Selector{Worktree: worktrees[i%2]}, Interval: "30s"})
					Expect(err).NotTo(HaveOccurred())
					got[i] = status.PR.Number
				}(i)
			}
			wg.Wait()
			for i := range calls {
				Expect(got[i]).To(Equal(want[i%2]), "call %d on %s", i, worktrees[i%2])
			}
		})
	})

	Describe("merge", func() {
		It("enables auto-merge with the chosen method and the worktree's HEAD as the pinned head", func() {
			change, err := deps.merge(mcp, "", MergeOptions{Selector: Selector{Worktree: trees.worktree}, Method: "squash", Auto: true, HeadSHA: "HEAD"})
			Expect(err).NotTo(HaveOccurred())
			Expect(change.Action).To(Equal("auto-merge enabled (squash)"))
			Expect(stub.merges).To(Equal([]model.MergeInput{{Method: "squash", Auto: true, HeadSHA: git(trees.worktree, "rev-parse", "HEAD")}}))
		})

		It("refuses a merged PR before sending the merge", func() {
			_, err := deps.merge(mcp, repoURL+"4", MergeOptions{Method: "rebase"})
			Expect(err).To(MatchError(ContainSubstring("already merged")))
			Expect(stub.recorded()).To(BeEmpty())
		})
	})

	DescribeTable("close and reopen refuse a PR in the wrong state before sending anything",
		func(action func(Deps, context.Context, string, CommentOptions) (*Change, error), number int, message string) {
			_, err := action(deps, mcp, fmt.Sprintf("%s%d", repoURL, number), CommentOptions{Comment: "note"})
			Expect(err).To(MatchError(ContainSubstring(message)))
			Expect(stub.recorded()).To(BeEmpty())
		},
		Entry("close a closed PR", Deps.close, 3, "already closed"),
		Entry("close a merged PR", Deps.close, 4, "already merged"),
		Entry("reopen an open PR", Deps.reopen, 1, "already open"),
		Entry("reopen a merged PR", Deps.reopen, 4, "merged and cannot be reopened"),
	)

	It("closes an open PR with its comment and reopens a closed one", func() {
		closed, err := deps.close(mcp, repoURL+"1", CommentOptions{Comment: "superseded"})
		Expect(err).NotTo(HaveOccurred())
		reopened, err := deps.reopen(mcp, repoURL+"3", CommentOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{closed.State, reopened.State}).To(Equal([]string{"CLOSED", "OPEN"}))
		Expect(stub.recorded()).To(Equal([]string{`close #1 "superseded"`, `reopen #3 ""`}))
	})

	It("resolves a review thread of the worktree's PR, refusing a call without a thread", func() {
		_, err := deps.resolveThread(mcp, "", ResolveThreadOptions{Selector: Selector{Worktree: trees.main}})
		Expect(err).To(MatchError(ContainSubstring("--thread is required")))
		_, err = deps.resolveThread(mcp, "", ResolveThreadOptions{Selector: Selector{Worktree: trees.main}, Thread: "thread-1"})
		Expect(err).NotTo(HaveOccurred())
		Expect(stub.recorded()).To(Equal([]string{"resolve #1 thread-1"}))
	})

	It("writes each failed job's full log under <dir>/<pr>/<job id>-<name>.log and returns its tail", func() {
		stub.runs = map[int]map[int64]*model.WorkflowRun{2: {7: {Name: "CI", Conclusion: "FAILURE", Jobs: []model.Job{
			{DatabaseID: 70, Name: "Unit Tests", Conclusion: "FAILURE", Logs: "compile\nFAIL pkg\nexit 1\n"},
			{DatabaseID: 71, Name: "lint", Conclusion: "SUCCESS", Logs: "ok\n"},
		}}}}
		logs, err := deps.logs(mcp, "", LogsOptions{Selector: Selector{Worktree: trees.worktree}, Tail: 2, Dir: ".gavel/pr-logs"})
		Expect(err).NotTo(HaveOccurred())
		path := filepath.Join(trees.worktree, ".gavel", "pr-logs", "2", "70-unit-tests.log")
		Expect(logs.Jobs).To(Equal([]JobLog{{Run: "CI", Name: "Unit Tests", Conclusion: "FAILURE", LogPath: path, Tail: "FAIL pkg\nexit 1"}}))
		Expect(os.ReadFile(path)).To(BeEquivalentTo("compile\nFAIL pkg\nexit 1\n"))
	})
})
