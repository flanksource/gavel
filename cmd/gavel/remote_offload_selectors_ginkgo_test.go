package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("remote offload selectors", func() {
	const root = "/work/app"

	It("carries matrix selectors into the remote child", func() {
		for flag, opts := range map[string]testrunner.RunOptions{
			"--cell=DB=a,partition=api": {Cell: "DB=a,partition=api"},
			"--shard=1/2":               {Shard: "1/2"},
			"--no-matrix":               {NoMatrix: true},
		} {
			opts.WorkDir, opts.Dirs.GitRoot = root, root
			test, _, err := testOffloadJobs(opts)
			Expect(err).NotTo(HaveOccurred())
			Expect(job.SelectorArgs(test)).To(ContainElement(flag))
		}
	})

	It("reports empty local cells even when other frameworks run remotely", func() {
		repo := newRefRepo()
		config := "test: {partitions: [{name: api, framework: [go]}]}\n"
		Expect(os.WriteFile(filepath.Join(repo.clone, ".gavel.yaml"), []byte(config), 0o600)).To(Succeed())
		plan := remoteOffload{frameworks: []string{"playwright"}, localFrameworks: []string{"go test"}}
		_, err := plan.runLocalTests(testrunner.RunOptions{WorkDir: repo.clone, Focus: "TestMissingFromSuite"})
		Expect(errors.Is(err, testrunner.ErrNoTestsExecuted)).To(BeTrue(), "%v", err)
	})

	It("keeps a remote Go assignment in its tagged partition without running the browser partition", func() {
		repo := newRefRepo()
		config := "test: {partitions: [{name: browser, paths: [./web], framework: [playwright]}, {name: api, framework: [go], tags: [integration], env: {MODE: slow}}]}\n"
		Expect(os.WriteFile(filepath.Join(repo.clone, ".gavel.yaml"), []byte(config), 0o600)).To(Succeed())
		Expect(os.Mkdir(filepath.Join(repo.clone, "web"), 0o755)).To(Succeed())
		source := "//go:build integration\n\npackage refs\nimport (\"testing\"; \"os\")\nfunc TestIntegration(t *testing.T) { if os.Getenv(\"MODE\") != \"slow\" { t.Fatal() } }\n"
		Expect(os.WriteFile(filepath.Join(repo.clone, "integration_test.go"), []byte(source), 0o600)).To(Succeed())
		test, _, err := testOffloadJobs(testrunner.RunOptions{WorkDir: repo.clone})
		Expect(err).NotTo(HaveOccurred())
		test.Frameworks = []string{"go test"}
		out, stderr, code := repo.run(nil, append([]string{"test", "--no-remote", "--format=json"}, job.SelectorArgs(test)...)...)
		Expect(code).To(Equal(0), out+stderr)
		Expect(out).To(And(ContainSubstring("TestIntegration"), ContainSubstring("partition=api"), Not(ContainSubstring("partition=browser"))))
	})

	DescribeTable("carries paths as git-root-relative paths",
		func(dir string, paths, want []string) {
			got, err := offloadRelPaths(root, dir, paths)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(want))
		},
		Entry("relative to a subdirectory", root+"/pkg", []string{"sub", "./...", "."}, []string{"pkg/sub", "pkg/...", "pkg"}),
		Entry("absolute inside the root", root, []string{root + "/lint/a.go"}, []string{"lint/a.go"}),
		Entry("the root itself", root, []string{"."}, []string{"."}),
	)

	It("fails on a path outside the offload git root", func() {
		_, err := offloadRelPaths(root, root+"/pkg", []string{"../../other"})
		Expect(err).To(MatchError(ContainSubstring("path ../../other is outside /work/app")))
	})

	It("rejects a lint plan whose --failed was not narrowed to linters and files first", func() {
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, ".gavel.yaml"), []byte("remote:\n  runners:\n    builder:\n      url: ssh://builder.lan:2222/app\n"), 0o600)).To(Succeed())
		_, err := planLintOffload(LintOptions{WorkDir: dir, Remote: "builder", Failed: filepath.Join(dir, "last.json")})
		Expect(err).To(MatchError(ContainSubstring("was not narrowed")))
	})

	It("rejects only the options that write local files or outputs", func() {
		Expect(unsupportedTestSelectors(testrunner.RunOptions{StartingPaths: []string{"./pkg"}, Focus: "TestAdd", Failed: "last.json",
			PassThroughArgs: []string{"-run", "X"}, ExtraArgs: []string{"-race"}, Bench: "."})).To(BeEmpty())
		Expect(unsupportedTestSelectors(testrunner.RunOptions{UIRExport: "tests.json"})).To(Equal([]string{"--uir-export"}))
		Expect(unsupportedLintSelectors(LintOptions{Files: []string{"a.go"}, Failed: "last.json", PassThroughArgs: []string{"--fast"}})).To(BeEmpty())
		Expect(unsupportedLintSelectors(LintOptions{Fix: true, Yes: true})).To(Equal([]string{"--fix", "--ai-fix/--yes"}))
	})
})

