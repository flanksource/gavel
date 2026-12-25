package prepare

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/flanksource/deps/pkg/projectenv"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPrepare(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Prepare Suite")
}

func writeTree(root string, files map[string]string) {
	for name, content := range files {
		path := filepath.Join(root, name)
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
	}
}

const (
	goMod     = "module example.com/acme\n\ngo 1.22\n"
	generator = "package acme\n\n//go:generate go run ./gen\n"
)

var _ = Describe("Framework preparation plans", func() {
	var root string
	BeforeEach(func() { root = GinkgoT().TempDir() })

	It("prepares Node prerequisites in the selected Go module before running its generator", func() {
		writeTree(root, map[string]string{
			"go.mod": goMod, "web/asset.go": generator, "web/package.json": "{}",
			"nested/go.mod": goMod, "nested/ui/asset.go": generator, "nested/ui/package.json": "{}",
			"docs/package.json": "{}",
		})
		steps, err := (Target{Category: "test", Name: "go test", WorkDir: root, Root: root}).plan()
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(HaveLen(3))
		Expect([]string{steps[0].Name, steps[1].Name, steps[2].Name}).To(Equal([]string{"toolchains .", "toolchains web", "go generate ."}))
	})

	DescribeTable("provisions only the selected family, except for commands the project configures",
		func(name string, prepared []verify.PrepareStep, want string) {
			writeTree(root, map[string]string{"go.mod": goMod, "package.json": "{}", "pnpm-lock.yaml": "lockfileVersion: '9.0'\n"})
			cfg := verify.GavelConfig{Lint: verify.LintConfig{Linters: map[string]verify.LintLinterConfig{name: {Prepare: prepared}}}}
			steps, err := (Target{Category: "lint", Name: name, WorkDir: root, Root: root, Config: cfg}).plan()
			Expect(err).NotTo(HaveOccurred())
			Expect(steps).NotTo(BeEmpty())
			Expect(steps[0].family).To(Equal(want))
		},
		Entry("Go", "golangci-lint", nil, ToolchainGo),
		Entry("Node", "eslint", nil, ToolchainNode),
		Entry("a configured command", "golangci-lint", []verify.PrepareStep{{Name: "assets", Run: "task assets"}}, ""),
	)

	It("adds Node to a Go module whose generators run it from the module root", func() {
		writeTree(root, map[string]string{"go.mod": goMod, "package.json": "{}", "pkg/gen.go": "package pkg\n\n//go:generate pnpm --dir .. run schema\n"})
		steps, err := (Target{Category: "test", Name: "ginkgo", WorkDir: root, Root: root}).plan()
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(HaveLen(3))
		Expect([]string{steps[0].family, steps[1].family, steps[2].Command}).To(Equal([]string{ToolchainGo, ToolchainNode, "go generate ./..."}))
	})

	It("does not install a module's tools when nothing generates code with them", func() {
		writeTree(root, map[string]string{"go.mod": goMod + "\ntool github.com/air-verse/air\n"})
		steps, err := (Target{Category: "lint", Name: "golangci-lint", WorkDir: root, Root: root}).plan()
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(HaveLen(1))
	})

	It("does not require toolchains for linters without preparation", func() {
		Expect((Target{Category: "lint", Name: "betterleaks", WorkDir: root, Root: root}).plan()).To(BeEmpty())
	})

	It("replaces a framework's default generator with its configured step", func() {
		writeTree(root, map[string]string{"go.mod": goMod, "acme.go": generator})
		cfg := verify.GavelConfig{Test: verify.TestConfig{Frameworks: map[string]verify.TestFrameworkConfig{
			"go": {Prepare: []verify.PrepareStep{{Name: "ui", Run: "task ui:build"}}},
		}}}
		steps, err := (Target{Category: "test", Name: "go test", WorkDir: root, Root: root, Config: cfg}).plan()
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(HaveLen(2))
		Expect(steps[1].Command).To(Equal("task ui:build"))
	})

	It("runs go generate in the module that declares it", func() {
		writeTree(root, map[string]string{
			"go.mod":  goMod,
			"acme.go": "package acme\n\n//go:generate sh -c \"echo generated > generated.txt\"\n",
		})
		steps, err := (Target{Category: "test", Name: "go test", WorkDir: root, Root: root}).plan()
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(HaveLen(2))
		Expect(steps[1].Run(context.Background(), io.Discard)).To(Succeed())
		Expect(os.ReadFile(filepath.Join(root, "generated.txt"))).To(Equal([]byte("generated\n")))
	})
})

var _ = Describe("ApplyEnvironment", func() {
	It("sets, unsets and prepends PATH for doctor's checks", func() {
		GinkgoT().Setenv("PATH", "/usr/bin")
		GinkgoT().Setenv("GOROOT", "/stale/go")
		GinkgoT().Setenv("GOWORK", "")
		Expect(ApplyEnvironment(projectenv.Environment{
			Set: map[string]string{"GOWORK": "off"}, Unset: []string{"GOROOT"}, PathPrepend: []string{"/opt/go/bin"},
		})).To(Succeed())
		_, gorootSet := os.LookupEnv("GOROOT")
		Expect(map[string]any{"PATH": os.Getenv("PATH"), "GOWORK": os.Getenv("GOWORK"), "GOROOT set": gorootSet}).To(Equal(map[string]any{
			"PATH": "/opt/go/bin" + string(os.PathListSeparator) + "/usr/bin", "GOWORK": "off", "GOROOT set": false,
		}))
	})
})
