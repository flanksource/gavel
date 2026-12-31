package testui

import (
	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/sdk/status"
)

var _ = Describe("remote work on the page", func() {
	It("lists task groups of one name once, whose tasks do not say their latest log line", func() {
		clicky.ClearGlobalTasks()
		DeferCleanup(clicky.ClearGlobalTasks)
		here := clicky.StartGroup[string](TestTaskGroupName).StartStep("go test")
		there := clicky.StartGroup[string](TestTaskGroupName).StartStep("builder · 18 packages")
		DeferCleanup(func() { here.Finish(nil); there.Finish(nil) })
		there.Task().SetDescription("Running on builder")
		for _, step := range []*clickytask.Step{here, there} {
			step.Task().Infof("Downgraded go test parallelism")
		}
		Expect(NewServer().Snapshot().Tests).To(HaveExactElements(And(HaveField("Name", TestTaskGroupName), HaveField("Running", true), HaveField("Children", HaveExactElements(
			And(HaveField("Name", "go test"), HaveField("Message", ""), HaveField("Stderr", "Downgraded go test parallelism")),
			And(HaveField("Name", "builder · 18 packages"), HaveField("Message", "Running on builder")),
		)))))
	})

	It("comes with the run's routes and jobs, from a saved run too, and goes with the next run", func() {
		live := NewServer()
		live.BeginRun("initial")
		live.SetRemoteWork([]RemoteWork{{ID: "builder/shard-1", State: RemoteDone}})
		live.SetRoutes([]status.Route{{ID: 1, Target: "builder"}})
		live.SetBuilderJobs([]BuilderJob{{Runner: "builder", Job: "job1"}})
		replayed := NewServer()
		replayed.LoadSnapshot(live.Snapshot())
		for _, server := range []*Server{live, replayed} {
			snapshot := server.Snapshot()
			Expect([]any{len(snapshot.Status.RemoteWork), len(snapshot.Metadata.Routes), len(snapshot.Metadata.BuilderJobs)}).To(Equal([]any{1, 1, 1}))
			server.BeginRun("rerun")
			snapshot = server.Snapshot()
			Expect([]any{len(snapshot.Status.RemoteWork), len(snapshot.Metadata.Routes), len(snapshot.Metadata.BuilderJobs)}).To(Equal([]any{0, 0, 0}))
		}
	})
})