var _ = Describe("--result-fd", func() {
	readResult := func(write func(*os.File) error) *testui.Snapshot {
		reader, writer, err := os.Pipe()
		Expect(err).NotTo(HaveOccurred())
		defer reader.Close()
		Expect(write(writer)).To(Succeed())
		data, err := io.ReadAll(reader)
		Expect(err).NotTo(HaveOccurred(), "the pipe is closed once the result is written")
		snapshot, err := job.DecodeResult(job.Event{Event: job.EventResult, Encoding: job.EncodingZstd, Data: data})
		Expect(err).NotTo(HaveOccurred())
		return snapshot
	}

	It("writes a finished test run as a decodable zstd snapshot", func() {
		run := &testui.Snapshot{Tests: []parsers.Test{{Name: "TestAdd", Passed: true}}}
		Expect(readResult(func(pipe *os.File) error { return emitResult(pipe, run, nil) })).To(Equal(run))
	})

	It("delivers the failure to the parent without echoing it on child stderr", func() {
		failure := errors.New("prepare toolchains .: exit status 1")
		run := &testui.Snapshot{Error: failure.Error()}
		var output strings.Builder
		got := readResult(func(pipe *os.File) error {
			err := emitFailure(pipe, run, nil, failure)
			Expect(errors.Is(err, failure)).To(BeTrue())
			printCommandError(&output, errors.Join(err, nil))
			return nil
		})
		Expect(got).To(Equal(run))
		Expect(output.String()).To(BeEmpty())
	})

	It("writes completed task states into the HTTPS result as well as test results", func() {
		GinkgoT().Setenv(remote.PushRunBaseEnv, remote.HTTPRunPrefix+"builder-run")
		srv := testui.NewServer()
		srv.SetTaskSource(func() []clickytask.TaskSnapshot {
			return []clickytask.TaskSnapshot{
				{ID: "build", GroupID: "build", Type: "group", Status: "failed"},
				{ID: "compile", GroupID: "build", Type: "task", Status: "failed"},
			}
		})
		result := parsers.Test{Name: "TestAdd", Passed: true}
		run := &testui.Snapshot{Tests: []parsers.Test{result}}
		saved := readResult(func(pipe *os.File) error { return emitResult(pipe, run, srv) })
		Expect(saved.Tests).To(HaveExactElements(
			SatisfyAll(HaveField("Framework", parsers.Framework("task")), HaveField("Children", ConsistOf(
				SatisfyAll(HaveField("TaskID", "compile"), HaveField("Failed", true))))),
			result,
		))
		Expect(run.Tests).To(Equal([]parsers.Test{result}))
	})

	It("delivers the failure to the parent without echoing it on child stderr", func() {
		failure := errors.New("prepare toolchains .: exit status 1")
		run := &testui.Snapshot{Error: failure.Error()}
		var output strings.Builder
		got := readResult(func(pipe *os.File) error {
			err := emitFailure(pipe, run, nil, failure)
			Expect(errors.Is(err, failure)).To(BeTrue())
			printCommandError(&output, errors.Join(err, nil))
			return nil
		})
		Expect(got).To(Equal(run))
		Expect(output.String()).To(BeEmpty())
	})

	It("saves and writes a lint run that failed before finishing, with what completed and its error", func() {
		partial := []*linters.LinterResult{{Linter: "golangci-lint", Violations: []models.Violation{{File: "a.go"}}}}
		stateRoot := GinkgoT().TempDir()
		options := LintOptions{WorkDir: GinkgoT().TempDir()}
		options.Dirs.StateRoot = stateRoot
		run := lintResultOptions{Options: options, Results: partial, Started: time.Now().UTC()}
		const runErr = "remote:builder (ruff): host key mismatch"
		got := readResult(func(pipe *os.File) error {
			run.ResultPipe = pipe
			failure := errors.New(runErr)
			err := recordLintError(run, failure)
			Expect(errors.Is(err, failure)).To(BeTrue())
			var output strings.Builder
			printCommandError(&output, err)
			Expect(output.String()).To(BeEmpty())
			return nil
		})
		Expect([]any{got.Error, got.Lint[0].Linter, got.Metadata.Kind}).To(Equal([]any{runErr, "golangci-lint", "lint"}))

		saved, err := filepath.Glob(filepath.Join(stateRoot, ".gavel", "run-*.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(HaveLen(1), "the failed run is kept as a run of its own")
		data, err := os.ReadFile(saved[0])
		Expect(err).NotTo(HaveOccurred())
		var snapshot testui.Snapshot
		Expect(json.Unmarshal(data, &snapshot)).To(Succeed())
		Expect([]any{snapshot.Error, snapshot.Lint[0].Linter}).To(Equal([]any{runErr, "golangci-lint"}))
		Expect(filepath.Join(stateRoot, ".gavel", "last.json")).NotTo(BeAnExistingFile(), "--failed keeps the last finished run")
	})
})

func decodeFailed(data []byte) []parsers.Test {
	var snapshot testui.Snapshot
	Expect(json.Unmarshal(data, &snapshot)).To(Succeed())
	return snapshot.Tests
}
