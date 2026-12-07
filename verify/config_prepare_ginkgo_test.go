package verify

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Prepare steps configuration", func() {
	var repo string
	BeforeEach(func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("XDG_CACHE_HOME", GinkgoT().TempDir())
		repo = GinkgoT().TempDir()
		Expect(os.Mkdir(filepath.Join(repo, ".git"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(repo, GavelConfigFileName), []byte(`
test:
  frameworks:
    go:
      prepare:
        - name: ui
          run: task ui:build
          inputs: [web/package.json, web/src/**]
          outputs: [web/dist]
          env: [PUBLIC_URL]
    vitest:
      prepare: []
lint:
  linters:
    eslint:
      prepare: []
`), 0o600)).To(Succeed())
	})

	type lookup struct {
		Steps []PrepareStep
		Set   bool
	}
	prepareOf := func(cfg GavelConfig, category, name string) lookup {
		steps, set := cfg.PrepareFor(category, name)
		return lookup{steps, set}
	}
	expectLookups := func(cfg GavelConfig) {
		Expect(map[string]lookup{
			"go test":       prepareOf(cfg, "test", "go test"),
			"vitest":        prepareOf(cfg, "test", "vitest"),
			"jest":          prepareOf(cfg, "test", "jest"),
			"eslint":        prepareOf(cfg, "lint", "eslint"),
			"golangci-lint": prepareOf(cfg, "lint", "golangci-lint"),
		}).To(Equal(map[string]lookup{
			"go test": {Steps: []PrepareStep{{Name: "ui", Run: "task ui:build", Inputs: []string{"web/package.json", "web/src/**"},
				Outputs: []string{"web/dist"}, Env: []string{"PUBLIC_URL"}}}, Set: true},
			"vitest":        {Steps: []PrepareStep{}, Set: true},
			"jest":          {},
			"eslint":        {Steps: []PrepareStep{}, Set: true},
			"golangci-lint": {},
		}))
	}

	It("replaces, disables or leaves the defaults per framework and linter, also from the config cache", func() {
		cfg, err := LoadGavelConfig(repo)
		Expect(err).NotTo(HaveOccurred())
		expectLookups(cfg)

		gavelConfigCache.Lock()
		gavelConfigCache.entries = map[string]gavelConfigCacheEntry{}
		gavelConfigCache.Unlock()
		cached, err := LoadGavelConfig(repo)
		Expect(err).NotTo(HaveOccurred())
		expectLookups(cached)
	})
})
