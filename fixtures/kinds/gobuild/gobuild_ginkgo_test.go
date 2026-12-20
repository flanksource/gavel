package gobuild

import (
	"context"
	"debug/elf"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/types"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/remote/runnerapi"
)

func TestGoStep(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Go fixture step")
}

var _ = Describe("go step", func() {
	var workDir, module string

	BeforeEach(func() {
		workDir, module = GinkgoT().TempDir(), GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(module, "go.mod"), []byte("module example.com/tiny\n\ngo 1.21\n"), 0o600)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(module, "main.go"), []byte(`package main
import ("encoding/json"; "os")
func main() { _ = json.NewEncoder(os.Stdout).Encode(map[string]string{"value": os.Args[1], "env": os.Getenv("FIXTURE_ITEM")}) }
`), 0o600)).To(Succeed())
	})

	run := func(runner *stepRunner, fields string) fixtures.FixtureResult {
		input := fmt.Sprintf("kind: Fixture\nname: Go fixture\nsteps:\n  - id: run\n    kind: go\n    run: .\n    cwd: %q\n%s", module, fields)
		tree, err := fixtures.ParseFixtureDocuments(filepath.Join(workDir, "test.yaml"), []byte(input), fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		scope := fixtures.NewStepScope(os.Environ())
		DeferCleanup(func() { _, _ = scope.Teardown(context.Background()) })
		opts := fixtures.RunOptions{WorkDir: workDir, Scope: scope}
		if runner != nil {
			opts.Runners = runner
		}
		results, _, err := fixtures.RunNodes(context.Background(), tree.Children, opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(1))
		return results[0]
	}

	const items = `    foreach: '["one", "two"]'
    concurrency: 2
    args: ["{{.item}}"]
    env:
      FIXTURE_ITEM: "{{.item}}"
    cel: json.value == item && json.env == item
`

	It("runs each item with its own args, environment and JSON result", func() {
		result := run(nil, items)
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(result.Children).To(HaveLen(2))
	})

	It("passes the program and its args to a script that redirects its output", func() {
		result := run(nil, `    args: [render]
    script: |
      umask 077
      exec "$@" > "{{.fixture.dir}}/outcomes.ndjson"
`)
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(result.Type).To(Equal("go"))
		output := filepath.Join(workDir, "outcomes.ndjson")
		contents, err := os.ReadFile(output)
		Expect(err).NotTo(HaveOccurred())
		Expect(contents).To(MatchJSON(`{"value":"render","env":""}`))
		info, err := os.Stat(output)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o600)))
	})

	It("copies the compiled program once for all remote items", func() {
		runner := &stepRunner{root: GinkgoT().TempDir(), platform: runnerapi.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}}
		result := run(runner, "    runsOn: target\n"+items)
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(result.Children).To(HaveLen(2))
		Expect(runner.calls).To(Equal([]string{"sync", "copy", "worker", "remove", "down"}))
		Expect(runner.root).To(BeADirectory())
		Expect(runner.destination).NotTo(BeAnExistingFile())
	})

	It("cross-compiles for the runner and stops before exec when a transfer fails", func() {
		runner := &stepRunner{root: GinkgoT().TempDir(), platform: runnerapi.Platform{OS: "linux", Arch: "arm64"}, failCopy: true}
		result := run(runner, "    runsOn: target\n"+items)
		Expect(result.Error).To(ContainSubstring("transfer refused"))
		Expect(runner.machine).To(Equal(elf.EM_AARCH64))
		Expect(runner.calls).To(Equal([]string{"sync", "copy", "remove"}))
	})

	It("does not start the worker when go run cannot compile the package", func() {
		Expect(os.WriteFile(filepath.Join(module, "main.go"), []byte("package main\nfunc main() { undefined() }"), 0o600)).To(Succeed())
		runner := &stepRunner{root: GinkgoT().TempDir(), platform: runnerapi.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}}
		result := run(runner, "    runsOn: target\n"+items)
		Expect(result.Error).To(ContainSubstring("go run"))
		Expect(runner.calls).To(Equal([]string{"sync"}))
	})
})

type stepRunner struct {
	runnerapi.Runner
	root, destination string
	platform          runnerapi.Platform
	machine           elf.Machine
	calls             []string
	failCopy          bool
}

func (r *stepRunner) Name() string                 { return "target" }
func (r *stepRunner) Platform() runnerapi.Platform { return r.platform }
func (r *stepRunner) SourceDir() string            { return r.root }
func (r *stepRunner) GavelPath() string            { return "gavel" }
func (r *stepRunner) Syncer() string               { return "inprocess" }
func (r *stepRunner) Has(name string) bool         { return name == r.Name() }
func (r *stepRunner) Resolve(context.Context, string) (runnerapi.Runner, error) {
	return r, nil
}

func (r *stepRunner) SyncUp(context.Context, string, []string) error {
	r.calls = append(r.calls, "sync")
	return nil
}

func (r *stepRunner) SyncDown(context.Context, string, []string) error {
	r.calls = append(r.calls, "down")
	return nil
}

func (r *stepRunner) CopyFile(_ context.Context, local, remote string, mode os.FileMode) error {
	r.calls = append(r.calls, "copy")
	r.destination = remote
	if r.failCopy {
		header, err := elf.Open(local)
		Expect(err).NotTo(HaveOccurred())
		r.machine = header.Machine
		Expect(header.Close()).To(Succeed())
		return fmt.Errorf("transfer refused")
	}
	data, err := os.ReadFile(local)
	Expect(err).NotTo(HaveOccurred())
	Expect(os.MkdirAll(filepath.Dir(remote), 0o700)).To(Succeed())
	return os.WriteFile(remote, data, mode)
}

func (r *stepRunner) RemoveAll(_ context.Context, remote string) error {
	r.calls = append(r.calls, "remove")
	if _, err := os.Lstat(remote); os.IsNotExist(err) {
		return nil
	}
	return safefs.SafeRemove(remote, safefs.RemoveContext{AllowedRoot: r.root})
}

func (r *stepRunner) Exec(_ context.Context, req runnerapi.ExecRequest) (int, error) {
	r.calls = append(r.calls, "worker")
	return 0, fixtures.RunWorker(fixtures.WorkerIO{Input: req.Stdin, Output: req.Stdout, Stdio: true})
}
