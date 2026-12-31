package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runner"
)

var _ = Describe("__prepare", func() {
	It("prepares a workspace once for every job that then runs in it", func() {
		home := GinkgoT().TempDir()
		src, err := filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		Expect(exec.Command("git", "init", "-q", src).Run()).To(Succeed())
		for name, content := range map[string]string{
			"go.mod":    "module example.com/acme\n\ngo 1.25\n",
			"a.txt":     "a\n",
			"report.sh": "#!/bin/sh\necho '[{\"linter\":\"notes\",\"success\":true}]'\n",
			".gavel.yaml": `lint:
  linters:
    notes: {command: [./report.sh], includes: ["**/*.txt"], prepare: [{name: generate, run: "echo $STAGE >> ` + home + `/runs"}]}
`,
		} {
			Expect(os.WriteFile(filepath.Join(src, name), []byte(content), 0o755)).To(Succeed())
		}
		exe, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		gavel := func(stdin string, env []string, args ...string) {
			GinkgoHelper()
			cmd := exec.Command(exe, args...)
			cmd.Dir, cmd.Stdin = src, strings.NewReader(stdin)
			cmd.Env = append(append(os.Environ(), asGavelEnv+"=1", database.EnvDisable+"=off", "HOME="+home, "XDG_CACHE_HOME="+home), env...)
			out, err := cmd.CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(out))
		}

		request, err := json.Marshal(job.Preparation{Protocol: job.ProtocolVersion, Lint: true, Linters: []string{"notes"}, Env: map[string]string{"STAGE": "prepared"}})
		Expect(err).NotTo(HaveOccurred())
		gavel(string(request), nil, runner.PrepareCommand)
		GinkgoT().Setenv("HOME", home)
		leased, err := prepare.HomeLease()
		Expect(err).NotTo(HaveOccurred())
		for range 2 {
			// What a job with Prepared set gives its child.
			gavel("", []string{prepare.LeaseEnv + "=" + leased, prepare.LeaseSourceEnv + "=" + src, "STAGE=again"}, "lint", "--no-remote", "--prepare", "--linters=notes")
		}
		runs, err := os.ReadFile(filepath.Join(home, "runs"))
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.Fields(string(runs))).To(Equal([]string{"prepared"}))
	})
})
