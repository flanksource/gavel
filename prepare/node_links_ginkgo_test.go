package prepare

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/flanksource/deps/pkg/projectenv"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/linkeddeps"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("LinkNodePackages", func() {
	var parent, root, linked string
	var session *Session
	link := linkeddeps.NodeLink{Dir: "web", Package: "@acme/ui", Target: "../ui/packages/ui"}

	BeforeEach(func() {
		var err error
		parent, err = filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		root, linked = filepath.Join(parent, "app"), filepath.Join(parent, "ui", "packages", "ui")
		writeTree(parent, map[string]string{
			"app/web/package.json":                       `{"name":"web"}`,
			"app/web/node_modules/@acme/ui/package.json": `{"name":"@acme/ui","version":"1.0.0"}`,
			"ui/packages/ui/package.json":                `{"name":"@acme/ui"}`,
		})
		Expect(exec.Command("git", "-C", filepath.Join(parent, "ui"), "init", "-q").Run()).To(Succeed())
		session = NewSession(nil)
		// The linked package's toolchain counts as provisioned: no deps use runs.
		session.tools[linked] = projectenv.Result{ProjectDir: linked}
	})

	It("replaces the installed published package with a relative link to the checkout beside the root", func(ctx SpecContext) {
		Expect(LinkNodePackages(ctx, session, root, []linkeddeps.NodeLink{link})).To(Succeed())
		Expect(os.Readlink(filepath.Join(root, "web/node_modules/@acme/ui"))).To(Equal("../../../../ui/packages/ui"))
		Expect(LinkNodePackages(ctx, session, root, []linkeddeps.NodeLink{link})).To(Succeed(), "an existing link is kept")
	})

	It("replaces a store symlink and creates a scoped entry install left out", func(ctx SpecContext) {
		modules := filepath.Join(root, "web/node_modules")
		Expect(safefs.SafeRemove(filepath.Join(modules, "@acme"), safefs.RemoveContext{AllowedRoot: modules})).To(Succeed())
		Expect(LinkNodePackages(ctx, session, root, []linkeddeps.NodeLink{link})).To(Succeed())
		Expect(os.Readlink(filepath.Join(modules, "@acme/ui"))).To(Equal("../../../../ui/packages/ui"))

		Expect(os.Remove(filepath.Join(modules, "@acme/ui"))).To(Succeed())
		Expect(os.Symlink(parent, filepath.Join(modules, "@acme/ui"))).To(Succeed())
		Expect(LinkNodePackages(ctx, session, root, []linkeddeps.NodeLink{link})).To(Succeed())
		Expect(os.Readlink(filepath.Join(modules, "@acme/ui"))).To(Equal("../../../../ui/packages/ui"))
		Expect(parent).To(BeADirectory(), "the old link's target is left alone")
	})

	It("leaves a package directory with no node_modules for the call after its install", func(ctx SpecContext) {
		Expect(safefs.SafeRemove(filepath.Join(root, "web/node_modules"), safefs.RemoveContext{AllowedRoot: root})).To(Succeed())
		Expect(LinkNodePackages(ctx, session, root, []linkeddeps.NodeLink{link})).To(Succeed())
		Expect(filepath.Join(root, "web/node_modules")).NotTo(BeADirectory())
	})

	It("fails when the linked package did not reach the runner", func(ctx SpecContext) {
		Expect(safefs.SafeRemove(filepath.Join(parent, "ui"), safefs.RemoveContext{AllowedRoot: parent})).To(Succeed())
		Expect(LinkNodePackages(ctx, session, root, []linkeddeps.NodeLink{link})).To(MatchError(ContainSubstring("node link web=@acme/ui=../ui/packages/ui: linked package")))
	})
})
