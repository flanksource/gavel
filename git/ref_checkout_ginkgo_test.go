package git_test

import (
	"context"
	"os"
	"path/filepath"
	"time"

	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/internal/safefs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("CheckoutRef", func() {
	var upstream, clone, first string

	BeforeEach(func() {
		tmp, err := filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		upstream, clone = filepath.Join(tmp, "upstream"), filepath.Join(tmp, "clone")
		runGit(tmp, "init", "-q", "-b", "main", upstream)
		runGit(upstream, "config", "user.email", "test@example.com")
		runGit(upstream, "config", "user.name", "Test")
		Expect(os.Mkdir(filepath.Join(upstream, "pkg"), 0o755)).To(Succeed())
		first = commitIn(upstream, "pkg/file", "first", "first")
		runGit(tmp, "clone", "-q", upstream, clone)
	})

	checkout := func(ref string) *gavelgit.RefCheckout {
		GinkgoHelper()
		checkout, err := gavelgit.CheckoutRef(context.Background(), filepath.Join(clone, "pkg"), ref)
		Expect(err).NotTo(HaveOccurred())
		return checkout
	}

	It("checks a commit out beside the repository and leaves nothing behind", func() {
		Expect(os.WriteFile(filepath.Join(clone, "pkg/file"), []byte("uncommitted"), 0o644)).To(Succeed())
		worktrees := runGit(clone, "worktree", "list")

		c := checkout("HEAD")
		Expect(c.SHA).To(Equal(first))
		Expect(c.IsHead()).To(BeTrue())
		Expect(filepath.Dir(c.Dir)).To(Equal(filepath.Dir(clone)))
		dir, err := c.Path(filepath.Join(clone, "pkg"))
		Expect(err).NotTo(HaveOccurred())
		Expect(filepath.Join(dir, "file")).To(BeARegularFile())
		Expect(os.ReadFile(filepath.Join(dir, "file"))).To(BeEquivalentTo("first"))
		Expect(os.WriteFile(filepath.Join(dir, "output"), nil, 0o644)).To(Succeed())

		Expect(c.Close()).To(Succeed())
		Expect(c.Dir).NotTo(BeADirectory())
		Expect(runGit(clone, "worktree", "list")).To(Equal(worktrees))
		Expect(os.ReadFile(filepath.Join(clone, "pkg/file"))).To(BeEquivalentTo("uncommitted"))
	})

	It("unregisters a checkout even when its directory has disappeared", func() {
		worktrees := runGit(clone, "worktree", "list")
		c := checkout("HEAD")
		Expect(safefs.SafeRemove(c.Dir, safefs.RemoveContext{AllowedRoot: filepath.Dir(clone)})).To(Succeed())
		Expect(c.Close()).To(Succeed())
		Expect(runGit(clone, "worktree", "list")).To(Equal(worktrees))
	})

	DescribeTable("fetches what the repository doesn't have without keeping a ref to it", func(ref string) {
		commit := commitIn(upstream, "pkg/file", "second", "second")
		runGit(upstream, "branch", "later")
		runGit(upstream, "update-ref", "refs/pull/12/head", commit)
		refs := runGit(clone, "for-each-ref")

		c := checkout(ref)
		Expect(c.SHA).To(Equal(commit))
		Expect(c.IsHead()).To(BeFalse())
		Expect(c.Close()).To(Succeed())
		Expect(runGit(clone, "for-each-ref")).To(Equal(refs))
		Expect(filepath.Join(clone, ".git", "FETCH_HEAD")).NotTo(BeAnExistingFile())
	},
		Entry("a branch", "later"),
		Entry("a pull request's head", "pull/12/head"),
	)

	It("leaves the index a git hook names alone", func() {
		commitIn(upstream, "pkg/file", "second", "second")
		runGit(clone, "pull", "-q")
		Expect(os.WriteFile(filepath.Join(clone, "pkg/file"), []byte("staged"), 0o644)).To(Succeed())
		runGit(clone, "add", "pkg/file")
		staged := runGit(clone, "diff", "--cached")
		GinkgoT().Setenv("GIT_INDEX_FILE", filepath.Join(clone, ".git", "index"))

		c := checkout(first)
		Expect(os.ReadFile(filepath.Join(c.Dir, "pkg/file"))).To(BeEquivalentTo("first"))
		Expect(c.Close()).To(Succeed())
		Expect(os.Unsetenv("GIT_INDEX_FILE")).To(Succeed())
		Expect(runGit(clone, "diff", "--cached")).To(Equal(staged))
	})

	DescribeTable("refuses", func(ref, message string) {
		_, err := gavelgit.CheckoutRef(context.Background(), clone, ref)
		Expect(err).To(MatchError(ContainSubstring(message)))
		Expect(filepath.Glob(filepath.Join(filepath.Dir(clone), ".clone-*"))).To(BeEmpty())
	},
		Entry("a ref nobody has", "nowhere", "fetching it from origin failed too"),
		Entry("an option", "--upload-pack=touch", "--upload-pack"),
	)

	It("runs no hook, neither the repository's nor the commit's", func() {
		marker := filepath.Join(filepath.Dir(clone), "hooked")
		hook := []byte("#!/bin/sh\ntouch " + marker + "\n")
		Expect(os.WriteFile(filepath.Join(clone, ".git", "hooks", "post-checkout"), hook, 0o755)).To(Succeed())
		Expect(checkout("HEAD").Close()).To(Succeed())
		Expect(marker).NotTo(BeAnExistingFile())

		Expect(os.Mkdir(filepath.Join(clone, "hooks"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(clone, "hooks", "post-checkout"), hook, 0o755)).To(Succeed())
		runGit(clone, "add", "hooks")
		runGit(clone, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-qm", "hooks")
		runGit(clone, "config", "core.hooksPath", "hooks")
		Expect(checkout("HEAD").Close()).To(Succeed())
		Expect(marker).NotTo(BeAnExistingFile())
	})

	It("doesn't wait for what a filter leaves running", func() {
		runGit(clone, "config", "filter.slow.smudge", "sleep 20 >&2 & cat")
		Expect(os.WriteFile(filepath.Join(clone, ".git", "info", "attributes"), []byte("* filter=slow\n"), 0o644)).To(Succeed())
		started := time.Now()
		Expect(checkout("HEAD").Close()).To(Succeed())
		Expect(time.Since(started)).To(BeNumerically("<", 15*time.Second))
	})

	It("finds a file that only the commit has", func() {
		Expect(safefs.SafeRemove(filepath.Join(clone, "pkg"), safefs.RemoveContext{AllowedRoot: clone})).To(Succeed())
		c, err := gavelgit.CheckoutRef(context.Background(), clone, "HEAD")
		Expect(err).NotTo(HaveOccurred())
		defer func() { Expect(c.Close()).To(Succeed()) }()
		path, err := c.Path(filepath.Join(clone, "pkg/file"))
		Expect(err).NotTo(HaveOccurred())
		Expect(path).To(Equal(filepath.Join(c.Dir, "pkg/file")))
	})

	It("follows a symlink to where it leads in the commit", func() {
		link := filepath.Join(upstream, "alias")
		Expect(os.Symlink("pkg/file", link)).To(Succeed())
		runGit(upstream, "add", "-A")
		runGit(upstream, "commit", "-q", "-m", "alias")
		runGit(upstream, "branch", "aliased")
		Expect(os.WriteFile(filepath.Join(clone, "other"), nil, 0o644)).To(Succeed())
		Expect(os.Symlink("other", filepath.Join(clone, "alias"))).To(Succeed())
		// The repository's own path can hold a symlink too.
		linked := filepath.Join(filepath.Dir(clone), "linked")
		Expect(os.Symlink(clone, linked)).To(Succeed())

		c := checkout("aliased")
		defer func() { Expect(c.Close()).To(Succeed()) }()
		for _, repo := range []string{clone, linked} {
			path, err := c.Path(filepath.Join(repo, "alias"))
			Expect(err).NotTo(HaveOccurred())
			Expect(os.ReadFile(path)).To(BeEquivalentTo("first"))
		}
	})

	It("follows a symlink below one that leads into a subdirectory", func() {
		Expect(os.Symlink("file", filepath.Join(upstream, "pkg/alias"))).To(Succeed())
		runGit(upstream, "add", "-A")
		runGit(upstream, "commit", "-q", "-m", "alias")
		runGit(upstream, "branch", "aliased")
		Expect(os.WriteFile(filepath.Join(clone, "pkg/other"), nil, 0o644)).To(Succeed())
		Expect(os.Symlink("other", filepath.Join(clone, "pkg/alias"))).To(Succeed())
		linked := filepath.Join(filepath.Dir(clone), "linked")
		Expect(os.Symlink(filepath.Join(clone, "pkg"), linked)).To(Succeed())

		c := checkout("aliased")
		defer func() { Expect(c.Close()).To(Succeed()) }()
		path, err := c.Path(filepath.Join(linked, "alias"))
		Expect(err).NotTo(HaveOccurred())
		Expect(os.ReadFile(path)).To(BeEquivalentTo("first"))
	})

	It("refuses a symlink that leads out of the commit", func() {
		Expect(os.Symlink(clone, filepath.Join(upstream, "out"))).To(Succeed())
		runGit(upstream, "add", "-A")
		runGit(upstream, "commit", "-q", "-m", "out")
		runGit(upstream, "branch", "leaving")
		c := checkout("leaving")
		defer func() { Expect(c.Close()).To(Succeed()) }()
		_, err := c.Path(filepath.Join(clone, "out"))
		Expect(err).To(MatchError(ContainSubstring("outside the repository")))
	})

	It("says when the directory isn't in the commit", func() {
		Expect(os.Mkdir(filepath.Join(clone, "new"), 0o755)).To(Succeed())
		c := checkout("HEAD")
		defer func() { Expect(c.Close()).To(Succeed()) }()
		_, err := c.Path(filepath.Join(clone, "new"))
		Expect(err).To(MatchError(ContainSubstring("new doesn't exist at")))
		_, err = c.Path(upstream)
		Expect(err).To(MatchError(ContainSubstring("outside the repository")))
	})
})
