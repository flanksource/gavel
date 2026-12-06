package gitstate

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("metadata stamps", func() {
	It("detects a nested loose ref replacement with unchanged parent and file timestamps", func() {
		root := GinkgoT().TempDir()
		repo := &trackedRepo{root: root, commonDir: filepath.Join(root, ".git")}
		const branch = "refs/heads/nested/branch"
		ref := filepath.Join(repo.commonDir, filepath.FromSlash(branch))
		parent := filepath.Dir(ref)
		replacement := filepath.Join(repo.commonDir, "ref-replacement")
		at := time.Unix(1200, 0)
		Expect(os.MkdirAll(parent, 0o755)).To(Succeed())
		Expect(os.WriteFile(ref, []byte(strings.Repeat("a", 40)+"\n"), 0o644)).To(Succeed())
		Expect(os.WriteFile(replacement, []byte(strings.Repeat("b", 40)+"\n"), 0o644)).To(Succeed())
		for _, path := range []string{ref, parent, replacement} {
			Expect(os.Chtimes(path, at, at)).To(Succeed())
		}
		before, err := stampMetadata(repo)
		Expect(err).NotTo(HaveOccurred())

		Expect(os.Rename(replacement, ref)).To(Succeed())
		Expect(os.Chtimes(parent, at, at)).To(Succeed())
		after, err := stampMetadata(repo)
		Expect(err).NotTo(HaveOccurred())

		Expect(changedMetadata(before, after)).To(Equal([]string{branch}))
		Expect(metadataJobs(repo, branch)).To(Equal([]jobKey{{root: root}}))
	})
})
