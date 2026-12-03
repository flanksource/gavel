package checkoutswitch_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/git/checkoutswitch"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Switch with promote", func() {
	ctx := context.Background()
	var upstream, repo string

	head := func(ref string) string { return git(repo, "rev-parse", ref) }
	promote := func(fallback checkoutswitch.Fallback) (checkoutswitch.Result, error) {
		return checkoutswitch.Switch(ctx, checkoutswitch.Options{
			Repo: repo, Branch: "main", ExpectedHead: head("HEAD"), Sync: checkoutswitch.SyncPromote, Fallback: fallback,
		})
	}
	commitOnMain := func(name, contents string) string {
		git(repo, "switch", "-q", "main")
		defer git(repo, "switch", "-q", "topic")
		return commit(repo, name, contents)
	}
	subjects := func(rev string) []string { return strings.Split(git(repo, "log", "--format=%s", rev), "\n") }
	expectPromotedMain := func() {
		GinkgoHelper()
		Expect(git(repo, "branch", "--show-current")).To(Equal("main"))
		Expect(git(repo, "branch", "--list", "topic")).To(BeEmpty(), "the promoted branch's old name is gone")
		Expect(git(repo, "rev-parse", "--abbrev-ref", "main@{upstream}")).To(Equal("origin/main"))
		Expect(git(repo, "config", "--get-all", "branch.main.merge")).To(Equal("refs/heads/main"))
		Expect(git(repo, "config", "--get-all", "branch.main.remote")).To(Equal("origin"))
		git(repo, "merge-base", "--is-ancestor", "origin/main", "main")
	}
	untouched := func(mainHead, topicHead string) {
		GinkgoHelper()
		Expect(git(repo, "branch", "--show-current")).To(Equal("topic"))
		Expect([]string{head("main"), head("topic")}).To(Equal([]string{mainHead, topicHead}))
		Expect(strings.Split(git(repo, "worktree", "list", "--porcelain"), "\n")[0]).To(Equal("worktree " + git(repo, "rev-parse", "--show-toplevel")))
		Expect(git(repo, "worktree", "list")).NotTo(ContainSubstring("\n"), "the scratch worktree is removed")
		Expect(git(repo, "status", "--porcelain")).To(BeEmpty())
	}

	BeforeEach(func() { upstream, repo = cloneWithTopic() })

	It("plans the commits only main holds and the current branch's lead over origin/main", func() {
		local := commitOnMain("local.txt", "local\n")
		plan, err := checkoutswitch.Inspect(ctx, repo, "main")
		Expect(err).NotTo(HaveOccurred())
		Expect(plan.BranchOnly).To(Equal([]checkoutswitch.Commit{{SHA: local, Subject: "change local.txt"}}))
		Expect(plan.CurrentAhead).To(Equal(1))
	})

	It("rebases onto main's own commits, then origin/main, and renames the branch to main", func() {
		oldMain := commitOnMain("local.txt", "local\n")
		landed := commit(upstream, "upstream.txt", "new\n")
		topicHead := head("topic")

		result, err := promote("")

		Expect(err).NotTo(HaveOccurred())
		expectPromotedMain()
		Expect(head("origin/main")).To(Equal(landed))
		Expect(subjects("main")).To(Equal([]string{"change topic.txt", "change local.txt", "change upstream.txt", "change base.txt"}))
		Expect(git(repo, "cherry", "main", oldMain)).NotTo(ContainSubstring("+"), "every commit main held survives in the promoted tip")
		Expect(result).To(Equal(checkoutswitch.Result{
			Branch: "main", Head: head("main"), Sync: checkoutswitch.SyncPromote,
			PreviousBranch: "topic", PreviousHead: topicHead, PreviousBranchHead: oldMain,
		}))
	})

	It("rebases straight onto origin/main when main holds nothing the branch lacks", func() {
		landed := commit(upstream, "upstream.txt", "new\n")

		_, err := promote("")

		Expect(err).NotTo(HaveOccurred())
		expectPromotedMain()
		Expect(head("main~1")).To(Equal(landed))
	})

	It("merges main and origin/main into the branch on the merge fallback", func() {
		commitOnMain("local.txt", "local\n")
		commit(upstream, "upstream.txt", "new\n")

		_, err := promote(checkoutswitch.FallbackMerge)

		Expect(err).NotTo(HaveOccurred())
		expectPromotedMain()
		Expect(git(repo, "rev-list", "--merges", "--count", "origin/main..main")).To(Equal("2"))
		for _, name := range []string{"local.txt", "upstream.txt", "topic.txt"} {
			Expect(filepath.Join(repo, name)).To(BeAnExistingFile())
		}
	})

	DescribeTable("stops on a conflict, names the step and files, and leaves the checkout as it was",
		func(fallback checkoutswitch.Fallback, onMain bool, step checkoutswitch.ConflictStep) {
			if onMain {
				commitOnMain("topic.txt", "main's version\n")
			} else {
				commit(upstream, "topic.txt", "upstream's version\n")
			}
			mainHead, topicHead := head("main"), head("topic")

			_, err := promote(fallback)

			var conflict *checkoutswitch.ConflictError
			Expect(err).To(BeAssignableToTypeOf(conflict))
			conflict = err.(*checkoutswitch.ConflictError)
			Expect([]any{conflict.Step, conflict.Files, conflict.Fallback}).To(Equal([]any{step, []string{"topic.txt"}, fallback}))
			untouched(mainHead, topicHead)
		},
		Entry("rebasing onto main", checkoutswitch.Fallback(""), true, checkoutswitch.StepOntoBranch),
		Entry("rebasing onto origin/main", checkoutswitch.Fallback(""), false, checkoutswitch.StepOntoUpstream),
		Entry("merging origin/main", checkoutswitch.FallbackMerge, false, checkoutswitch.StepOntoUpstream),
	)

	DescribeTable("refuses a promote the checkout cannot take",
		func(prepare func() string, want string) {
			expected := prepare()
			_, err := checkoutswitch.Switch(ctx, checkoutswitch.Options{Repo: repo, Branch: "main", ExpectedHead: expected, Sync: checkoutswitch.SyncPromote})
			Expect(err).To(MatchError(checkoutswitch.ErrRefused))
			Expect(err.Error()).To(ContainSubstring(want))
		},
		Entry("on a detached HEAD", func() string {
			git(repo, "switch", "-q", "--detach")
			return head("HEAD")
		}, "detached"),
		Entry("when the checkout is already on main", func() string {
			git(repo, "switch", "-q", "main")
			return head("HEAD")
		}, "already on main"),
		Entry("with uncommitted tracked changes", func() string {
			Expect(os.WriteFile(filepath.Join(repo, "topic.txt"), []byte("edited\n"), 0600)).To(Succeed())
			return head("HEAD")
		}, "1 tracked files"),
		Entry("when another worktree has main checked out", func() string {
			git(repo, "worktree", "add", "-q", filepath.Join(GinkgoT().TempDir(), "main-wt"), "main")
			return head("HEAD")
		}, "is checked out in the worktree"),
		Entry("when main tracks no upstream", func() string {
			git(repo, "branch", "--unset-upstream", "main")
			return head("HEAD")
		}, "tracks no upstream"),
		Entry("when origin deleted main", func() string {
			deleteUpstreamMain(upstream)
			return head("HEAD")
		}, "the upstream origin/main of main no longer exists"),
		Entry("when HEAD moved since the plan", func() string {
			stale := head("HEAD")
			commit(repo, "later.txt", "later\n")
			return stale
		}, "refresh and try again"),
	)

	It("refuses to land a tip once main moved since planning, leaving everything as it was", func() {
		plannedMain, topicHead := head("main"), head("topic")
		moved := commitOnMain("local.txt", "local\n")

		_, err := checkoutswitch.Land(ctx, checkoutswitch.LandOptions{
			Repo: repo, Branch: "main", ExpectedHead: topicHead, ExpectedBranchHead: plannedMain, Tip: topicHead,
		})

		Expect(err).To(MatchError(checkoutswitch.ErrRefused))
		Expect(err.Error()).To(ContainSubstring("main moved from " + plannedMain))
		untouched(moved, topicHead)
	})
})
