package safefs

import (
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ContainedPath", func() {
	const root = "/workspace/root"

	It("joins local names strictly inside root", func() {
		for name, expected := range map[string]string{
			"file.txt":      "/workspace/root/file.txt",
			"dir/":          "/workspace/root/dir",
			"a/../b/c.json": "/workspace/root/b/c.json",
		} {
			Expect(ContainedPath(root, filepath.FromSlash(name))).To(Equal(filepath.FromSlash(expected)), name)
		}
		Expect(ContainedPath("/", "etc")).To(Equal(filepath.FromSlash("/etc")))
	})

	It("rejects absolute, escaping and root-itself names", func() {
		for _, name := range []string{"../evil", "a/../../evil", "/etc/passwd", ".", "a/..", ""} {
			_, err := ContainedPath(root, filepath.FromSlash(name))
			Expect(err).To(HaveOccurred(), name)
		}
		_, err := ContainedPath("", "file.txt")
		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("AbsolutePath", func() {
	It("cleans absolute paths and refuses any remaining dot-dot", func() {
		Expect(AbsolutePath("/workspace/a/../b/")).To(Equal(filepath.FromSlash("/workspace/b")))
		for _, path := range []string{"", "/workspace/a..b"} {
			_, err := AbsolutePath(path)
			Expect(err).To(HaveOccurred(), path)
		}
	})
})
