package golangci

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/linters"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestGolangciScope(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Golangci scope")
}

var _ = Describe("a file-scoped golangci-lint run", func() {
	It("keeps the requested file's issues within native caps and only fixes that file", func(ctx SpecContext) {
		binary, err := exec.LookPath("golangci-lint")
		if err != nil {
			Skip("golangci-lint is not installed")
		}
		root := GinkgoT().TempDir()
		git := exec.CommandContext(ctx, "git", "init", "--quiet")
		git.Dir = root
		Expect(git.CombinedOutput()).To(BeEmpty())
		write := func(name, source string) {
			Expect(os.WriteFile(filepath.Join(root, name), []byte(source), 0o600)).To(Succeed())
		}
		write("go.mod", "module example.test/scope\n\ngo 1.24\n")
		const config = `version: "2"
linters:
  default: none
  enable: [errcheck]
formatters:
  enable: [gofmt]
issues:
  max-same-issues: 1
  max-issues-per-linter: 1
`
		write(".golangci.yml", config)
		const sibling = "package scope\nfunc check() error { return nil }\nfunc sibling(){ check() }\n"
		const selected = "package scope\nfunc selected(){\ncheck()\ncheck()\n}\n"
		write("a.go", sibling)
		write("z.go", selected)

		g := GolangciLint{RunOptions: linters.RunOptions{
			WorkDir: root, Executable: binary, Files: []string{"z.go"},
			ForceJSON: true, ExtraArgs: []string{"--fix", "--allow-parallel-runners"},
		}}
		violations, err := g.Run(commonsContext.NewContext(ctx), nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(violations).To(HaveLen(1))
		Expect(violations[0].File).To(Equal(filepath.Join(root, "z.go")))
		Expect(os.ReadFile(filepath.Join(root, "a.go"))).To(Equal([]byte(sibling)))
		Expect(os.ReadFile(filepath.Join(root, "z.go"))).To(Equal([]byte("package scope\n\nfunc selected() {\n\tcheck()\n\tcheck()\n}\n")))
		Expect(os.ReadFile(filepath.Join(root, ".golangci.yml"))).To(Equal([]byte(config)))
		Expect(filepath.Glob(filepath.Join(root, ".gavel-golangci-*.yaml"))).To(BeEmpty())
	})
})
