package types

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/flanksource/gavel/fixtures"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a test or lint step's directory", func() {
	var repo, checks string
	resolve := func(cwd, workDir string, opts fixtures.RunOptions) (string, error) {
		return resolveStepWorkDir(fixtures.FixtureTest{SourceDir: checks}, opts, stepDirs{Cwd: cwd, WorkDir: workDir})
	}

	BeforeEach(func() {
		var err error
		repo, err = filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		checks = filepath.Join(repo, "checks")
		Expect(os.MkdirAll(filepath.Join(checks, "nested"), 0o755)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(repo, "service"), 0o755)).To(Succeed())
		Expect(exec.Command("git", "init", "--quiet", repo).Run()).To(Succeed())
	})

	It("resolves cwd as a command step does, and defaults to the repository root", func() {
		for cwd, expected := range map[string]string{
			"":                             repo,
			".":                            checks,
			"nested":                       filepath.Join(checks, "nested"),
			"../service":                   filepath.Join(repo, "service"),
			"$GIT_ROOT_DIR/service":        filepath.Join(repo, "service"),
			"{{.GIT_ROOT_DIR}}/service":    filepath.Join(repo, "service"),
			filepath.Join(repo, "service"): filepath.Join(repo, "service"),
		} {
			Expect(resolve(cwd, "", fixtures.RunOptions{})).To(Equal(expected), "cwd %q", cwd)
		}
		Expect(resolve("", "service", fixtures.RunOptions{})).To(Equal("service"), "work-dir is passed on as written")
	})

	It("refuses a cwd beside work-dir, and one that is not a directory", func() {
		_, err := resolve("nested", "service", fixtures.RunOptions{})
		Expect(err).To(MatchError(ContainSubstring("cwd and work-dir")))
		_, err = resolve("absent", "", fixtures.RunOptions{})
		Expect(err).To(MatchError(ContainSubstring(filepath.Join(checks, "absent"))))
	})

	It("runs the tests found there", func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("GOWORK", "off")
		GinkgoT().Setenv("GOFLAGS", "")
		for path, body := range map[string]string{
			"go.mod":       "module example.com/service\n\ngo 1.22\n",
			"step_test.go": "package service\nimport \"testing\"\nfunc TestService(t *testing.T) {}\n",
		} {
			Expect(os.WriteFile(filepath.Join(repo, "service", path), []byte(body), 0o600)).To(Succeed())
		}
		result := fixtures.RunNode(GinkgoT().Context(), runnerStepFixture("suite", fixtures.RunnerKindTest, "cwd: ../service\npaths: [.]\n", checks), fixtures.RunOptions{WorkDir: repo})
		var failures []string
		for _, child := range result.Children {
			failures = append(failures, child.Name+": "+child.Results.Error+child.Results.Stderr+child.Results.Stdout)
		}
		Expect(result.Error).To(BeEmpty(), "%v", failures)
		Expect(result.CWD).To(Equal(filepath.Join(repo, "service")))
		Expect(result.Run.Passed).To(Equal(1))
	})

	It("lints there", func() {
		result := RunLintStep(runnerStepFixture("lint", fixtures.RunnerKindLint, "cwd: nested\n", checks), fixtures.RunOptions{WorkDir: repo})
		Expect(result.CWD).To(Equal(filepath.Join(checks, "nested")))
	})
})
