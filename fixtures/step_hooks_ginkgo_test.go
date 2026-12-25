package fixtures

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// fakeHookConfig scripts a fake-hook entry: its tag in the log, the env its
// runs add and which of its phases fail.
type fakeHookConfig struct {
	Tag        string            `json:"tag"`
	Env        map[string]string `json:"env"`
	FailBefore bool              `json:"failBefore"`
	FailAfter  bool              `json:"failAfter"`
}

// fakeHook logs every Before and After it runs and numbers its runs, so a
// spec sees which attempt each run belonged to.
type fakeHook struct {
	mu   sync.Mutex
	log  []string
	runs atomic.Int32
}

func (h *fakeHook) Name() string { return "fake-hook" }
func (h *fakeHook) Schema() json.RawMessage {
	return json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
		"tag":{"type":"string"},"env":{"type":"object","additionalProperties":{"type":"string"}},
		"failBefore":{"type":"boolean"},"failAfter":{"type":"boolean"}}}`)
}

func (h *fakeHook) record(entry string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.log = append(h.log, entry)
}

func (h *fakeHook) entries() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.log...)
}

func (h *fakeHook) Before(_ context.Context, step *StepContext, config json.RawMessage) (HookRun, error) {
	var cfg fakeHookConfig
	if err := json.Unmarshal(config, &cfg); err != nil {
		return nil, err
	}
	h.record("before:" + cfg.Tag + ":" + stepLabel(step))
	if cfg.FailBefore {
		return nil, errors.New("before boom")
	}
	return &fakeHookRun{hook: h, cfg: cfg, id: int(h.runs.Add(1))}, nil
}

type fakeHookRun struct {
	hook *fakeHook
	cfg  fakeHookConfig
	id   int
}

func (r *fakeHookRun) Env() map[string]string {
	env := map[string]string{"RUN_ID": fmt.Sprint(r.id)}
	for key, value := range r.cfg.Env {
		env[key] = value
	}
	return env
}

func (r *fakeHookRun) After(_ context.Context, step *StepContext, outcome *StepOutcome) error {
	r.hook.record(fmt.Sprintf("after:%s:%s:%d", r.cfg.Tag, stepLabel(step), r.id))
	if r.cfg.FailAfter {
		return errors.New("after boom")
	}
	return nil
}

func useFakeHook() *fakeHook {
	hook := &fakeHook{}
	DeferCleanup(DefaultHooks.Replace(hook))
	return hook
}

func fakeHookSpec(name, config string) HookSpec {
	return HookSpec{Name: name, Kind: "fake-hook", Config: json.RawMessage(config)}
}

func parseHookedDocument(body string) (*FixtureNode, error) {
	return ParseFixtureDocuments(filepath.Join(GinkgoT().TempDir(), "hooks.fixture.yaml"), []byte(body), ParseOptions{})
}

// hooksByStep lists each parsed step's resolved hooks as name=config.
func hooksByStep(root *FixtureNode) map[string][]string {
	GinkgoHelper()
	hooks := map[string][]string{}
	for _, test := range testsOf(root) {
		entries := []string{}
		for _, hook := range test.Step.Hooks {
			entries = append(entries, hook.Key()+"="+string(hook.Config))
		}
		hooks[test.Step.ID] = entries
	}
	return hooks
}

var _ = Describe("step hooks around each attempt", func() {
	var (
		hook *fakeHook
		seen *sync.Map
	)
	BeforeEach(func() {
		hook, seen = useFakeHook(), &sync.Map{}
		useKind(fakeKind{name: "hooked", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			hook.record("execute:" + stepLabel(step))
			opts, err := step.Opts.ChildEnv()
			if err != nil {
				return StepOutcome{}, err
			}
			seen.Store(stepLabel(step), opts)
			outcome := StepOutcome{Result: FixtureResult{Status: task.StatusPASS}}
			if step.Spec.ID == "first" {
				outcome.Exports = map[string]string{"SHARED": "scope"}
			}
			return outcome, nil
		}})
	})

	It("runs Before in order, After in reverse, and reports each hook", func() {
		results := runSteps(StepSpec{ID: "build", Kind: "hooked",
			Hooks: []HookSpec{fakeHookSpec("a", `{"tag":"a"}`), fakeHookSpec("b", `{"tag":"b"}`)}})

		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		Expect(hook.entries()).To(Equal([]string{"before:a:build", "before:b:build", "execute:build", "after:b:build:2", "after:a:build:1"}))
		reports := metadataJSON(results[0])["hooks"].([]any)
		Expect(reports).To(HaveLen(2))
		Expect(reports[0]).To(SatisfyAll(HaveKeyWithValue("name", "a"), HaveKeyWithValue("kind", "fake-hook"), HaveKey("durationMs"), Not(HaveKey("error"))))
		Expect(reports[1]).To(HaveKeyWithValue("name", "b"))
	})

	It("hands the attempt's hook env to every child, over scope env, for that step only", func() {
		runSteps(
			StepSpec{ID: "first", Kind: "hooked"},
			StepSpec{ID: "second", Kind: "hooked", Hooks: []HookSpec{
				fakeHookSpec("a", `{"tag":"a","env":{"SHARED":"a","ONLY_A":"1"}}`),
				fakeHookSpec("b", `{"tag":"b","env":{"SHARED":"hook"}}`)}},
			StepSpec{ID: "third", Kind: "hooked"},
		)

		pick := func(label string) []string {
			env, ok := seen.Load(label)
			Expect(ok).To(BeTrue(), label)
			vars := env.(map[string]string)
			return []string{vars["SHARED"], vars["ONLY_A"], vars["RUN_ID"]}
		}
		Expect(pick("second")).To(Equal([]string{"hook", "1", "2"}))
		Expect(pick("third")).To(Equal([]string{"scope", "", ""}))
	})

	It("starts a fresh run for every retry attempt", func() {
		attempts := 0
		useKind(fakeKind{name: "flaky", execute: func(context.Context, *StepContext) (StepOutcome, error) {
			attempts++
			if attempts == 1 {
				return StepOutcome{}, errors.New("first attempt fails")
			}
			return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}}, nil
		}})
		results := runSteps(StepSpec{ID: "flaky", Kind: "flaky", Retry: &RetryPolicy{Attempts: 2, When: "true"},
			Hooks: []HookSpec{fakeHookSpec("a", `{"tag":"a"}`)}})

		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		Expect(hook.entries()).To(Equal([]string{"before:a:flaky", "after:a:flaky:1", "before:a:flaky", "after:a:flaky:2"}))
	})

	It("gives every foreach item a run of its own, even concurrently", func() {
		results := runSteps(StepSpec{ID: "each", Kind: "hooked", Foreach: "['x','y','z']", Concurrency: 3,
			Hooks: []HookSpec{fakeHookSpec("a", `{"tag":"a"}`)}})

		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		ids := map[string]bool{}
		for i := range 3 {
			env, ok := seen.Load(fmt.Sprintf("each[%d]", i))
			Expect(ok).To(BeTrue())
			id := env.(map[string]string)["RUN_ID"]
			ids[id] = true
			Expect(hook.entries()).To(ContainElement(fmt.Sprintf("after:a:each[%d]:%s", i, id)))
		}
		Expect(ids).To(Equal(map[string]bool{"1": true, "2": true, "3": true}))
		Expect(hook.entries()).To(HaveLen(9))
	})

	It("fails the attempt on a Before error without executing, ending the hooks already started", func() {
		results := runSteps(StepSpec{ID: "build", Kind: "hooked", Hooks: []HookSpec{
			fakeHookSpec("a", `{"tag":"a"}`), fakeHookSpec("b", `{"tag":"b","failBefore":true}`), fakeHookSpec("c", `{"tag":"c"}`)}})

		Expect(hook.entries()).To(Equal([]string{"before:a:build", "before:b:build", "after:a:build:1"}))
		Expect(results[0].Status).To(Equal(task.StatusERR))
		Expect(results[0].Error).To(Equal("hook b: before boom"))
		reports := metadataJSON(results[0])["hooks"].([]any)
		Expect(reports).To(HaveLen(2))
		Expect(reports[1]).To(SatisfyAll(HaveKeyWithValue("name", "b"), HaveKeyWithValue("error", "before boom")))
	})

	It("fails the step on an After error, after the outcome's own error", func() {
		useKind(fakeKind{name: "broken", execute: func(context.Context, *StepContext) (StepOutcome, error) {
			return StepOutcome{}, errors.New("kind boom")
		}})
		results := runSteps(
			StepSpec{ID: "passes", Kind: "hooked", ContinueOnError: true, Hooks: []HookSpec{fakeHookSpec("a", `{"tag":"a","failAfter":true}`)}},
			StepSpec{ID: "fails", Kind: "broken", Hooks: []HookSpec{fakeHookSpec("a", `{"tag":"a","failAfter":true}`)}},
		)

		Expect([]task.Status{results[0].Status, results[1].Status}).To(Equal([]task.Status{task.StatusFAIL, task.StatusERR}))
		Expect(results[0].Error).To(Equal("hook a: after boom"))
		Expect(results[1].Error).To(Equal("kind boom; hook a: after boom"))
	})

	It("keeps the attempt's hook env for its wait observations and teardown, and its outputs past the wait", func() {
		var observed, tornDown string
		useKind(observingKind{
			fakeKind: fakeKind{name: "polled", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
				return StepOutcome{Result: FixtureResult{Status: task.StatusPASS},
					Outputs: map[string]any{"outputs": map[string]any{"answer": "42"}},
					Cleanup: func(context.Context) error { tornDown = step.ChildEnv()["RUN_ID"]; return nil }}, nil
			}},
			observe: func(_ context.Context, step *StepContext, _ any) (map[string]any, error) {
				observed = step.ChildEnv()["RUN_ID"]
				return map[string]any{"ready": true}, nil
			},
		})
		results := runSteps(StepSpec{ID: "polled", Kind: "polled", Wait: &WaitPolicy{Until: "ready"},
			CEL: "ready && outputs.outputs.answer == '42'", Hooks: []HookSpec{fakeHookSpec("a", `{"tag":"a"}`)}})

		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error+results[0].CELTrace)
		Expect([]string{observed, tornDown}).To(Equal([]string{"1", "1"}))
	})

	It("runs no hooks around a skipped step", func() {
		results := runSteps(StepSpec{ID: "gated", Kind: "hooked", If: "false", Hooks: []HookSpec{fakeHookSpec("a", `{"tag":"a"}`)}})

		Expect(results[0].Status).To(Equal(task.StatusSKIP))
		Expect(hook.entries()).To(BeEmpty())
	})

	It("round-trips a step's hooks through JSON with their inline config", func() {
		disabled := false
		spec := StepSpec{ID: "build", Kind: "hooked", Hooks: []HookSpec{{Name: "files", Kind: "fake-hook",
			On: &HookSelector{Kinds: []string{"hooked"}, Steps: []string{"build"}}, Enabled: &disabled,
			Config: json.RawMessage(`{"tag":"t","env":{"X":"1"}}`)}}}
		raw, err := json.Marshal(spec)
		Expect(err).NotTo(HaveOccurred())
		var decoded StepSpec
		Expect(json.Unmarshal(raw, &decoded)).To(Succeed())
		Expect(decoded.Hooks).To(HaveLen(1))
		Expect(string(decoded.Hooks[0].Config)).To(MatchJSON(`{"tag":"t","env":{"X":"1"}}`))
		decoded.Hooks[0].Config = spec.Hooks[0].Config
		Expect(decoded).To(Equal(spec))
	})
})

var _ = Describe("hooks: declarations", func() {
	BeforeEach(func() {
		useFakeHook()
		useKind(fakeKind{name: "hooked", execute: passing(nil, nil)})
		useKind(fakeKind{name: "other-hooked", execute: passing(nil, nil)})
	})

	It("resolves each step's hooks: selected by kind and id, overridden or opted out per step", func() {
		root, err := parseHookedDocument(`kind: Fixture
