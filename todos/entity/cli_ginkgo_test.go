package entity

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"

	clickyentity "github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/lifecycle"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/bulk"
	lifecycle1 "github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/query"
	"github.com/flanksource/gavel/todos/run"
	"github.com/flanksource/gavel/todos/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// filteringProvider is a workspace whose List honours the discovery filters, as
// native storage does, and whose Get and GetGlobal resolve by id.
type filteringProvider struct {
	todos.Provider
	items types.TODOS
}

func (p filteringProvider) List(_ context.Context, filters todos.DiscoveryFilters) (types.TODOS, error) {
	var out types.TODOS
	for _, item := range p.items {
		if filters.Matches(item) && (filters.ParentID == "" || item.ParentID == filters.ParentID) {
			copied := *item
			out = append(out, &copied)
		}
	}
	return out, nil
}

func (p filteringProvider) Get(_ context.Context, ref string) (*types.TODO, error) {
	for _, item := range p.items {
		if item.ID == ref || item.ShortID == ref {
			return item, nil
		}
	}
	return nil, todos.ErrExecutionCancelled
}

func (p filteringProvider) GetGlobal(ctx context.Context, ref string) (*types.TODO, error) {
	return p.Get(ctx, ref)
}

func withStatus(todo *types.TODO, status types.Status, dir string) *types.TODO {
	todo.Status, todo.CWD = status, dir
	return todo
}

func bulkAction(info clickyentity.EntityInfo, name string) clickyentity.BulkActionInfo {
	for _, action := range info.BulkActions {
		if action.Name == name {
			return action
		}
	}
	Fail("no bulk action " + name)
	return clickyentity.BulkActionInfo{}
}

