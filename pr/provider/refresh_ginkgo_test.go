package provider

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Refreshing a PR source branch that moved", func() {
	var (
		ctx                  context.Context
		root, remote, work   string
		git                  func(dir string, args ...string) string
		commit               func(dir, file, content, message string) string
		published, turnStart string
	)

	BeforeEach(func() {
		ctx = context.Background()
		root = GinkgoT().TempDir()
		remote, work = filepath.Join(root, "source.git"), filepath.Join(root, "work")
		git = func(dir string, args ...string) string {
			GinkgoHelper()
			out, err := targetGit(ctx, dir, args...)
			Expect(err).NotTo(HaveOccurred())
			return out
		}
		commit = func(dir, file, content, message string) string {
			GinkgoHelper()
			Expect(os.WriteFile(filepath.Join(dir, file), []byte(content), 0600)).To(Succeed())
			git(dir, "add", file)
			git(dir, "commit", "-m", message)
			return git(dir, "rev-parse", "HEAD")
		}
		git(root, "init", "--bare", remote)
		git(root, "clone", remote, work)
		git(work, "config", "user.name", "Fixture User")
		git(work, "config", "user.email", "fixture@example.com")
		published = commit(work, "file", "base", "test: published")
		git(work, "push", "origin", "HEAD:refs/heads/topic")
		turnStart = published
	})

	pushFromElsewhere := func(file, content string) string {
		GinkgoHelper()
		other := filepath.Join(root, "other")
		git(root, "clone", "-b", "topic", remote, other)
		git(other, "config", "user.name", "Other User")
		git(other, "config", "user.email", "other@example.com")
		head := commit(other, file, content, "test: pushed by someone else")
		git(other, "push", "origin", "HEAD:refs/heads/topic")
		return head
	}

	It("adopts someone else's push and publishes the turn's commits on top of it", func() {
		turn := commit(work, "turn", "turn work", "fix: turn work")
		external := pushFromElsewhere("external", "external work")
		target := &RunTarget{RepositoryURL: remote, Branch: "topic", HeadSHA: turnStart}

		previous, err := target.Refresh(ctx, work)
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{previous, target.HeadSHA}).To(Equal([]string{published, external}))
		Expect(target.Replay(ctx, work, previous)).To(Succeed())
		pushed, err := target.PushHead(ctx, work)
		Expect(err).NotTo(HaveOccurred())

		Expect(pushed).NotTo(Equal(turn))
		Expect(git(remote, "rev-parse", "refs/heads/topic")).To(Equal(pushed))
		Expect(git(work, "rev-parse", "HEAD^")).To(Equal(external))
		Expect(git(remote, "log", "--format=%s", "refs/heads/topic")).To(Equal("fix: turn work\ntest: pushed by someone else\ntest: published"))
	})

	It("adopts the run's own push made through another copy of the target", func() {
		commit(work, "turn", "turn work", "fix: turn work")
		git(work, "push", "origin", "HEAD:refs/heads/topic")
		own := git(work, "rev-parse", "HEAD")
		stale := &RunTarget{RepositoryURL: remote, Branch: "topic", HeadSHA: turnStart, RebaseBase: published}

		previous, err := stale.Refresh(ctx, work)
		Expect(err).NotTo(HaveOccurred())
		Expect(stale.Replay(ctx, work, previous)).To(Succeed())
		pushed, err := stale.PushHead(ctx, work)
		Expect(err).NotTo(HaveOccurred())

		Expect([]string{pushed, stale.HeadSHA, stale.RebaseBase, git(work, "rev-parse", "HEAD")}).To(Equal([]string{own, own, "", own}))
	})

	It("fast-forwards a checkout with no commits of its own", func() {
		external := pushFromElsewhere("external", "external work")
		target := &RunTarget{RepositoryURL: remote, Branch: "topic", HeadSHA: turnStart}

		previous, err := target.Refresh(ctx, work)
		Expect(err).NotTo(HaveOccurred())
		Expect(target.Replay(ctx, work, previous)).To(Succeed())

		Expect(git(work, "rev-parse", "HEAD")).To(Equal(external))
	})

	It("refuses a branch rewritten so it no longer continues the run's head", func() {
		other := filepath.Join(root, "other")
		git(root, "init", "-b", "topic", other)
		git(other, "config", "user.name", "Other User")
		git(other, "config", "user.email", "other@example.com")
		commit(other, "unrelated", "unrelated", "test: unrelated history")
		git(other, "push", "--force", remote, "HEAD:refs/heads/topic")
		target := &RunTarget{RepositoryURL: remote, Branch: "topic", HeadSHA: turnStart}

		_, err := target.Refresh(ctx, work)

		Expect(err).To(MatchError(ContainSubstring("rewritten")))
		Expect(target.HeadSHA).To(Equal(turnStart))
	})

	It("aborts a replay that conflicts and leaves the checkout as it was", func() {
		turn := commit(work, "file", "turn edit", "fix: turn work")
		pushFromElsewhere("file", "conflicting edit")
		target := &RunTarget{RepositoryURL: remote, Branch: "topic", HeadSHA: turnStart}

		previous, err := target.Refresh(ctx, work)
		Expect(err).NotTo(HaveOccurred())
		Expect(target.Replay(ctx, work, previous)).To(MatchError(ContainSubstring("replay the turn's commits")))

		Expect(git(work, "rev-parse", "HEAD")).To(Equal(turn))
		Expect(git(work, "status", "--porcelain")).To(BeEmpty())
		_, err = targetGit(ctx, work, "rev-parse", "--verify", "--quiet", "REBASE_HEAD")
		Expect(err).To(HaveOccurred(), "the stopped rebase is aborted")
	})
})