hooks:
  - {name: a, kind: fake-hook, tag: a}
  - {name: b, kind: fake-hook, tag: b, on: {kinds: [other-hooked]}}
  - {name: c, kind: fake-hook, tag: c, on: {steps: [two]}}
steps:
  - {id: one, kind: hooked}
  - id: two
    kind: hooked
    hooks:
      - {name: d, kind: fake-hook, tag: d}
      - {name: a, tag: a2}
  - id: three
    kind: other-hooked
    hooks:
      - {name: a, enabled: false}
`)
		Expect(err).NotTo(HaveOccurred())
		Expect(hooksByStep(root)).To(Equal(map[string][]string{
			"one":   {`a={"tag":"a"}`},
			"two":   {`a={"tag":"a2"}`, `c={"tag":"c"}`, `d={"tag":"d"}`},
			"three": {`b={"tag":"b"}`},
		}))
	})

	It("merges a step's hook over the document's as a layer does: config key-wise, null deletes, $patch: delete drops", func() {
		root, err := parseHookedDocument(`kind: Fixture
hooks:
  - {name: a, kind: fake-hook, tag: a, env: {X: "1", Y: "2"}}
steps:
  - {id: merged, kind: hooked, hooks: [{name: a, env: {Y: "3"}}]}
  - {id: nulled, kind: hooked, hooks: [{name: a, tag: null}]}
  - {id: deleted, kind: hooked, hooks: [{name: a, $patch: delete}]}
