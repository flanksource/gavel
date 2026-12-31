package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"time"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/traces"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("remote offload", func() {
	It("flattens nested task rows without retaining unprefixed or stoppable children", func() {
		parent := parsers.Test{Name: "compile", TaskID: "parent", CanStop: true, Children: []parsers.Test{
			{Children: []parsers.Test{{Name: "link", TaskID: "child", CanStop: true}}},
		}}
		Expect(remoteTaskRows("run", parent)).To(Equal([]parsers.Test{
			{Name: "compile", TaskID: "run:parent"}, {Name: "link", TaskID: "run:child"},
		}))
	})

	It("settles an observed task that fails in the final snapshot and clears its live row", func() {
		previous := clicky.Flags.NoProgress
		clicky.Flags.NoProgress = false
		DeferCleanup(func() { clicky.Flags.NoProgress = previous })
		const id = "000000000000000000000001"
		job := &remoteJob{view: testui.RemoteRunRef{ID: id, Runner: "builder", Kind: job.KindTest, URL: "https://builder.example" + remote.HTTPRunPrefix + id}}
		progress := &jobProgress{job: job, token: "fixture-token"}
		DeferCleanup(progress.finishRemoteTasks, false)
		offload := &remoteOffload{ui: testui.NewServer()}
		offload.publishRemoteView(progress, &testui.Snapshot{Status: testui.SnapshotStatus{Running: true},
			Tests: []parsers.Test{{Framework: "task", TaskID: "compile", Running: true}}})
		Expect(offload.ui.Snapshot().Status.RemoteTasks).To(HaveLen(1))
		offload.publishRemoteView(progress, &testui.Snapshot{
			Tests: []parsers.Test{{Framework: "task", TaskID: "compile", Failed: true}}})
		progress.finishRemoteTasks(false)
		Expect(progress.children[id+":compile"].Task().Status()).To(Equal(clickytask.StatusFailed))
		Expect(offload.ui.Snapshot().Status.RemoteTasks).To(BeEmpty())
	})

	It("unions HTTPS builder task and process sources without adding test results", func() {
		server := testui.NewServer()
		offload := &remoteOffload{ui: server}
		ids := []string{"000000000000000000000001", "000000000000000000000002"}
		for i, id := range ids {
			kind := []string{job.KindTest, job.KindLint}[i]
			job := &remoteJob{view: testui.RemoteRunRef{ID: id, Runner: "builder", Kind: kind, URL: "https://builder.example" + remote.HTTPRunPrefix + id}}
			progress := &jobProgress{job: job, token: "fixture-token"}
			offload.publishRemoteView(progress, &testui.Snapshot{
				Status: testui.SnapshotStatus{Running: true, Traces: &testui.TracesStatus{ProcessRun: "same-run-id", Process: &traces.ProcessRefs{}}},
				Tests:  []parsers.Test{{Framework: "task", TaskID: "task-1", Name: "compile", Passed: true, CanStop: true}},
			})
		}
		snapshot := server.Snapshot()
		Expect(snapshot.Tests).To(BeEmpty())
		Expect(snapshot.Status.RemoteTasks).To(HaveExactElements(
			HaveField("Children", ConsistOf(SatisfyAll(HaveField("TaskID", ids[1]+":task-1"), HaveField("CanStop", false)))),
			HaveField("Children", ConsistOf(SatisfyAll(HaveField("TaskID", ids[0]+":task-1"), HaveField("CanStop", false)))),
		))
		Expect(snapshot.Status.Traces.ProcessSources).To(HaveExactElements(
			SatisfyAll(HaveField("Run", "remote-"+ids[1]), HaveField("Label", "builder · lint")),
			SatisfyAll(HaveField("Run", "remote-"+ids[0]), HaveField("Label", "builder · test")),
		))
	})

	builder := verify.RemoteRunner{SSH: &verify.SSHRunner{URL: "ssh://builder.lan:2222/acme/app"}}
	cfg := verify.RemoteConfig{
		Runners: map[string]verify.RemoteRunner{"builder": builder},
		Rules:   []verify.RemoteRule{{Runner: "builder", Frameworks: []string{"go"}, Linters: []string{"golangci-lint"}}},
		Env:     verify.RemoteEnv{Set: map[string]string{"AWS_REGION": "eu-west-1"}},
	}
	plan := func(frameworks, linterNames []string) *remoteOffload {
		o, err := planOffload(offloadRequest{Config: cfg, GitRoot: "/work/app", Frameworks: frameworks, Linters: linterNames,
			Changed: []string{"pkg/a.go"},
			TestJob: job.Job{Tags: []string{"integration"}, Timeout: "20m0s", Paths: []string{"pkg/sub"}, Focus: "TestAdd"},
			LintJob: job.Job{Tags: []string{"integration"}, Timeout: "5m"}})
		Expect(err).NotTo(HaveOccurred())
		return o
	}

	It("sends one job per kind, each with its own selectors, and keeps the unassigned frameworks and linters local", func() {
		o := plan([]string{"go test", "vitest"}, []string{"golangci-lint", "eslint"})
		env := map[string]string{"AWS_REGION": "eu-west-1"} // the runner's environment travels in each job, not a push option
		Expect(o.jobs).To(Equal([]*remoteJob{
			{runner: "builder", job: job.Job{Kind: job.KindTest, Frameworks: []string{"go test"},
				Tags: []string{"integration"}, ChangedFiles: []string{"pkg/a.go"}, Timeout: "20m0s", Paths: []string{"pkg/sub"}, Focus: "TestAdd", Env: env}},
			{runner: "builder", job: job.Job{Kind: job.KindLint, Linters: []string{"golangci-lint"},
				Tags: []string{"integration"}, ChangedFiles: []string{"pkg/a.go"}, Timeout: "5m", Env: env}},
		}))
		Expect([][]string{o.localFrameworks, o.localLinters}).To(Equal([][]string{{"vitest"}, {"eslint"}}))
	})

	It("plans nothing when no rule claims a detected framework or linter", func() {
		Expect(plan([]string{"jest"}, []string{"eslint"})).To(BeNil())
	})

	DescribeTable("skips a local share only when everything detected for it runs remotely",
		func(frameworks, linterNames []string, wantSkipTests, wantSkipLint bool) {
			o := plan(frameworks, linterNames)
			Expect([]bool{o.skipsLocalTests(), o.skipsLocalLint()}).To(Equal([]bool{wantSkipTests, wantSkipLint}))
		},
		Entry("every framework and linter remote", []string{"go test"}, []string{"golangci-lint"}, true, true),
		Entry("no framework detected, so none offloaded", nil, []string{"golangci-lint"}, false, true),
		Entry("a framework and a linter left local", []string{"go test", "vitest"}, []string{"golangci-lint", "eslint"}, false, false),
	)

	It("runs no local tests, instead of every test, when every framework runs remotely", func() {
		updates := make(chan []parsers.Test, 1)
		// A missing work dir makes testrunner.Run fail, so reaching it fails the spec.
		result, err := plan([]string{"go test"}, nil).runLocalTests(testrunner.RunOptions{WorkDir: "/nonexistent/gavel-offload", Updates: updates})
		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(Equal([]parsers.Test{}))
		Expect(updates).To(BeClosed())
	})

	Describe("--failed", func() {
		goFailure := parsers.Test{Name: "TestAdd", PackagePath: "./pkg", Framework: parsers.GoTest, Failed: true}
		webFailure := parsers.Test{Name: "renders map", PackagePath: "./web", Framework: parsers.Vitest, Failed: true}
		planFailed := func(failed map[parsers.Framework][]parsers.Test) *remoteOffload {
			o, err := planOffload(offloadRequest{Config: cfg, GitRoot: "/work/app", Frameworks: []string{"go test", "vitest"}, Failed: failed})
			Expect(err).NotTo(HaveOccurred())
			return o
		}

		DescribeTable("sends each test job only the failed tests of its own frameworks",
			func(failed map[parsers.Framework][]parsers.Test, want []parsers.Test) {
				var got []parsers.Test
				for _, j := range planFailed(failed).jobs {
					got = append(got, decodeFailed(j.job.Failed)...)
				}
				Expect(got).To(Equal(want))
			},
			Entry("mixed: the go failure goes remote, the vitest one stays local",
				map[parsers.Framework][]parsers.Test{parsers.GoTest: {goFailure}, parsers.Vitest: {webFailure}}, []parsers.Test{goFailure}),
			Entry("remote-only", map[parsers.Framework][]parsers.Test{parsers.GoTest: {goFailure}}, []parsers.Test{goFailure}),
			Entry("local-only", map[parsers.Framework][]parsers.Test{parsers.Vitest: {webFailure}}, nil),
			Entry("none", map[parsers.Framework][]parsers.Test{}, nil),
		)

		It("does not start a remote test job with no failures to re-run, and still keeps its frameworks off the local share", func() {
			o := planFailed(map[parsers.Framework][]parsers.Test{parsers.Vitest: {webFailure}})
			Expect([]any{o.jobs, o.remoteFrameworks(), o.localFrameworks}).To(Equal([]any{[]*remoteJob(nil), []string{"go test"}, []string{"vitest"}}))
		})
	})

	It("wraps a runner's tests under remote:<runner>, dropping the remote UI's live task pseudo-tests", func() {
		pkg := parsers.Test{Name: "pkg/a", Failed: true, Children: []parsers.Test{{Name: "TestA", Passed: true}, {Name: "TestB", Failed: true}}}
		task := parsers.Test{Name: testui.TestTaskGroupName, Framework: parsers.Framework("task"), Pending: true}
		Expect(remoteTestTree("builder", []parsers.Test{pkg, task})).To(Equal(parsers.Test{
			Name: "remote:builder", Package: "remote:builder", Failed: true, Children: []parsers.Test{pkg},
		}))
	})

	It("prepends hooks, then each runner's latest tree, to every update batch", func() {
		extraTests.reset()
		DeferCleanup(extraTests.reset)
		extraTests.appendRunningHook("pre", "deps", "make deps")
		extraTests.setRemote(remoteTests{runner: "builder", tests: []parsers.Test{{Name: "A", Pending: true}}})
		extraTests.setRemote(remoteTests{runner: "builder", tests: []parsers.Test{{Name: "A", Passed: true}}})
		merged := extraTests.merge([]parsers.Test{{Name: "TestLocal", Passed: true}})
		Expect(merged).To(Equal([]parsers.Test{
			{Name: "deps", Package: "hook:pre", Framework: parsers.Framework("hook"), Command: "make deps", Pending: true},
			remoteTestTree("builder", []parsers.Test{{Name: "A", Passed: true}}),
			{Name: "TestLocal", Passed: true},
		}))
	})

	It("re-sends the last local batch on remote updates and closes once local and remote both finished", func() {
		o := &remoteOffload{pokes: make(chan struct{}, 1), finished: make(chan struct{})}
		downstream := make(chan []parsers.Test, 8)
		in := o.relay(downstream)
		batch := []parsers.Test{{Name: "TestLocal", Passed: true}}
		in <- batch
		Eventually(downstream).Should(Receive(Equal(batch)))
		close(in)
		o.pokes <- struct{}{}
		Eventually(downstream).Should(Receive(Equal(batch)))
		Consistently(downstream, 100*time.Millisecond).ShouldNot(BeClosed())
		close(o.finished)
		Eventually(downstream).Should(Receive(Equal(batch)))
		Eventually(downstream).Should(BeClosed())
	})

	It("goes on with the live progress when the builder ends its stream before the job", func() {
		pause := watchPause
		watchPause = time.Millisecond
		DeferCleanup(func() { watchPause = pause })
		var asked atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			n := asked.Add(1)
			fmt.Fprintf(w, "data: {\"lint\":[%s]}\n\n", strings.TrimSuffix(strings.Repeat(`{"linter":"golangci-lint","success":true},`, int(n)), ","))
			if n == 3 {
				fmt.Fprint(w, "event: done\ndata: {}\n\n")
			}
		}))
		DeferCleanup(server.Close)
		clicky.StartTask("watch", func(_ commonsContext.Context, t *clickytask.Task) (any, error) {
			o := &remoteOffload{}
			o.watch(context.Background(), o.progress(&remoteJob{runner: "builder", job: job.Job{Kind: job.KindLint}}, t, nil), runner.UI{URL: server.URL, Client: server.Client()})
			return nil, nil
		})
		Eventually(asked.Load, "10s").Should(Equal(int32(3)))
		Consistently(asked.Load, "100ms").Should(Equal(int32(3)), "a stream that is done is not asked for again")
	})

	DescribeTable("checks a runner's final result",
		func(j job.Job, result remoteJobResult, wantErr string) {
			err := checkRemoteResult(j, result)
			if wantErr == "" {
				Expect(err).NotTo(HaveOccurred())
				return
			}
			Expect(err).To(MatchError(ContainSubstring(wantErr)))
		},
		Entry("failing tests with a non-zero exit", job.Job{Kind: job.KindTest},
			remoteJobResult{snapshot: &testui.Snapshot{Tests: []parsers.Test{{Name: "TestB", Failed: true}}}, exitCode: 1}, ""),
		Entry("a run error", job.Job{Kind: job.KindTest},
			remoteJobResult{snapshot: &testui.Snapshot{Error: "go: cannot find main module"}, exitCode: 1}, "cannot find main module"),
		Entry("a non-zero exit with nothing failing", job.Job{Kind: job.KindTest},
			remoteJobResult{snapshot: &testui.Snapshot{Tests: []parsers.Test{{Name: "TestA", Passed: true}}}, exitCode: 2}, "exited 2 without a failing result"),
		Entry("no tests for a whole-framework job", job.Job{Kind: job.KindTest},
			remoteJobResult{snapshot: &testui.Snapshot{}, exitCode: 1}, "ran no tests"),
		Entry("no tests for a change-selected job", job.Job{Kind: job.KindTest, ChangedFiles: []string{"README.md"}},
			remoteJobResult{snapshot: &testui.Snapshot{}}, ""),
	)

	It("folds remote results into the local run and fails it naming a runner that could not run", func() {
		DeferCleanup(func() { exitCode = 0 })
		noRetry := clickytask.WithRetryConfig(clickytask.RetryConfig{Retryable: func(error) bool { return false }})
		group := clicky.StartGroup[remoteJobResult]("remote offload spec")
		finished := func(result remoteJobResult, err error) clickytask.TypedTask[remoteJobResult] {
			return group.Add("job", func(commonsContext.Context, *clickytask.Task) (remoteJobResult, error) { return result, err }, noRetry)
		}
		remoteTest := parsers.Test{Name: "TestRemote", Failed: true}
		violation := &linters.LinterResult{Linter: "golangci-lint", Violations: []models.Violation{{File: "pkg/a.go"}}}
		o := &remoteOffload{jobs: []*remoteJob{
			{runner: "builder", job: job.Job{Kind: job.KindTest},
				task: finished(remoteJobResult{snapshot: &testui.Snapshot{Tests: []parsers.Test{remoteTest}}, exitCode: 1}, nil)},
			{runner: "builder", job: job.Job{Kind: job.KindLint},
				task: finished(remoteJobResult{snapshot: &testui.Snapshot{Lint: []*linters.LinterResult{violation}}}, nil)},
			{runner: "mac", job: job.Job{Kind: job.KindTest}, task: finished(remoteJobResult{}, errors.New("remote:mac (go test): host key mismatch"))},
		}}
		local := parsers.Test{Name: "TestLocal", Passed: true}
		var result any = []parsers.Test{local}
		summary := parsers.TestSummary{Total: 1, Passed: 1}
		var lint []*linters.LinterResult

		err := o.mergeFinal(offloadMerge{Result: &result, Summary: &summary, Lint: &lint})

		Expect(err).To(MatchError(ContainSubstring("remote:mac (go test): host key mismatch")))
		Expect(result).To(Equal([]parsers.Test{
			{Name: "remote:builder", Package: "remote:builder", Failed: true, Children: []parsers.Test{remoteTest}}, local,
		}))
		Expect([]int{summary.Total, summary.Failed, summary.Passed}).To(Equal([]int{2, 1, 1}))
		Expect(lint).To(Equal([]*linters.LinterResult{violation}))
		Expect(exitCode).To(BeZero(), "the failing results decide it, once the baseline is applied")
	})

	DescribeTable("names a finished job's task by its counts, or by the phase it failed in",
		func(planned job.Job, snapshot *testui.Snapshot, failedIn string, want string) {
			j := &remoteJob{runner: "builder", job: planned}
			progress := &jobProgress{job: j}
			if failedIn != "" {
				progress.phase = remote.Phase{Name: failedIn}
				Expect(progress.failedName()).To(Equal(want))
				return
			}
			Expect(progress.outcomeName(snapshot)).To(Equal(want))
		},
		Entry("passing and failing tests", job.Job{Kind: job.KindTest, Frameworks: []string{"go test"}},
			&testui.Snapshot{Tests: []parsers.Test{{Name: "pkg", Children: []parsers.Test{{Name: "A", Passed: true}, {Name: "B", Failed: true}, {Name: "C", Passed: true}}}}},
			"", "remote:builder (go test) 2/3 ✗1"),
		Entry("every test passing", job.Job{Kind: job.KindTest, Frameworks: []string{"go test"}},
			&testui.Snapshot{Tests: []parsers.Test{{Name: "A", Passed: true}}}, "", "remote:builder (go test) 1/1"),
		Entry("lint violations", job.Job{Kind: job.KindLint, Linters: []string{"golangci-lint"}},
			&testui.Snapshot{Lint: []*linters.LinterResult{{Linter: "golangci-lint", Violations: []models.Violation{{File: "a.go"}, {File: "b.go"}}}}},
			"", "remote:builder (golangci-lint) 2 violations"),
		Entry("a push that failed", job.Job{Kind: job.KindTest, Frameworks: []string{"go test"}}, nil, remote.PhasePush,
			"remote:builder (go test) ✗ push failed"),
	)

	It("rewrites the runner's checkout paths to the local git root", func() {
		snapshot := &testui.Snapshot{
			Git: &testui.SnapshotGit{Root: "/tmp/gavel-run-1/src"},
			Tests: []parsers.Test{{Name: "pkg", WorkDir: "/tmp/gavel-run-1/src",
				Children: []parsers.Test{{Name: "TestA", File: "/tmp/gavel-run-1/src/pkg/a_test.go"}}}},
			Lint: []*linters.LinterResult{{Linter: "golangci-lint", WorkDir: "/tmp/gavel-run-1/src/sub",
				Violations: []models.Violation{{File: "/tmp/gavel-run-1/src/sub/x.go"}, {File: "/tmp/gavel-run-1/srcx/y.go"}, {File: "rel.go"}}}},
		}
		rebaseRemotePaths(snapshot, "/work/app")
		Expect(snapshot.Tests).To(Equal([]parsers.Test{{Name: "pkg", WorkDir: "/work/app",
			Children: []parsers.Test{{Name: "TestA", File: "/work/app/pkg/a_test.go"}}}}))
		Expect(snapshot.Lint[0].WorkDir).To(Equal("/work/app/sub"))
		Expect(snapshot.Lint[0].Violations).To(Equal([]models.Violation{{File: "/work/app/sub/x.go"}, {File: "/tmp/gavel-run-1/srcx/y.go"}, {File: "rel.go"}}))
	})
})
