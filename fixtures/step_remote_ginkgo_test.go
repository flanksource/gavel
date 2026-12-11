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

	"github.com/flanksource/gavel/remote/targetapi"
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

// hostProbeKind runs on the host whatever its runsOn, reporting the target.
type hostProbeKind struct{}

func (hostProbeKind) Name() string            { return "host_probe" }
func (hostProbeKind) Schema() json.RawMessage { return json.RawMessage(`{"type":"object"}`) }
func (hostProbeKind) RunsOnHost()             {}
func (hostProbeKind) Execute(_ context.Context, step *StepContext) (StepOutcome, error) {
	target, ok := step.Target()
	if !ok {
		return StepOutcome{}, fmt.Errorf("host probe has no target")
	}
	return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}, Outputs: map[string]any{"target": target.Name()}}, nil
}

// inProcessTarget is a remote target whose worker runs in this process over
// the stdio protocol, rooted at root.
type inProcessTarget struct {
	name, root string
	calls      []string
	argv       []string
}

func (t *inProcessTarget) Name() string { return t.name }
func (t *inProcessTarget) Platform() targetapi.Platform {
	return targetapi.Platform{OS: "linux", Arch: "amd64"}
}
func (t *inProcessTarget) SourceDir() string { return t.root }
func (t *inProcessTarget) GavelPath() string { return "/opt/gavel" }
func (t *inProcessTarget) Syncer() string    { return "inprocess" }
func (t *inProcessTarget) SyncUp(_ context.Context, local string, _ []string) error {
	t.calls = append(t.calls, "up:"+local)
	return nil
}
func (t *inProcessTarget) SyncDown(_ context.Context, local string, _ []string) error {
	t.calls = append(t.calls, "down:"+local)
	return nil
}
func (t *inProcessTarget) CopyFile(context.Context, string, string, os.FileMode) error { return nil }
func (t *inProcessTarget) RemoveAll(context.Context, string) error                     { return nil }
func (t *inProcessTarget) Exec(_ context.Context, req targetapi.ExecRequest) (int, error) {
	t.calls = append(t.calls, "exec:"+req.Dir)
	t.argv = req.Argv
	if err := RunWorker(WorkerIO{Input: req.Stdin, Output: req.Stdout, Stdio: true}); err != nil {
		fmt.Fprintln(req.Stderr, err)
		return 1, nil
	}
	return 0, nil
}

type targetSet map[string]targetapi.Target

func (s targetSet) Has(name string) bool { _, ok := s[name]; return ok }
func (s targetSet) Resolve(_ context.Context, name string) (targetapi.Target, error) {
	if target, ok := s[name]; ok {
		return target, nil
	}
	return nil, fmt.Errorf("no target %q", name)
}

type answeringPrompter struct{ asked []string }

func (p *answeringPrompter) Ask(_ context.Context, q prompt.Prompt) (prompt.Answer, error) {
	p.asked = append(p.asked, q.Title)
	return prompt.Answer{Values: map[string]any{"name": "ada"}}, nil
}

