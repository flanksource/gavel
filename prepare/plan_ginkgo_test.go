package prepare

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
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

// shown is a step as logs and the UI show it.
type shown struct{ Name, Command string }

func planOf(opts Options) []shown {
	steps, err := Plan(opts)
	Expect(err).NotTo(HaveOccurred())
	out := []shown{}
	for _, step := range steps {
		out = append(out, shown{step.Name, step.Command})
	}
	return out
}

func writeTree(root string, files map[string]string) {
	for name, content := range files {
		path := filepath.Join(root, name)
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
	}
}

const (
	goMod       = "module example.com/acme\n\ngo 1.22\n"
	generator   = "package acme\n\n//go:generate go run ./gen\n"
	plainGoFile = "package acme\n\n// go:generate is only mentioned here\n"
)

var _ = Describe("Plan", func() {
	var root string
	toolchains := func() shown { return shown{"toolchains", "deps use " + root} }
	BeforeEach(func() { root = GinkgoT().TempDir() })

	It("generates once per module that declares //go:generate, shared by go test and golangci-lint", func() {
		writeTree(root, map[string]string{
			"go.mod": goMod, "acme.go": generator,
			"tools/go.mod": goMod, "tools/plain.go": plainGoFile,
			"vendor/x/x.go": generator, "testdata/x.go": generator,
		})
		Expect(planOf(Options{WorkDir: root, Frameworks: []string{"go"}, Linters: []string{"golangci-lint"}})).To(Equal([]shown{
			toolchains(),
			{"go generate .", "go generate ./..."},
		}))
	})

	It("installs node lockfiles before building, and fetches playwright browsers", func() {
		writeTree(root, map[string]string{
			"go.mod": goMod, "acme.go": generator,
			"ui/package.json": `{"devDependencies":{"@playwright/test":"1.0.0"}}`, "ui/pnpm-lock.yaml": "",
			"ui/playwright.config.ts": "",
		})
		Expect(planOf(Options{WorkDir: root, Frameworks: []string{"go test", "playwright"}, Linters: []string{"eslint"}})).To(Equal([]shown{
			toolchains(),
			{"node install ui", "pnpm install --frozen-lockfile"},
			{"go generate .", "go generate ./..."},
			{"playwright browsers ui", "pnpm exec playwright install"},
		}))
	})

	It("replaces a framework's defaults with its configured steps, and an empty list runs none", func() {
		writeTree(root, map[string]string{"go.mod": goMod, "acme.go": generator, "package.json": "{}", "package-lock.json": "{}"})
		cfg := verify.GavelConfig{
			Test: verify.TestConfig{Frameworks: map[string]verify.TestFrameworkConfig{
				"go":     {Prepare: []verify.HookStep{{Name: "ui", Run: "task ui:build"}, {Run: "make embed"}}},
				"vitest": {Prepare: []verify.HookStep{}},
			}},
		}
		Expect(planOf(Options{WorkDir: root, Frameworks: []string{"go", "vitest"}, Config: cfg})).To(Equal([]shown{
			toolchains(),
			{"ui", "task ui:build"},
			{"go test prepare", "make embed"},
		}))
	})

	It("needs nothing for linters outside the toolchain families", func() {
		writeTree(root, map[string]string{"go.mod": goMod, "acme.go": generator})
		Expect(planOf(Options{WorkDir: root, Linters: []string{"markdownlint", "betterleaks"}})).To(Equal([]shown{}))
	})

	It("rejects an unknown framework", func() {
		_, err := Plan(Options{WorkDir: root, Frameworks: []string{"no-such-framework"}})
		Expect(err).To(MatchError(ContainSubstring("prepare:")))
	})

	It("runs go generate in the module that declares it", func() {
		writeTree(root, map[string]string{
			"go.mod":  goMod,
			"acme.go": "package acme\n\n//go:generate sh -c \"echo generated > generated.txt\"\n",
		})
		steps, err := Plan(Options{WorkDir: root, Frameworks: []string{"go"}})
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(HaveLen(2))
		Expect(steps[1].Run(context.Background(), io.Discard)).To(Succeed())
		Expect(os.ReadFile(filepath.Join(root, "generated.txt"))).To(Equal([]byte("generated\n")))
	})
})

var _ = Describe("ApplyEnvironment", func() {
	It("sets, unsets and prepends PATH for every later child process", func() {
		GinkgoT().Setenv("PATH", "/usr/bin")
		GinkgoT().Setenv("GOROOT", "/stale/go")
		GinkgoT().Setenv("GOWORK", "")
		Expect(ApplyEnvironment(projectenv.Environment{
			Set:         map[string]string{"GOWORK": "off", "GOTOOLCHAIN": "auto"},
			Unset:       []string{"GOROOT"},
			PathPrepend: []string{"/opt/go/bin", "/usr/bin"},
		})).To(Succeed())
		_, gorootSet := os.LookupEnv("GOROOT")
		Expect(map[string]any{
			"PATH": os.Getenv("PATH"), "GOWORK": os.Getenv("GOWORK"), "GOTOOLCHAIN": os.Getenv("GOTOOLCHAIN"), "GOROOT set": gorootSet,
		}).To(Equal(map[string]any{
			"PATH": strings.Join([]string{"/opt/go/bin", "/usr/bin"}, string(os.PathListSeparator)), "GOWORK": "off", "GOTOOLCHAIN": "auto", "GOROOT set": false,
		}))
	})
})