`)
		Expect(err).NotTo(HaveOccurred())
		Expect(hooksByStep(root)).To(Equal(map[string][]string{
			"merged":  {`a={"env":{"X":"1","Y":"3"},"tag":"a"}`},
			"nulled":  {`a={"env":{"X":"1","Y":"2"}}`},
			"deleted": {},
		}))
	})

	It("leaves a background step out of a hook that does not name it", func() {
		useKind(backgroundKind{fakeKind: fakeKind{name: "watcher", execute: passing(nil, nil)},
			start: func(context.Context, *StepContext) (BackgroundHandle, error) {
				return handleFunc(func(context.Context) FixtureResult { return FixtureResult{Status: task.StatusPASS} }), nil
			}})
		root, err := parseHookedDocument("kind: Fixture\nhooks: [{name: a, kind: fake-hook}]\nsteps: [{id: bg, kind: watcher, background: true}, {id: fg, kind: hooked}]\n")
		Expect(err).NotTo(HaveOccurred())
		Expect(hooksByStep(root)).To(Equal(map[string][]string{"bg": {}, "fg": {"a="}}))
	})

	DescribeTable("refuses a declaration it cannot run",
		func(body, want string) {
			_, err := parseHookedDocument(body)
			Expect(err).To(MatchError(ContainSubstring(want)))
		},
		Entry("an unknown hook kind, listing the registered ones",
			"kind: Fixture\nhooks: [{name: a, kind: nope}]\nsteps: [{id: one, kind: hooked}]\n",
			`hook "a": unknown hook kind "nope" (registered: [fake-hook`),
		Entry("config the hook's schema refuses",
			"kind: Fixture\nhooks: [{name: a, kind: fake-hook, tagg: a}]\nsteps: [{id: one, kind: hooked}]\n",
			`hook "a": config does not match the fake-hook schema`),
		Entry("a step's config the hook's schema refuses",
			"kind: Fixture\nhooks: [{name: a, kind: fake-hook}]\nsteps: [{id: one, kind: hooked, hooks: [{name: a, failBefore: 'no'}]}]\n",
			`step "one": hook "a": config does not match the fake-hook schema`),
		Entry("two document hooks with one name",
			"kind: Fixture\nhooks: [{name: a, kind: fake-hook}, {name: a, kind: fake-hook}]\nsteps: [{id: one, kind: hooked}]\n",
			`hook "a" is declared twice`),
		Entry("two step hooks with one name",
			"kind: Fixture\nsteps: [{id: one, kind: hooked, hooks: [{kind: fake-hook}, {kind: fake-hook}]}]\n",
			`step "one": hook "fake-hook" is declared twice`),
		Entry("a selector naming a step the document does not have",
			"kind: Fixture\nhooks: [{name: a, kind: fake-hook, on: {steps: [missing]}}]\nsteps: [{id: one, kind: hooked}]\n",
			`hook "a" selects step "missing", which the document does not have`),
		Entry("a hook naming a background step",
			"kind: Fixture\nhooks: [{name: a, kind: fake-hook, on: {steps: [bg]}}]\nsteps: [{id: bg, kind: hooked, background: true}]\n",
			`step "bg": hook "a" selects a background step`),
		Entry("a background step declaring a hook of its own",
			"kind: Fixture\nsteps: [{id: bg, kind: hooked, background: true, hooks: [{kind: fake-hook}]}]\n",
			`step "bg": hook "fake-hook" selects a background step`),
		Entry("a step hook that names no kind and overrides nothing",
			"kind: Fixture\nsteps: [{id: one, kind: hooked, hooks: [{name: x}]}]\n",
			`step "one": hook "x" names no kind and the document declares no hook "x"`),
	)
})

var _ = Describe("hooks on a remote step", func() {
	It("run in the worker that runs the step, reported on the landed result", func() {
		hook := useFakeHook()
		useKind(newEchoKind())
		localRoot := GinkgoT().TempDir()
		runner := &inProcessRunner{name: "linux", root: GinkgoT().TempDir()}
		scope := NewStepScope(os.Environ())
		DeferCleanup(func() { _, _ = scope.Teardown(context.Background()) })
		test := FixtureTest{Name: "remote", SourceDir: localRoot, Step: &StepSpec{ID: "remote", Kind: "echo", RunsOn: "linux",
			Config: json.RawMessage(`{"say":"hi"}`), Hooks: []HookSpec{fakeHookSpec("a", `{"tag":"a"}`)}}}

		result := runStep(context.Background(), test, RunOptions{WorkDir: localRoot, Scope: scope, Runners: runnerSet{"linux": runner}})

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(hook.entries()).To(Equal([]string{"before:a:remote", "after:a:remote:1"}))
		Expect(metadataJSON(result)["hooks"]).To(ConsistOf(HaveKeyWithValue("name", "a")))
	})
})
