package follow

import (
	"context"
	"errors"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/runtimeprofiles"
	"github.com/flanksource/gavel/lifecycle"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/bulk"
	lifecycle1 "github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/run"
	"github.com/flanksource/gavel/todos/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// stubRunSeams replaces run.Resolve and run.Start with recorders, so a followed
// run can be asserted without standing up an agent. finish decides each run's
// outcome by todo id: nil finishes it cleanly.
func stubRunSeams(resolution *lifecycle1.Resolution, step string, finish map[string]error) *[]run.Request {
	var started []run.Request
	oldResolve, oldStart := run.Resolve, run.Start
	run.Resolve = func(_ context.Context, req run.Request) (*run.Prepared, error) {
		return &run.Prepared{Step: lifecycle.Step{Name: step}, Reason: "applies: subject.status == 'pending'", Resolution: resolution}, nil
	}
	run.Start = func(req run.Request) (run.StartResult, error) {
		started = append(started, req)
		done := make(chan error, 1)
		if req.OnComplete != nil {
			req.OnComplete(nil, "review", finish[req.Todo.ID])
		}
		done <- finish[req.Todo.ID]
		close(done)
		return run.StartResult{Status: "started", SessionID: "session-" + req.Todo.ID, Done: done}, nil
	}
	DeferCleanup(func() { run.Resolve, run.Start = oldResolve, oldStart })
	return &started
}

func target(id, title string) bulk.Target {
	todo := &types.TODO{ID: id, CWD: "/work/acme", Provider: todos.ProviderDB}
	todo.Title, todo.Status = title, types.StatusPending
	return bulk.Target{Ref: id, Todo: todo}
}

var _ = Describe("Following TODO runs in the terminal", func() {
	registry := run.NewRegistry()

	It("runs every target in turn under the shared options, telling each the whole batch", func() {
		started := stubRunSeams(&lifecycle1.Resolution{}, "plan", nil)
		first, second := target("aaaaaaaa-0000-4000-8000-000000000001", "First"), target("aaaaaaaa-0000-4000-8000-000000000002", "Second")
		var result bulk.Result
		var err error
		out := captureStdout(func() {
			result, err = Run(context.Background(), Spec{
				Targets: []bulk.Target{first, second}, Registry: registry,
				Options: run.Options{Step: "plan", Resume: true, Host: lifecycle1.HostCLI},
				Policy:  Policy{AllowCommit: true},
			})
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(*started).To(HaveLen(2))
		for i, req := range *started {
			Expect(req.Todo).To(BeIdenticalTo([]bulk.Target{first, second}[i].Todo))
			Expect(req.Options).To(SatisfyAll(
				HaveField("Step", "plan"), HaveField("Resume", true), HaveField("Concurrent", false),
				HaveField("Host", lifecycle1.HostCLI), HaveField("Batch", []string{first.Todo.ID, second.Todo.ID}),
			))
			Expect(req.Dir).To(Equal("/work/acme"))
		}
		Expect(result).To(SatisfyAll(HaveField("Applied", 2), HaveField("Failed", 0)))
		Expect(result.Results[0]).To(SatisfyAll(HaveField("Ref", first.Ref), HaveField("SessionID", "session-"+first.Todo.ID), HaveField("Status", "review")))
		Expect(out).To(SatisfyAll(
			ContainSubstring("=== TODO 1/2"), ContainSubstring("=== TODO 2/2"),
			ContainSubstring("step: plan  applies: subject.status == 'pending'"),
		))
	})

	It("reports a failed run as that item's failure and carries on with the next", func() {
		failing, passing := target("aaaaaaaa-0000-4000-8000-000000000003", "Breaks"), target("aaaaaaaa-0000-4000-8000-000000000004", "Works")
		started := stubRunSeams(&lifecycle1.Resolution{}, "run", map[string]error{failing.Todo.ID: errors.New("agent exited 1")})
		var result bulk.Result
		var err error
		captureStdout(func() {
			result, err = Run(context.Background(), Spec{Targets: []bulk.Target{failing, passing}, Registry: registry, Policy: Policy{AllowCommit: true}})
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(*started).To(HaveLen(2))
		Expect(result).To(SatisfyAll(HaveField("Applied", 1), HaveField("Failed", 1)))
		Expect(result.Results[0].Error).To(Equal("agent exited 1"))
	})

	It("prints the prompt, the layers lowest-precedence first and the spec on a dry run, dispatching nothing", func() {
		started := stubRunSeams(&lifecycle1.Resolution{
			Prompt:   "IMPLEMENT-THIS-TODO",
			Spec:     api.Spec{Budget: api.Budget{MaxTurns: 9}},
			Warnings: []string{"permissions.plugins is unsupported by this runtime"},
			Trace: []api.SpecLayer{
				{Name: ".gavel.yaml ai", Scope: api.SpecLayerGlobal},
				{Name: "todos-run.prompt", Scope: api.SpecLayerSurface},
			},
			RuntimePresets: &runtimeprofiles.PresetResolution{Presets: []runtimeprofiles.Preset{{ID: "preset-review-id", Name: "Review preset"}}},
		}, "run", nil)
		var err error
		out := captureStdout(func() {
			_, err = Run(context.Background(), Spec{Targets: []bulk.Target{target("aaaaaaaa-0000-4000-8000-000000000005", "Preview")}, Registry: registry, Policy: Policy{DryRun: true}})
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(*started).To(BeEmpty())
		Expect(out).To(MatchRegexp(`(?s)Warning: permissions.plugins.*Review preset \(preset-review-id\).*IMPLEMENT-THIS-TODO.*\.gavel\.yaml ai.*todos-run\.prompt.*maxTurns: 9`))
	})

	It("refuses --commit=false for a step that declares commits, before dispatching", func() {
		started := stubRunSeams(&lifecycle1.Resolution{Spec: api.Spec{Workflow: &api.Workflow{
			Commits: []api.Commit{{On: api.CommitOnRun, Gates: api.CommitGatesFull}},
		}}}, "run", nil)
		var err error
		captureStdout(func() {
			_, err = Run(context.Background(), Spec{Targets: []bulk.Target{target("aaaaaaaa-0000-4000-8000-000000000006", "Commits")}, Registry: registry})
		})

		Expect(err).To(MatchError(ContainSubstring("--commit=false: the run step declares commits")))
		Expect(*started).To(BeEmpty())
	})
})
