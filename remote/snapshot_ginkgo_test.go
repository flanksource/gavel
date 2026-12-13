package remote

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/remote/job"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("SnapshotCommit", func() {
	var repo string

	git := func(args ...string) string {
		GinkgoHelper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "git %v: %s", args, out)
		return strings.TrimSpace(string(out))
	}
	write := func(name, content string) {
		GinkgoHelper()
		Expect(os.WriteFile(filepath.Join(repo, name), []byte(content), 0o644)).To(Succeed())
	}

	BeforeEach(func() {
		repo = GinkgoT().TempDir()
		git("init", "-q", "-b", "main")
		write(".gitignore", "*.log\n")
		write("modified.txt", "v1\n")
		write("staged.txt", "v1\n")
		write("deleted.txt", "doomed\n")
		git("add", "-A")
		git("commit", "-q", "-m", "base")
	})

	It("returns HEAD for a clean tree", func() {
		snapshot, err := SnapshotCommit(context.Background(), SnapshotOptions{GitRoot: repo})
		Expect(err).NotTo(HaveOccurred())
		head := git("rev-parse", "HEAD")
		Expect(snapshot).To(Equal(WorkingTreeSnapshot{SHA: head, Base: job.SourceBase{SHA: head, Main: head}}))
	})

	It("carries the reachable main commit separately from a feature branch base", func() {
		main := git("rev-parse", "HEAD")
		git("checkout", "-q", "-b", "feature")
		write("modified.txt", "feature\n")
		git("commit", "-qam", "feature")
		head := git("rev-parse", "HEAD")

		snapshot, err := SnapshotCommit(context.Background(), SnapshotOptions{GitRoot: repo})
		Expect(err).NotTo(HaveOccurred())
		Expect(snapshot).To(Equal(WorkingTreeSnapshot{SHA: head, Base: job.SourceBase{SHA: head, Main: main}}))
	})

	It("commits Include files even though they are ignored", func() {
		write(".gitignore", "*.log\ngo.work\n")
		git("commit", "-qam", "ignore go.work")
		write("go.work", "go 1.22\n\nuse ../lib\n")
		write("other.log", "noise\n")

		snapshot, err := SnapshotCommit(context.Background(), SnapshotOptions{GitRoot: repo, Include: []string{"go.work"}})

		Expect(err).NotTo(HaveOccurred())
		Expect(strings.Fields(git("ls-tree", "-r", "--name-only", snapshot.SHA))).To(ConsistOf(".gitignore", "deleted.txt", "go.work", "modified.txt", "staged.txt"))
		Expect(git("status", "--porcelain")).To(BeEmpty())
	})

	It("commits Rewrite content over the working tree's, ignored files included, leaving the files alone", func() {
		write(".gitignore", "*.log\ngo.work\n")
		git("commit", "-qam", "ignore go.work")
		write("go.work", "go 1.22\n\nuse /abs/lib\n")
		write("modified.txt", "local\n")

		snapshot, err := SnapshotCommit(context.Background(), SnapshotOptions{GitRoot: repo, Include: []string{"go.work"},
			Rewrite: map[string][]byte{"go.work": []byte("go 1.22\n\nuse ../lib\n"), "modified.txt": []byte("rewritten\n")}})

		Expect(err).NotTo(HaveOccurred())
		Expect([]string{git("show", snapshot.SHA+":go.work"), git("show", snapshot.SHA+":modified.txt")}).To(Equal([]string{"go 1.22\n\nuse ../lib", "rewritten"}))
		content, err := os.ReadFile(filepath.Join(repo, "go.work"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(content)).To(Equal("go 1.22\n\nuse /abs/lib\n"))
	})

	It("commits an Orphan snapshot with no parent and no base, one commit per tree", func() {
		write("modified.txt", "dirty\n")

		first, err := SnapshotCommit(context.Background(), SnapshotOptions{GitRoot: repo, Orphan: true})
		Expect(err).NotTo(HaveOccurred())
		again, err := SnapshotCommit(context.Background(), SnapshotOptions{GitRoot: repo, Orphan: true})
		Expect(err).NotTo(HaveOccurred())

		Expect(first).To(Equal(WorkingTreeSnapshot{SHA: first.SHA}))
		Expect(again.SHA).To(Equal(first.SHA))
		Expect(git("rev-list", "--count", first.SHA)).To(Equal("1"))
		Expect(git("show", first.SHA+":modified.txt")).To(Equal("dirty"))
	})

	It("commits the whole working tree on HEAD without touching the index or working tree", func() {
		write("modified.txt", "v2 unstaged\n")
		write("staged.txt", "v2 staged\n")
		git("add", "staged.txt")
		write("untracked.txt", "new\n")
		write("ignored.log", "noise\n")
		Expect(os.Remove(filepath.Join(repo, "deleted.txt"))).To(Succeed())
		statusBefore, cachedBefore := git("status", "--porcelain"), git("diff", "--cached", "--name-status")

		snapshot, err := SnapshotCommit(context.Background(), SnapshotOptions{GitRoot: repo})

		Expect(err).NotTo(HaveOccurred())
		sha := snapshot.SHA
		head := git("rev-parse", "HEAD")
		Expect(snapshot.Base).To(Equal(job.SourceBase{SHA: head, Main: head}))
		Expect(git("rev-parse", sha+"^")).To(Equal(head))
		Expect(strings.Fields(git("ls-tree", "-r", "--name-only", sha))).To(ConsistOf(".gitignore", "modified.txt", "staged.txt", "untracked.txt"))
		Expect(git("show", sha+":modified.txt")).To(Equal("v2 unstaged"))
		Expect(git("show", sha+":staged.txt")).To(Equal("v2 staged"))
		Expect(git("show", sha+":untracked.txt")).To(Equal("new"))
		Expect(git("status", "--porcelain")).To(Equal(statusBefore))
		Expect(git("diff", "--cached", "--name-status")).To(Equal(cachedBefore))
	})
})
