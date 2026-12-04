// Tests `gavel-doctor`: a remote.Doctor client pushes a commit to an offload
// ref on a real in-process server, which checks it out and runs a fake
// `gavel doctor` child that prints its report on stdout.
package serve

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/remote"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("gavel-doctor", func() {
	const (
		gavelPath = "/opt/gavel/bin/gavel"
		source    = "package main\n\nfunc main() {}\n"
		// problemsExit is the doctor's exit code while its report has problems.
		problemsExit = 1
	)
	report := `{"workDir":"/w","checks":[{"kind":"toolchain","name":"go","status":"missing"}]}`

	// doctorChild prints stdout and exits with code, recording its argv and checkout.
	doctorChild := func(stdout string, code int, args *[]string, checkout *string) func(context.Context, RunCommandSpec) (int, error) {
		return func(_ context.Context, spec RunCommandSpec) (int, error) {
			*args = spec.Args
			data, err := os.ReadFile(filepath.Join(spec.Dir, "main.go"))
			*checkout = string(data)
			fmt.Fprint(spec.Stdout, stdout)
			fmt.Fprintln(spec.Stderr, "doctor log line")
			return code, err
		}
	}

	It("runs gavel doctor on the pushed commit and returns its report and exit code", func() {
		f := newRunFixture()
		repoDir := GinkgoT().TempDir()
		var args []string
		var checkout string
		f.serve(Options{RepoDir: repoDir, GavelPath: gavelPath, RunCommand: doctorChild(report+"\n", problemsExit, &args, &checkout)})
		gitRoot, sha := committedRepo(source)

		var stderr bytes.Buffer
		raw, code, err := remote.Doctor(context.Background(), remote.DoctorOptions{
			Runner: f.runner(), Name: "local", ClientVersion: testVersion, GitRoot: gitRoot, Stderr: &stderr,
			Job: remote.DoctorJob{SHA: sha, Fix: true, Frameworks: []string{"go"}, Linters: []string{"eslint", "ruff"}},
		})
		Expect(err).NotTo(HaveOccurred(), "remote stderr: %s", stderr.String())
		Expect(map[string]any{"report": string(raw), "code": code, "checkout": checkout, "args": args}).To(Equal(map[string]any{
			"report": report, "code": problemsExit, "checkout": source,
			"args": []string{gavelPath, "doctor", "--work-dir", args[3], "--format", "json", "--no-color",
				"--fix", "--framework=go", "--linters=eslint", "--linters=ruff"},
		}))
		Expect(stderr.String()).To(ContainSubstring("doctor log line"))
		bareRepo := filepath.Join(repoDir, "acme.git")
		Expect(strings.TrimSpace(gitIn(bareRepo, "for-each-ref", "refs/gavel"))).To(BeEmpty(), "offload ref must be deleted after the doctor")
		Expect(filepath.Dir(args[3])).NotTo(BeADirectory(), "doctor directory must be removed")
	})

	It("fails when the child prints no JSON report", func() {
		f := newRunFixture()
		var args []string
		var checkout string
		f.serve(Options{RepoDir: GinkgoT().TempDir(), GavelPath: gavelPath, RunCommand: doctorChild("not json", 2, &args, &checkout)})
		gitRoot, sha := committedRepo(source)
		_, _, err := remote.Doctor(context.Background(), remote.DoctorOptions{
			Runner: f.runner(), Name: "local", ClientVersion: testVersion, GitRoot: gitRoot, Stderr: &bytes.Buffer{},
			Job: remote.DoctorJob{SHA: sha},
		})
		Expect(err).To(MatchError(ContainSubstring(`gavel doctor exited 2 without a JSON report: "not json"`)))
	})

	It("rejects a selector that could be read as a flag before connecting", func() {
		_, _, err := remote.Doctor(context.Background(), remote.DoctorOptions{
			Runner: newRunFixture().runner(), Name: "local", ClientVersion: testVersion, Stderr: &bytes.Buffer{},
			Job: remote.DoctorJob{SHA: strings.Repeat("a", 40), Linters: []string{"--fix"}},
		})
		Expect(err).To(MatchError(ContainSubstring(`job linters value "--fix"`)))
	})
})
