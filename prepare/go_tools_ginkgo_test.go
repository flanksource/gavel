package prepare

import (
	"io"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Go tool preparation", func() {
	It("installs a module's tools before generation and exposes them only to that module", func(ctx SpecContext) {
		root := GinkgoT().TempDir()
		GinkgoT().Setenv("GOBIN", filepath.Join(root, "user-bin"))
		writeTree(root, map[string]string{
			"go.mod": "module example.com/app\n\ngo 1.24\n\ntool example.com/app/cmd/makeasset\n",
			"cmd/makeasset/main.go": `package main
import "os"
func main() {
	if err := os.WriteFile("asset.txt", []byte("generated"), 0644); err != nil { panic(err) }
}
`,
			"asset.go":     "package app\n//go:generate makeasset\n",
			"other/go.mod": goMod,
		})
		var steps []string
		s := NewSession(func(step Step, run func(io.Writer) error) error {
			steps = append(steps, step.Name)
			return run(GinkgoWriter)
		})
		target := Target{Category: "test", Name: "go test", WorkDir: root, Root: root}
		env, err := s.Ensure(ctx, target)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.ReadFile(filepath.Join(root, "asset.txt"))).To(Equal([]byte("generated")))
		Expect(env.Executable("makeasset")).To(BeAnExistingFile())
		Expect(filepath.Join(root, "user-bin", "makeasset")).NotTo(BeAnExistingFile())
		target.Name = "ginkgo"
		again, err := s.Ensure(ctx, target)
		Expect(err).NotTo(HaveOccurred())
		Expect(again.Executable("makeasset")).To(Equal(env.Executable("makeasset")))
		Expect(steps).To(Equal([]string{"toolchains .", "go install makeasset .", "go generate ."}))
		target.WorkDir = filepath.Join(root, "other")
		other, err := s.Ensure(ctx, target)
		Expect(err).NotTo(HaveOccurred())
		Expect(other.Executable("makeasset")).To(Equal("makeasset"))
	})

	It("resolves direct parser generator commands without installing unrelated or nested tools", func() {
		root := GinkgoT().TempDir()
		writeTree(root, map[string]string{
			"go.mod":        goMod + "\nrequire golang.org/x/tools v0.52.0\n",
			"pkg/parse.go":  "package parse\n//go:generate goyacc syntax.y\n//go:generate golex syntax.l\n//go:generate goyacc more.y\n",
			"nested/go.mod": goMod, "nested/gen.go": generator,
		})
		steps, err := (Target{Category: "test", Name: "go test", WorkDir: root, Root: root}).plan()
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(HaveLen(4))
		Expect(steps[1].Command).To(Equal("go install golang.org/x/tools/cmd/goyacc@v0.52.0"))
		Expect(steps[2].Command).To(Equal("go install modernc.org/golex@v1.1.0"))
		Expect(steps[3].Command).To(Equal("go generate ./..."))
	})

	It("honors a framework's explicit opt-out of pre-build steps", func() {
		root := GinkgoT().TempDir()
		writeTree(root, map[string]string{"go.mod": "module example.com/app\n\ngo 1.24\n\ntool example.com/app/cmd/makeasset\n"})
		cfg := verify.GavelConfig{Test: verify.TestConfig{Frameworks: map[string]verify.TestFrameworkConfig{
			"go": {Prepare: []verify.PrepareStep{}},
		}}}
		steps, err := (Target{Category: "test", Name: "go test", WorkDir: root, Root: root, Config: cfg}).plan()
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(HaveExactElements(HaveField("Name", "toolchains .")))
	})

	It("prepares Corepack after the Node workspace when the generator explicitly invokes it", func(ctx SpecContext) {
		root := GinkgoT().TempDir()
		writeTree(root, map[string]string{
			"go.mod": goMod, "web/package.json": "{}",
			"web/asset.go": "package web\n//go:generate corepack pnpm run build\n",
		})
		steps, err := (Target{Category: "test", Name: "go test", WorkDir: root, Root: root}).plan()
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(HaveExactElements(
			HaveField("Name", "toolchains ."), HaveField("Name", "toolchains web"),
			HaveField("Name", "corepack web"), HaveField("Name", "go generate ."),
		))

		system := filepath.Join(root, "system")
		for _, dir := range []string{system, steps[2].binDir} {
			writeTree(dir, map[string]string{"corepack": "#!/bin/sh\n"})
			Expect(os.Chmod(filepath.Join(dir, "corepack"), 0o755)).To(Succeed())
		}
		GinkgoT().Setenv("PATH", system)
		b := batch{Session: NewSession(nil)}
		env, err := b.execute(ctx, Target{Root: root}, steps[2:3])
		Expect(err).NotTo(HaveOccurred())
		Expect(env.Executable("corepack")).To(Equal(filepath.Join(system, "corepack")))
	})
})
