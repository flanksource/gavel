package runners

import (
	"context"
	"io"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("findLockfile", func() {
	var root string
	BeforeEach(func() {
		root = GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(root, "packages", "ui"), 0o755)).To(Succeed())
	})

	It("finds a workspace's lockfile from a package below it", func() {
		Expect(os.WriteFile(filepath.Join(root, "pnpm-lock.yaml"), nil, 0o644)).To(Succeed())
		manager, dir := findLockfile(filepath.Join(root, "packages", "ui"))
		Expect([]string{manager, dir}).To(Equal([]string{"pnpm", root}))
	})

	It("prefers the nearest lockfile, and pnpm over npm in one directory", func() {
		Expect(os.WriteFile(filepath.Join(root, "yarn.lock"), nil, 0o644)).To(Succeed())
		pkg := filepath.Join(root, "packages", "ui")
		Expect(os.WriteFile(filepath.Join(pkg, "package-lock.json"), nil, 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(pkg, "pnpm-lock.yaml"), nil, 0o644)).To(Succeed())
		manager, dir := findLockfile(pkg)
		Expect([]string{manager, dir}).To(Equal([]string{"pnpm", pkg}))
	})

	It("refuses to install a directory without a lockfile", func() {
		err := InstallNodeDependencies(context.Background(), filepath.Join(root, "packages", "ui"), io.Discard)
		Expect(err).To(MatchError(ContainSubstring("no lockfile in " + filepath.Join(root, "packages", "ui"))))
	})
})

var _ = Describe("NodeLockfileDirs", func() {
	It("lists the lockfile directory governing each package once, skipping node_modules and unlocked packages", func() {
		root := GinkgoT().TempDir()
		files := map[string]string{
			"pnpm-lock.yaml":                        "",
			"package.json":                          `{"workspaces":["packages/*"]}`,
			"packages/a/package.json":               `{}`,
			"packages/b/package.json":               `{}`,
			"ui/package.json":                       `{}`,
			"ui/package-lock.json":                  "{}",
			"ui/node_modules/dep/package.json":      `{}`,
			"ui/node_modules/dep/package-lock.json": "{}",
			"docs/site/package.json":                `{}`,
			"docs/site/node_modules/x/yarn.lock":    "",
		}
		for name, content := range files {
			path := filepath.Join(root, name)
			Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
			Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
		}
		Expect(NodeLockfileDirs(root)).To(Equal([]string{root, filepath.Join(root, "ui")}))
	})
})

var _ = DescribeTable("NodeInstallArgs installs exactly what the lockfile pins",
	func(manager string, want []string) {
		Expect(NodeInstallArgs(manager)).To(Equal(want))
	},
	Entry("pnpm", "pnpm", []string{"pnpm", "install", "--frozen-lockfile"}),
	Entry("yarn classic and berry", "yarn", []string{"yarn", "install", "--frozen-lockfile"}),
	Entry("bun", "bun", []string{"bun", "install", "--frozen-lockfile"}),
	Entry("npm", "npm", []string{"npm", "ci"}),
)
