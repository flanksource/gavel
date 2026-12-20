package fixtures

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

var _ = Describe("partial fixture files", func() {
	var dir string
	BeforeEach(func() { dir = GinkgoT().TempDir() })

	write := func(rel, content string) string {
		GinkgoHelper()
		path := filepath.Join(dir, rel)
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
		return path
	}
	load := func(document string, opts ParseOptions) ([]fixtureDocument, error) {
		GinkgoHelper()
		path := write("doc.fixture.yaml", document)
		return loadFixtureDocuments(path, []byte(document), opts)
	}
	hooksOf := func(document string, opts ParseOptions) []map[string]any {
		GinkgoHelper()
		docs, err := load(document, opts)
		Expect(err).NotTo(HaveOccurred())
		encoded, err := json.Marshal(docs[0].Hooks)
		Expect(err).NotTo(HaveOccurred())
		var view []map[string]any
		Expect(json.Unmarshal(encoded, &view)).To(Succeed())
		return view
	}
	registered := func(label, yaml string) string {
		name := fmt.Sprintf("h2-%s-%d", label, time.Now().UnixNano())
		RegisterPartial(name, []byte(yaml))
		return PartialRefPrefix + name
	}

	Describe("merging", func() {
		It("layers env by key, defaults field by field and runsOn last-wins under the document", func() {
			write("base.partial.yaml", `kind: FixturePartial
env: {A: from-partial, B: from-partial}
defaults: {timeout: 30s, retry: {attempts: 2}}
runsOn: partial-runner
traces: [http]
connections: {lab: conn-a, db: conn-b}
`)
			path := write("doc.fixture.yaml", `kind: Fixture
include: [./base.partial.yaml]
env: {B: from-doc, C: from-doc}
defaults: {retry: {attempts: 5}}
connections: {lab: conn-c}
steps:
  - eval: "1"
`)
			data, err := os.ReadFile(path)
			Expect(err).NotTo(HaveOccurred())
			tree, err := ParseFixtureDocuments(path, data, ParseOptions{})
			Expect(err).NotTo(HaveOccurred())
			var test *FixtureTest
			tree.Walk(func(n *FixtureNode) {
				if n.Test != nil && test == nil {
					test = n.Test
				}
			})
			Expect(test.FrontMatter.Env).To(Equal(map[string]any{"A": "from-partial", "B": "from-doc", "C": "from-doc"}))
			Expect(test.Step.Defaults.Timeout.Std()).To(Equal(30 * time.Second))
			Expect(test.Step.Defaults.Retry.Attempts).To(Equal(5))
			Expect(test.RunsOn).To(Equal("partial-runner"))
			Expect(test.FrontMatter.Traces).NotTo(BeNil())
			Expect(test.Connections.Named).To(Equal(map[string]any{"lab": "conn-c", "db": "conn-b"}))
		})

		It("merges hooks by name, defaulting to kind, narrowing and extending config", func() {
			write("hooks.partial.yaml", `kind: FixturePartial
hooks:
  - kind: recorder
    files: {out: a.txt, err: b.txt}
  - name: audit
    kind: auditor
    on: {kinds: [exec]}
`)
			Expect(hooksOf(`kind: Fixture
include: [./hooks.partial.yaml]
hooks:
  - name: recorder
    files: {err: c.txt}
    on: {steps: [build]}
  - kind: extra
steps: [{eval: "1"}]
`, ParseOptions{})).To(Equal([]map[string]any{
				{"name": "recorder", "kind": "recorder", "files": map[string]any{"out": "a.txt", "err": "c.txt"}, "on": map[string]any{"steps": []any{"build"}}},
				{"name": "audit", "kind": "auditor", "on": map[string]any{"kinds": []any{"exec"}}},
				{"name": "extra", "kind": "extra"},
			}))
		})

		It("drops an inherited hook with $patch: delete", func() {
			write("hooks.partial.yaml", "kind: FixturePartial\nhooks:\n  - {kind: recorder}\n  - {kind: auditor}\n")
			Expect(hooksOf(`kind: Fixture
include: [./hooks.partial.yaml]
hooks:
  - {name: recorder, $patch: delete}
steps: [{eval: "1"}]
`, ParseOptions{})).To(Equal([]map[string]any{{"name": "auditor", "kind": "auditor"}}))
		})

		It("includes nested partials relative to the including file, depth first", func() {
			write("shared/inner.partial.yaml", "kind: FixturePartial\nenv: {WHO: inner, KEEP: inner}\n")
			write("shared/outer.partial.yaml", "kind: FixturePartial\ninclude: [./inner.partial.yaml]\nenv: {WHO: outer}\n")
			docs, err := load("kind: Fixture\ninclude: [./shared/outer.partial.yaml]\nsteps: [{eval: \"1\"}]\n", ParseOptions{})
			Expect(err).NotTo(HaveOccurred())
			Expect(docs[0].Env).To(Equal(map[string]any{"WHO": "outer", "KEEP": "inner"}))
		})

		It("merges a partial reached twice once, at its first position", func() {
			write("c.partial.yaml", "kind: FixturePartial\nenv: {X: c}\n")
			write("a.partial.yaml", "kind: FixturePartial\ninclude: [./c.partial.yaml]\nenv: {X: a}\n")
			write("b.partial.yaml", "kind: FixturePartial\ninclude: [./c.partial.yaml]\n")
			docs, err := load("kind: Fixture\ninclude: [./a.partial.yaml, ./b.partial.yaml]\nsteps: [{eval: \"1\"}]\n", ParseOptions{})
			Expect(err).NotTo(HaveOccurred())
			Expect(docs[0].Env).To(Equal(map[string]any{"X": "a"}))
		})

		It("includes a partial registered in code and refuses its relative includes", func() {
			ref := registered("env", "kind: FixturePartial\nenv: {FROM: code}\nhooks: [{kind: recorder}]\n")
			docs, err := load(fmt.Sprintf("kind: Fixture\ninclude: [%s]\nsteps: [{eval: \"1\"}]\n", ref), ParseOptions{})
			Expect(err).NotTo(HaveOccurred())
			Expect(docs[0].Env).To(Equal(map[string]any{"FROM": "code"}))
			Expect(docs[0].Hooks).To(HaveLen(1))

			relative := registered("relative", "kind: FixturePartial\ninclude: [./sibling.partial.yaml]\n")
			_, err = load(fmt.Sprintf("kind: Fixture\ninclude: [%s]\nsteps: [{eval: \"1\"}]\n", relative), ParseOptions{})
			Expect(err).To(MatchError(ContainSubstring("a registered partial cannot include the relative path")))
		})
	})

	Describe("errors", func() {
		It("names the include chain of a cycle", func() {
			write("a.partial.yaml", "kind: FixturePartial\ninclude: [./b.partial.yaml]\n")
			write("b.partial.yaml", "kind: FixturePartial\ninclude: [./a.partial.yaml]\n")
			_, err := load("kind: Fixture\ninclude: [./a.partial.yaml]\nsteps: [{eval: \"1\"}]\n", ParseOptions{})
			Expect(err).To(MatchError(ContainSubstring("include cycle a.partial.yaml → b.partial.yaml → a.partial.yaml")))
		})

		It("names the missing file and the layer that included it", func() {
			_, err := load("kind: Fixture\ninclude: [./missing.partial.yaml]\nsteps: [{eval: \"1\"}]\n", ParseOptions{})
			Expect(err).To(MatchError(And(ContainSubstring("include ./missing.partial.yaml (from "), ContainSubstring("doc.fixture.yaml"), ContainSubstring("no such file"))))
		})

		DescribeTable("refuses keys that belong to one document",
			func(key, body string) {
				write("bad.partial.yaml", "kind: FixturePartial\n"+body)
				_, err := load("kind: Fixture\ninclude: [./bad.partial.yaml]\nsteps: [{eval: \"1\"}]\n", ParseOptions{})
				Expect(err).To(MatchError(ContainSubstring(fmt.Sprintf("key %q is not allowed in a FixturePartial", key))))
			},
			Entry("steps", "steps", "steps: [{eval: '1'}]\n"),
			Entry("params", "params", "params: {type: object}\n"),
			Entry("setup", "setup", "setup: {}\n"),
			Entry("id", "id", "id: one\n"),
			Entry("needs", "needs", "needs: [one]\n"),
			Entry("monitors", "monitors", "monitors: []\n"),
		)

		It("refuses to run a partial file and a file mixing partials with fixtures", func() {
			path := write("only.partial.yaml", "kind: FixturePartial\nenv: {A: b}\n")
			_, err := ParseFixtureFile(path, ParseOptions{})
			Expect(err).To(MatchError(ContainSubstring("only.partial.yaml is a partial; include it from a fixture")))

			mixed := write("mixed.fixture.yaml", "kind: Fixture\nsteps: [{eval: '1'}]\n---\nkind: FixturePartial\nenv: {A: b}\n")
			_, err = ParseFixtureFile(mixed, ParseOptions{})
			Expect(err).To(MatchError(ContainSubstring("mixes FixturePartial documents [2] with Fixture documents")))
		})
	})

	Describe("includes from the caller", func() {
		It("merges ParseOptions.Includes under a document with no include:, relative to BaseDir", func() {
			write("api/api.partial.yaml", "kind: FixturePartial\nenv: {FROM: api}\nhooks: [{kind: recorder}]\n")
			docs, err := load("kind: Fixture\nsteps: [{eval: \"1\"}]\n", ParseOptions{Includes: []string{"./api.partial.yaml"}, BaseDir: filepath.Join(dir, "api")})
			Expect(err).NotTo(HaveOccurred())
			Expect(docs[0].Env).To(Equal(map[string]any{"FROM": "api"}))
			Expect(docs[0].Hooks).To(HaveLen(1))
		})

		It("lets the file narrow and delete what its caller supplied", func() {
			write("api.partial.yaml", "kind: FixturePartial\nhooks:\n  - {kind: recorder}\n  - {kind: auditor}\n")
			opts := ParseOptions{Includes: []string{"api.partial.yaml"}, BaseDir: dir}
			Expect(hooksOf(`kind: Fixture
hooks:
  - {name: recorder, on: {kinds: [exec]}}
  - {name: auditor, $patch: delete}
steps: [{eval: "1"}]
`, opts)).To(Equal([]map[string]any{{"name": "recorder", "kind": "recorder", "on": map[string]any{"kinds": []any{"exec"}}}}))
		})

		It("merges a partial the caller and the file both include once, at the caller's position", func() {
			write("shared.partial.yaml", "kind: FixturePartial\nenv: {X: shared}\n")
			write("own.partial.yaml", "kind: FixturePartial\nenv: {X: own}\n")
			docs, err := load("kind: Fixture\ninclude: [./own.partial.yaml, ./shared.partial.yaml]\nsteps: [{eval: \"1\"}]\n",
				ParseOptions{Includes: []string{"shared.partial.yaml"}, BaseDir: dir})
			Expect(err).NotTo(HaveOccurred())
			Expect(docs[0].Env).To(Equal(map[string]any{"X": "own"}))
		})

		It("names the caller's origin when a caller include is unknown", func() {
			_, err := load("kind: Fixture\nsteps: [{eval: \"1\"}]\n", ParseOptions{Includes: []string{PartialRefPrefix + "nope"}})
			Expect(err).To(MatchError(ContainSubstring(`include gavel:nope (from ParseOptions.Includes): no partial registered as "nope"; registered: [`)))

			_, err = load("kind: Fixture\nsteps: [{eval: \"1\"}]\n", ParseOptions{Includes: []string{PartialRefPrefix + "nope"}, Origin: "--include"})
			Expect(err).To(MatchError(ContainSubstring(`include gavel:nope (from --include): no partial registered as "nope"`)))
		})
	})

	It("validates a partial and a fixture against the document schema, and refuses a partial with steps", func() {
		schema, err := DocumentSchema(nil)
		Expect(err).NotTo(HaveOccurred())
		encoded, err := json.Marshal(schema)
		Expect(err).NotTo(HaveOccurred())
		resource, err := jsonschema.UnmarshalJSON(bytes.NewReader(encoded))
		Expect(err).NotTo(HaveOccurred())
		compiler := jsonschema.NewCompiler()
		Expect(compiler.AddResource("fixture.json", resource)).To(Succeed())
		compiled, err := compiler.Compile("fixture.json")
		Expect(err).NotTo(HaveOccurred())
		validate := func(document string) error {
			instance, err := jsonschema.UnmarshalJSON(strings.NewReader(document))
			Expect(err).NotTo(HaveOccurred())
			return compiled.Validate(instance)
		}
		Expect(validate(`{"kind":"FixturePartial","include":["gavel:github-actions"],"env":{"A":"b"},"hooks":[{"name":"files","kind":"github-file-commands"}]}`)).To(Succeed())
		Expect(validate(`{"kind":"Fixture","steps":[{"kind":"eval","eval":"1"}]}`)).To(Succeed())
		Expect(validate(`{"kind":"FixturePartial","steps":[{"kind":"eval","eval":"1"}]}`)).NotTo(Succeed())
		Expect(validate(`{"kind":"Fixture"}`)).NotTo(Succeed())
	})
})
