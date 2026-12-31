package snapshots

import (
	"context"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var _ = Describe("PR gate evidence", func() {
	It("matches precommit content and rejects changes during execution", func() {
		dir := GinkgoT().TempDir()
		git := func(args ...string) string {
			cmd := exec.Command("git", args...)
			cmd.Dir = dir
			b, err := cmd.CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(b))
			return strings.TrimSpace(string(b))
		}
		git("init")
		git("config", "user.email", "dev@example.org")
		git("config", "user.name", "Dev")
		git("commit", "--allow-empty", "-m", "base")
		ctx := context.Background()
		Expect(os.WriteFile(filepath.Join(dir, "feature"), []byte("new"), 0600)).To(Succeed())
		start := CaptureRevision(ctx, dir)
		end := CaptureRevision(ctx, dir)
		Expect(git("diff", "--cached", "--name-only")).To(BeEmpty())
		git("add", "feature")
		git("commit", "-m", "feature")
		head := git("rev-parse", "HEAD")
		tree := git("rev-parse", "HEAD^{tree}")
		Expect(Attribution(start, end, head, tree)).To(Equal("content_match"))
		clean := CaptureRevision(ctx, dir)
		Expect(Attribution(clean, clean, head, tree)).To(Equal("exact"))
		Expect(Attribution(nil, nil, head, tree)).To(Equal("unknown"))
		Expect(os.Remove(filepath.Join(dir, "feature"))).To(Succeed())
		dirty := CaptureRevision(ctx, dir)
		Expect(Attribution(clean, dirty, head, tree)).To(Equal("changed_during_run"))
		Expect(Attribution(dirty, dirty, head, tree)).To(Equal("stale"))
		git("restore", "feature")
		git("-c", "protocol.file.allow=always", "submodule", "add", dir, "child")
		git("commit", "-m", "add child")
		Expect(CaptureRevision(ctx, dir).Error).To(BeEmpty())
		Expect(os.WriteFile(filepath.Join(dir, "child", "feature"), []byte("modified"), 0600)).To(Succeed())
		Expect(CaptureRevision(ctx, dir).Error).To(ContainSubstring("submodule"))
	})
})
