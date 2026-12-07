package lint

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"

	deps "github.com/flanksource/deps"
	"github.com/flanksource/deps/pkg/installer"
	"github.com/flanksource/gavel/linters/golangci"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Linter executable cache", func() {
	It("installs golangci-lint once for concurrent fresh checkouts", func(ctx SpecContext) {
		GinkgoT().Setenv("XDG_CACHE_HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("PATH", GinkgoT().TempDir())
		original := installGolangciLint
		DeferCleanup(func() { installGolangciLint = original })
		var installs atomic.Int32
		installGolangciLint = func(_ context.Context, name, _ string, options ...deps.InstallOption) (*deps.InstallResult, error) {
			installs.Add(1)
			return writeTestGolangciBinary(name, options)
		}

		type resolution struct {
			path, reason string
			err          error
		}
		results := make(chan resolution, 2)
		for range 2 {
			repo := GinkgoT().TempDir()
			go func() {
				path, reason, err := resolveLinterExecutable(ctx, golangci.NewGolangciLint(repo), repo, repo, true, false)
				results <- resolution{path, reason, err}
			}()
		}
		first, second := <-results, <-results
		Expect(first.err).NotTo(HaveOccurred())
		Expect(first.path).To(BeAnExistingFile())
		Expect(second).To(Equal(first))
		Expect(installs.Load()).To(BeEquivalentTo(1))
	})
})

func writeTestGolangciBinary(name string, options []deps.InstallOption) (*deps.InstallResult, error) {
	var configured installer.InstallOptions
	for _, apply := range options {
		apply(&configured)
	}
	path := filepath.Join(configured.BinDir, executableFileName(name))
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		return nil, err
	}
	return &deps.InstallResult{BinDir: configured.BinDir}, nil
}
