package main

import (
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("--prepare scope", func() {
	var dir string

	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		files := map[string]string{
			"go.mod":               "module example.com/app\n\ngo 1.22\n",
			"app_test.go":          "package app\n\nimport \"testing\"\n\nfunc TestApp(t *testing.T) {}\n",
			".golangci.yml":        "version: \"2\"\n",
			"web/package.json":     `{"name":"web","devDependencies":{"vitest":"^3.0.0","eslint":"^9.0.0"}}`,
			"web/pnpm-lock.yaml":   "lockfileVersion: '9.0'\n",
			"web/vitest.config.ts": "export default {}\n",
			"web/eslint.config.js": "export default []\n",
			"web/sum.test.ts":      "test('sum', () => {})\n",
		}
		for name, content := range files {
			path := filepath.Join(dir, name)
			Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
			Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
		}
	})

	stepNames := func(opts prepare.Options) []string {
		steps, err := prepare.Plan(opts)
		Expect(err).NotTo(HaveOccurred())
		var names []string
		for _, step := range steps {
			names = append(names, step.Name)
		}
		return names
	}

	It("prepares every framework discovered in the work dir, not only the one selected to run", func() {
		opts, err := prepareTestOptions(testrunner.RunOptions{WorkDir: dir, Frameworks: []string{"go"}, StartingPaths: []string{"."}}, verify.GavelConfig{}, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(opts.Frameworks).To(ContainElements(string(parsers.GoTest), string(parsers.Vitest)))
		Expect(stepNames(opts)).To(ContainElement("node install web"))
	})

	It("prepares nothing locally when every selected framework runs remotely", func() {
		offload := &remoteOffload{frameworks: []string{string(parsers.GoTest)}}
		opts, err := prepareTestOptions(testrunner.RunOptions{WorkDir: dir, Frameworks: []string{"go"}}, verify.GavelConfig{}, offload)
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{opts.Frameworks, opts.Linters}).To(Equal([]any{[]string(nil), []string(nil)}))
	})

	It("prepares every linter discovered in the work dir, not only the one selected to lint", func() {
		opts, err := prepareLintOptions(LintOptions{WorkDir: dir, Linters: []string{"golangci-lint"}, Files: []string{"app_test.go"}}, verify.GavelConfig{}, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(opts.Linters).To(ContainElements("golangci-lint", "eslint"))
		Expect(stepNames(opts)).To(ContainElement("node install web"))
	})
})
