package runners

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Ginkgo bootstrap detection", func() {
	DescribeTable("finds the function that calls RunSpecs, not one quoted in a fixture", func(suite, want string) {
		dir := GinkgoT().TempDir()
		Expect(os.Mkdir(filepath.Join(dir, "nested"), 0o755)).To(Succeed())
		for name, content := range map[string]string{
			"a_fixture_test.go":     "package app\n\nvar fixture = `func TestQuoted(t *testing.T) { RunSpecs(t, \"quoted\") }`\n",
			"app_suite_test.go":     suite,
			"nested/suite_test.go":  "package nested\n\nfunc TestNested(t *testing.T) { RunSpecs(t, \"nested\") }\n",
			"not_compiled_test.txt": "func TestText(t *testing.T) { RunSpecs(t, \"text\") }\n",
		} {
			Expect(os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600)).To(Succeed())
		}
		Expect(GinkgoBootstrap(dir, nil)).To(Equal(want))
	},
		Entry("dot import", "package app\n\nfunc TestApp(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, \"app\") }\n", "TestApp"),
		Entry("qualified call after a nested block", "package app\n\nfunc TestApp(t *testing.T) { if testing.Short() { t.Skip() }; ginkgo.RunSpecs(t, \"app\") }\n", "TestApp"),
	)

	It("says which directory has no suite", func() {
		dir := GinkgoT().TempDir()
		_, err := GinkgoBootstrap(dir, nil)
		Expect(err).To(MatchError(ContainSubstring("no Test function calling RunSpecs in " + dir)))
	})

	It("picks the suite the build tags include and skips the rest, even unparsable ones", func() {
		dir := GinkgoT().TempDir()
		for name, content := range map[string]string{
			"a_broken_test.go":      "//go:build never\n\npackage app\n\nfunc {\n",
			"app_test.go":           "//go:build !integration\n\npackage app\n\nfunc TestApp(t *testing.T) { RunSpecs(t, \"app\") }\n",
			"a_integration_test.go": "//go:build integration\n\npackage app\n\nfunc TestIntegration(t *testing.T) { RunSpecs(t, \"integration\") }\n",
		} {
			Expect(os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600)).To(Succeed())
		}
		Expect(GinkgoBootstrap(dir, nil)).To(Equal("TestApp"))
		Expect(GinkgoBootstrap(dir, []string{"integration"})).To(Equal("TestIntegration"))
	})
})
