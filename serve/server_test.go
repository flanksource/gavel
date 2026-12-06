package serve

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/flanksource/gavel/internal/safefs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestServe(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Serve Suite")
}

var _ = Describe("cleanRepoPath", func() {
	DescribeTable("strips quotes and leading slashes",
		func(input, expected string) {
			path, err := cleanRepoPath(input)
			Expect(err).NotTo(HaveOccurred())
			Expect(path).To(Equal(expected))
		},
		Entry("bare path", "myproject", "myproject"),
		Entry("quoted path", "'/myproject'", "myproject"),
		Entry("leading slash", "/myproject", "myproject"),
		Entry("multiple slashes", "///myproject", "myproject"),
		Entry("nested path", "'/org/repo'", "org/repo"),
		Entry("dots and dashes in a name", "my.repo_v2-x", "my.repo_v2-x"),
		Entry("empty becomes default", "", "default"),
		Entry("just slash becomes default", "/", "default"),
		Entry("quoted empty becomes default", "'/'", "default"),
	)

	DescribeTable("rejects paths that could leave the repository directory",
		func(input, reason string) {
			_, err := cleanRepoPath(input)
			Expect(err).To(MatchError(ContainSubstring(reason)))
		},
		Entry("parent directory", "../x", `".."`),
		Entry("parent in the middle", "a/../../b", `".."`),
		Entry("current directory", "a/./b", `"."`),
		Entry("empty segment", "a//b", "empty"),
		Entry("trailing slash", "a/b/", "empty"),
		Entry("three segments", "a/b/c", "at most 2"),
		Entry("space", "'a b'", "letters, digits"),
		Entry("backslash", `a\b`, "letters, digits"),
		Entry("NUL byte", "a\x00b", "letters, digits"),
	)
})

var _ = Describe("ensureBareRepo", func() {
	It("initializes a bare git repo", func() {
		tmpDir, err := os.MkdirTemp("", "gavel-bare-*")
		Expect(err).NotTo(HaveOccurred())
		defer safefs.SafeRemove(tmpDir, safefs.RemoveContext{AllowedRoot: os.TempDir()})

		repoPath := filepath.Join(tmpDir, "test.git")
		err = ensureBareRepo(repoPath)
		Expect(err).NotTo(HaveOccurred())

		// HEAD file should exist in a bare repo
		_, err = os.Stat(filepath.Join(repoPath, "HEAD"))
		Expect(err).NotTo(HaveOccurred())
	})

	It("is idempotent", func() {
		tmpDir, err := os.MkdirTemp("", "gavel-bare-*")
		Expect(err).NotTo(HaveOccurred())
		defer safefs.SafeRemove(tmpDir, safefs.RemoveContext{AllowedRoot: os.TempDir()})

		repoPath := filepath.Join(tmpDir, "test.git")
		Expect(ensureBareRepo(repoPath)).To(Succeed())
		Expect(ensureBareRepo(repoPath)).To(Succeed())
	})
})

var _ = Describe("LoadOrGenerateHostKey", func() {
	It("generates and persists a host key", func() {
		tmpDir, err := os.MkdirTemp("", "gavel-key-*")
		Expect(err).NotTo(HaveOccurred())
		defer safefs.SafeRemove(tmpDir, safefs.RemoveContext{AllowedRoot: os.TempDir()})

		keyPath := filepath.Join(tmpDir, "host_key")
		signer, err := LoadOrGenerateHostKey(keyPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(signer).NotTo(BeNil())

		// Key file should exist
		_, err = os.Stat(keyPath)
		Expect(err).NotTo(HaveOccurred())

		// Loading again should return the same key type
		signer2, err := LoadOrGenerateHostKey(keyPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(signer2.PublicKey().Type()).To(Equal(signer.PublicKey().Type()))
	})
})
