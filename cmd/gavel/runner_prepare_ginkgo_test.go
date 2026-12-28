package main

import (
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/prepare"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
)

// fixtureRepo writes files into a fresh git repository and returns its resolved path.
func fixtureRepo(files map[string]string) string {
	dir, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	for name, content := range files {
		path := filepath.Join(dir, name)
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
	}
	gitRun(dir, "init", "-q", "-b", "main")
	return dir
}

var _ = Describe("gavel runner prepare", func() {
	goModule := map[string]string{
		"go.mod":         "module example.com/widget\n\ngo 1.22\n",
		"widget.go":      "package widget\n\nfunc Answer() int { return 42 }\n",
		"widget_test.go": "package widget\n\nimport \"testing\"\n\nfunc TestAnswer(t *testing.T) {}\n",
	}

	It("selects the preparation targets gavel test builds for the named frameworks", func(ctx SpecContext) {
		dir := fixtureRepo(goModule)
		targets, err := runnerPreparationTargets(ctx, dir, []string{"go"})
		Expect(err).NotTo(HaveOccurred())
		Expect(targets).To(HaveLen(1))
		Expect(targets[0]).To(MatchFields(IgnoreExtras, Fields{
			"Category": Equal("test"), "Name": Equal("go test"), "WorkDir": Equal(dir), "Root": Equal(dir),
		}))
	})

	It("fails on a name that is neither a detected framework nor a known linter", func(ctx SpecContext) {
		dir := fixtureRepo(goModule)
		Expect(runnerPreparationTargets(ctx, dir, []string{"cobol"})).Error().To(MatchError(ContainSubstring(`unknown linter "cobol"`)))
		Expect(runnerPreparationTargets(ctx, dir, []string{"vitest"})).Error().To(HaveOccurred(), "a framework the repository doesn't use")
	})

	It("prepares nothing in a repository without projects", func(ctx SpecContext) {
		dir := fixtureRepo(map[string]string{"README.md": "docs only"})
		Expect(runnerPrepare(ctx, runnerPrepareOptions{Dir: dir, Session: prepare.NewSession(nil)})).To(Succeed())
	})

	It("requires a git checkout", func(ctx SpecContext) {
		dir, err := filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		Expect(runnerPrepare(ctx, runnerPrepareOptions{Dir: dir, Session: prepare.NewSession(nil)})).
			To(MatchError(ContainSubstring("is not the top of a git checkout")))
	})
})
