package gobuild

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/remote/targetapi"
)

func TestGoBuild(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "gobuild")
}

// copyRecorder is a remote target that records the files copied to it.
type copyRecorder struct {
	copies []copied
}

type copied struct {
	Local, Remote string
	Mode          os.FileMode
}

func (t *copyRecorder) Name() string { return "linux-box" }
func (t *copyRecorder) Platform() targetapi.Platform {
	return targetapi.Platform{OS: "linux", Arch: "arm64"}
}
func (t *copyRecorder) SourceDir() string                                        { return "/work/src" }
func (t *copyRecorder) GavelPath() string                                        { return "/work/gavel" }
func (t *copyRecorder) Syncer() string                                           { return "rsync" }
func (t *copyRecorder) SyncUp(context.Context, string) error                     { return nil }
func (t *copyRecorder) SyncDown(context.Context, string) error                   { return nil }
func (t *copyRecorder) RemoveAll(context.Context, string) error                  { return nil }
func (t *copyRecorder) Exec(context.Context, targetapi.ExecRequest) (int, error) { return 0, nil }
func (t *copyRecorder) CopyFile(_ context.Context, local, remote string, mode os.FileMode) error {
	t.copies = append(t.copies, copied{Local: local, Remote: remote, Mode: mode})
	return nil
}

var _ = Describe("go step config", func() {
	DescribeTable("rejects what cannot be built",
		func(cfg Config, want string) {
			Expect(cfg.Validate()).To(MatchError(ContainSubstring(want)))
		},
		Entry("no package", Config{Output: "bin/foo"}, "build is required"),
		Entry("no output", Config{Build: "./cmd/foo"}, "output is required"),
		Entry("an absolute output", Config{Build: "./cmd/foo", Output: "/usr/bin/foo"}, "relative"),
		Entry("an output escaping the work dir", Config{Build: "./cmd/foo", Output: "../foo"}, "relative"),
	)
})

var _ = Describe("planning a go build", func() {
	const root, workDir = "/repo", "/repo/tests"
	cfg := Config{Build: "./cmd/foo", Output: "bin/foo", Tags: []string{"integration", "e2e"}, Ldflags: "-s -w", Trimpath: true}

	It("builds for the host into the work dir, with the package relative to the module root", func() {
		build, err := planBuild(cfg, root, workDir, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(build).To(Equal(Build{
			Dir:      root,
			Args:     []string{"build", "-o", "/repo/tests/bin/foo", "-tags", "integration,e2e", "-ldflags", "-s -w", "-trimpath", "./tests/cmd/foo"},
			Env:      map[string]string{},
			Output:   "/repo/tests/bin/foo",
			Platform: targetapi.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH},
		}))
	})

	It("cross-compiles for a target without cgo into the target's staging dir", func() {
		build, err := planBuild(Config{Build: "example.com/foo", Output: "bin/foo"}, root, workDir, &copyRecorder{})
		Expect(err).NotTo(HaveOccurred())
		Expect(build.Env).To(Equal(map[string]string{"GOOS": "linux", "GOARCH": "arm64", "CGO_ENABLED": "0"}))
		Expect(build.Args).To(Equal([]string{"build", "-o", "/repo/tests/.gavel/targets/linux-box/bin/bin/foo", "example.com/foo"}))
		Expect(build.Platform).To(Equal(targetapi.Platform{OS: "linux", Arch: "arm64"}))
	})

	It("lets the step's env override the target's defaults", func() {
		build, err := planBuild(Config{Build: "./x", Output: "x", Env: map[string]string{"CGO_ENABLED": "1", "GOARCH": "amd64"}}, root, root, &copyRecorder{})
		Expect(err).NotTo(HaveOccurred())
		Expect(build.Env).To(Equal(map[string]string{"GOOS": "linux", "GOARCH": "amd64", "CGO_ENABLED": "1"}))
		Expect(build.Platform).To(Equal(targetapi.Platform{OS: "linux", Arch: "amd64"}))
	})
})

var _ = Describe("go step", func() {
	const mainGo = "package main\n\nfunc main() { println(\"hi\") }\n"
	var workDir string

	BeforeEach(func() {
		workDir = GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(workDir, "go.mod"), []byte("module example.com/tiny\n\ngo 1.21\n"), 0o600)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(workDir, "cmd", "tiny"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(workDir, "cmd", "tiny", "main.go"), []byte(mainGo), 0o600)).To(Succeed())
	})

	// execute runs a `go` step named tool and returns its outputs and the
	// variables its scope holds afterwards.
	execute := func(runsOn string, targets targetapi.Resolver) (map[string]any, map[string]string) {
		config := json.RawMessage(`{"build":"./cmd/tiny","output":"bin/tiny"}`)
		test := fixtures.FixtureTest{Name: "tool", SourceDir: workDir, Step: &fixtures.StepSpec{ID: "tool", Kind: "go", RunsOn: runsOn, Config: config}}
		scope := fixtures.NewStepScope(os.Environ())
		DeferCleanup(func() { _, _ = scope.Teardown(context.Background()) })
		results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{{Name: "tool", Type: fixtures.TestNode, Test: &test}},
			fixtures.RunOptions{WorkDir: workDir, Targets: targets, Scope: scope})
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(1))
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		return scope.StepOutputs()["tool"].(map[string]any), scope.Env.Map()
	}

	sha := func(path string) string {
		data, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		sum := sha256.Sum256(data)
		return hex.EncodeToString(sum[:])
	}

	It("builds a local binary into the work dir and exports its path", func() {
		outputs, env := execute("", nil)
		binary := filepath.Join(workDir, "bin", "tiny")
		Expect(outputs).To(Equal(map[string]any{"path": binary, "goos": runtime.GOOS, "goarch": runtime.GOARCH,
			"target": targetapi.Local, "sha256": sha(binary)}))
		Expect(env).To(HaveKeyWithValue("GO_BIN_TOOL", binary))
	})

	It("cross-compiles for a remote target and copies the binary to its source dir", func() {
		target := &copyRecorder{}
		outputs, env := execute("linux-box", oneTarget{target})
		staged := filepath.Join(workDir, ".gavel", "targets", "linux-box", "bin", "bin", "tiny")
		Expect(target.copies).To(Equal([]copied{{Local: staged, Remote: "/work/src/bin/tiny", Mode: 0o755}}))
		Expect(outputs).To(Equal(map[string]any{"path": "/work/src/bin/tiny", "goos": "linux", "goarch": "arm64",
			"target": "linux-box", "sha256": sha(staged)}))
		Expect(env).To(HaveKeyWithValue("GO_BIN_TOOL", "/work/src/bin/tiny"))
	})
})

type oneTarget struct{ target targetapi.Target }

func (o oneTarget) Has(name string) bool { return name == o.target.Name() }
func (o oneTarget) Resolve(context.Context, string) (targetapi.Target, error) {
	return o.target, nil
}
