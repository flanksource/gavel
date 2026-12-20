package types

import (
	"context"
	"encoding/json"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

// envHook adds its config's env to every attempt it wraps.
type envHook struct{}

func (envHook) Name() string { return "env-hook" }
func (envHook) Schema() json.RawMessage {
	return json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"env":{"type":"object","additionalProperties":{"type":"string"}}}}`)
}

func (envHook) Before(_ context.Context, _ *fixtures.StepContext, config json.RawMessage) (fixtures.HookRun, error) {
	var cfg struct {
		Env map[string]string `json:"env"`
	}
	if err := json.Unmarshal(config, &cfg); err != nil {
		return nil, err
	}
	return envRun(cfg.Env), nil
}

type envRun map[string]string

func (r envRun) Env() map[string]string { return r }
func (envRun) After(context.Context, *fixtures.StepContext, *fixtures.StepOutcome) error {
	return nil
}

var _ = Describe("a hook around an exec step", func() {
	It("hands its env to the step's process over the runner's own environment", func() {
		DeferCleanup(fixtures.DefaultHooks.Replace(envHook{}))
		GinkgoT().Setenv("GITHUB_OUTPUT", "/runner/own/output")
		results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(`
kind: Fixture
hooks:
  - {kind: env-hook, env: {GITHUB_OUTPUT: /hook/output, EXTRA: added}}
steps:
  - id: show
    kind: exec
    script: echo "$GITHUB_OUTPUT $EXTRA"
    cel: stdout == "/hook/output added\n"
`), fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})

		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(1))
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error+results[0].Stdout+results[0].CELTrace)
	})

	It("wins over the document's and the step's own env", func() {
		DeferCleanup(fixtures.DefaultHooks.Replace(envHook{}))
		results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(`
kind: Fixture
env: {GITHUB_OUTPUT: /document/output}
hooks:
  - {kind: env-hook, env: {GITHUB_OUTPUT: /hook/output}}
steps:
  - id: show
    kind: exec
    env: {GITHUB_OUTPUT: /step/output}
    script: echo "$GITHUB_OUTPUT"
    cel: stdout == "/hook/output\n"
`), fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})

		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(1))
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error+results[0].Stdout+results[0].CELTrace)
	})
})
