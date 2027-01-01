package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote/job"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Preparation task tree", func() {
	BeforeEach(func() {
		DeferCleanup(func(old bool) { clicky.Flags.NoProgress = old }, clicky.Flags.NoProgress)
		clicky.Flags.NoProgress = false
	})

	It("schedules local work with the project queue visible and reports module progress", func(ctx SpecContext) {
		steps := []prepare.Step{
			{Name: "toolchains app", Project: "app"},
			{Name: "go generate app", Project: "app"},
			{Name: "toolchains web", Project: "web"},
		}
		var running []task.TaskSnapshot
		err := showPreparation(ctx, steps, func(ctx context.Context, report prepare.StepReporter) error {
			for i, step := range steps {
				if err := report(step, func(out io.Writer) error {
					if i == 1 {
						running = task.SnapshotByID(task.GroupFromContext(ctx).ID())
					}
					return nil
				}); err != nil {
					return err
				}
			}
			return nil
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(running).To(ContainElements(
			SatisfyAll(HaveField("Name", "Prepare"), HaveField("Description", "app 2/2"), HaveField("Progress", 1), HaveField("MaxValue", 3)),
			SatisfyAll(HaveField("Name", "app"), HaveField("Completed", 1), HaveField("Running", 1)),
			SatisfyAll(HaveField("Name", ContainSubstring("web · toolchains")), HaveField("Status", string(task.StatusPending))),
		))
	})

	It("streams pending, running and failed steps into the runner group without losing stderr", func(ctx SpecContext) {
		group := clicky.StartGroup[struct{}]("remote build")
		parent := group.StartStep("remote:builder")
		defer parent.Finish(nil)
		progress := &jobProgress{group: group.Group, task: parent.Task(), job: &remoteJob{runner: "builder"}}
		log := progress.runnerLog()
		defer log.Flush()
		steps := []prepare.Step{
			{Name: "toolchains .", Project: "."},
			{Name: "toolchains web", Project: "web"},
			{Name: "go generate .", Project: "."},
		}
		failed := errors.New("install failed")
		err := streamPreparation(log)(ctx, steps, func(_ context.Context, report prepare.StepReporter) error {
			tree := progress.preparing
			Expect(tree).NotTo(BeNil())
			Expect(tree.steps).To(HaveLen(3))
			Expect(tree.steps[2].Task().Status()).To(Equal(task.StatusPending))
			Expect(report(steps[0], func(out io.Writer) error {
				Expect(tree.steps[0].Task().Status()).To(Equal(task.StatusRunning))
				_, err := fmt.Fprintln(out, "reused toolchains . (3ms)")
				return err
			})).To(Succeed())
			Expect(tree.steps[0].Task().Description()).To(Equal("reused"))
			Expect(task.SnapshotTask(tree.total, tree.group)).To(SatisfyAll(HaveField("Progress", 1), HaveField("MaxValue", 3)))
			return report(steps[1], func(out io.Writer) error {
				_, err := io.WriteString(out, "Progress: resolved 5, reused 4, downloaded 1, added 3\rError: missing package")
				Expect(err).NotTo(HaveOccurred())
				Expect(tree.steps[1].Task().Description()).To(ContainSubstring("resolved 5"))
				return failed
			})
		})
		Expect(err).To(MatchError(failed))
		log.Flush()
		snaps := task.SnapshotByID(group.ID())
		Expect(snaps).To(ContainElement(SatisfyAll(HaveField("Type", "group"), HaveField("Name", "web"), HaveField("ParentGroupID", Not(BeEmpty())))))
		Expect(snaps).To(ContainElement(SatisfyAll(HaveField("Name", ContainSubstring("web")), HaveField("Status", "failed"),
			HaveField("Logs", ContainElement(SatisfyAll(HaveField("Message", "Error: missing package"), HaveField("Level", "error")))))))
		Expect(snaps).To(ContainElement(SatisfyAll(HaveField("Name", ContainSubstring("go generate")), HaveField("Status", string(task.StatusCancelled)))))
		Expect(task.SnapshotTask(parent.Task(), group.Group).Logs).To(BeEmpty())
	})

	It("shows preparation headings and diagnostics without protocol data in plain logs", func(ctx SpecContext) {
		clicky.Flags.NoProgress = true
		var output strings.Builder
		DeferCleanup(logger.SetOutput, logger.GetOutput())
		logger.SetOutput(&output)
		progress := &jobProgress{job: &remoteJob{runner: "builder"}}
		log := progress.runnerLog()
		step := prepare.Step{Name: "go generate .", Project: "."}
		Expect(streamPreparation(log)(ctx, []prepare.Step{step}, func(_ context.Context, report prepare.StepReporter) error {
			return report(step, func(out io.Writer) error {
				_, err := io.WriteString(out, "generator output\n")
				return err
			})
		})).To(Succeed())
		log.Flush()
		Expect(output.String()).To(Equal("[builder] ===== prepare: go generate . =====\n[builder] generator output\n"))
	})

	It("names the failed preparation instead of showing a zero test count", func() {
		progress := &jobProgress{job: &remoteJob{runner: "builder", job: job.Job{Kind: job.KindTest, Frameworks: []string{"go test"}}}}
		snapshot := &testui.Snapshot{Error: "prepare go generate .: go generate ./...: exit status 1"}
		Expect(progress.outcomeName(snapshot)).To(Equal("remote:builder (go test) ✗ prepare go generate . failed"))
	})

	It("closes every remaining task when the stream ends between markers", func() {
		group := clicky.StartGroup[struct{}]("interrupted")
		parent := group.StartStep("remote")
		defer parent.Finish(nil)
		progress := &jobProgress{group: group.Group, task: parent.Task(), job: &remoteJob{runner: "builder"}}
		log := progress.runnerLog()
		for _, chunk := range []string{"remote: ::gavel-pre", "pare::{\"event\":\"plan\",\"steps\":[{\"project\":\".\",\"name\":\"go generate .\"}]}   \n", "remote: ::gavel-prepare::{\"event\":\"start\"}\n", "remote: Error: missing tool\n"} {
			_, err := io.Copy(log, strings.NewReader(chunk))
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(progress.preparing).NotTo(BeNil())
		tree := progress.preparing
		Expect(task.SnapshotTask(tree.active, tree.group).Logs).To(ContainElement(HaveField("Message", "Error: missing tool")))
		progress.finishPreparation(context.Canceled)
		Expect(tree.steps[0].Task().Status()).To(Equal(task.StatusCancelled))
		Expect(tree.total.Status()).To(Equal(task.StatusCancelled))
	})
})
