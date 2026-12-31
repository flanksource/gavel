package main

import (
	"bytes"
	"errors"
	"regexp"
	"time"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	clickytext "github.com/flanksource/clicky/text"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/builder/workspace"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// plainLines runs work without progress display and returns the lines it logs.
func plainLines(work func()) []string {
	previous, output := clicky.Flags.NoProgress, logger.GetOutput()
	defer func() { clicky.Flags.NoProgress = previous; logger.SetOutput(output) }()
	var log bytes.Buffer
	clicky.Flags.NoProgress = true
	logger.SetOutput(&log)
	work()
	var lines []string
	for _, line := range regexp.MustCompile(`(?m) INF (.*)$`).FindAllStringSubmatch(clickytext.StripANSI(log.String()), -1) {
		lines = append(lines, line[1])
	}
	return lines
}

var _ = Describe("the state of remote work", func() {
	step := func(name string) *clickytask.Step {
		GinkgoHelper()
		step := clicky.StartGroup[remoteJobResult](testui.TestTaskGroupName, clickytask.WithNoRender()).StartStep(name)
		DeferCleanup(func() { step.Finish(nil); clicky.ClearGlobalTasks() })
		return step
	}

	It("says each change once, in a line, on the task and on the page", func() {
		server, shown := testui.NewServer(), step("remote:builder")
		o := &remoteOffload{ui: server}
		progress := o.progress(&remoteJob{runner: "builder", job: job.Job{Kind: job.KindTest, Frameworks: []string{"go test", "ginkgo"}}}, shown.Task(), nil)
		var states []testui.RemoteWork
		queue := func(ahead int) remote.Phase {
			return remote.Phase{Name: remote.PhaseQueue, Queue: &workspace.Queue{Ahead: ahead, Limit: 2}}
		}
		lines := plainLines(func() {
			for _, phase := range []remote.Phase{{Name: remote.PhaseConnect}, {Name: remote.PhaseSync}, queue(1), queue(1), queue(0), {Name: remote.PhasePrepare},
				{Name: remote.PhaseRunning}, {Name: remote.PhaseResult}, {Name: remote.PhaseShutdown}} {
				progress.onPhase(phase, func() {})
				states = append(states, server.Snapshot().Status.RemoteWork...)
			}
			progress.running(3, 18)
			Expect(clickytask.SnapshotTask(shown.Task(), nil).Description).To(Equal("Running on builder"), "its progress has the counts")
			progress.status.end(nil)
		})
		Expect(lines).To(Equal([]string{"Connecting to builder (go test, ginkgo)", "Sending your changes to builder (go test, ginkgo)",
			"Waiting for builder: 2 of 2 slots busy, 1 ahead of you (go test, ginkgo)", "Waiting for builder: 2 of 2 slots busy, you're next (go test, ginkgo)",
			"Preparing the workspace on builder (go test, ginkgo)", "Running on builder (go test, ginkgo)", "Finished on builder (go test, ginkgo)"}))
		Expect(states[3]).To(Equal(testui.RemoteWork{ID: "builder/test", Runner: "builder", Kind: "test", State: testui.RemoteQueued, Since: states[2].Since,
			Message: "Waiting for builder: 2 of 2 slots busy, 1 ahead of you", Queue: &workspace.Queue{Ahead: 1, Limit: 2}}))
		Expect(states[4].Since).To(Equal(states[2].Since), "it is still the same wait")

		saved := testui.Snapshot{Metadata: &testui.SnapshotMetadata{}}
		o.attachRemoteRuns(&saved)
		Expect(saved.Status.RemoteWork).To(HaveExactElements(And(HaveField("State", testui.RemoteDone), HaveField("Queue", BeNil()))))
		Expect(server.Snapshot().Status.RemoteWork).To(Equal(saved.Status.RemoteWork))
	})

	It("shows each step of a long preparation, and logs only one now and then", func() {
		server, shown := testui.NewServer(), step("remote:builder")
		progress := (&remoteOffload{ui: server}).progress(&remoteJob{runner: "builder", job: job.Job{Kind: job.KindTest}}, shown.Task(), nil)
		preparing := func(detail string) {
			progress.onPhase(remote.Phase{Name: remote.PhasePrepare, Detail: detail}, func() {})
		}
		lines := plainLines(func() {
			preparing("layer 1")
			preparing("layer 2")
			Expect(server.Snapshot().Status.RemoteWork).To(HaveExactElements(HaveField("Message", "Preparing the workspace on builder: layer 2")))
			progress.status.saidPreparing = time.Now().Add(-sayPreparingEvery)
			preparing("layer 3")
			progress.onPhase(remote.Phase{Name: remote.PhaseRunning}, func() {})
		})
		Expect(lines).To(HaveExactElements(ContainSubstring("layer 1"), ContainSubstring("layer 3"), ContainSubstring("Running on builder")))
	})

	It("tells how long a run waited for a slot, of the work that waited longest", func() {
		o := &remoteOffload{}
		Expect(o.waitedFor()).To(BeEmpty())
		wait := func(runner string, waits ...time.Duration) {
			progress := o.progress(&remoteJob{runner: runner, job: job.Job{Kind: job.KindTest}}, step("job").Task(), nil)
			for _, waited := range waits {
				progress.onPhase(remote.Phase{Name: remote.PhaseQueue}, func() {})
				progress.status.work.Since = time.Now().Add(-waited)
				progress.onPhase(remote.Phase{Name: remote.PhasePrepare}, func() {})
			}
		}
		wait("other", 200*time.Millisecond)
		Expect(o.waitedFor()).To(BeEmpty(), "every job is queued for a moment")
		wait("builder", time.Minute, 61*time.Second)
		wait("other", 90*time.Second)
		Expect(o.waitedFor()).To(Equal("2m1s of it waiting for a free slot on builder"))
		Expect((*remoteOffload)(nil).waitedFor()).To(BeEmpty())
	})

	DescribeTable("ends work", func(err error, want []string) {
		o := &remoteOffload{}
		progress := o.progress(&remoteJob{runner: "builder", job: job.Job{Kind: job.KindTest}}, step("job").Task(), nil)
		progress.onPhase(remote.Phase{Name: remote.PhaseRunning}, func() {})
		progress.status.end(err)
		var states []string
		for _, work := range o.remoteWork() {
			states = append(states, work.State)
		}
		Expect(states).To(Equal(want))
	},
		Entry("that is done", nil, []string{testui.RemoteDone}),
		Entry("that failed", errors.New("push rejected"), []string{testui.RemoteFailed}),
		Entry("some of which the runner cannot do", &router.UnfitError{Err: errors.New("no ruff")}, []string{testui.RemoteDone}),
		Entry("that did not start for lack of a slot, which is placed again", router.ErrBusy, nil),
	)

	It("keeps a runner's log lines free of terminal codes in its task", func() {
		previous := clicky.Flags.NoProgress
		clicky.Flags.NoProgress = false
		DeferCleanup(func() { clicky.Flags.NoProgress = previous })
		shown := step("builder · 18 packages")
		log := newRemoteLog(shown.Task(), "builder")
		_, err := log.Write([]byte("\x1b[2m06:07:58.822\x1b[0m \x1b[92mINF\x1b[0m Downgraded go test parallelism\n"))
		Expect(err).NotTo(HaveOccurred())
		Expect(clickytask.SnapshotTask(shown.Task(), nil).Logs).To(HaveExactElements(HaveField("Message", "06:07:58.822 INF Downgraded go test parallelism")))
	})
})

var _ = Describe("packages that a runner was given", func() {
	const root = "/work/app"
	pending := func(path string, framework parsers.Framework) parsers.Test {
		return parsers.Test{Name: path, PackagePath: path, WorkDir: root + "/svc", Framework: framework, Pending: true}
	}
	local := parsers.Test{Name: "TestHere", PackagePath: "./here", WorkDir: root + "/svc", Framework: parsers.GoTest, Passed: true}
	batch := []parsers.Test{{Name: "svc", WorkDir: root + "/svc", Pending: true, Children: []parsers.Test{
		local, pending("./git", parsers.GoTest), pending("./git", parsers.Ginkgo), pending("./todo", parsers.GoTest), pending("./todo", parsers.Vitest)}}}
	shard := router.Shard{Units: []router.Unit{{Kind: job.KindTest, Name: "go test+ginkgo", Path: "svc/git"}, {Kind: job.KindTest, Name: "go test", Path: "svc/todo"}}}
	// shown are the leaves of the page by the node they are under.
	shown := func() map[string][]string {
		leaves := map[string][]string{}
		for _, node := range extraTests.merge(batch) {
			for _, leaf := range collectLeaves([]parsers.Test{node}, func(parsers.Test) bool { return true }) {
				leaves[node.Name] = append(leaves[node.Name], leaf.Name)
			}
		}
		return leaves
	}

	BeforeEach(func() {
		extraTests.reset()
		DeferCleanup(extraTests.reset)
		extraTests.setRemote(remoteTests{runner: "builder", part: "shard-1", packages: shardPackages(shard, root), root: root})
	})

	It("move under it, each until the runner shows tests of it, and all once it is done", func() {
		Expect(shown()).To(Equal(map[string][]string{"svc": {"TestHere", "./todo"}, "remote:builder": {"./git", "./git", "./todo"}}))

		git := parsers.Test{Name: "TestGit", PackagePath: "./git", WorkDir: root + "/svc", Framework: parsers.GoTest, Running: true}
		extraTests.setRemote(remoteTests{runner: "builder", part: "shard-1", tests: []parsers.Test{git}})
		Expect(shown()).To(Equal(map[string][]string{"svc": {"TestHere", "./todo"}, "remote:builder": {"TestGit", "./todo"}}))

		extraTests.setRemote(remoteTests{runner: "builder", part: "shard-1", tests: []parsers.Test{git}, settled: true})
		Expect(shown()).To(Equal(map[string][]string{"svc": {"TestHere", "./todo"}, "remote:builder": {"TestGit"}}))
		Expect(batch[0].Children).To(HaveLen(5), "the run's own tests are left as they are")
	})

	It("come back when the runner does not take them", func() {
		extraTests.dropRemote("builder", "shard-1")
		Expect(extraTests.merge(batch)).To(Equal(batch))
	})
})
