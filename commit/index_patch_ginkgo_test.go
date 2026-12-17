package commit

import (
	"context"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("index-patch commits", func() {
	var repo string

	BeforeEach(func() {
		GinkgoT().Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
		repo = initCommitRepo(GinkgoT())
		GinkgoT().Setenv(testEnvVar, "1")
		writeFile(GinkgoT(), repo, "lines.txt", "a\nb\nc\nd\ne\n")
		writeFile(GinkgoT(), repo, "one.txt", "one\n")
		writeFile(GinkgoT(), repo, "two.txt", "two\n")
		gitRun(GinkgoT(), repo, "add", ".")
		gitRun(GinkgoT(), repo, "commit", "-qm", "files")
	})

	snapshot := func(id string, paths ...string) string {
		GinkgoHelper()
		patch, err := IndexPatchFile(repo, id)
		Expect(err).NotTo(HaveOccurred())
		Expect(SnapshotStagedPatch(context.Background(), SnapshotOptions{WorkDir: repo, Paths: paths, PatchFile: patch})).To(Succeed())
		return patch
	}
	staged := func() string { return gitOutput(GinkgoT(), repo, "diff", "--cached", "--name-only") }

	nativeHook := func(name, script string) {
		GinkgoHelper()
		dir := filepath.Join(repo, ".git", "hooks")
		Expect(os.MkdirAll(dir, 0755)).To(Succeed())
		gitRun(GinkgoT(), repo, "config", "core.hooksPath", dir)
		Expect(os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nset -e\n"+script+"\n"), 0755)).To(Succeed())
	}

	queued := func() Options {
		writeFile(GinkgoT(), repo, "one.txt", "selected\n")
		writeFile(GinkgoT(), repo, "two.txt", "staged\n")
		gitRun(GinkgoT(), repo, "add", "one.txt", "two.txt")
		return Options{WorkDir: repo, IndexPatch: snapshot("queued", "one.txt"), Message: "fix: selected"}
	}

	DescribeTable("prepares whitespace for message hooks", func(mode, want string) {
		opts := queued()
		opts.Message = "fix: selected   \n\n# note\nbody"
		gitRun(GinkgoT(), repo, "config", "commit.cleanup", mode)
		nativeHook("prepare-commit-msg", `cp "$1" prepared`)
		_, err := Run(context.Background(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.ReadFile(filepath.Join(repo, "prepared"))).To(Equal([]byte(want)))
	}, Entry("whitespace", "whitespace", "fix: selected\n\n# note\nbody\n"),
		Entry("strip retains comments until after hooks", "strip", "fix: selected\n\n# note\nbody\n"),
		Entry("verbatim", "verbatim", "fix: selected   \n\n# note\nbody\n"))

	It("rejects a message stripped to empty after commit-msg", func() {
		opts := queued()
		head := gitOutput(GinkgoT(), repo, "rev-parse", "HEAD")
		gitRun(GinkgoT(), repo, "config", "commit.cleanup", "strip")
		nativeHook("commit-msg", `echo "# only" > "$1"`)
		_, err := Run(context.Background(), opts)
		Expect(err).To(MatchError(ContainSubstring("empty commit message")))
		Expect(gitOutput(GinkgoT(), repo, "rev-parse", "HEAD")).To(Equal(head))
	})

	DescribeTable("cleans hook comments according to Git configuration", func(mode, want string) {
		opts := queued()
		gitRun(GinkgoT(), repo, "config", "commit.cleanup", mode)
		nativeHook("commit-msg", `echo "# note" >> "$1"`)
		_, err := Run(context.Background(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(gitOutput(GinkgoT(), repo, "log", "-1", "--format=%B")).To(Equal(want))
	}, Entry("strip", "strip", "fix: selected\n\n"), Entry("whitespace", "whitespace", "fix: selected\n# note\n\n"))

	DescribeTable("strips with the comment character core.commentChar=auto selects", func(message, hookLine, want string) {
		opts := queued()
		opts.Message = message
		gitRun(GinkgoT(), repo, "config", "commit.cleanup", "strip")
		gitRun(GinkgoT(), repo, "config", "core.commentChar", "auto")
		nativeHook("commit-msg", `echo "`+hookLine+`" >> "$1"`)
		_, err := Run(context.Background(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(gitOutput(GinkgoT(), repo, "log", "-1", "--format=%B")).To(Equal(want))
	},
		Entry("keeps a message line starting with #", "#12 fix: selected", "; note", "#12 fix: selected\n\n"),
		Entry("skips every prefix starting a message line", "#12 fix\n;x\n@y", "! note", "#12 fix\n;x\n@y\n\n"),
		Entry("uses # when the message has none", "fix: selected", "# note", "fix: selected\n\n"))

	It("refuses an active merge without publishing", func() {
		opts := queued()
		head := gitOutput(GinkgoT(), repo, "rev-parse", "HEAD")
		writeFile(GinkgoT(), repo, ".git/MERGE_HEAD", gitOutput(GinkgoT(), repo, "rev-parse", "HEAD^"))
		_, err := Run(context.Background(), opts)
		Expect(err).To(MatchError(ContainSubstring("merge")))
		Expect(gitOutput(GinkgoT(), repo, "rev-parse", "HEAD")).To(Equal(head))
		Expect(staged()).To(Equal("two.txt\n"))
	})

	It("returns and synchronizes the post-commit amendment only within the patch", func() {
		opts := queued()
		nativeHook("post-commit", "echo amended > one.txt\ngit add one.txt\ngit -c core.hooksPath=/dev/null commit --amend --no-edit")
		result, err := Run(context.Background(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Hash + "\n").To(Equal(gitOutput(GinkgoT(), repo, "rev-parse", "HEAD")))
		Expect(gitOutput(GinkgoT(), repo, "show", ":one.txt")).To(Equal("amended\n"))
		Expect(staged()).To(Equal("two.txt\n"))
	})

	It("reports out-of-scope amendments without resetting unrelated staging", func() {
		opts := queued()
		nativeHook("post-commit", "echo amended > two.txt\ngit add two.txt\ngit -c core.hooksPath=/dev/null commit --amend --no-edit")
		_, err := Run(context.Background(), opts)
		Expect(err).To(MatchError(ContainSubstring("two.txt")))
		Expect(gitOutput(GinkgoT(), repo, "show", ":two.txt")).To(Equal("staged\n"))
		Expect(gitOutput(GinkgoT(), repo, "show", "HEAD:one.txt")).To(Equal("selected\n"))
		Expect(opts.IndexPatch).NotTo(BeAnExistingFile())
		_, err = QueuedIndexPatchFile(repo, opts.IndexPatch)
		Expect(err).To(MatchError(ContainSubstring("published")))
	})

	DescribeTable("rejects changes outside the patch from a native Git hook", func(name string) {
		writeFile(GinkgoT(), repo, "one.txt", "selected\n")
		writeFile(GinkgoT(), repo, "two.txt", "staged\n")
		gitRun(GinkgoT(), repo, "add", "one.txt", "two.txt")
		patch := snapshot("native", "one.txt")
		writeFile(GinkgoT(), repo, "two.txt", "unstaged\n")
		head := gitOutput(GinkgoT(), repo, "rev-parse", "HEAD")
		nativeHook(name, "git add two.txt")
		_, err := Run(context.Background(), Options{WorkDir: repo, IndexPatch: patch})
		Expect(err).To(MatchError(ContainSubstring("two.txt")))
		Expect(gitOutput(GinkgoT(), repo, "rev-parse", "HEAD")).To(Equal(head))
		Expect(gitOutput(GinkgoT(), repo, "show", ":two.txt")).To(Equal("staged\n"))
		Expect(patch).To(BeAnExistingFile())
	}, Entry("pre-commit", "pre-commit"), Entry("prepare-commit-msg", "prepare-commit-msg"), Entry("commit-msg", "commit-msg"))

	It("runs native Git hooks once and preserves their in-scope edits", func() {
		writeFile(GinkgoT(), repo, "one.txt", "selected\n")
		gitRun(GinkgoT(), repo, "add", "one.txt")
		patch := snapshot("format", "one.txt")
		nativeHook("pre-commit", "echo formatted >> one.txt\ngit add one.txt")
		nativeHook("prepare-commit-msg", `echo prepared >> "$1"`)
		nativeHook("commit-msg", `echo checked >> "$1"`)
		nativeHook("post-commit", "git rev-parse HEAD >> recorded")
		result, err := Run(context.Background(), Options{WorkDir: repo, IndexPatch: patch, Message: "fix: format"})
		Expect(err).NotTo(HaveOccurred())
		Expect(gitOutput(GinkgoT(), repo, "show", "HEAD:one.txt")).To(Equal("selected\nformatted\n"))
		Expect(gitOutput(GinkgoT(), repo, "log", "-1", "--format=%B")).To(ContainSubstring("fix: format\nprepared\nchecked"))
		Expect(os.ReadFile(filepath.Join(repo, "recorded"))).To(Equal([]byte(result.Hash + "\n")))
		Expect(staged()).To(BeEmpty())
	})

	It("refuses additional paths staged by a hook without touching HEAD or the real index", func() {
		writeFile(GinkgoT(), repo, "one.txt", "selected\n")
		writeFile(GinkgoT(), repo, "two.txt", "unrelated\n")
		gitRun(GinkgoT(), repo, "add", "one.txt", "two.txt")
		patch := snapshot("selected", "one.txt")
		head := gitOutput(GinkgoT(), repo, "rev-parse", "HEAD")
		_, err := Run(context.Background(), Options{WorkDir: repo, IndexPatch: patch, Config: verify.CommitConfig{
			Hooks: []verify.CommitHook{{Name: "stage other", Run: "git add two.txt"}},
		}})
		Expect(err).To(MatchError(ContainSubstring("two.txt")))
		Expect(gitOutput(GinkgoT(), repo, "rev-parse", "HEAD")).To(Equal(head))
		Expect(staged()).To(Equal("two.txt\n"))
	})

	It("preserves exact content and raw names when synchronizing a private index", func() {
		const name = " café.txt "
		writeFile(GinkgoT(), repo, name, "selected\n")
		gitRun(GinkgoT(), repo, "add", "--", name)
		patch := snapshot("unicode", name)
		_, err := Run(context.Background(), Options{WorkDir: repo, IndexPatch: patch})
		Expect(err).NotTo(HaveOccurred())
		Expect(gitOutput(GinkgoT(), repo, "show", "HEAD:"+name)).To(Equal("selected\n"))
		Expect(staged()).To(BeEmpty())
	})

	It("does not run a text converter when snapshotting staged content", func() {
		writeFile(GinkgoT(), repo, ".gitattributes", "*.txt diff=converted\n")
		gitRun(GinkgoT(), repo, "config", "diff.converted.textconv", "sed s/changed/converted/g")
		writeFile(GinkgoT(), repo, "one.txt", "changed\n")
		gitRun(GinkgoT(), repo, "add", "one.txt")
		Expect(os.ReadFile(snapshot("contents", "one.txt"))).To(ContainSubstring("+changed"))
	})

	It("commits only the staged lines through a private index and leaves the rest unstaged", func() {
		writeFile(GinkgoT(), repo, "lines.txt", "a\nB\nc\nd\ne\n")
		gitRun(GinkgoT(), repo, "add", "lines.txt")
		writeFile(GinkgoT(), repo, "lines.txt", "a\nB\nc\nD\ne\n")
		writeFile(GinkgoT(), repo, "other.txt", "other\n")
		gitRun(GinkgoT(), repo, "add", "other.txt")

		patch := snapshot("lines", "lines.txt")
		Expect(staged()).To(Equal("other.txt\n"), "the snapshot leaves the real index")

		hookOutput := filepath.Join(repo, ".git", "hook-staged")
		_, err := Run(context.Background(), Options{WorkDir: repo, IndexPatch: patch, Config: verify.CommitConfig{
			Hooks: []verify.CommitHook{{Name: "list staged", Run: "git diff --cached --name-only > " + hookOutput}},
		}})
		Expect(err).NotTo(HaveOccurred())

		Expect(gitOutput(GinkgoT(), repo, "show", "HEAD:lines.txt")).To(Equal("a\nB\nc\nd\ne\n"))
		Expect(gitOutput(GinkgoT(), repo, "show", "--name-only", "--pretty=", "HEAD")).To(Equal("lines.txt\n"))
		Expect(os.ReadFile(hookOutput)).To(Equal([]byte("lines.txt\n")), "hooks see the private index")
		Expect(staged()).To(Equal("other.txt\n"), "the real index keeps its own staging and is in sync for committed paths")
		Expect(gitOutput(GinkgoT(), repo, "diff", "--", "lines.txt")).To(ContainSubstring("-d\n+D\n"))
		Expect(patch).NotTo(BeAnExistingFile())
		Expect(patch + ".index").NotTo(BeAnExistingFile())
	})

	It("lands two snapshots of disjoint files in order without reverting each other", func() {
		writeFile(GinkgoT(), repo, "one.txt", "one changed\n")
		writeFile(GinkgoT(), repo, "two.txt", "two changed\n")
		gitRun(GinkgoT(), repo, "add", "one.txt", "two.txt")
		first := snapshot("first", "one.txt")
		second := snapshot("second", "two.txt")
		Expect(staged()).To(BeEmpty())

		_, err := Run(context.Background(), Options{WorkDir: repo, IndexPatch: first})
		Expect(err).NotTo(HaveOccurred())
		_, err = Run(context.Background(), Options{WorkDir: repo, IndexPatch: second})
		Expect(err).NotTo(HaveOccurred())

		Expect(gitOutput(GinkgoT(), repo, "show", "--name-only", "--pretty=", "HEAD~1")).To(Equal("one.txt\n"))
		Expect(gitOutput(GinkgoT(), repo, "show", "--name-only", "--pretty=", "HEAD")).To(Equal("two.txt\n"))
		Expect(gitOutput(GinkgoT(), repo, "show", "HEAD:one.txt")).To(Equal("one changed\n"))
		Expect(gitOutput(GinkgoT(), repo, "status", "--porcelain")).To(BeEmpty())
	})

	It("keeps the patch and the real index when the commit fails, so a retry lands it", func() {
		writeFile(GinkgoT(), repo, "one.txt", "one changed\n")
		gitRun(GinkgoT(), repo, "add", "one.txt")
		patch := snapshot("retry", "one.txt")
		head := gitOutput(GinkgoT(), repo, "rev-parse", "HEAD")

		_, err := Run(context.Background(), Options{WorkDir: repo, IndexPatch: patch, Config: verify.CommitConfig{
			Hooks: []verify.CommitHook{{Name: "fail", Run: "exit 3"}},
		}})
		Expect(err).To(HaveOccurred())
		Expect(patch).To(BeAnExistingFile())
		Expect(gitOutput(GinkgoT(), repo, "rev-parse", "HEAD")).To(Equal(head))
		Expect(staged()).To(BeEmpty())

		_, err = Run(context.Background(), Options{WorkDir: repo, IndexPatch: patch})
		Expect(err).NotTo(HaveOccurred())
		Expect(gitOutput(GinkgoT(), repo, "show", "HEAD:one.txt")).To(Equal("one changed\n"))
		Expect(gitOutput(GinkgoT(), repo, "status", "--porcelain")).To(BeEmpty())
	})

	It("refuses to snapshot a path that is not staged and leaves the index alone", func() {
		writeFile(GinkgoT(), repo, "one.txt", "one changed\n")
		writeFile(GinkgoT(), repo, "two.txt", "two changed\n")
		gitRun(GinkgoT(), repo, "add", "one.txt")
		patch, err := IndexPatchFile(repo, "partial")
		Expect(err).NotTo(HaveOccurred())

		err = SnapshotStagedPatch(context.Background(), SnapshotOptions{WorkDir: repo, Paths: []string{"one.txt", "two.txt"}, PatchFile: patch})

		Expect(err).To(MatchError(ContainSubstring("two.txt")))
		Expect(staged()).To(Equal("one.txt\n"))
		Expect(patch).NotTo(BeAnExistingFile())
	})

	It("re-derives a queued snapshot path from its id", func() {
		patch, err := IndexPatchFile(repo, "queued")
		Expect(err).NotTo(HaveOccurred())
		Expect(QueuedIndexPatchFile(repo, patch)).To(Equal(patch))
	})

	DescribeTable("refuses a recorded snapshot path outside the commit queue",
		func(file func() string) {
			_, err := QueuedIndexPatchFile(repo, file())
			Expect(err).To(HaveOccurred())
		},
		Entry("another directory", func() string { return filepath.Join(repo, "queued.patch") }),
		Entry("traversal out of the queue", func() string {
			return filepath.Join(repo, ".git", "gavel", "commit-queue", "..", "..", "config.patch")
		}),
		Entry("not a patch file", func() string { return filepath.Join(repo, ".git", "gavel", "commit-queue", "queued") }),
		Entry("dot id", func() string { return filepath.Join(repo, ".git", "gavel", "commit-queue", "..patch") }),
	)

	DescribeTable("rejects options that pick their own staging",
		func(opts Options, message string) {
			opts.WorkDir, opts.IndexPatch = repo, filepath.Join(repo, ".git", "missing.patch")
			_, err := Run(context.Background(), opts)
			Expect(err).To(MatchError(ErrIndexPatchExclusive))
			Expect(err.Error()).To(ContainSubstring(message))
		},
		Entry("file arguments", Options{Files: []string{"one.txt"}}, "file arguments"),
		Entry("interactive", Options{Interactive: true}, "--interactive"),
		Entry("fixup", Options{Fixup: FixupAuto}, "--fixup"),
		Entry("since", Options{Since: "HEAD~1"}, "--since"),
	)
})
