package main

import (
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("newRunnerResolver", func() {
	It("reads the runners configured for the work dir and syncs its git root, not the process's", func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		repo, err := filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		Expect(exec.Command("git", "init", "-q", repo).Run()).To(Succeed())
		workDir := filepath.Join(repo, "services", "api")
		Expect(os.MkdirAll(workDir, 0o755)).To(Succeed())
		config := "remote:\n  runners:\n    acme-linux:\n      docker: {image: golang}\n"
		Expect(os.WriteFile(filepath.Join(workDir, ".gavel.yaml"), []byte(config), 0o600)).To(Succeed())

		resolver, err := newRunnerResolver(workDir)
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{resolver.Names(), resolver.WorkDir()}).To(Equal([]any{[]string{"acme-linux"}, repo}))
	})
})
