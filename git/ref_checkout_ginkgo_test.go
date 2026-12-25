package git_test

import (
	"context"
	"os"
	"path/filepath"

	gavelgit "github.com/flanksource/gavel/git"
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
		Expect(c.InHead(context.Background())).To(BeTrue())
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

	DescribeTable("fetches what the repository doesn't have without keeping a ref to it", func(ref string) {
		commit := commitIn(upstream, "pkg/file", "second", "second")
		runGit(upstream, "branch", "later")
		runGit(upstream, "update-ref", "refs/pull/12/head", commit)
		refs := runGit(clone, "for-each-ref")

		c := checkout(ref)
		Expect(c.SHA).To(Equal(commit))
		Expect(c.InHead(context.Background())).To(BeFalse())
		Expect(c.Close()).To(Succeed())
		Expect(runGit(clone, "for-each-ref")).To(Equal(refs))
		Expect(filepath.Join(clone, ".git", "FETCH_HEAD")).NotTo(BeAnExistingFile())
	},
		Entry("a branch", "later"),
		Entry("a pull request's head", "pull/12/head"),
	)

	DescribeTable("refuses", func(ref, message string) {
		_, err := gavelgit.CheckoutRef(context.Background(), clone, ref)
		Expect(err).To(MatchError(ContainSubstring(message)))
		Expect(filepath.Glob(filepath.Join(filepath.Dir(clone), ".clone-*"))).To(BeEmpty())
	},
		Entry("a ref nobody has", "nowhere", "fetching it from origin failed too"),
		Entry("an option", "--upload-pack=touch", "--upload-pack"),
	)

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
