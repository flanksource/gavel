package main

import (
	"context"
	"errors"
	"io"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Remote Git push task", func() {
	var progress *jobProgress
	var runContext context.Context
	var cancelRun context.CancelFunc

	BeforeEach(func() {
		DeferCleanup(func(previous bool) { clicky.Flags.NoProgress = previous }, clicky.Flags.NoProgress)
		clicky.Flags.NoProgress = false
		group := clicky.StartGroup[struct{}](testui.LintTaskGroupName)
		parent := group.StartStep("remote job")
		DeferCleanup(func() { parent.Finish(nil) })
		runContext, cancelRun = context.WithCancel(GinkgoT().Context())
		DeferCleanup(cancelRun)
		progress = &jobProgress{group: group.Group, task: parent.Task(), job: &remoteJob{runner: "builder", job: job.Job{Kind: job.KindLint, Linters: []string{"yaml"}}}}
		DeferCleanup(progress.cancelTesters)
		DeferCleanup(func() { progress.finishPush(nil) })
	})

	It("plans the main and linked pushes and streams progress and diagnostics to the active repo", func() {
		g := &gitSyncProgress{runner: "builder", group: progress.group, cancel: cancelRun}
		g.Plan([]string{"acme/app", "acme/lib", "acme/other"})
		defer g.cancelPending()
		Expect(g.steps).To(HaveLen(3))
		first, second, last := g.steps[0].Task(), g.steps[1].Task(), g.steps[2].Task()
		Expect(second.Name()).To(ContainSubstring("acme/lib"))
		Expect(g.Push("acme/app", func(out io.Writer) error {
			_, err := io.WriteString(out, "Writing objects: 50% (1/2)\rremote: accepted\n")
			Expect(clickytask.SnapshotTask(first, progress.group)).To(SatisfyAll(
				HaveField("Progress", 1), HaveField("MaxValue", 2), HaveField("Logs", ContainElement(HaveField("Message", "remote: accepted")))))
			Expect(second.Status()).To(Equal(clickytask.StatusPending))
			return err
		})).To(Succeed())
		Expect(first.Status()).To(Equal(clickytask.StatusSuccess))
		Expect(first.Description()).To(BeEmpty())
		Expect(clickytask.SnapshotTask(first, progress.group).MaxValue).To(BeZero())
		Expect(g.Push("acme/lib", func(out io.Writer) error {
			_, err := io.WriteString(out, "remote: error: rejected")
			return errors.Join(err, errors.New("push failed"))
		})).To(MatchError("push failed"))
		g.cancelPending()
		Expect(second.Status()).To(Equal(clickytask.StatusFailed))
		Expect(clickytask.SnapshotTask(second, progress.group).Logs).To(ContainElement(HaveField("Level", "error")))
		Expect(last.Status()).To(Equal(clickytask.StatusCancelled))
	})

	It("updates a single git push step and leaves ordinary diagnostics in the log stream", func() {
		progress.onPhase(remote.Phase{Name: remote.PhasePush}, cancelRun)
		Expect(progress.push).NotTo(BeNil())
		step := progress.push.Task()
		Expect(step.Name()).To(Equal("git push · builder (lint)"))

		Expect(progress.updatePush("  Enumerating objects: 8, done.  ")).To(BeTrue())
		Expect(clickytask.SnapshotTask(step, progress.group)).To(SatisfyAll(
			HaveField("Description", "Enumerating objects: 8, done."), HaveField("MaxValue", 0)))
		Expect(progress.updatePush("Writing objects:  25% (2/8), 1.25 MiB | 5.00 MiB/s")).To(BeTrue())
		Expect(clickytask.SnapshotTask(step, progress.group)).To(SatisfyAll(
			HaveField("Description", HaveSuffix("1.25 MiB | 5.00 MiB/s")), HaveField("Progress", 2), HaveField("MaxValue", 8)))
		Expect(progress.updatePush("remote: Resolving deltas: 50% (1/2)")).To(BeTrue())
		Expect(clickytask.SnapshotTask(step, progress.group)).To(SatisfyAll(
			HaveField("Description", "Resolving deltas: 50% (1/2)"), HaveField("Progress", 1), HaveField("MaxValue", 2)))
		Expect(testui.NewServer().Snapshot().Tests).To(ContainElement(HaveField("Children", ContainElement(SatisfyAll(
			HaveField("TaskID", step.ID()), HaveField("Message", "Resolving deltas: 50% (1/2)"),
			HaveField("Progress", &parsers.TestProgress{Phase: "Resolving deltas: 50% (1/2)", Done: 1, Total: 2}),
		)))))
		Expect(progress.updatePush("remote: error: permission denied")).To(BeFalse())
		Expect(progress.group.GetTasks()).To(HaveLen(2))

		progress.onPhase(remote.Phase{Name: remote.PhaseRunning}, cancelRun)
		Expect(clickytask.SnapshotTask(step, progress.group)).To(SatisfyAll(
			HaveField("Description", "Waiting for remote job"), HaveField("MaxValue", 0), HaveField("Status", string(clickytask.StatusRunning))))
		progress.finishPush(nil)
		Expect(step.Status()).To(Equal(clickytask.StatusSuccess))
		Consistently(runContext.Done()).ShouldNot(BeClosed())
	})

	DescribeTable("ends the push step on failure or cancellation", func(err error, status clickytask.Status) {
		progress.onPhase(remote.Phase{Name: remote.PhasePush}, cancelRun)
		Expect(progress.push).NotTo(BeNil())
		progress.finishPush(err)
		Expect(clickytask.SnapshotTask(progress.push.Task(), progress.group)).To(SatisfyAll(
			HaveField("Status", string(status)), HaveField("Error", err.Error())))
	},
		Entry("failed push", errors.New("push rejected"), clickytask.StatusFailed),
		Entry("canceled push", context.Canceled, clickytask.StatusCancelled),
	)

	It("cancels the in-flight remote run when its git push step is stopped", func() {
		progress.onPhase(remote.Phase{Name: remote.PhasePush}, cancelRun)
		Expect(progress.push).NotTo(BeNil())
		progress.push.Task().Cancel()
		Eventually(runContext.Done()).Should(BeClosed())
		progress.finishPush(runContext.Err())
		Expect(progress.push.Task().Status()).To(Equal(clickytask.StatusCancelled))
	})

	It("keeps raw progress available when progress display is off", func() {
		clicky.Flags.NoProgress = true
		progress.onPhase(remote.Phase{Name: remote.PhasePush}, cancelRun)
		Expect(progress.push).To(BeNil())
		Expect(progress.updatePush("Writing objects: 25% (2/8)")).To(BeFalse())
		Expect(progress.group.GetTasks()).To(HaveLen(1))
	})
})
