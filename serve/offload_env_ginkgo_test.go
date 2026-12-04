package serve

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("offloaded job environment", func() {
	const gavelPath = "/opt/gavel/bin/gavel"
	canned := testui.Snapshot{Tests: []parsers.Test{{Name: "TestEnv", Package: "example.com/acme"}}}

	It("carries the client's env as a push option into the child and deletes it after the run", func() {
		f := newRunFixture()
		repoDir := GinkgoT().TempDir()
		envDir := filepath.Join(repoDir, "acme.git", offloadEnvDir)
		child := newFakeChild(&canned, 0)
		var stashed []fs.FileInfo
		f.serve(Options{RepoDir: repoDir, GavelPath: gavelPath, RunCommand: func(ctx context.Context, spec RunCommandSpec) (int, error) {
			entries, _ := os.ReadDir(envDir)
			for _, entry := range entries {
				info, err := entry.Info()
				Expect(err).NotTo(HaveOccurred())
				stashed = append(stashed, info)
			}
			return child.run(ctx, spec)
		}})
		gitRoot, sha := committedRepo("package main\n")
		env := map[string]string{"NPM_TOKEN": "s3cret value\nsecond line", "CI_FLAG": "1"}

		var stderr bytes.Buffer
		_, _, err := remote.Run(context.Background(), remote.RunOptions{
			Runner: f.runner(), Name: "local", ClientVersion: testVersion, GitRoot: gitRoot, Stderr: &stderr,
			Job: remote.Job{Kind: remote.KindTest, SHA: sha, Frameworks: []string{"go"}}, Env: env,
		})
		Expect(err).NotTo(HaveOccurred(), "remote stderr: %s", stderr.String())

		spec, _, _ := child.recorded()
		Expect(spec.Env).To(ContainElements("CI_FLAG=1", "NPM_TOKEN=s3cret value\nsecond line"))
		Expect(spec.Env[len(spec.Env)-1]).To(HavePrefix(testui.TokenEnv+"="), "the runner's UI token comes last so the job env cannot override it")
		Expect(stashed).To(HaveLen(1))
		Expect(stashed[0].Mode().Perm()).To(Equal(fs.FileMode(0o600)))
		Expect(os.ReadDir(envDir)).To(BeEmpty(), "the stored env must be deleted after the run")
		Expect(stderr.String()).NotTo(ContainSubstring("s3cret"))
	})

	DescribeTable("readOffloadEnv",
		func(stored *string, names []string, want []string, wantErr string) {
			bare := GinkgoT().TempDir()
			ref := remote.OffloadRefPrefix + "run1"
			if stored != nil {
				Expect(os.MkdirAll(filepath.Join(bare, offloadEnvDir), 0o700)).To(Succeed())
				Expect(os.WriteFile(offloadEnvPath(bare, ref), []byte(*stored), 0o600)).To(Succeed())
			}
			got, err := readOffloadEnv(bare, ref, names)
			if wantErr != "" {
				Expect(err).To(MatchError(ContainSubstring(wantErr)))
				return
			}
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(want))
		},
		Entry("no env listed and none stored", nil, nil, nil, ""),
		Entry("the stored env as sorted pairs", ptr(`{"B":"2","A":"1"}`), []string{"A", "B"}, []string{"A=1", "B=2"}, ""),
		Entry("names listed but nothing stored", nil, []string{"A"}, nil, "carried no gavel.env option"),
		Entry("a stored name the job does not list", ptr(`{"A":"1","B":"2"}`), []string{"A"}, nil, "the job lists [A]"),
		Entry("a reserved name", ptr(`{"LD_PRELOAD":"/x.so"}`), []string{"LD_PRELOAD"}, nil, "reserved"),
		Entry("malformed JSON", ptr(`{`), []string{"A"}, nil, "decode job env"),
	)

	Describe("post-receive hook", func() {
		runHook := func(gitDir, ref string, options ...string) {
			script := filepath.Join(GinkgoT().TempDir(), "post-receive")
			Expect(os.WriteFile(script, []byte(renderHookScript(filepath.Join(gitDir, "missing.git"), "false")), 0o755)).To(Succeed())
			cmd := exec.Command("bash", script)
			cmd.Stdin = strings.NewReader(strings.Repeat("0", 40) + " " + strings.Repeat("a", 40) + " " + ref + "\n")
			fakeBin := GinkgoT().TempDir()
			Expect(os.WriteFile(filepath.Join(fakeBin, "yq"), []byte("#!/bin/sh\n"), 0o755)).To(Succeed())
			cmd.Env = append(os.Environ(), "PATH="+fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"), "GIT_DIR="+gitDir,
				"GIT_PUSH_OPTION_COUNT="+strconv.Itoa(len(options)))
			for i, option := range options {
				cmd.Env = append(cmd.Env, "GIT_PUSH_OPTION_"+strconv.Itoa(i)+"="+option)
			}
			out, err := cmd.CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), "hook output: %s", out)
			Expect(string(out)).To(BeEmpty(), "the hook prints nothing for an offload ref")
		}

		It("stores the gavel.env option of an offload push, owner-only", func() {
			gitDir := GinkgoT().TempDir()
			runHook(gitDir, remote.OffloadRefPrefix+"run-1", "other=x", `gavel.env={"A":"it's \"quoted\" $HOME"}`)
			path := offloadEnvPath(gitDir, remote.OffloadRefPrefix+"run-1")
			Expect(os.ReadFile(path)).To(Equal([]byte(`{"A":"it's \"quoted\" $HOME"}`)))
			info, err := os.Stat(path)
			Expect(err).NotTo(HaveOccurred())
			Expect(info.Mode().Perm()).To(Equal(fs.FileMode(0o600)))
		})

		It("drops a stale env when a re-push of the ref carries none", func() {
			gitDir := GinkgoT().TempDir()
			path := offloadEnvPath(gitDir, remote.OffloadRefPrefix+"run-1")
			Expect(os.MkdirAll(filepath.Dir(path), 0o700)).To(Succeed())
			Expect(os.WriteFile(path, []byte(`{"A":"old"}`), 0o600)).To(Succeed())
			runHook(gitDir, remote.OffloadRefPrefix+"run-1")
			Expect(path).NotTo(BeAnExistingFile())
		})

		It("ignores the option on other refs/gavel/* refs", func() {
			gitDir := GinkgoT().TempDir()
			runHook(gitDir, "refs/gavel/other", `gavel.env={"A":"1"}`)
			Expect(filepath.Join(gitDir, offloadEnvDir)).NotTo(BeADirectory())
		})
	})
})

func ptr(s string) *string { return &s }