var _ = Describe("The todo entity on the command line", func() {
	const hereDir, otherDir = "/work/here", "/work/other"
	cli := clickyentity.ContextWithOperationSurface(context.Background(), "cli")
	dashboard := clickyentity.ContextWithOperationSurface(context.Background(), "http")

	var deps Deps
	var here filteringProvider

	BeforeEach(func() {
		here = filteringProvider{items: types.TODOS{
			withStatus(listedTodo("6408dc66", "Open here", types.PriorityHigh), types.StatusPending, hereDir),
			withStatus(listedTodo("33e85357", "Verified here", types.PriorityLow), types.StatusVerified, hereDir),
			withStatus(listedTodo("5c4b3a29", "Completed here", types.PriorityLow), types.StatusCompleted, hereDir),
		}}
		other := filteringProvider{items: types.TODOS{withStatus(listedTodo("e28bd740", "Open elsewhere", types.PriorityMedium), types.StatusPending, otherDir)}}
		deps = testDeps()
		deps.DefaultDir = func(context.Context) (string, error) { return hereDir, nil }
		deps.OpenProvider = func(_ context.Context, dir string) (todos.Provider, error) {
			return map[string]todos.Provider{hereDir: here, otherDir: other}[dir], nil
		}
		deps.OpenGlobal = func(context.Context) (todos.GlobalReferenceProvider, error) { return here, nil }
		deps.Workspaces = func(context.Context) ([]query.Workspace, error) {
			return []query.Workspace{{Name: "here", Dir: hereDir}, {Name: "other", Dir: otherDir}}, nil
		}
	})

	list := func(ctx context.Context, opts ListOpts) []string {
		opts.Limit = 50
		page, err := deps.list(ctx, opts)
		Expect(err).NotTo(HaveOccurred())
		return titles(page)
	}

	DescribeTable("scopes a list the way the terminal means it",
		func(ctx context.Context, opts ListOpts, want ...string) {
			Expect(list(ctx, opts)).To(ConsistOf(want))
		},
		Entry("the CLI lists the current workspace's open TODOs", cli, ListOpts{}, "Open here"),
		Entry("--done keeps verified and completed ones", cli, ListOpts{Done: true}, "Open here", "Verified here", "Completed here"),
		Entry("a status filter overrides the default hide", cli, ListOpts{ListOpts: query.ListOpts{Status: []string{"completed"}}}, "Completed here"),
		Entry("--all lists every registered project", cli, ListOpts{All: true}, "Open here", "Open elsewhere"),
		Entry("HTTP still lists every project, finished TODOs included", dashboard, ListOpts{},
			"Open here", "Verified here", "Completed here", "Open elsewhere"),
	)

	It("rejects --all beside a named workspace", func() {
		_, err := deps.list(cli, ListOpts{All: true, ListOpts: query.ListOpts{Project: "other", Limit: 50}})
		expectBadRequest(err, "--all lists every registered project")
	})

	It("places every row in its --group-by group, rows of a group together", func() {
		page, err := deps.list(cli, ListOpts{All: true, GroupBy: "all", ListOpts: query.ListOpts{Limit: 50}})
		Expect(err).NotTo(HaveOccurred())
		Expect(page.Data).To(HaveEach(HaveField("Group", "All TODOs")))
		Expect(page.Data[0].PrettyRow(nil)).To(HaveKey("Group"))

		_, err = deps.list(cli, ListOpts{GroupBy: "severity", ListOpts: query.ListOpts{Limit: 50}})
		expectBadRequest(err, `unknown --group-by "severity"`)
	})

	It("returns a parent with its children, keeping the record's fields at the top level", func() {
		child := withStatus(listedTodo("9f8e7d6c", "Split the importer", types.PriorityMedium), types.StatusVerified, hereDir)
		child.ParentID = here.items[0].ID
		here.items = append(here.items, child)

		detail, err := deps.get(cli, "6408dc66")
		Expect(err).NotTo(HaveOccurred())
		Expect(detail.Children).To(ConsistOf(HaveField("Title", "Split the importer")))
		Expect(stripped(detail.Pretty().ANSI())).To(ContainSubstring("Children (1/1 done)"))

		encoded, err := json.Marshal(detail)
		Expect(err).NotTo(HaveOccurred())
		var fields map[string]any
		Expect(json.Unmarshal(encoded, &fields)).To(Succeed())
		Expect(fields).To(SatisfyAll(HaveKeyWithValue("title", "Open here"), HaveKey("children")))
	})

	Describe("run", func() {
		var runAction clickyentity.BulkActionInfo
		registrations := 0
		BeforeEach(func() {
			registrations++
			deps.Registry = run.NewRegistry()
			runAction = bulkAction(declared(GinkgoTB(), fmt.Sprintf("todo-run-%d", registrations), deps), "run")
		})
		invoke := func(ctx context.Context, flags map[string]string, ids ...string) (bulk.Result, error) {
			result, err := runAction.ContextDataFunc(ctx, flags, ids)
			if err != nil {
				return bulk.Result{}, err
			}
			return result.(bulk.Result), nil
		}

		It("rejects --follow off the CLI and --dry-run without --follow", func() {
			_, err := invoke(dashboard, map[string]string{"follow": "true"}, "6408dc66")
			expectBadRequest(err, "only available from the CLI")
			_, err = invoke(cli, map[string]string{"dry-run": "true"}, "6408dc66")
			expectBadRequest(err, "add --follow")
		})

		It("follows each TODO in the terminal, letting the lifecycle pick the step", func() {
			var started []run.Request
			oldResolve, oldStart := run.Resolve, run.Start
			DeferCleanup(func() { run.Resolve, run.Start = oldResolve, oldStart })
			run.Resolve = func(_ context.Context, req run.Request) (*run.Prepared, error) {
				return &run.Prepared{Step: lifecycle.Step{Name: "triage"}, Resolution: &lifecycle1.Resolution{}}, nil
			}
			run.Start = func(req run.Request) (run.StartResult, error) {
				started = append(started, req)
				return run.StartResult{SessionID: "session-1"}, nil
			}

			result, err := invoke(cli, map[string]string{"follow": "true", "max-turns": "4", "force": "true"}, "6408dc66")

			Expect(err).NotTo(HaveOccurred())
			Expect(result).To(SatisfyAll(HaveField("Applied", 1), HaveField("Failed", 0)))
			Expect(started).To(HaveLen(1))
			Expect(started[0].Options).To(SatisfyAll(
				HaveField("Step", ""), HaveField("Concurrent", true), HaveField("Request.Budget.MaxTurns", 4),
			))
			Expect(started[0].Dir).To(Equal(hereDir))
		})

		It("dispatches the run step when no --step is named and returns its session", func() {
			var resolvedStep string
			oldResolve, oldStart := run.Resolve, run.Start
			DeferCleanup(func() { run.Resolve, run.Start = oldResolve, oldStart })
			run.Resolve = func(_ context.Context, req run.Request) (*run.Prepared, error) {
				resolvedStep = req.Options.Step
				return &run.Prepared{Step: lifecycle.Step{Name: req.Options.Step}, Resolution: &lifecycle1.Resolution{}}, nil
			}
			run.Start = func(run.Request) (run.StartResult, error) { return run.StartResult{SessionID: "session-2"}, nil }

			result, err := invoke(cli, map[string]string{}, "6408dc66")
			Expect(err).NotTo(HaveOccurred())
			Expect(resolvedStep).To(Equal("run"))
			Expect(result.Results).To(ConsistOf(HaveField("SessionID", "session-2")))
		})
	})

	It("refuses --issue for more than one TODO before pushing anything", func() {
		push := bulkAction(declared(GinkgoTB(), "todo-push-issue", deps), "push")
		_, err := push.ContextDataFunc(cli, map[string]string{"issue": "12"}, []string{"6408dc66", "33e85357"})
		expectBadRequest(err, "--issue names a single issue but 2 TODOs were selected")
	})
})

var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripped(s string) string { return ansiEscape.ReplaceAllString(s, "") }