var _ = Describe("runsOn envelope", func() {
	BeforeEach(func() { DeferCleanup(DefaultKinds.Replace(probeKind{})) })

	parse := func(doc string) []FixtureTest {
		root, err := ParseFixtureDocuments(filepath.Join(GinkgoT().TempDir(), "f.yaml"), []byte(doc))
		Expect(err).NotTo(HaveOccurred())
		var tests []FixtureTest
		root.Walk(func(n *FixtureNode) {
			if n.Test != nil {
				tests = append(tests, *n.Test)
			}
		})
		return tests
	}

	It("takes the document's runsOn unless the step names its own or local", func() {
		tests := parse("kind: Fixture\nrunsOn: linux\nparams: {type: object, properties: {}}\nsteps:\n" +
			"  - {id: a, kind: remote_probe}\n  - {id: b, kind: remote_probe, runsOn: arm}\n  - {id: c, kind: remote_probe, runsOn: local}\n")
		var placed []string
		for _, test := range tests {
			placed = append(placed, test.Step.ID+"="+test.EffectiveRunsOn())
		}
		Expect(placed).To(Equal([]string{"params=local", "a=linux", "b=arm", "c=local"}))
	})

	It("accepts a background step on a remote target, inherited from the document", func() {
		_, err := ParseFixtureDocuments("f.yaml", []byte("kind: Fixture\nrunsOn: linux\nsteps:\n  - {id: a, kind: remote_probe, background: true}\n"))
		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("validates runsOn against the run's targets",
		func(runsOn string, targets targetapi.Resolver, want string) {
			err := validateRunsOn(runsOn, targets)
			if want == "" {
				Expect(err).NotTo(HaveOccurred())
				return
			}
			Expect(err).To(MatchError(ContainSubstring(want)))
		},
		Entry("empty runs on the host without targets", "", nil, ""),
		Entry("local runs on the host without targets", targetapi.Local, nil, ""),
		Entry("a remote target needs a resolver", "linux", nil, "this run has no remote targets"),
		Entry("an unknown target fails", "linux", targetSet{"arm": nil}, `unknown remote target "linux"`),
		Entry("a known target passes", "linux", targetSet{"linux": nil}, ""),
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

		remote, err := seededScope(seed, []string{"PATH=/target/bin"})
		Expect(err).NotTo(HaveOccurred())
		Expect(remote.Env.Map()).To(Equal(map[string]string{"PATH": "/target/bin", "FRONT": "matter", "FIRST_ID": "42"}))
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
		target    *inProcessTarget
		prompter  *answeringPrompter
		scope     *StepScope
		opts      RunOptions
	)

	BeforeEach(func() {
		DeferCleanup(DefaultKinds.Replace(probeKind{}))
		DeferCleanup(DefaultKinds.Replace(hostProbeKind{}))
		localRoot, prompter = GinkgoT().TempDir(), &answeringPrompter{}
		target = &inProcessTarget{name: "linux", root: GinkgoT().TempDir()}
		scope = NewStepScope(os.Environ())
		DeferCleanup(func() { _, _ = scope.Teardown(context.Background()) })
		Expect(scope.Env.Export("first", "SEEDED", "from-host", false)).To(Succeed())
		Expect(scope.SetOutputs("first", map[string]any{"value": "v1"}, nil)).To(Succeed())
		evaluator, err := NewCELEvaluator()
		Expect(err).NotTo(HaveOccurred())
		opts = RunOptions{WorkDir: localRoot, Scope: scope, Prompter: prompter, Targets: targetSet{"linux": target}, Evaluator: evaluator}
	})

	step := func(kind, id, config string) FixtureTest {
		return FixtureTest{Name: id, SourceDir: filepath.Join(localRoot, "fixtures"),
			Step: &StepSpec{ID: id, Kind: kind, RunsOn: "linux", Config: json.RawMessage(config)}}
	}

	It("runs the step in the target's stdio worker and lands its outputs, exports and paths here", func() {
		result := runStep(context.Background(), step("remote_probe", "probe", `{"seen":"{{.steps.first.value}}"}`), opts)

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(target.argv).To(Equal([]string{"/opt/gavel", WorkerCommand, WorkerStdioFlag}))
		Expect(target.calls).To(Equal([]string{"up:" + localRoot, "exec:" + target.root, "down:" + localRoot}))
		Expect(prompter.asked).To(Equal([]string{"name?"}))
		Expect(scope.StepOutputs()["probe"]).To(Equal(map[string]any{
			"answer": "ada", "seen": "v1", "seeded": "from-host", "dir": filepath.Join(localRoot, "fixtures")}))
		Expect(scope.Env.Map()).To(HaveKeyWithValue("PROBE_ANSWER", "ada"))
		Expect(scope.Env.Origin("PROBE_ANSWER")).To(Equal("probe"))
		Expect(result.Metadata["runsOn"]).To(Equal(RunsOnReport{Target: "linux", Syncer: "inprocess"}))
	})

	It("runs a HostKind step here with its target resolved", func() {
		result := runStep(context.Background(), step("host_probe", "build", `{}`), opts)

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(target.calls).To(BeEmpty())
		Expect(scope.StepOutputs()["build"]).To(Equal(map[string]any{"target": "linux"}))
	})

	It("fails a remote step whose run has no targets", func() {
		opts.Targets = nil
		result := runStep(context.Background(), step("remote_probe", "probe", `{}`), opts)

		Expect(result.Status).To(Equal(task.StatusERR))
		Expect(result.Error).To(ContainSubstring("runsOn: linux needs a remote target"))
		Expect(scope.StepOutputs()).NotTo(HaveKey("probe"))
	})
})
