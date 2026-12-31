package fixtures

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/prompt"
	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/runnerapi"
)

// probeKind is a step kind that records what it saw where it ran: the answer
// its prompt got, its rendered config and a seeded variable.
type probeKind struct{}

func (probeKind) Name() string            { return "remote_probe" }
func (probeKind) Schema() json.RawMessage { return json.RawMessage(`{"type":"object"}`) }
func (probeKind) Start(context.Context, *StepContext) (BackgroundHandle, error) {
	return nil, fmt.Errorf("probe steps do not start")
}

func (probeKind) Execute(ctx context.Context, step *StepContext) (StepOutcome, error) {
	cfg, err := KindConfig[struct {
		Seen string `json:"seen"`
	}](step)
	if err != nil {
		return StepOutcome{}, err
	}
	fmt.Fprintln(step.Stdout(), "::status::Reading batches\n::progress::2/5")
	if err := step.SetDetail(QueryMetadataKey, map[string]any{"batch": "second"}); err != nil {
		return StepOutcome{}, err
	}
	answer, err := step.Opts.Prompter.Ask(ctx, prompt.Prompt{Title: "name?"})
	if err != nil {
		return StepOutcome{}, err
	}
	seeded, _ := step.Scope.Env.Get("SEEDED")
	return StepOutcome{
		Result:  FixtureResult{Status: task.StatusPASS},
		Outputs: map[string]any{"answer": answer.Values["name"], "seen": cfg.Seen, "seeded": seeded, "dir": step.Test.SourceDir},
		Exports: map[string]string{"PROBE_ANSWER": fmt.Sprint(answer.Values["name"])},
	}, nil
}

// hostProbeKind runs on the host whatever its runsOn, reporting the runner.
type hostProbeKind struct{}

func (hostProbeKind) Name() string            { return "host_probe" }
func (hostProbeKind) Schema() json.RawMessage { return json.RawMessage(`{"type":"object"}`) }
func (hostProbeKind) RunsOnHost()             {}
func (hostProbeKind) Execute(_ context.Context, step *StepContext) (StepOutcome, error) {
	runner, ok := step.Runner()
	if !ok {
		return StepOutcome{}, fmt.Errorf("host probe has no runner")
	}
	return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}, Outputs: map[string]any{"runner": runner.Name()}}, nil
}

// inProcessRunner is a remote runner whose worker runs in this process over
// the stdio protocol, rooted at root.
type inProcessRunner struct {
	runnerapi.Runner
	name, root string
	calls      []string
	argv       []string
}

func (t *inProcessRunner) Name() string { return t.name }
func (t *inProcessRunner) Platform() runnerapi.Platform {
	return runnerapi.Platform{OS: "linux", Arch: "amd64"}
}
func (t *inProcessRunner) SourceDir() string { return t.root }
func (t *inProcessRunner) GavelPath() string { return "/opt/gavel" }
func (t *inProcessRunner) Syncer() string    { return "inprocess" }
func (t *inProcessRunner) SyncUp(_ context.Context, local string, _ []string) error {
	t.calls = append(t.calls, "up:"+local)
	return nil
}
func (t *inProcessRunner) SyncDown(_ context.Context, local string, _ []string) error {
	t.calls = append(t.calls, "down:"+local)
	return nil
}
func (t *inProcessRunner) CopyFile(context.Context, string, string, os.FileMode) error { return nil }
func (t *inProcessRunner) RemoveAll(context.Context, string) error                     { return nil }
func (t *inProcessRunner) Exec(_ context.Context, req runnerapi.ExecRequest) (int, error) {
	t.calls = append(t.calls, "exec:"+req.Dir)
	t.argv = req.Argv
	if err := RunWorker(WorkerIO{Input: req.Stdin, Output: req.Stdout, Stdio: true}); err != nil {
		fmt.Fprintln(req.Stderr, err)
		return 1, nil
	}
	return 0, nil
}

type runnerSet map[string]runnerapi.Runner

type blockedSync struct {
	*inProcessRunner
	started chan struct{}
}

func (r blockedSync) SyncUp(ctx context.Context, _ string, _ []string) error {
	close(r.started)
	<-ctx.Done()
	return context.Cause(ctx)
}

