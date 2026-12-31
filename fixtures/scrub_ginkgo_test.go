package fixtures

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const testCredential = `s3cr"et/value+1`

var _ = Describe("scrubbing a fixture's credentials from what it reports", func() {
	var seen []string
	BeforeEach(func() {
		seen = nil
		useKind(fakeKind{name: "leak", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			step.Scope.AddSecrets(testCredential)
			for _, chunk := range []string{"token=s3cr", `"et/val`, "ue+1 done\ns3c"} {
				if _, err := step.Stdout().Write([]byte(chunk)); err != nil {
					return StepOutcome{}, err
				}
			}
			fmt.Fprintf(step.Stderr(), "::warning::saw %s\n", testCredential)
			step.SetCommand("login "+testCredential, "")
			if err := step.SetDetail("request", map[string]any{"password": testCredential}); err != nil {
				return StepOutcome{}, err
			}
			outputs := map[string]any{"token": testCredential, "nested": []any{map[string]any{"json": `{"p":"s3cr\"et/value+1"}`}}}
			return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}, Outputs: outputs, Exports: map[string]string{"TOKEN": testCredential}}, nil
		}})
		useKind(fakeKind{name: "read", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			text, err := step.Expand("{{.login.token}} $TOKEN")
			seen = append(seen, text)
			return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}}, err
		}})
		useKind(fakeKind{name: "broken", execute: func(context.Context, *StepContext) (StepOutcome, error) {
			return StepOutcome{}, errors.New("refused password " + testCredential)
		}})
	})
	expectClean := func(reported any) string {
		GinkgoHelper()
		raw, err := json.Marshal(reported)
		Expect(err).NotTo(HaveOccurred())
		for _, spelling := range secretSpellings(testCredential) {
			quoted, err := json.Marshal(spelling)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(raw)).NotTo(ContainSubstring(strings.Trim(string(quoted), `"`)))
		}
		return string(raw)
	}

	It("redacts every part of the result, and leaves later steps the value", func() {
		results := runSteps(StepSpec{ID: "login", Kind: "leak", CEL: "token.startsWith('s3cr')"}, StepSpec{ID: "use", Kind: "read"},
			StepSpec{ID: "check", Kind: "read", CEL: "login.token == 'no'"})

		expectClean(results)
		Expect(results[0].Status).To(Equal(task.StatusWarning), results[0].Error)
		Expect(results[0].Stdout).To(Equal("token=[REDACTED] done\ns3c"))
		Expect(results[0].Command).To(Equal("login [REDACTED]"))
		Expect(metadataJSON(results[0])["exports"]).To(Equal(map[string]any{"TOKEN": map[string]any{"value": Redacted, "step": "login"}}))
		Expect(metadataJSON(results[0])["outputs"]).To(HaveKeyWithValue("token", Redacted))
		Expect(results[2].Status).To(Equal(task.StatusFAIL))
		Expect(seen).To(Equal([]string{testCredential + " " + testCredential, testCredential + " " + testCredential}))
	})

	It("redacts what the live view shows while the step runs", func() {
		var mu sync.Mutex
		var snapshots []ExecutionSnapshot
		ctx := WithProgressSink(context.Background(), func(_ context.Context, snapshot ExecutionSnapshot) error {
			mu.Lock()
			defer mu.Unlock()
			snapshots = append(snapshots, snapshot)
			return nil
		})
		_, final, err := RunNodes(ctx, []*FixtureNode{stepNode(StepSpec{ID: "login", Kind: "leak"})}, RunOptions{WorkDir: GinkgoT().TempDir()})
		Expect(err).NotTo(HaveOccurred())

		mu.Lock()
		defer mu.Unlock()
		Expect(expectClean(snapshots)).To(ContainSubstring(Redacted))
		expectClean(final)
	})

	It("redacts the error a failure handler is told", func() {
		var told string
		useKind(fakeKind{name: "tell", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			var err error
			told, err = step.Template("{{.fixture.failed.error}}")
			return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}}, err
		}})
		results := runSteps(StepSpec{ID: "login", Kind: "leak"}, StepSpec{ID: "deploy", Kind: "broken"}, StepSpec{ID: "alert", Kind: "tell", If: "failure()"})

		Expect(told).To(Equal("refused password [REDACTED]"))
		expectClean(results)
	})

	It("redacts each item of a foreach step, its name included", func() {
		results := runSteps(StepSpec{ID: "login", Kind: "leak"}, StepSpec{ID: "each", Kind: "read", Foreach: "[login.token, 'plain']"})

		expectClean(results)
		Expect(results[1].Children[0].Name).To(Equal("0: [REDACTED]"))
		Expect(results[1].Children[1].Name).To(Equal("1: plain"))
	})

	It("redacts a retried step's attempts, whose condition still sees the error", func() {
		results := runSteps(StepSpec{ID: "login", Kind: "leak"},
			StepSpec{ID: "deploy", Kind: "broken", Retry: &RetryPolicy{Attempts: 2, When: `error.contains("et/value")`}})

		Expect(metadataJSON(results[1])["attempts"]).To(HaveLen(2))
		expectClean(results)
	})

	It("redacts a credential that one document hands to another through needs", func() {
		dir := GinkgoT().TempDir()
		path := filepath.Join(dir, "dag.fixture.yaml")
		Expect(os.WriteFile(path, []byte(`kind: Fixture
id: first
outputs: {token: "{{.login.token}}"}
steps:
- {id: login, kind: leak}
---
kind: Fixture
id: second
needs: [first]
steps:
- {id: show, kind: show}
`), 0o600)).To(Succeed())
		var handed string
		useKind(fakeKind{name: "show", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			var err error
			handed, err = step.Template("{{.needs.first.outputs.token}}")
			return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}, Outputs: map[string]any{"handed": handed}}, err
		}})
		runner, err := NewRunner(RunnerOptions{Paths: []string{path}, WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())

		tree, err := runner.Run()

		Expect(err).NotTo(HaveOccurred())
		Expect(handed).To(Equal(testCredential))
		tree.Walk(func(node *FixtureNode) {
			if node.Results != nil {
				expectClean(node.Results)
			}
		})
	})

	It("refuses to resume over an export the saved run could not keep", func() {
		nodes := []*FixtureNode{stepNode(StepSpec{ID: "login", Kind: "leak"}), stepNode(StepSpec{ID: "use", Kind: "read"})}
		results, _, err := RunNodes(context.Background(), nodes, RunOptions{WorkDir: GinkgoT().TempDir(), Resume: &Resume{FromStep: "use",
			Prior: map[string]PriorStep{"login": {Exports: map[string]ExportRecord{"TOKEN": {Value: "Bearer " + Redacted, Step: "login"}}}}}})
		Expect(err).NotTo(HaveOccurred())

		Expect(results[0].Status).To(Equal(task.StatusERR))
		Expect(results[0].Error).To(ContainSubstring("TOKEN"))
		Expect(results[1].Status).To(Equal(task.StatusSKIP))
	})

	It("finds a credential however a stream is cut", func() {
		set := &secretSet{}
		set.add([]string{"abcd", "abcdef", "bcdefgh"})
		index := set.index.Load()
		const text = "xabcdefgh abcd abcde abcdef ab"
		whole := index.text(text)
		Expect(whole).To(Equal("x[REDACTED]gh [REDACTED] [REDACTED]e [REDACTED] ab"))
		for size := 1; size < len(text); size++ {
			var out, held, shown string
			for rest := text; rest != ""; {
				n := min(size, len(rest))
				shown, held = index.scrub(held+rest[:n], false)
				out, rest = out+shown, rest[n:]
			}
			shown, _ = index.scrub(held, true)
			Expect(out+shown).To(Equal(whole), "in chunks of %d", size)
		}
	})

	DescribeTable("knows the ways a credential is spelled", func(value, text, want string) {
		scope := NewStepScope(nil)
		scope.AddSecrets(value)
		Expect(scope.Scrub(text)).To(Equal(want))
	},
		Entry("in a query string", "p@ss word", "?p=p%40ss+word", "?p=[REDACTED]"),
		Entry("with the newline a file ends in", "token-1\n", "is token-1.", "is [REDACTED]."),
		Entry("as the password of a URL", "postgres://app:hunter22@db/x", "hunter22 failed", "[REDACTED] failed"),
		Entry("as a line of a key", "-----BEGIN KEY-----\nQUJDREVG\n-----END KEY-----\n", "  QUJDREVG", "  [REDACTED]"),
		Entry("but not one too short to tell from text", "abc", "abc", "abc"),
		Entry("nor a word of JSON", "true", "true", "true"),
	)

	It("keeps encoded JSON valid", func() {
		scope := NewStepScope(nil)
		scope.AddSecrets("12345")
		clean := scrubbed(scope, map[string]any{"schema": json.RawMessage(`{"max":12345,"const":"12345"}`)})
		Expect(clean["schema"]).To(MatchJSON(`{"max":12345,"const":"[REDACTED]"}`))
	})

	It("takes a setup's credentials by where they came from", func() {
		Expect(setupSecrets(map[string]string{"AWS_SECRET_ACCESS_KEY": "aws", "REGION": "eu", "OWN_TOKEN": "written"}, nil)).To(ConsistOf("aws", "written"))
	})
})

var _ = Describe("a credential in a workflow command", func() {
	It("is redacted from the log, and real in the output later steps read", func() {
		scope := NewStepScope(nil)
		scope.AddSecrets("hunter2-hunter2")
		step := &StepContext{Scope: scope}

		_, err := step.Stdout().Write([]byte("login hunter2-\n::set-output name=token::hunter2-hun"))
		Expect(err).NotTo(HaveOccurred())
		_, err = step.Stdout().Write([]byte("ter2\ndone hunter2-hunter2\n"))
		Expect(err).NotTo(HaveOccurred())

		outputs, _ := step.WorkflowOutputs()
		Expect(outputs).To(Equal(map[string]string{"token": "hunter2-hunter2"}))
		result := step.recorder().fill(FixtureResult{Status: task.StatusPASS})
		Expect(result.Stdout).To(Equal("login hunter2-\ndone [REDACTED]\n"))
		Expect(result.Log).To(ContainSubstring("::set-output name=token::[REDACTED]"))
		Expect(result.Log).NotTo(ContainSubstring("hunter2-hunter2"))
	})
})
