package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
)

// The docker specs run only when selected (--label-filter docker); once
// selected, a missing docker daemon fails them.
var _ = Describe("remote offload to a docker runner", Label("docker"), func() {
	It("routes a module's go tests to the runner by rule and merges them under remote:<runner>", func(ctx SpecContext) {
		if filter := GinkgoLabelFilter(); filter == "" || !Label("docker").MatchesLabelFilter(filter) {
			Skip("docker runners run with --label-filter docker")
		}
		host, linux := buildGavel(""), buildGavel(dockerArch())
		repo := tinyGoModule()
		name := "goffload-" + strings.ToLower(filepath.Base(GinkgoT().TempDir()))
		DeferCleanup(func() { _ = exec.Command("docker", "rm", "-f", runner.ResourceName(name)).Run() })
		cfg := verify.RemoteConfig{
			Runners: map[string]verify.RemoteRunner{name: {Docker: &verify.DockerRunner{Image: "golang:1.24"}}},
			Rules:   []verify.RemoteRule{{Runner: name, Frameworks: []string{"go"}}},
		}

		o, err := planOffload(offloadRequest{Config: cfg, GitRoot: repo, StateRoot: GinkgoT().TempDir(), Frameworks: []string{"go test"}})
		Expect(err).NotTo(HaveOccurred())
		o.runners = runner.NewResolver(cfg, runner.Options{WorkDir: repo, Executable: host, Binary: provision.BinaryOptions{Binary: linux}})
		Expect(o.start(ctx, nil)).To(Succeed())
		var result any = []parsers.Test{}
		var summary parsers.TestSummary
		Expect(o.mergeFinal(offloadMerge{Result: &result, Summary: &summary})).To(Succeed())

		tests := result.([]parsers.Test)
		Expect(tests).To(HaveLen(1))
		Expect(tests[0].Name).To(Equal(remoteNodeName(name)))
		Expect(summary.Passed).To(BeNumerically(">", 0))
	}, SpecTimeout(10*time.Minute))
})

// buildGavel builds this checkout's gavel for goarch on linux, or for the
// host when goarch is empty.
func buildGavel(goarch string) string {
	out := filepath.Join(GinkgoT().TempDir(), "gavel")
	build := exec.Command("go", "build", "-o", out, ".")
	build.Env = os.Environ()
	if goarch != "" {
		build.Env = append(build.Env, "GOOS=linux", "GOARCH="+goarch, "CGO_ENABLED=0")
	}
	output, err := build.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "build gavel: %s", output)
	return out
}

func dockerArch() string {
	arch, err := exec.Command("docker", "version", "--format", "{{.Server.Arch}}").Output()
	Expect(err).NotTo(HaveOccurred(), "docker version")
	return strings.TrimSpace(string(arch))
}

// tinyGoModule is a committed git repository holding one passing go test.
func tinyGoModule() string {
	repo := GinkgoT().TempDir()
	files := map[string]string{
		"go.mod":      "module example.com/tiny\n\ngo 1.22\n",
		"add.go":      "package tiny\n\nfunc Add(a, b int) int { return a + b }\n",
		"add_test.go": "package tiny\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal(\"1+2\")\n\t}\n}\n",
	}
	for file, content := range files {
		Expect(os.WriteFile(filepath.Join(repo, file), []byte(content), 0o644)).To(Succeed())
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.email=t@example.com", "-c", "user.name=t", "-c", "commit.gpgsign=false", "commit", "-qm", "init"}} {
		out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "git %v: %s", args, out)
	}
	return repo
}
