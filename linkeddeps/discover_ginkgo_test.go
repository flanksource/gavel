package linkeddeps_test

import (
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/linkeddeps"
)

// workspace is a parent directory of sibling git checkouts, the layout
// go.work and pnpm links wire together.
type workspace struct{ parent string }

func newWorkspace() workspace {
	parent, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	return workspace{parent: parent}
}

func (w workspace) repo(name string) string {
	dir := filepath.Join(w.parent, name)
	Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
	out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(out))
	return dir
}

func (w workspace) write(rel, content string) {
	path := filepath.Join(w.parent, rel)
	Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
}

func (w workspace) symlink(target, link string) {
	path := filepath.Join(w.parent, link)
	Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	Expect(os.Symlink(target, path)).To(Succeed())
}

func stringMap(m map[string][]byte) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = string(v)
	}
	return out
}

var _ = Describe("Discover", func() {
	var w workspace
	var app string

	BeforeEach(func() {
		w = newWorkspace()
		app = w.repo("app")
		w.write("app/.gitignore", "go.work*\nnode_modules/\n")
	})

	It("finds an ignored go.work's sibling modules, a nested module once per checkout, and includes go.work", func() {
		w.repo("lib")
		w.write("lib/go.mod", "module example.com/lib\n\ngo 1.22\n")
		w.write("lib/sub/go.mod", "module example.com/lib/sub\n\ngo 1.22\n")
		w.write("app/go.mod", "module example.com/app\n\ngo 1.22\n")
		w.write("app/go.work", "go 1.22\n\nuse (\n\t.\n\t../lib\n\t../lib/sub\n)\n")

		links, err := linkeddeps.Discover(app, linkeddeps.DiscoverOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(links).To(Equal(linkeddeps.Links{
			Repos:   []linkeddeps.LinkedRepo{{Root: filepath.Join(w.parent, "lib"), Rel: "../lib"}},
			Include: []string{"go.work"},
		}))
	})

	It("records a pnpm link symlink into a sibling checkout and skips store links", func() {
		ui := w.repo("ui")
		w.write("ui/packages/ui/package.json", `{"name":"@acme/ui"}`)
		w.write("store/links/@acme/x/1/node_modules/@acme/x/package.json", `{"name":"@acme/x"}`)
		w.write("app/web/package.json", `{"name":"web","dependencies":{"@acme/ui":"^1.0.0","@acme/x":"^1.0.0"}}`)
		w.symlink(filepath.Join(ui, "packages/ui"), "app/web/node_modules/@acme/ui")
		w.symlink(filepath.Join(w.parent, "store/links/@acme/x/1/node_modules/@acme/x"), "app/web/node_modules/@acme/x")

		links, err := linkeddeps.Discover(app, linkeddeps.DiscoverOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(links).To(Equal(linkeddeps.Links{
			Repos: []linkeddeps.LinkedRepo{{Root: ui, Rel: "../ui"}},
			Node:  []linkeddeps.NodeLink{{Dir: "web", Package: "@acme/ui", Target: "../ui/packages/ui"}},
		}))
	})

	It("follows a linked repo's own link: refs to further siblings", func() {
		w.repo("ui")
		w.repo("icons")
		w.write("icons/package.json", `{"name":"icons"}`)
		w.write("ui/package.json", `{"name":"ui","dependencies":{"icons":"link:../icons"}}`)
		w.write("app/package.json", `{"name":"app","dependencies":{"ui":"link:../ui"}}`)

		links, err := linkeddeps.Discover(app, linkeddeps.DiscoverOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(links.Repos).To(Equal([]linkeddeps.LinkedRepo{
			{Root: filepath.Join(w.parent, "icons"), Rel: "../icons"},
			{Root: filepath.Join(w.parent, "ui"), Rel: "../ui"},
		}))
	})

	It("resolves a relative root before placing linked checkouts beside it", func() {
		w.repo("lib")
		w.write("app/go.work", "go 1.22\n\nuse ../lib\n")
		cwd, err := os.Getwd()
		Expect(err).NotTo(HaveOccurred())
		relative, err := filepath.Rel(cwd, app)
		Expect(err).NotTo(HaveOccurred())

		links, err := linkeddeps.Discover(relative, linkeddeps.DiscoverOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(links.Repos).To(Equal([]linkeddeps.LinkedRepo{{Root: filepath.Join(w.parent, "lib"), Rel: "../lib"}}))
	})

	Describe("absolute paths", func() {
		It("rewrites go.work, go.mod and package.json paths relative to each manifest, inside the root or beside it", func() {
			lib := w.repo("lib")
			w.write("lib/go.mod", "module example.com/lib\n\ngo 1.22\n\nreplace example.com/x => "+filepath.Join(w.parent, "lib", "x")+"\n")
			w.write("app/go.work", "go 1.22\n\nuse (\n\t.\n\t"+lib+"\n)\n")
			w.write("app/svc/go.mod", "module example.com/app/svc\n\ngo 1.22\n\nreplace example.com/fork => \""+filepath.Join(app, "internal", "fork")+"\"\n")
			w.write("app/web/package.json", `{"name":"web","dependencies":{"lib":"file:`+lib+`","near":"link:`+filepath.Join(app, "pkg")+`"}}`)

			links, err := linkeddeps.Discover(app, linkeddeps.DiscoverOptions{})
			Expect(err).NotTo(HaveOccurred())
			Expect(links.Repos).To(HaveLen(1))
			Expect(stringMap(links.Rewrite)).To(Equal(map[string]string{
				"go.work":          "go 1.22\n\nuse (\n\t.\n\t../lib\n)\n",
				"svc/go.mod":       "module example.com/app/svc\n\ngo 1.22\n\nreplace example.com/fork => \"../internal/fork\"\n",
				"web/package.json": `{"name":"web","dependencies":{"lib":"file:../../lib","near":"link:../pkg"}}`,
			}))
			Expect(stringMap(links.Repos[0].Rewrite)).To(Equal(map[string]string{
				"go.mod": "module example.com/lib\n\ngo 1.22\n\nreplace example.com/x => ./x\n",
			}))
		})

		It("rewrites pnpm-lock refs against the importer or the lockfile, as pnpm resolves them", func() {
			ui := w.repo("ui")
			w.write("ui/z/package.json", `{"name":"z"}`)
			w.write("app/web/pnpm-lock.yaml", "lockfileVersion: '9.0'\n\nimporters:\n  apps/site:\n    dependencies:\n      ui:\n        specifier: link:"+ui+"\n        version: link:"+ui+"\n      z:\n        specifier: file:"+ui+"/z\n        version: file:"+ui+"/z\n")

			links, err := linkeddeps.Discover(app, linkeddeps.DiscoverOptions{})
			Expect(err).NotTo(HaveOccurred())
			Expect(string(links.Rewrite["web/pnpm-lock.yaml"])).To(Equal("lockfileVersion: '9.0'\nimporters:\n  apps/site:\n    dependencies:\n      ui:\n        specifier: link:../../../../ui\n        version: link:../../../../ui\n      z:\n        specifier: file:../../../../ui/z\n        version: file:../../ui/z\n"))
		})

		It("resolves an absolute path through symlinks before making it relative", func() {
			w.repo("lib")
			w.symlink(w.parent, "alias")
			w.write("app/go.work", "go 1.22\n\nuse "+filepath.Join(w.parent, "alias", "lib")+"\n")

			links, err := linkeddeps.Discover(app, linkeddeps.DiscoverOptions{})
			Expect(err).NotTo(HaveOccurred())
			Expect(string(links.Rewrite["go.work"])).To(Equal("go 1.22\n\nuse ../lib\n"))
		})

		It("rewrites a path as a whole token, never inside a longer path sharing its prefix", func() {
			lib := w.repo("lib")
			w.repo("lib-extra")
			w.write("app/go.work", "go 1.22\n\nuse (\n\t"+lib+"\n\t"+lib+"-extra\n)\n")

			links, err := linkeddeps.Discover(app, linkeddeps.DiscoverOptions{})
			Expect(err).NotTo(HaveOccurred())
			Expect(string(links.Rewrite["go.work"])).To(Equal("go 1.22\n\nuse (\n\t../lib\n\t../lib-extra\n)\n"))
		})
	})

	Describe("with GOWORK=off", func() {
		It("leaves an ignored go.work out but still follows go.mod replaces", func() {
			w.repo("lib")
			fork := w.repo("fork")
			w.write("fork/go.mod", "module example.com/fork\n\ngo 1.22\n")
			w.write("app/go.mod", "module example.com/app\n\ngo 1.22\n\nreplace example.com/fork => ../fork\n")
			w.write("app/go.work", "go 1.22\n\nuse (\n\t.\n\t../lib\n)\n")

			links, err := linkeddeps.Discover(app, linkeddeps.DiscoverOptions{GoWorkOff: true})
			Expect(err).NotTo(HaveOccurred())
			Expect(links).To(Equal(linkeddeps.Links{Repos: []linkeddeps.LinkedRepo{{Root: fork, Rel: "../fork"}}}))
		})

		It("does not follow or rewrite a tracked go.work", func() {
			w.write("app/go.work", "go 1.22\n\nuse "+filepath.Join(w.parent, "gone")+"\n")
			out, err := exec.Command("git", "-C", app, "add", "-f", "go.work").CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(out))

			links, err := linkeddeps.Discover(app, linkeddeps.DiscoverOptions{GoWorkOff: true})
			Expect(err).NotTo(HaveOccurred())
			Expect(links).To(Equal(linkeddeps.Links{}))
		})
	})

	It("ignores manifests under testdata", func() {
		w.write("app/testdata/go.mod", "module fixture\n\ngo 1.22\n\nreplace foo => ../../missing\n")

		links, err := linkeddeps.Discover(app, linkeddeps.DiscoverOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(links.Empty()).To(BeTrue())
	})

	DescribeTable("refuses a link it cannot reproduce beside the root",
		func(setup func(), wantErr string) {
			setup()
			_, err := linkeddeps.Discover(app, linkeddeps.DiscoverOptions{})
			Expect(err).To(MatchError(ContainSubstring(wantErr)))
		},
		Entry("a target outside the root's parent", func() {
			outside, err := filepath.EvalSymlinks(GinkgoT().TempDir())
			Expect(err).NotTo(HaveOccurred())
			Expect(exec.Command("git", "-C", outside, "init", "-q").Run()).To(Succeed())
			w.write("app/package.json", `{"name":"app","dependencies":{"x":"file:`+outside+`"}}`)
		}, "must sit beside"),
		Entry("a target outside any git work tree", func() {
			w.write("plain/package.json", `{"name":"plain"}`)
			w.write("app/package.json", `{"name":"app","dependencies":{"plain":"link:../plain"}}`)
		}, "is not in a git work tree"),
		Entry("a missing target", func() {
			w.write("app/go.work", "go 1.22\n\nuse ../gone\n")
		}, `go.work use "../gone"`),
	)
})

var _ = Describe("ClassifyPkgDep", func() {
	DescribeTable("classifies package.json dependency specs",
		func(raw string, kind linkeddeps.Kind, path string, local bool) {
			gotKind, gotPath, ok := linkeddeps.ClassifyPkgDep(raw)
			Expect([]any{gotKind, gotPath, ok}).To(Equal([]any{kind, path, local}))
		},
		Entry("semver", "^1.2.3", linkeddeps.Kind(""), "", false),
		Entry("pnpm workspace", "workspace:*", linkeddeps.Kind(""), "", false),
		Entry("git URL", "git+ssh://git@example.com/x.git", linkeddeps.Kind(""), "", false),
		Entry("file:", "file:../foo", linkeddeps.KindPkgJSONFile, "../foo", true),
		Entry("link:", "link:./packages/x", linkeddeps.KindPkgJSONLink, "./packages/x", true),
		Entry("portal:", "portal:../../pkg", linkeddeps.KindPkgJSONPortal, "../../pkg", true),
		Entry("relative ./", "./local/pkg", linkeddeps.KindPkgJSONRelPath, "./local/pkg", true),
		Entry("relative ../", "../outside", linkeddeps.KindPkgJSONRelPath, "../outside", true),
		Entry("absolute", "/abs/path", linkeddeps.KindPkgJSONRelPath, "/abs/path", true),
	)
})

var _ = Describe("IsLocalReplaceTarget", func() {
	DescribeTable("tells filesystem replace targets from module versions",
		func(target string, local bool) {
			Expect(linkeddeps.IsLocalReplaceTarget(target)).To(Equal(local))
		},
		Entry("./fork", "./fork", true),
		Entry("../fork", "../fork", true),
		Entry("absolute", "/abs/path", true),
		Entry("module path", "example.com/fork", false),
		Entry("empty", "", false),
		Entry("module version", "example.com/fork v1.2.3", false),
	)
})
