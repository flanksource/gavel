package commit

import (
	"context"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("commit push lease retry", func() {
	const (
		remote = "upstream"
		branch = "feature/lease"
		ref    = "refs/heads/" + branch
	)
	var (
		workDir, remoteDir    string
		remoteHead, localHead string
		push                  func(string, string) error
	)

	BeforeEach(func() {
		t := GinkgoT()
		workDir = t.TempDir()
		remoteDir = filepath.Join(t.TempDir(), "remote.git")
		runGit(workDir, "init", "--bare", remoteDir)
		runGit(workDir, "init", "-b", branch)
		runGit(workDir, "remote", "add", remote, remoteDir)
		runGit(workDir, "commit", "--allow-empty", "-m", "root")
		runGit(workDir, "commit", "--allow-empty", "-m", "original commit")
		runGit(workDir, "push", remote, "HEAD:"+ref)
		remoteHead = gitOutput(t, workDir, "rev-parse", "HEAD")
		runGit(workDir, "commit", "--amend", "--allow-empty", "-m", "rewritten commit")
		localHead = gitOutput(t, workDir, "rev-parse", "HEAD")
		push = defaultPushDeps(t.Context(), Options{
			AssumeYes: true,
			target:    commitTarget{remote: remote},
		}).gitPush
		previous := promptSelectFunc
		DeferCleanup(func() { promptSelectFunc = previous })
	})

	DescribeTable("requires an explicit answer after a history rejection", func(answer int, submitted, succeeds bool) {
		prompts := 0
		promptSelectFunc = func(_ context.Context, options []promptSelectOption, title string) (promptSelectOption, bool) {
			prompts++
			Expect(title).To(ContainSubstring(remote + "/" + branch))
			Expect(title).To(ContainSubstring(strings.TrimSpace(remoteHead)))
			Expect(options[1].Label).To(ContainSubstring("--force-with-lease"))
			Expect(gitOutput(GinkgoT(), remoteDir, "rev-parse", ref)).To(Equal(remoteHead))
			return options[answer], submitted
		}

		err := push(workDir, "HEAD:"+branch)
		Expect(prompts).To(Equal(1))
		if succeeds {
			Expect(err).NotTo(HaveOccurred())
			Expect(gitOutput(GinkgoT(), remoteDir, "rev-parse", ref)).To(Equal(localHead))
		} else {
			Expect(err).To(HaveOccurred())
			Expect(gitOutput(GinkgoT(), remoteDir, "rev-parse", ref)).To(Equal(remoteHead))
		}
	},
		Entry("accepts an explicit retry even with --yes set", 1, true, true),
		Entry("leaves the remote alone when declining", 0, true, false),
		Entry("leaves the remote alone without an answer", 1, false, false),
	)

	It("preserves a remote advance even when the tracking ref changes during confirmation", func() {
		var advancedHead string
		promptSelectFunc = func(_ context.Context, options []promptSelectOption, _ string) (promptSelectOption, bool) {
			runGit(workDir, "checkout", "--detach", strings.TrimSpace(remoteHead))
			runGit(workDir, "commit", "--allow-empty", "-m", "concurrent update")
			advancedHead = gitOutput(GinkgoT(), workDir, "rev-parse", "HEAD")
			runGit(workDir, "push", remote, "HEAD:"+ref)
			runGit(workDir, "checkout", branch)
			return options[1], true
		}

		Expect(push(workDir, "HEAD:"+branch)).To(MatchError(ContainSubstring("--force-with-lease")))
		Expect(gitOutput(GinkgoT(), remoteDir, "rev-parse", ref)).To(Equal(advancedHead))
	})

	Context("with --force-with-lease", func() {
		BeforeEach(func() {
			push = defaultPushDeps(GinkgoT().Context(), Options{
				ForceWithLease: true,
				target:         commitTarget{remote: remote},
			}).gitPush
			promptSelectFunc = func(context.Context, []promptSelectOption, string) (promptSelectOption, bool) {
				Fail("--force-with-lease prompted for a retry")
				return promptSelectOption{}, false
			}
		})

		It("replaces rewritten remote history without asking", func() {
			Expect(push(workDir, "HEAD:"+branch)).To(Succeed())
			Expect(gitOutput(GinkgoT(), remoteDir, "rev-parse", ref)).To(Equal(localHead))
		})

		It("refuses when another clone advanced the remote past the pinned lease", func() {
			other := filepath.Join(GinkgoT().TempDir(), "other")
			runGit(workDir, "clone", "-b", branch, remoteDir, other)
			runGit(other, "commit", "--allow-empty", "-m", "concurrent update")
			runGit(other, "push", "origin", "HEAD:"+ref)
			advancedHead := gitOutput(GinkgoT(), other, "rev-parse", "HEAD")

			Expect(push(workDir, "HEAD:"+branch)).To(MatchError(ContainSubstring("--force-with-lease")))
			Expect(gitOutput(GinkgoT(), remoteDir, "rev-parse", ref)).To(Equal(advancedHead))
		})
	})

	It("publishes a normal fast-forward without asking", func() {
		promptSelectFunc = func(context.Context, []promptSelectOption, string) (promptSelectOption, bool) {
			Fail("fast-forward push prompted for a retry")
			return promptSelectOption{}, false
		}
		runGit(workDir, "checkout", "--detach", strings.TrimSpace(remoteHead))
		runGit(workDir, "commit", "--allow-empty", "-m", "fast-forward update")
		Expect(push(workDir, "HEAD:"+branch)).To(Succeed())
		Expect(gitOutput(GinkgoT(), remoteDir, "rev-parse", ref)).To(Equal(gitOutput(GinkgoT(), workDir, "rev-parse", "HEAD")))
	})

	It("keeps reporting a missing remote without asking", func() {
		runGit(workDir, "remote", "set-url", remote, filepath.Join(remoteDir, "missing.git"))
		promptSelectFunc = func(context.Context, []promptSelectOption, string) (promptSelectOption, bool) {
			Fail("push to a missing remote prompted for a retry")
			return promptSelectOption{}, false
		}
		Expect(push(workDir, "HEAD:"+branch)).To(HaveOccurred())
	})

	It("requires a tracking commit before offering to overwrite a branch", func() {
		runGit(workDir, "update-ref", "-d", "refs/remotes/"+remote+"/"+branch)
		promptSelectFunc = func(context.Context, []promptSelectOption, string) (promptSelectOption, bool) {
			Fail("push without a tracking commit prompted for a retry")
			return promptSelectOption{}, false
		}
		Expect(push(workDir, "HEAD:"+branch)).To(MatchError(ContainSubstring("git fetch " + remote + " " + branch)))
		Expect(gitOutput(GinkgoT(), remoteDir, "rev-parse", ref)).To(Equal(remoteHead))
	})
})
