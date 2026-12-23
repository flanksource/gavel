//go:build !gavel_embed_assets

package webassets

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestWebAssets(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Web assets")
}

var _ = Describe("Checkout web assets", func() {
	BeforeEach(func() {
		t := GinkgoT()
		for _, key := range []string{"GAVEL_WEB_ASSET_DIR", "GAVEL_WEB_ASSET_TAG", "GAVEL_WEB_ASSET_PIN", "PATH"} {
			t.Setenv(key, "")
		}
		root := t.TempDir()
		Expect(os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/flanksource/gavel\n"), 0o600)).To(Succeed())
		dist := filepath.Join(root, ".bin/web-assets/dist")
		for _, name := range []string{"pr/prui.js", "pr/prui.css", "testrunner/testui.js", "editor/index.html", "editor/page-runtime/sw.js"} {
			path := filepath.Join(dist, name)
			Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
			Expect(os.WriteFile(path, []byte("local"), 0o600)).To(Succeed())
		}
		t.Chdir(filepath.Join(root, ".bin"))
	})

	It("loads the local bundle from a subdirectory without git or pnpm", func() {
		bundle, err := load()
		Expect(err).NotTo(HaveOccurred())
		Expect(fs.ReadFile(bundle.Files, "pr/prui.js")).To(Equal([]byte("local")))
	})

	It("reports an incomplete local bundle", func() {
		Expect(os.Remove("web-assets/dist/pr/prui.js")).To(Succeed())
		_, err := load()
		Expect(err).To(MatchError(ContainSubstring("verify Gavel web asset pr/prui.js")))
	})

	DescribeTable("pins a local bundle directory from outside any checkout",
		func(pin string) {
			bundleDir, err := filepath.Abs("web-assets")
			Expect(err).NotTo(HaveOccurred())
			GinkgoT().Chdir(GinkgoT().TempDir())
			GinkgoT().Setenv("GAVEL_WEB_ASSET_PIN", filepath.Join(bundleDir, pin))

			bundle, err := load()
			Expect(err).NotTo(HaveOccurred())
			Expect(fs.ReadFile(bundle.Files, "pr/prui.js")).To(Equal([]byte("local")))
		},
		Entry("the bundle directory holding dist", ""),
		Entry("the dist directory itself", "dist"),
	)

	It("honors an explicit directory even when it is missing", func() {
		GinkgoT().Setenv("GAVEL_WEB_ASSET_DIR", "missing")
		_, err := load()
		Expect(err).To(MatchError(fs.ErrNotExist))
	})
})
