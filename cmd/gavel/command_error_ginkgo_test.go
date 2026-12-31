package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/task"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/remote/job"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("command error reporting", func() {
	It("prints a failed test command once and exits one", func() {
		missing := filepath.Join(GinkgoT().TempDir(), "missing")
		cmd := exec.Command(os.Args[0], "-test.run=^TestLintUIChild$", "--", "test", "--work-dir", missing)
		cmd.Env = append(os.Environ(), "GAVEL_LINT_UI_CHILD=1")
		out, err := cmd.CombinedOutput()
		Expect(err).To(HaveOccurred())
		Expect(cmd.ProcessState.ExitCode()).To(Equal(1))
		Expect(strings.Count(string(out), "working directory "+missing)).To(Equal(1), string(out))
	})

	It("keeps the remote failure in the task and prints unrelated errors separately", func() {
		DeferCleanup(task.SetNoRender, task.IsNoRender())
		task.SetNoRender(false)
		DeferCleanup(func(old bool) { clicky.Flags.NoProgress = old }, clicky.Flags.NoProgress)
		clicky.Flags.NoProgress = false
		group := clicky.StartGroup[remoteJobResult]("remote failure")
		failure := errors.New("prepare toolchains .: exit status 1")
		j := &remoteJob{runner: "builder", job: job.Job{Frameworks: []string{"go test"}}}
		j.task = group.Add(j.label(), func(_ commonsContext.Context, t *task.Task) (remoteJobResult, error) {
			t.Errorf("go: workspace version too old")
			return remoteJobResult{}, j.failure(failure)
		}, task.WithRetryConfig(task.RetryConfig{Retryable: func(error) bool { return false }}))
		offload := &remoteOffload{jobs: []*remoteJob{j}}
		err := offload.mergeFinal(offloadMerge{})
		Expect(errors.Is(err, failure)).To(BeTrue())
		Expect(task.SnapshotTask(j.task.Task, group.Group).Logs).To(HaveExactElements(
			HaveField("Message", "go: workspace version too old"), HaveField("Message", "remote:builder (go test): "+failure.Error())))
		var output strings.Builder
		printCommandError(&output, errors.Join(err, errors.New("local failure")))
		Expect(output.String()).To(Equal("local failure\n"))
	})

	DescribeTable("prints the runner failure when the task is hidden", func(noProgress, noRender bool) {
		DeferCleanup(task.SetNoRender, task.IsNoRender())
		task.SetNoRender(noRender)
		DeferCleanup(func(old bool) { clicky.Flags.NoProgress = old }, clicky.Flags.NoProgress)
		clicky.Flags.NoProgress = noProgress
		j := remoteJob{runner: "builder", job: job.Job{Linters: []string{"ruff"}}}
		var output strings.Builder
		printCommandError(&output, j.failure(errors.New("connection lost")))
		Expect(output.String()).To(Equal("remote:builder (ruff): connection lost\n"))
	}, Entry("plain runner logs", true, false), Entry("task rendering disabled", false, true))

	It("keeps both failures visible when the result pipe cannot deliver the snapshot", func() {
		writer, err := os.Open(os.DevNull)
		Expect(err).NotTo(HaveOccurred())
		failure := errors.New("prepare toolchains failed")
		err = emitFailure(&resultPipe{file: writer}, &testui.Snapshot{Error: failure.Error()}, nil, failure)
		var output strings.Builder
		printCommandError(&output, err)
		Expect(output.String()).To(And(ContainSubstring(failure.Error()), ContainSubstring("--result-fd")))
	})
})
