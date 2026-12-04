package testrunner

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("requested framework across execution roots", func() {
	var goRoot, emptyRoot string

	BeforeEach(func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("GOWORK", "off")
		goRoot = GinkgoT().TempDir()
		emptyRoot = GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(goRoot, "go.mod"), []byte("module example.com/withgo\n\ngo 1.22\n"), 0o600)).To(Succeed())
		code := "package sample\nimport \"testing\"\nfunc TestOK(t *testing.T) {}\n"
		Expect(os.WriteFile(filepath.Join(goRoot, "sample_test.go"), []byte(code), 0o600)).To(Succeed())
	})

	run := func(groups ...string) error {
		var testGroups []testGroup
		for _, dir := range groups {
			testGroups = append(testGroups, testGroup{workDir: dir, paths: []string{"."}})
		}
		_, err := runMultiRoot(RunOptions{WorkDir: groups[0], Frameworks: []string{"go"}, DryRun: true}, testGroups)
		return err
	}

	It("skips a root that lacks the framework when another root detects it", func() {
		Expect(run(goRoot, emptyRoot)).To(Succeed())
		Expect(run(emptyRoot, goRoot)).To(Succeed())
	})

	It("fails when no root detects the framework", func() {
		Expect(run(emptyRoot, GinkgoT().TempDir())).To(MatchError(ContainSubstring("not detected")))
	})

	It("keeps the not-detected error for a single root", func() {
		_, err := runSingleRoot(RunOptions{WorkDir: emptyRoot, Frameworks: []string{"go"}, DryRun: true})
		Expect(err).To(MatchError(ContainSubstring("not detected")))
	})
})
