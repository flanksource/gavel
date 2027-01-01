package fixtures_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/types"
)

var _ = Describe("on:", func() {
	const steps = "\nsteps:\n  - {id: a, exec: 'true'}\n"
	parse := func(on string) (*fixtures.FixtureNode, error) {
		return fixtures.ParseFixtureDocuments("e.fixture.yaml", []byte("kind: Fixture\non: "+on+steps), fixtures.ParseOptions{})
	}
	seconds := func(n time.Duration) *fixtures.Duration { return new(fixtures.Duration(n * time.Second)) }

	It("is read from a YAML document, each source's own keys kept as its config", func() {
		file, err := parse(`{sources: [{id: gh, kind: webhook, path: deploys, key: json.id, if: json.ok}], batch: {maxEvents: 5, maxWait: 10s, quiet: 1s, groupBy: json.repo}}`)
		Expect(err).NotTo(HaveOccurred())
		Expect(file.On).To(Equal(&fixtures.Triggers{
			Sources:    []fixtures.EventSource{{ID: "gh", Kind: "webhook", Key: "json.id", If: "json.ok", Config: json.RawMessage(`{"path":"deploys"}`)}},
			Batch:      fixtures.BatchPolicy{MaxEvents: 5, MaxWait: seconds(10), Quiet: seconds(1), GroupBy: "json.repo"},
			MaxPending: fixtures.DefaultMaxPending,
		}))
	})

	It("starts a run per event by default", func() {
		file, err := parse(`{sources: [{id: gh, kind: webhook, path: x}]}`)
		Expect(err).NotTo(HaveOccurred())
		Expect(file.On.Batch).To(Equal(fixtures.BatchPolicy{MaxEvents: 1}))
	})

	It("is read from Markdown front matter", func() {
		file, err := fixtures.ParseFixtureContent("e.fixture.md", []byte("---\non:\n  sources:\n    - {id: gh, kind: webhook, path: deploys}\n---\n# T\n\n```bash\ntrue\n```\n"), fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(file.On.Sources).To(Equal([]fixtures.EventSource{{ID: "gh", Kind: "webhook", Config: json.RawMessage(`{"path":"deploys"}`)}}))
	})

	DescribeTable("refuses", func(on, message string) {
		_, err := parse(on)
		Expect(err).To(MatchError(ContainSubstring(message)))
	},
		Entry("no sources", `{sources: []}`, "at least one source"),
		Entry("a source without an id", `{sources: [{kind: webhook}]}`, "id"),
		Entry("a source without a kind", `{sources: [{id: a}]}`, "kind is required"),
		Entry("two sources of one id", `{sources: [{id: a, kind: x}, {id: a, kind: y}]}`, `source id "a" is used twice`),
		Entry("a batch that might never close", `{sources: [{id: a, kind: x}], batch: {maxEvents: 5}}`, "maxWait or quiet"),
		Entry("a wait that no batch needs", `{sources: [{id: a, kind: x}], batch: {quiet: 1s}}`, "maxEvents above 1"),
		Entry("a negative size", `{sources: [{id: a, kind: x}], batch: {maxEvents: -1}}`, "maxEvents"),
		Entry("a wait that is not positive", `{sources: [{id: a, kind: x}], batch: {maxEvents: 2, maxWait: 0s}}`, "maxWait"),
		Entry("fewer pending than a batch", `{sources: [{id: a, kind: x}], batch: {maxEvents: 9, quiet: 1s}, maxPending: 5}`, "maxPending"),
		Entry("an unknown key", `{sources: [{id: a, kind: x}], batches: {}}`, "batches"),
	)

	It("refuses a second on: in one file", func() {
		doc := "kind: Fixture\non: {sources: [{id: a, kind: x}]}\nsteps: [{exec: 'true'}]\n"
		_, err := fixtures.ParseFixtureDocuments("e.fixture.yaml", []byte(doc+"---\n"+doc), fixtures.ParseOptions{})
		Expect(err).To(MatchError(ContainSubstring("on: may be declared once per file")))
	})

	It("reserves events and batch only where on: is declared", func() {
		_, err := fixtures.ParseFixtureDocuments("e.fixture.yaml", []byte("kind: Fixture\nsteps:\n  - {id: events, exec: 'true'}\n"), fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		_, err = fixtures.ParseFixtureDocuments("e.fixture.yaml", []byte("kind: Fixture\non: {sources: [{id: a, kind: x}]}\nsteps:\n  - {id: batch, exec: 'true'}\n"), fixtures.ParseOptions{})
		Expect(err).To(MatchError(ContainSubstring(`step id "batch"`)))
	})

	Describe("a run", func() {
		batch := &fixtures.EventBatch{ID: "b1", Group: "gavel", Attempt: 1, Events: []fixtures.TriggerEvent{
			{ID: "1", Source: "gh", Headers: map[string]string{"X-Kind": "push"}, JSON: json.RawMessage(`{"id":9007199254740993,"name":"$(touch pwned)"}`)},
			{ID: "2", Source: "gh", Content: "plain"},
		}}
		run := func(body string, events *fixtures.EventBatch) (*fixtures.FixtureNode, string, error) {
			dir := GinkgoT().TempDir()
			path := filepath.Join(dir, "e.fixture.yaml")
			Expect(os.WriteFile(path, []byte(body), 0o600)).To(Succeed())
			runner, err := fixtures.NewRunner(fixtures.RunnerOptions{Paths: []string{path}, WorkDir: dir, Events: events})
			Expect(err).NotTo(HaveOccurred())
			tree, err := runner.Run()
			if err != nil && tree != nil {
				tree.Walk(func(node *fixtures.FixtureNode) {
					if node.Results != nil {
						err = fmt.Errorf("%w: %s: %s\n%s", err, node.Name, node.Results.Error, node.Results.CELTrace)
					}
				})
			}
			return tree, dir, err
		}
		const on = "kind: Fixture\non: {sources: [{id: gh, kind: webhook, path: x}]}\n"

		It("reads the batch in CEL and in templates", func() {
			_, _, err := run(on+`steps:
  - id: a
    exec: echo {{ .batch.id }} {{ (index .events 0).json.id }} {{ (index .events 0).headers }}
    cel: stdout.contains("b1 9007199254740993") && size(events) == 2 && events[1].content == "plain" && batch.count == 2 && batch.group == "gavel"
`, batch)
			Expect(err).NotTo(HaveOccurred())
		})

		DescribeTable("gives a command event data through env: without running it", func(command string) {
			_, dir, err := run(on+`steps:
  - id: a
    kind: exec
    `+command+`
    env: {NAME: "{{ (index .events 0).json.name }}"}
    cel: stdout == "$(touch pwned)"
`, batch)
			Expect(err).NotTo(HaveOccurred())
			Expect(filepath.Join(dir, "pwned")).NotTo(BeAnExistingFile())
		},
			Entry("a script", `script: printf '%s' "$NAME"`),
			Entry("a script, braced", `script: printf '%s' "${NAME}"`),
			Entry("a one-line exec", `exec: printf '%s' "$NAME"`),
			Entry("an exec with args", "exec: printf\n    args: ['%s', '$NAME']"),
			Entry("an exec with args that only a shell can run", "exec: printf '%s'\n    args: ['\"$NAME\"']"),
		)

		It("exports event data to a later step without running it", func() {
			_, dir, err := run(on+`steps:
  - {id: a, kind: exec, script: "true", export: {NAME: "{{ (index .events 0).json.name }}"}}
  - {id: b, kind: exec, exec: 'printf "%s" "$NAME"', cel: 'stdout == "$(touch pwned)"'}
`, batch)
			Expect(err).NotTo(HaveOccurred())
			Expect(filepath.Join(dir, "pwned")).NotTo(BeAnExistingFile())
		})

		It("leaves $events to the shell, in place of pasting the events into the command", func() {
			vars := map[string]any{"events": []any{"$(touch pwned)"}, "batch": map[string]any{"id": "b"}, "name": "x"}
			Expect(fixtures.ExpandVars("$events ${batch} $name", vars)).To(Equal("$events ${batch} x"))
		})

		It("is refused without events", func() {
			_, _, err := run(on+"steps:\n  - {id: a, exec: 'true'}\n", nil)
			Expect(err).To(MatchError(fixtures.ErrNeedsEvents))
		})

		It("is refused with events a file does not take", func() {
			_, _, err := run("kind: Fixture\nsteps:\n  - {id: a, exec: 'true'}\n", batch)
			Expect(err).To(MatchError(ContainSubstring("declares no on:")))
		})
	})
})
