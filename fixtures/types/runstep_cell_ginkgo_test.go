package types

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/processruntime"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("fixture test cells", func() {
	It("runs a test step once inside its enclosing cell", func() {
		dir := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("GOWORK", "off")
		Expect(exec.Command("git", "init", "--quiet", dir).Run()).To(Succeed())
		for path, body := range map[string]string{
			".gavel.yaml":  "test: {matrix: {axes: {DB: [a, b]}}}\n",
			"go.mod":       "module example.com/steps\n\ngo 1.22\n",
			"step_test.go": "package steps\nimport (\"testing\"; \"os\")\nfunc TestDB(t *testing.T) { if os.Getenv(\"DB\") != \"b\" { t.Fatal() } }\n",
		} {
			Expect(os.WriteFile(filepath.Join(dir, path), []byte(body), 0o600)).To(Succeed())
		}
		GinkgoT().Setenv("DB", "postgres")
		result := fixtures.RunNode(GinkgoT().Context(), runnerStepFixture("suite", fixtures.RunnerKindTest, "paths: [.]\n", dir), fixtures.RunOptions{
			WorkDir: dir, TestCell: "DB=b", ProcessRuntime: processruntime.Options{Env: map[string]string{"DB": "b"}},
		})
		Expect(result.Run).NotTo(BeNil())
		Expect(result.Run.Total).To(Equal(1))
		Expect(result.Summary.Failed).To(BeZero())
	})
})
