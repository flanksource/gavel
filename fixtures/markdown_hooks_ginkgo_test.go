package fixtures_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/types"
)

type envHook struct{}

func (envHook) Name() string { return "md-env-hook" }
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

const rows = "| Name | Command |\n| --- | --- |\n| first | echo one |\n| second | echo two |\n"

var _ = Describe("markdown fixture front-matter include and hooks", func() {
	var dir string
	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		DeferCleanup(fixtures.DefaultHooks.Replace(envHook{}))
	})

	write := func(name, content string) string {
		GinkgoHelper()
		path := filepath.Join(dir, name)
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
		return path
	}
	parse := func(document string, opts fixtures.ParseOptions) (*fixtures.FixtureNode, error) {
		return fixtures.ParseMarkdownDocument("doc.fixture.md", document, dir, opts)
	}
	testsOf := func(root *fixtures.FixtureNode) []*fixtures.FixtureTest {
		var tests []*fixtures.FixtureTest
		root.Walk(func(node *fixtures.FixtureNode) { tests = append(tests, node.Test) })
		return tests
	}
	hookKeys := func(root *fixtures.FixtureNode) map[string][]string {
		keys := map[string][]string{}
		for _, test := range testsOf(root) {
			keys[test.Name] = []string{}
			for _, hook := range test.StepSpec().Hooks {
				keys[test.Name] = append(keys[test.Name], hook.Key())
			}
		}
		return keys
	}

	It("lowers front-matter hooks onto each row selected by kind", func() {
		root, err := parse("---\nhooks:\n  - {name: all, kind: md-env-hook, env: {A: a}}\n  - {name: queries, kind: md-env-hook, on: {kinds: [query]}}\n---\n"+rows, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(hookKeys(root)).To(Equal(map[string][]string{"first": {"all"}, "second": {"all"}}))
	})

	It("merges a front-matter include under the front matter's own env and hooks", func() {
		write("base.partial.yaml", "kind: FixturePartial\nenv: {A: base, B: base}\nhooks:\n  - {name: base, kind: md-env-hook}\n")
		root, err := parse("---\ninclude: [./base.partial.yaml]\nenv: {B: own}\nhooks:\n  - {name: own, kind: md-env-hook}\n---\n"+rows, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(testsOf(root)[0].Env).To(Equal(map[string]any{"A": "base", "B": "own"}))
		Expect(hookKeys(root)).To(Equal(map[string][]string{"first": {"base", "own"}, "second": {"base", "own"}}))
	})

	It("applies ParseOptions.Includes to a markdown file parsed from disk", func() {
		write("caller.partial.yaml", "kind: FixturePartial\nenv: {FROM: caller}\nhooks:\n  - {name: caller, kind: md-env-hook}\n")
		path := write("doc.fixture.md", rows)
		root, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{Includes: []string{"caller.partial.yaml"}, BaseDir: dir})
		Expect(err).NotTo(HaveOccurred())
		Expect(testsOf(root)[0].Env).To(Equal(map[string]any{"FROM": "caller"}))
		Expect(hookKeys(root)).To(Equal(map[string][]string{"first": {"caller"}, "second": {"caller"}}))
	})

	It("runs a markdown command with the hook's env", func() {
		root, err := parse("---\nhooks:\n  - {kind: md-env-hook, env: {HOOKED: yes-from-hook}}\n---\n| Name | Command | CEL |\n| --- | --- | --- |\n| env | printenv HOOKED | stdout == 'yes-from-hook\\n' |\n", fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		results, _, err := fixtures.RunNodes(context.Background(), root.Children, fixtures.RunOptions{WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(1))
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
	})

	It("fails loudly on an unknown include, a step selector and partial defaults", func() {
		_, err := parse("---\ninclude: [./missing.partial.yaml]\n---\n"+rows, fixtures.ParseOptions{})
		Expect(err).To(MatchError(ContainSubstring("include ./missing.partial.yaml (from doc.fixture.md): read partial")))

		_, err = parse("---\nhooks:\n  - {kind: md-env-hook, on: {steps: [build]}}\n---\n"+rows, fixtures.ParseOptions{})
		Expect(err).To(MatchError(ContainSubstring(`selects step "build", which the document does not have`)))

		write("defaults.partial.yaml", "kind: FixturePartial\ndefaults: {timeout: 5s}\n")
		_, err = parse("---\ninclude: [./defaults.partial.yaml]\n---\n"+rows, fixtures.ParseOptions{})
		Expect(err).To(MatchError(ContainSubstring("sets defaults:, which markdown fixtures do not support")))
	})
})
