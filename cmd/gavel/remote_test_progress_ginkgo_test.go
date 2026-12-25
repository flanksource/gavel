package main

import (
	"context"
	"io"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Remote framework progress", func() {
	BeforeEach(func() {
		DeferCleanup(func(previous bool) { clicky.Flags.NoProgress = previous }, clicky.Flags.NoProgress)
		clicky.Flags.NoProgress = false
		extraTests.reset()
		DeferCleanup(extraTests.reset)
	})

	It("keeps the UI stream running across preparation until the test stream closes", func() {
		DeferCleanup(func(old *testui.Server) { uiServer = old }, uiServer)
		uiServer = testui.NewServer()
		uiServer.BeginRun("initial")
		Expect(reportStep("prepare", "toolchains .", "go version", io.Discard, func(io.Writer) error {
			Expect(uiServer.Snapshot().Status.Running).To(BeTrue())
			return nil
		})).To(Succeed())
		Expect(uiServer.Done()).To(BeFalse())
		updates := make(chan []parsers.Test, 1)
		updates <- []parsers.Test{{Framework: "ginkgo", Name: "example", Passed: true}}
		close(updates)
		Eventually(uiServer.StreamFrom(updates)).Should(BeClosed())
		Expect(uiServer.Done()).To(BeTrue())
	})

	It("plans each SSH tester, counts only its leaves and settles mixed results independently", func() {
		group := clicky.StartGroup[struct{}]("remote tests")
		parent := group.StartStep("remote job")
		DeferCleanup(func() { parent.Finish(nil) })
		p := &jobProgress{group: group.Group, task: parent.Task(), job: &remoteJob{runner: "builder",
			job: job.Job{Kind: job.KindTest, Frameworks: []string{"go test", "ginkgo", "vitest", "playwright"}}}}
		ctx, cancel := context.WithCancel(GinkgoT().Context())
		DeferCleanup(cancel)
		p.onPhase(remote.Phase{Name: remote.PhaseRunning}, cancel)
		DeferCleanup(p.cancelTesters)
		Expect(p.task.Name()).To(Equal("remote:builder (test)"))
		Expect(group.GetTasks()).To(HaveLen(5))
		o := &remoteOffload{ctx: ctx}
		snap := &testui.Snapshot{Tests: []parsers.Test{
			{Framework: "hook", Passed: true}, {Framework: "task", Running: true},
			{Framework: "go test", Children: []parsers.Test{{Passed: true}, {Running: true}}},
			{Framework: "ginkgo", Failed: true}, {Framework: "playwright", Pending: true},
		}}
		o.publish(p, snap)
		Expect(task.SnapshotTask(p.task, p.group)).To(SatisfyAll(HaveField("Progress", 2), HaveField("MaxValue", 4)))
		Expect(task.SnapshotTask(p.testers["go test"].Task(), p.group)).To(SatisfyAll(HaveField("Progress", 1), HaveField("MaxValue", 2)))
		Expect(p.testers["playwright"].Task().Status()).To(Equal(task.StatusPending))
		Expect(p.testers["ginkgo"].Task().Status()).To(Equal(task.StatusFailed))
		snap.Tests = append(snap.Tests, parsers.Test{Framework: "vitest", Pending: true, Children: []parsers.Test{{Passed: true}}})
		o.publish(p, snap)
		Expect(p.testers["vitest"].Task().Status()).To(Equal(task.StatusRunning))
		snap.Tests[2].Children[1] = parsers.Test{Passed: true}
		snap.Tests[4] = parsers.Test{Framework: "playwright", Skipped: true}
		snap.Tests[5] = parsers.Test{Framework: "vitest", Passed: true}
		o.publish(p, snap)
		p.finish(snap)
		Expect(p.testers["go test"].Task().Status()).To(Equal(task.StatusSuccess))
		Expect(p.testers["vitest"].Task().Status()).To(Equal(task.StatusSuccess))
		Expect(p.testers["ginkgo"].Task().Status()).To(Equal(task.StatusFailed))
		Expect(p.task.Name()).To(Equal("remote:builder (test) 3/5 ✗1"))
	})

	It("tracks each linter across workspaces and cancels only unfinished steps on disconnect", func() {
		group := clicky.StartGroup[struct{}]("remote lint")
		parent := group.StartStep("remote job")
		DeferCleanup(func() { parent.Finish(nil) })
		p := &jobProgress{group: group.Group, task: parent.Task(), job: &remoteJob{runner: "builder",
			job: job.Job{Kind: job.KindLint, Linters: []string{"eslint", "yaml"}}}}
		_, cancel := context.WithCancel(GinkgoT().Context())
		DeferCleanup(cancel)
		p.onPhase(remote.Phase{Name: remote.PhaseRunning}, cancel)
		DeferCleanup(p.cancelTesters)
		p.updateTesters(&testui.Snapshot{Lint: []*linters.LinterResult{
			{Linter: "eslint", WorkDir: "app", Success: true},
			{Linter: "eslint", WorkDir: "lib", Status: linters.LinterStatusRunning},
			{Linter: "yaml", Success: true},
		}}, false)
		Expect(task.SnapshotTask(p.testers["eslint"].Task(), p.group)).To(SatisfyAll(HaveField("Progress", 1), HaveField("MaxValue", 2)))
		p.cancelTesters()
		Expect(p.testers["eslint"].Task().Status()).To(Equal(task.StatusCancelled))
		Expect(p.testers["yaml"].Task().Status()).To(Equal(task.StatusSuccess))
	})
})
