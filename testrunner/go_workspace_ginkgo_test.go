package testrunner

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/testrunner/parsers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Modules and the active Go workspace", func() {
	var root string
	write := func(name, text string) {
		path := filepath.Join(root, name)
		ExpectWithOffset(1, os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		ExpectWithOffset(1, os.WriteFile(path, []byte(text), 0o600)).To(Succeed())
	}
	// module writes a module whose test fails unless GOWORK is off exactly when it should be.
	module := func(dir, path, needs string, off bool) {
		condition := "=="
		if off {
			condition = "!="
		}
		write(filepath.Join(dir, "go.mod"), "module "+path+"\n\ngo 1.22\n"+needs)
		write(filepath.Join(dir, "sample.go"), "package sample\n")
		write(filepath.Join(dir, "sample_test.go"), "package sample\nimport (\"os\"; \"testing\")\nfunc TestWorkspace(t *testing.T) { if got := os.Getenv(\"GOWORK\"); got "+condition+" \"off\" { t.Fatalf(\"GOWORK=%q\", got) } }\n")
	}
	run := func(opts RunOptions) ([]int, string) {
		var sum parsers.TestSummary
		opts.WorkDir, opts.Frameworks, opts.SummaryOut = root, []string{"go"}, &sum
		result, err := Run(opts)
		ExpectWithOffset(1, err).NotTo(HaveOccurred())
		detail, err := json.Marshal(result)
		ExpectWithOffset(1, err).NotTo(HaveOccurred())
		return []int{sum.Passed, sum.Failed}, string(detail)
	}

	BeforeEach(func() {
		root = GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("GOFLAGS", "")
		Expect(os.MkdirAll(filepath.Join(root, ".git"), 0o755)).To(Succeed())
		module(".", "example.com/root", "\nrequire example.com/replaced v0.0.0\n\nreplace example.com/replaced => ./replaced\n", false)
		module("listed", "example.com/listed", "", false)
		module("replaced", "example.com/replaced", "", true)
		module("outside", "example.com/outside", "", true)
	})

	DescribeTable("tests the modules that the workspace uses with it, and the others without it", func(file string, explicit bool, opts RunOptions) {
		write(file, "go 1.22\n\nuse (\n\t.\n\t./listed\n)\n")
		GinkgoT().Setenv("GOWORK", "")
		if explicit {
			GinkgoT().Setenv("GOWORK", filepath.Join(root, file))
		}
		counts, detail := run(opts)
		Expect(counts).To(Equal([]int{4, 0}), detail)
	},
		Entry("that GOWORK names", "go.work.ci", true, RunOptions{}),
		Entry("that Go finds in a parent folder", "go.work", false, RunOptions{}),
		Entry("while it selects packages by the run cache", "go.work", false, RunOptions{Cache: true}),
	)

	It("keeps a GOWORK that the runtime sets", func() {
		o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: root, Runtime: processruntime.Options{Env: map[string]string{"GOWORK": "/chosen/go.work"}}}, outsideWorkspace: true}
		runtime, _, err := o.runtimeFor(parsers.GoTest, "outside")
		Expect(err).NotTo(HaveOccurred())
		Expect(runtime.Env).To(HaveKeyWithValue("GOWORK", "/chosen/go.work"))
	})

	It("changes nothing for other frameworks", func() {
		o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: root}, outsideWorkspace: true}
		runtime, _, err := o.runtimeFor(parsers.Vitest, "outside")
		Expect(err).NotTo(HaveOccurred())
		Expect(runtime.Env).NotTo(HaveKey("GOWORK"))
	})
})
