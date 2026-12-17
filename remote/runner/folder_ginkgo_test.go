package runner

import (
	"context"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("folder sync", func() {
	It("syncs an empty standalone directory and refreshes it without adding history", func() {
		ctx := context.Background()
		dir := GinkgoT().TempDir()
		normal, err := containerGitRemote(GinkgoT().TempDir()).Stable(ctx)
		Expect(err).NotTo(HaveOccurred())
		folder, err := normal.Folder(ctx, dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(folder.SyncUp(ctx, dir, nil)).To(Succeed())
		Expect(gitOut(folder.SourceDir(), "ls-files")).To(BeEmpty())
		writeFiles(dir, map[string]string{"message": "hello"})
		Expect(folder.SyncUp(ctx, dir, nil)).To(Succeed())
		Expect(gitOut(folder.SourceDir(), "ls-files")).To(Equal("message\n"))
		Expect(gitOut(folder.SourceDir(), "rev-list", "--count", "HEAD")).To(Equal("1\n"))
	})

	It("pushes only selected files without sharing history or the normal workspace", func() {
		ctx := context.Background()
		repo := gitCheckout("main", "")
		writeFiles(repo, map[string]string{".gitignore": "*.secret\n", "input/key.secret": "private", "input/nested/data": "ok", "sibling": "omit"})
		before := gitOut(repo, "status", "--porcelain")
		normal, err := containerGitRemote(GinkgoT().TempDir()).Stable(ctx)
		Expect(err).NotTo(HaveOccurred())
		dir := filepath.Join(repo, "input")
		folder, err := normal.Folder(ctx, dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(folder.SourceDir()).NotTo(Equal(normal.SourceDir()))
		Expect(folder.SyncUp(ctx, dir, nil)).To(Succeed())
		Expect(gitOut(folder.SourceDir(), "ls-tree", "-r", "--name-only", "HEAD")).To(Equal("nested/data\n"))
		Expect(gitOut(folder.SourceDir(), "rev-list", "--count", "HEAD")).To(Equal("1\n"))
		Expect(gitOut(repo, "status", "--porcelain")).To(Equal(before))
	})
})
