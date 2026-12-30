package stepplugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/plugin"
	"github.com/flanksource/commons-db/plugin/fixturestep"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/types"
)

// serveVariable makes this test binary the plugin of the kind it names.
const serveVariable = "FIXTURE_ACME_SERVES"

func TestStepPlugin(t *testing.T) {
	if kind := os.Getenv(serveVariable); kind != "" {
		if err := fixturestep.Serve(context.Background(), acme(kind)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	RegisterFailHandler(Fail)
	RunSpecs(t, "Step plugins")
}

// acme answers with what it was asked, under the kind it is named.
type acme string

func (a acme) Info() fixturestep.Info {
	if a == "acme-broken" {
		return fixturestep.Info{Kind: "something-else", Schema: json.RawMessage(`{}`)}
	}
	return fixturestep.Info{
		Kind: string(a), Label: "Acme", Icon: "rocket", RawKeys: []string{"raw"},
		Schema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
			"say":{"type":"string"},"raw":{"type":"string"},"fail":{"type":"boolean"},"warn":{"type":"string"},"error":{"type":"string"},"db":{},"secret":{}}}`),
		Connections: []fixturestep.ConnectionKey{{Key: "db"}, {Key: "secret", Credentials: true}},
	}
}

func (a acme) Execute(_ context.Context, request fixturestep.ExecuteRequest, run fixturestep.Run) (fixturestep.Outcome, error) {
	var config struct {
		Say, Raw, Warn, Error string
		Fail                  bool
	}
	if err := json.Unmarshal(request.Config, &config); err != nil {
		return fixturestep.Outcome{}, err
	}
	if err := run.Log("said " + config.Say + "\n"); err != nil {
		return fixturestep.Outcome{}, err
	}
	outcome := fixturestep.Outcome{Status: fixturestep.StatusPassed, Message: "done", Handle: json.RawMessage(`{"n":1}`),
		View:    json.RawMessage(`{"node":{"kind":"text"}}`),
		Outputs: map[string]any{"say": config.Say, "raw": config.Raw, "count": 3, "id": int64(9007199254740993), "dir": request.FixtureDir, "connections": request.Connections, "config": string(request.Config)}}
	if config.Error != "" {
		outcome.Findings = append(outcome.Findings, fixturestep.Finding{Severity: fixturestep.SeverityError, Rule: "acme-rule", Message: config.Error})
	}
	if config.Warn != "" {
		outcome.Findings = append(outcome.Findings, fixturestep.Finding{Severity: fixturestep.SeverityWarning, Rule: "acme-rule", Message: config.Warn, File: "a.yaml", Line: 3})
	}
	if config.Fail {
		outcome.Status, outcome.Message = fixturestep.StatusFailed, "it went wrong"
	}
	return outcome, nil
}

func (acme) Observe(_ context.Context, request fixturestep.ObserveRequest) (fixturestep.Observation, error) {
	return fixturestep.Observation{Outputs: map[string]any{"id": int64(9007199254740993), "ready": string(request.Handle) == `{"n":1}`}}, nil
}

var _ = Describe("a kind of step a plugin adds", func() {
	var dir string
	install := func(kind string) {
		GinkgoHelper()
		script := fmt.Sprintf("#!/bin/sh\n%s=%s exec '%s' -test.run='^TestStepPlugin$'\n", serveVariable, kind, os.Args[0])
		Expect(os.WriteFile(filepath.Join(dir, "fixture-"+kind), []byte(script), 0o700)).To(Succeed())
	}
	discover := func() []plugin.Binary {
		return fixturestep.Family(fixtures.DefaultKinds.Taken).Discover(plugin.SearchPath{Dirs: dir})
	}
	run := func(ctx context.Context, document string) []fixtures.FixtureResult {
		GinkgoHelper()
		path := filepath.Join(dir, "acme.fixture.yaml")
		Expect(os.WriteFile(path, []byte("kind: Fixture\nsteps:\n"+document), 0o600)).To(Succeed())
		file, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})
		Expect(err).ToNot(HaveOccurred())
		results, _, err := fixtures.RunNodes(ctx, []*fixtures.FixtureNode{file}, fixtures.RunOptions{WorkDir: dir})
		Expect(err).ToNot(HaveOccurred())
		return results
	}
	outputs := func(result fixtures.FixtureResult) map[string]any {
		GinkgoHelper()
		Expect(result.Metadata["outputs"]).To(BeAssignableToTypeOf(map[string]any{}), result.Error)
		return result.Metadata["outputs"].(map[string]any)
	}

	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		install("acme")
		var registry *fixturestep.Registry
		fixtures.DefaultKinds.Plugins = func() fixtures.KindSource {
			if registry == nil {
				registry = fixturestep.Open(fixturestep.Options{Binaries: discover(), Host: "test"})
			}
			return Source{Registry: registry}
		}
		DeferCleanup(func() {
			fixtures.DefaultKinds.Plugins = nil
			Expect(registry.Close()).To(Succeed())
		})
	})

	It("runs with its templates rendered, but for the keys it keeps, and gives its outputs to later steps", func(ctx SpecContext) {
		results := run(ctx, `
  - {id: first, kind: acme, say: hello, raw: "{{.not.rendered}}", cel: count == 3}
  - {id: second, kind: acme, say: "{{.steps.first.say}} again"}
`)
		Expect(results).To(HaveLen(2))
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		Expect(results[0].Stdout).To(ContainSubstring("said hello"))
		Expect(results[0].Metadata).To(HaveKey(fixtures.ViewMetadataKey))
		Expect(outputs(results[0])).To(And(HaveKeyWithValue("raw", "{{.not.rendered}}"), HaveKeyWithValue("dir", dir)))
		Expect(outputs(results[1])).To(HaveKeyWithValue("say", "hello again"))
	})

	It("fails with the plugin's message, and warns of its findings", func(ctx SpecContext) {
		Expect(run(ctx, "  - {id: bad, kind: acme, fail: true}\n")[0]).To(And(HaveField("Status", task.StatusFAIL), HaveField("Error", ContainSubstring("it went wrong"))))
		warned := run(ctx, "  - {id: odd, kind: acme, warn: careful}\n")[0]
		Expect(warned.Status).To(Equal(task.StatusWarning), warned.Error)
		Expect(warned.Children).To(HaveLen(1))
		Expect(warned.Children[0].Name).To(Equal("acme-rule: careful"))
	})

	It("fails for an error it found, whatever else it found, and stops the steps after it", func(ctx SpecContext) {
		results := run(ctx, "  - {id: bad, kind: acme, error: broken, warn: careful}\n  - {id: after, kind: acme}\n")
		Expect(results[0].Status).To(Equal(task.StatusFAIL), results[0].Error)
		Expect(results[0].Children).To(HaveLen(2))
		Expect(results[1].Status).To(Equal(task.StatusSKIP), results[1].Error)
	})

	It("keeps a whole number past 2^53, run or waited on", func(ctx SpecContext) {
		results := run(ctx, `
  - {id: first, kind: acme, cel: id == 9007199254740993}
  - {id: waits, kind: acme, wait: {until: ready && id == 9007199254740993, attempts: 2, interval: 10ms}}
  - {id: second, kind: acme, say: "{{.steps.first.id}}"}
`)
		for _, result := range results {
			Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		}
		Expect(outputs(results[2])).To(HaveKeyWithValue("say", "9007199254740993"))
	})

	It("can be waited on", func(ctx SpecContext) {
		result := run(ctx, "  - {id: waits, kind: acme, wait: {until: ready, attempts: 2, interval: 10ms}}\n")[0]
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
	})

	It("gets credentials only for a connection it asked them of", func(ctx SpecContext) {
		result := run(ctx, `
  - id: connects
    kind: acme
    db: {type: postgres, url: "postgres://db.example/app", username: ada, password: hunter2}
    secret: {type: postgres, url: "postgres://db.example/app", username: ada, password: hunter2}
`)[0]
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		connections := outputs(result)["connections"].(map[string]any)
		Expect(connections["db"]).To(Equal(map[string]any{"name": "inline", "type": "postgres"}))
		Expect(connections["secret"]).To(And(HaveKeyWithValue("username", "ada"), HaveKey("url")))

		var config map[string]any
		Expect(json.Unmarshal([]byte(outputs(result)["config"].(string)), &config)).To(Succeed())
		Expect(config["db"]).To(Equal(map[string]any{"name": "inline", "type": "postgres"}))
		Expect(config["secret"]).To(HaveKeyWithValue("password", "hunter2"))
	})

	It("refuses config its schema does not have, the background, and a remote runner", func(ctx SpecContext) {
		for document, message := range map[string]string{
			"  - {id: a, kind: acme, typo: 1}\n":          "typo",
			"  - {id: a, kind: acme, background: true}\n": "cannot run in the background",
		} {
			path := filepath.Join(dir, "refused.fixture.yaml")
			Expect(os.WriteFile(path, []byte("kind: Fixture\nsteps:\n"+document), 0o600)).To(Succeed())
			_, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})
			Expect(err).To(MatchError(ContainSubstring(message)))
		}
		result := run(ctx, "  - {id: a, kind: acme, runsOn: linux}\n")[0]
		Expect(result.Error).To(ContainSubstring(`kind "acme" only runs on this host`))
	})

	It("cannot replace a kind gavel has, and one that does not answer leaves the others", func() {
		install("exec")
		install("acme-broken")
		problems := map[string]string{}
		for _, binary := range discover() {
			problems[binary.Type] = binary.Problem
		}
		Expect(problems).To(And(HaveKeyWithValue("exec", ContainSubstring("built in")), HaveKeyWithValue("acme", "")))
		Expect(fixtures.DefaultKinds.Names()).To(ContainElements("acme", "acme-broken", "exec"))

		_, err := fixtures.DefaultKinds.Lookup("acme-broken")
		Expect(err).To(MatchError(ContainSubstring("something-else")))
		schema, err := fixtures.DocumentSchema(nil)
		Expect(err).ToNot(HaveOccurred())
		encoded, err := json.Marshal(schema)
		Expect(err).ToNot(HaveOccurred())
		Expect(string(encoded)).To(And(ContainSubstring(`"acme"`), Not(ContainSubstring("acme-broken"))))
	})

	It("is unknown once plugins are off", func() {
		fixtures.DefaultKinds.Plugins = nil
		_, err := fixtures.DefaultKinds.Lookup("acme")
		Expect(err).To(MatchError(ContainSubstring(`unknown fixture step kind "acme"`)))
	})
})