func (s runnerSet) Has(name string) bool { _, ok := s[name]; return ok }
func (s runnerSet) Resolve(_ context.Context, name string) (runnerapi.Runner, error) {
	if runner, ok := s[name]; ok {
		return runner, nil
	}
	return nil, fmt.Errorf("no runner %q", name)
}

type answeringPrompter struct{ asked []string }

func (p *answeringPrompter) Ask(_ context.Context, q prompt.Prompt) (prompt.Answer, error) {
	p.asked = append(p.asked, q.Title)
	return prompt.Answer{Values: map[string]any{"name": "ada"}}, nil
}

var _ = Describe("runsOn envelope", func() {
	BeforeEach(func() { DeferCleanup(DefaultKinds.Replace(probeKind{})) })

	parse := func(doc string) []FixtureTest {
		root, err := ParseFixtureDocuments(filepath.Join(GinkgoT().TempDir(), "f.yaml"), []byte(doc), ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		var tests []FixtureTest
		root.Walk(func(n *FixtureNode) {
			if n.Test != nil {
				tests = append(tests, *n.Test)
			}
		})
		return tests
	}

	It("rebases CLI-relative origins for runsOn and rejects a path outside the checkout", func() {
		root, err := filepath.Abs(".")
		Expect(err).NotTo(HaveOccurred())
		step := remoteStep{localRoot: root, runner: &inProcessRunner{root: "/workspace/src"}}
		Expect(step.remotePath("fixtures/check.fixture.yaml")).To(Equal("/workspace/src/fixtures/check.fixture.yaml"))
		_, err = step.remotePath("../other.fixture.yaml")
		Expect(err).To(HaveOccurred())
	})

	It("takes the document's runsOn unless the step names its own or local", func() {
		tests := parse("kind: Fixture\nrunsOn: linux\nparams: {type: object, properties: {}}\nsteps:\n" +
			"  - {id: a, kind: remote_probe}\n  - {id: b, kind: remote_probe, runsOn: arm}\n  - {id: c, kind: remote_probe, runsOn: local}\n")
		var placed []string
		for _, test := range tests {
			placed = append(placed, test.Step.ID+"="+test.EffectiveRunsOn())
		}
		Expect(placed).To(Equal([]string{"params=local", "a=linux", "b=arm", "c=local"}))
	})

	It("accepts a background step on a remote runner, inherited from the document", func() {
		_, err := ParseFixtureDocuments("f.yaml", []byte("kind: Fixture\nrunsOn: linux\nsteps:\n  - {id: a, kind: remote_probe, background: true}\n"), ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("validates runsOn against the run's runners",
		func(runsOn string, runners runnerapi.Resolver, want string) {
			err := validateRunsOn(runsOn, runners)
			if want == "" {
				Expect(err).NotTo(HaveOccurred())
				return
			}
			Expect(err).To(MatchError(ContainSubstring(want)))
		},
		Entry("empty runs on the host without runners", "", nil, ""),
		Entry("local runs on the host without runners", runnerapi.Local, nil, ""),
		Entry("a remote runner needs a resolver", "linux", nil, "this run has no remote runners"),
		Entry("an unknown runner fails", "linux", runnerSet{"arm": nil}, `unknown remote runner "linux"`),
		Entry("a known runner passes", "linux", runnerSet{"linux": nil}, ""),
	)
})

var _ = Describe("scope seed", func() {
	It("carries outputs and non-process variables, and returns only what the remote run added", func() {
		local := NewStepScope([]string{"PATH=/host/bin", "HOME=/host", "FRONT=matter"})
		Expect(local.Env.Export("first", "FIRST_ID", "42", false)).To(Succeed())
		Expect(local.SetOutputs("first", map[string]any{"value": "v1"}, nil)).To(Succeed())

		seed := captureScopeSeed(local, []string{"PATH=/host/bin", "HOME=/host"})
		Expect(seed).To(Equal(ScopeSeed{
			Outputs: map[string]map[string]any{"first": {"value": "v1"}},
			Env:     map[string]string{"FRONT": "matter", "FIRST_ID": "42"},
			Origins: map[string]string{"FIRST_ID": "first"},
		}))

		remote, err := seededScope(seed, []string{"PATH=/runner/bin"})
		Expect(err).NotTo(HaveOccurred())
		Expect(remote.Env.Map()).To(Equal(map[string]string{"PATH": "/runner/bin", "FRONT": "matter", "FIRST_ID": "42"}))
		Expect(remote.Env.Origin("FIRST_ID")).To(Equal("first"))

		Expect(remote.SetOutputs("second", map[string]any{"n": 2}, nil)).To(Succeed())
		Expect(remote.Env.Export("second", "SECOND", "s", false)).To(Succeed())
		outputs, exports := scopeChanges(remote, seed)
		Expect(outputs).To(Equal(map[string]map[string]any{"second": {"n": 2}}))
		Expect(exports).To(Equal(map[string]ExportRecord{"SECOND": {Value: "s", Step: "second"}}))
	})
})

var _ = Describe("remote step dispatch", func() {
	var (
		localRoot string
		runner    *inProcessRunner
		prompter  *answeringPrompter
		scope     *StepScope
		opts      RunOptions
	)

	BeforeEach(func() {
		DeferCleanup(DefaultKinds.Replace(probeKind{}))
		DeferCleanup(DefaultKinds.Replace(hostProbeKind{}))
		localRoot, prompter = GinkgoT().TempDir(), &answeringPrompter{}
		runner = &inProcessRunner{name: "linux", root: GinkgoT().TempDir()}
		scope = NewStepScope(os.Environ())
		DeferCleanup(func() { _, _ = scope.Teardown(context.Background()) })
		Expect(scope.Env.Export("first", "SEEDED", "from-host", false)).To(Succeed())
		Expect(scope.SetOutputs("first", map[string]any{"value": "v1"}, nil)).To(Succeed())
		evaluator, err := NewCELEvaluator()
		Expect(err).NotTo(HaveOccurred())
		opts = RunOptions{WorkDir: localRoot, Scope: scope, Prompter: prompter, Runners: runnerSet{"linux": runner}, Evaluator: evaluator}
	})

	step := func(kind, id, config string) FixtureTest {
		return FixtureTest{Name: id, SourceDir: filepath.Join(localRoot, "fixtures"),
			Step: &StepSpec{ID: id, Kind: kind, RunsOn: "linux", Config: json.RawMessage(config)}}
	}

	It("restores an iconless unnamed step's host position", func() {
		test := step("remote_probe", "", `{}`)
		test.Name = test.Step.Kind
		test.Step.position = 3
		result := runStep(context.Background(), test, opts)
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(result.Metadata["step"]).To(Equal(test.Step.ref()))
	})

	It("publishes remote phases and structured worker progress before completion", func() {
		test := step("remote_probe", "probe", `{}`)
		var phases []string
		var reading *ExecutionNode
		ctx := WithProgressSink(context.Background(), func(_ context.Context, snapshot ExecutionSnapshot) error {
			node := snapshot.Root.Children[0]
			if phase, ok := node.Metadata["phase"].(string); ok {
				phases = append(phases, phase)
			}
			if node.Metadata["status"] == "Reading batches" {
				reading = node
			}
			return nil
		})
		results, _, err := RunNodes(ctx, []*FixtureNode{{Name: test.Name, Type: TestNode, Test: &test}}, opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		Expect(phases).To(ContainElements("linux · Resolving runner", "linux · Syncing workspace (inprocess)", "linux · Reading batches", "linux · Downloading results"))
		Expect(reading).NotTo(BeNil())
		Expect([]int{reading.Done, reading.Total}).To(Equal([]int{2, 5}))
		Expect(reading.Metadata[QueryMetadataKey]).To(HaveKeyWithValue("batch", "second"))
		Expect(string(ResultDetail(&results[0]))).To(ContainSubstring(`"runsOn"`))
	})

	It("runs the step in the runner's stdio worker and lands its outputs, exports and paths here", func() {
		test := step("remote_probe", "probe", `{"seen":"{{.steps.first.value}}"}`)
		test.Step.Icon = "pulse"
		result := runStep(context.Background(), test, opts)

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(result.Metadata["step"]).To(Equal(test.Step.ref()))
		Expect(runner.argv).To(Equal([]string{"/opt/gavel", WorkerCommand, WorkerStdioFlag}))
		Expect(runner.calls).To(Equal([]string{"up:" + localRoot, "exec:" + runner.root, "down:" + localRoot}))
		Expect(prompter.asked).To(Equal([]string{"name?"}))
		Expect(scope.StepOutputs()["probe"]).To(Equal(map[string]any{
			"answer": "ada", "seen": "v1", "seeded": "from-host", "dir": filepath.Join(localRoot, "fixtures")}))
		Expect(scope.Env.Map()).To(HaveKeyWithValue("PROBE_ANSWER", "ada"))
		Expect(scope.Env.Origin("PROBE_ANSWER")).To(Equal("probe"))
		report := result.Metadata["runsOn"].(RunsOnReport)
		Expect([]string{report.Runner, report.Syncer, report.Phase}).To(Equal([]string{"linux", "inprocess", ""}))
		Expect(report.Phases).To(ContainElement(HaveField("Name", "Executing")))
	})

	It("reports a blocked sync before cancellation and saves the failed phase", func() {
		test := step("remote_probe", "probe", `{}`)
		blocked := blockedSync{runner, make(chan struct{})}
		opts.Runners = runnerSet{"linux": blocked}
		phases := make(chan string, 8)
		ctx, cancel := context.WithCancel(WithProgressSink(context.Background(), func(_ context.Context, snapshot ExecutionSnapshot) error {
			if phase, ok := snapshot.Root.Children[0].Metadata["phase"].(string); ok {
				phases <- phase
			}
			return nil
		}))
		defer cancel()
		finished := make(chan []FixtureResult, 1)
		go func() {
			defer GinkgoRecover()
			results, _, err := RunNodes(ctx, []*FixtureNode{{Name: test.Name, Type: TestNode, Test: &test}}, opts)
			Expect(err).NotTo(HaveOccurred())
			finished <- results
		}()
		Eventually(blocked.started).Should(BeClosed())
		Expect(phases).To(Receive(Equal("linux · Resolving runner")))
		Expect(phases).To(Receive(Equal("linux · Syncing workspace (inprocess)")))
		cancel()
		var results []FixtureResult
		Eventually(finished).Should(Receive(&results))
		Expect(results[0].Error).To(ContainSubstring("context canceled"))
		Expect(results[0].Metadata["runsOn"].(RunsOnReport).Phases).To(HaveLen(2))
	})

	It("preserves concurrent remote foreach children and reports aggregate counts", func() {
		DeferCleanup(DefaultKinds.Replace(newEchoKind()))
		test := step("echo", "items", `{"say":"{{.item}}"}`)
		test.Step.Foreach, test.Step.Concurrency = "['north','south']", 2
		test.Step.Icon = "pulse"
		var counts []int
		ctx := WithProgressSink(context.Background(), func(_ context.Context, snapshot ExecutionSnapshot) error {
			node := snapshot.Root.Children[0]
			if node.Total == 2 {
				counts = append(counts, node.Done)
			}
			return nil
		})
		results, snapshot, err := RunNodes(ctx, []*FixtureNode{{Name: test.Name, Type: TestNode, Test: &test}}, opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		Expect(counts).To(ContainElements(0, 2))
		parent := snapshot.Root.Children[0]
		Expect(parent.Children).To(HaveLen(2))
		for i, child := range parent.Children {
			Expect(child.Key).To(Equal(fmt.Sprintf("%s/iteration:%d", parent.Key, i)))
			Expect(child.State).To(Equal(ExecutionPassed))
			Expect(child.Result).NotTo(BeNil())
			Expect(child.Step).To(Equal(parent.Step))
			Expect(child.Result.Metadata["step"]).To(Equal(test.Step.ref()))
		}
		Expect(string(parent.Children[1].IterationInput)).To(Equal(`"south"`))
	})

	It("runs a HostKind step here with its runner resolved", func() {
		result := runStep(context.Background(), step("host_probe", "build", `{}`), opts)

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(runner.calls).To(BeEmpty())
		Expect(scope.StepOutputs()["build"]).To(Equal(map[string]any{"runner": "linux"}))
	})

	It("fails a remote step whose run has no runners", func() {
		opts.Runners = nil
		result := runStep(context.Background(), step("remote_probe", "probe", `{}`), opts)

		Expect(result.Status).To(Equal(task.StatusERR))
		Expect(result.Error).To(ContainSubstring("runsOn: linux needs a remote runner"))
		Expect(scope.StepOutputs()).NotTo(HaveKey("probe"))
	})
})
