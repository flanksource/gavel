package doctor

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestDoctor(t *testing.T) {
	RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "Doctor Suite")
}

// fakeTools puts scripts printing each tool's version on a fresh PATH. Any
// other git command reaches the real git, which the checkout walk uses.
func fakeTools(versions map[string]string) string {
	realGit, err := exec.LookPath("git")
	Expect(err).NotTo(HaveOccurred())
	bin := ginkgo.GinkgoT().TempDir()
	for name, version := range versions {
		script := "#!/bin/sh\necho '" + version + "'\n"
		if name == "git" {
			script = "#!/bin/sh\nif [ \"$1\" = --version ]; then echo '" + version + "'; else exec " + realGit + " \"$@\"; fi\n"
		}
		Expect(os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755)).To(Succeed())
	}
	ginkgo.GinkgoT().Setenv("PATH", bin)
	return bin
}

var _ = ginkgo.Describe("checkToolchains", func() {
	const (
		gitVersion = "git version 2.99.0"
		goVersion  = "go version go1.25.0 linux/amd64"
	)

	ginkgo.It("checks git, then each family the frameworks and linters need, with the lockfiles' package manager", func() {
		bin := fakeTools(map[string]string{"git": gitVersion, "go": goVersion})
		workDir := ginkgo.GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(workDir, "package.json"), []byte(`{}`), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(workDir, "pnpm-lock.yaml"), nil, 0o644)).To(Succeed())

		checks, err := checkToolchains(context.Background(), workDir, []string{"go test", "golangci-lint", "vitest", "betterleaks"})
		Expect(err).NotTo(HaveOccurred())
		missing := func(name string) Check {
			return Check{Kind: KindToolchain, Name: name, Status: StatusMissing, For: []string{"vitest"}, Detail: "not found on PATH", Hint: fixHint}
		}
		Expect(checks).To(Equal([]Check{
			{Kind: KindToolchain, Name: "git", Status: StatusOK, Version: gitVersion, Path: filepath.Join(bin, "git")},
			{Kind: KindToolchain, Name: "go", Status: StatusOK, Version: goVersion, Path: filepath.Join(bin, "go"), For: []string{"go test", "golangci-lint"}},
			missing("node"),
			missing("pnpm"),
		}))
	})

	ginkgo.It("fails a git older than the release gavel recommends", func() {
		fakeTools(map[string]string{"git": "git version 1.8.0"})
		checks, err := checkToolchains(context.Background(), ginkgo.GinkgoT().TempDir(), nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(checks).To(HaveLen(1))
		Expect([]any{checks[0].Status, checks[0].Hint}).To(Equal([]any{StatusFailed, gitHint}))
		Expect(checks[0].Detail).To(HavePrefix("git 1.8 is older than"))
	})

	ginkgo.It("fails a tool whose version command exits non-zero", func() {
		bin := ginkgo.GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\necho broken >&2\nexit 3\n"), 0o755)).To(Succeed())
		ginkgo.GinkgoT().Setenv("PATH", bin)
		c := probe(context.Background(), tool{"go", []string{"version"}, fixHint})
		Expect([]any{c.Status, c.Hint}).To(Equal([]any{StatusFailed, fixHint}))
		Expect(c.Detail).To(And(ContainSubstring("go version exited 3"), ContainSubstring("broken")))
	})
})

var _ = ginkgo.Describe("Report", func() {
	ginkgo.It("marks checks that were not ok before --fix and are after it as fixed", func() {
		before := []Check{
			{Kind: KindToolchain, Name: "go", Status: StatusOK},
			{Kind: KindToolchain, Name: "node", Status: StatusMissing},
			{Kind: KindLinter, Name: "golangci-lint", Status: StatusMissing},
		}
		after := []Check{
			{Kind: KindToolchain, Name: "go", Status: StatusOK},
			{Kind: KindToolchain, Name: "node", Status: StatusOK},
			{Kind: KindLinter, Name: "golangci-lint", Status: StatusMissing},
		}
		Expect(markFixed(before, after)).To(Equal([]Check{
			{Kind: KindToolchain, Name: "go", Status: StatusOK},
			{Kind: KindToolchain, Name: "node", Status: StatusFixed},
			{Kind: KindLinter, Name: "golangci-lint", Status: StatusMissing},
		}))
	})

	ginkgo.It("names only the checks that are neither ok nor fixed", func() {
		report := Report{Checks: []Check{
			{Kind: KindToolchain, Name: "go", Status: StatusOK},
			{Kind: KindToolchain, Name: "node", Status: StatusFixed},
			{Kind: KindLinter, Name: "ruff", Status: StatusMissing},
			{Kind: KindPrepare, Name: "toolchains", Status: StatusFailed},
		}}
		Expect(report.Err()).To(MatchError("2 problem(s): linter ruff missing, prepare toolchains failed"))
		Expect(Report{Checks: report.Checks[:2]}.Err()).To(Succeed())
	})
})
