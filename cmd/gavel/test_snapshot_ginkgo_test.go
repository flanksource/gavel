package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/baseline"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/workspace"
)

var _ = Describe("persisting a completed run", func() {
	It("returns and delivers the completed tests when snapshot storage fails", func() {
		previous := clicky.Flags.Format
		clicky.Flags.Format = "json"
		DeferCleanup(func() { clicky.Flags.Format = previous })
		reader, writer, err := os.Pipe()
		Expect(err).NotTo(HaveOccurred())
		defer reader.Close()
		run := testCommandRun{resultPipe: writer, started: time.Now()}
		tests := []parsers.Test{{Name: "TestCompleted", Passed: true}}
		_, err = run.finishTests(tests, testCommandResult{})
		var failure testRunFailure
		Expect(errors.As(err, &failure)).To(BeTrue())
		Expect(failure.Snapshot.Error).To(ContainSubstring("record test execution"))
		Expect(failure.Tests).To(Equal(tests))
		stream, err := snapshots.DecodeZstd(reader)
		Expect(err).NotTo(HaveOccurred())
		defer stream.Close()
		var remote testui.Snapshot
		Expect(json.NewDecoder(stream).Decode(&remote)).To(Succeed())
		Expect(remote.Error).To(Equal(failure.Snapshot.Error))
		Expect(remote.Tests).To(HaveExactElements(HaveField("Name", "TestCompleted")))
		Expect(*remote.Metadata.ExitCode).To(Equal(1))
	})

	It("moves last.json to the run so a bare --failed re-runs its failures", func() {
		workDir, err := filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).ToNot(HaveOccurred())
		for _, args := range [][]string{{"init", "-q"}, {"-c", "user.email=t@example.com", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "init"}} {
			Expect(exec.Command("git", append([]string{"-C", workDir}, args...)...).Run()).To(Succeed())
		}
		failing := parsers.Test{Framework: parsers.GoTest, PackagePath: "./pkg/foo", Name: "TestFoo", Failed: true}
		opts := testrunner.RunOptions{WorkDir: workDir, Dirs: workspace.Dirs{Invocation: workDir, StateRoot: workDir}}
		snapshot := buildTestSnapshot(opts, []parsers.Test{failing}, nil, time.Now().UTC(), time.Now().UTC(), nil)

		Expect(persistRunSnapshot(workDir, &snapshot, snapshot.Metadata.Started)).To(Succeed())

		last, err := snapshots.ResolveLast(workDir)
		Expect(err).ToNot(HaveOccurred())
		loaded, err := baseline.LoadSnapshot(last)
		Expect(err).ToNot(HaveOccurred())
		Expect(baseline.ExtractFailedTestPackages(loaded.Tests)).To(Equal(map[parsers.Framework]map[string][]string{
			parsers.GoTest: {failing.PackagePath: {failing.Name}},
		}))
		runs, err := snapshots.LatestRuns(workDir)
		Expect(err).ToNot(HaveOccurred())
		Expect(runs).To(HaveLen(1))
	})
})

var _ = Describe("saving a run the runner failed", func() {
	It("records the partial tests and the failure where `gavel ui serve` finds the latest run", func() {
		workDir := GinkgoT().TempDir()
		started := time.Date(2026, time.October, 23, 11, 59, 0, 0, time.UTC)
		completed := parsers.Test{Framework: parsers.GoTest, PackagePath: "./pkg/foo", Name: "TestFoo", Passed: true}
		runErr := errors.New("test execution failed: read the process samples of pid 3916: session ended")

		saved, saveErr := saveFinishedRun(finishedRun{
			Opts: testrunner.RunOptions{WorkDir: workDir, Dirs: workspace.Dirs{Invocation: workDir, StateRoot: workDir}}, Tests: []parsers.Test{completed},
			Started: started, Err: runErr,
		})

		Expect(saveErr).NotTo(HaveOccurred())
		paths, err := snapshots.LatestRuns(workDir)
		Expect(err).ToNot(HaveOccurred())
		Expect(paths).To(HaveLen(1))
		loaded, err := snapshots.LoadRunFile(paths[0])
		Expect(err).ToNot(HaveOccurred())
		Expect(loaded.Error).To(Equal(runErr.Error()))
		Expect(*loaded.Metadata.ExitCode).To(Equal(1))
		Expect(loaded.Tests).To(HaveExactElements(HaveField("Name", completed.Name)))
		Expect(saved.Error).To(Equal(runErr.Error()))
	})
})

var _ = Describe("saving a UI rerun", func() {
	step := func(file, id string) parsers.Test {
		return parsers.Test{Framework: parsers.Fixture, File: file, Name: id, Passed: true}
	}
	var opts testrunner.RunOptions

	BeforeEach(func() {
		workDir := GinkgoT().TempDir()
		opts = testrunner.RunOptions{WorkDir: workDir, Dirs: workspace.Dirs{Invocation: workDir, StateRoot: workDir}}
	})

	It("keeps the fixtures the rerun left out, so a step of any of them can be resumed", func() {
		before := []parsers.Test{step("a.fixture.yaml", "a"), step("b.fixture.yaml", "b")}

		savedMeta, saveErr := saveRerun(before, finishedRun{Opts: opts, Tests: []parsers.Test{step("b.fixture.yaml", "b")}, Started: time.Now()}, testui.RerunMergeOptions{})

		Expect(saveErr).NotTo(HaveOccurred())
		id, path := savedMeta.SavedRun, savedMeta.SavedRunPath
		saved, err := snapshots.LoadRun(opts.WorkDir, id)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved.Tests).To(HaveExactElements(HaveField("File", "a.fixture.yaml"), HaveField("File", "b.fixture.yaml")))
		Expect(path).To(Equal(filepath.Join(opts.WorkDir, snapshots.Dir, id+".json")))
		Expect(path).To(BeAnExistingFile())
		Expect(saved.Tests[0].Inherited).To(BeTrue())
		Expect(saved.Tests[1].Inherited).To(BeFalse())
	})

	It("records only the fresh tests for a non-fixture rerun", func() {
		tests := []parsers.Test{{Framework: parsers.GoTest, Name: "TestFoo", Passed: true}}

		meta, err := saveRerun(nil, finishedRun{Opts: opts, Tests: tests, Started: time.Now()}, testui.RerunMergeOptions{})
		Expect(err).NotTo(HaveOccurred())
		saved, err := snapshots.LoadRun(opts.WorkDir, meta.SavedRun)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved.Tests).To(Equal(tests))
	})
})
