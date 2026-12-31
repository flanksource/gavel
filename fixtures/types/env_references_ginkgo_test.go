package types

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

// fakeOnePassword is `op`: it prints the reference it was asked for, and fails
// on one that names "missing".
const fakeOnePassword = `#!/bin/sh
for last; do :; done
for arg; do case "$arg" in op://*) ref=$arg ;; esac; done
case "$ref" in *missing*) echo "no such item" >&2; exit 1 ;; esac
printf 'value-of-%s' "${ref#op://}"
`

var _ = Describe("env read with valueFrom", func() {
	BeforeEach(func() {
		bin := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(bin, "op"), []byte(fakeOnePassword), 0o700)).To(Succeed())
		GinkgoT().Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		GinkgoT().Setenv("OP_SERVICE_ACCOUNT_TOKEN", "test")
	})

	run := func(name, body string) map[string]fixtures.FixtureResult {
		GinkgoHelper()
		path := filepath.Join(GinkgoT().TempDir(), name)
		Expect(os.WriteFile(path, []byte(body), 0o600)).To(Succeed())
		file, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{file}, fixtures.RunOptions{WorkDir: filepath.Dir(path)})
		Expect(err).NotTo(HaveOccurred())
		byName := map[string]fixtures.FixtureResult{}
		for _, result := range results {
			byName[result.Name] = result
		}
		return byName
	}
	summary := func(results map[string]fixtures.FixtureResult) map[string]string {
		out := map[string]string{}
		for name, result := range results {
			out[name] = string(result.Status) + " " + result.Error + result.Stdout
		}
		return out
	}

	It("reaches a step's command and its cleanup, over the file's own", func() {
		cleaned := filepath.Join(GinkgoT().TempDir(), "cleaned")
		results := run("step.fixture.yaml", `
kind: Fixture
env:
  FILE: {valueFrom: {onePassword: op://v/file/f}}
  BOTH: {valueFrom: {onePassword: op://v/file/both}}
  LITERAL: {valueFrom: {onePassword: op://v/file/literal}}
steps:
  - id: own
    exec: sh
    args: ["-c", 'printf "%s|%s|%s|%s" "$FILE" "$BOTH" "$LITERAL" "$OWN"']
    cleanup: printf "%s" "$OWN" > `+cleaned+`
    env:
      OWN: {valueFrom: {onePassword: op://v/step/own}}
      BOTH: {valueFrom: {onePassword: op://v/step/both}}
      LITERAL: text
    cel: stdout == "value-of-v/file/f|value-of-v/step/both|text|value-of-v/step/own"
  - id: later
    exec: sh
    args: ["-c", 'printf "%s|%s" "$BOTH" "$OWN"']
    cel: env.FILE == "value-of-v/file/f" && stdout == "value-of-v/file/both|"
`)
		Expect(summary(results)).To(Equal(map[string]string{
			"own":   "PASS [REDACTED]|[REDACTED]|text|[REDACTED]",
			"later": "PASS [REDACTED]|",
		}))
		Expect(os.ReadFile(cleaned)).To(Equal([]byte("value-of-v/step/own")))
	})

	It("is read for each foreach item, and reported as the reference", func() {
		seen := filepath.Join(GinkgoT().TempDir(), "seen")
		results := run("each.fixture.yaml", `
kind: Fixture
steps:
  - id: each
    foreach: "['a', 'b']"
    exec: "true"
    env: {ITEM: {valueFrom: {onePassword: "op://v/{{.item}}/f"}}}
    cleanup: echo "$ITEM" >> `+seen+`
`)
		Expect(results["each"].Status).To(BeEquivalentTo("PASS"), results["each"].Error)
		read, err := os.ReadFile(seen)
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.Fields(string(read))).To(ConsistOf("value-of-v/a/f", "value-of-v/b/f"))
		reported, err := json.Marshal(results)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(reported)).NotTo(ContainSubstring("value-of-"))
	})

	It("reaches markdown commands, from the file and from the block", func() {
		seen := filepath.Join(GinkgoT().TempDir(), "seen")
		results := run("doc.fixture.md", "---\nenv:\n  FILE: {valueFrom: {onePassword: op://v/file/f}}\n---\n\n### command: block\n\n```yaml\nenv:\n  OWN: {valueFrom: {onePassword: op://v/block/f}}\n```\n\n```bash\nprintf '%s|%s' \"$FILE\" \"$OWN\" | tee "+seen+"\n```\n\n### command: plain\n\n```bash\nprintf '%s' \"$FILE\"\n```\n")
		Expect(results["block"].Stdout).To(Equal("[REDACTED]|[REDACTED]"), results["block"].Error)
		Expect(results["plain"].Stdout).To(Equal("[REDACTED]"), results["plain"].Error)
		Expect(os.ReadFile(seen)).To(Equal([]byte("value-of-v/file/f|value-of-v/block/f")))
	})

	It("reaches the processes of a test step, from its runtime.env", func() {
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, "x"), nil, 0o600)).To(Succeed())
		config, err := runnerConfig("runtime:\n  nice: 5\n  env:\n    PLAIN: a\n    TOKEN: {valueFrom: {onePassword: op://v/test/f}}\n")
		Expect(err).NotTo(HaveOccurred())
		Expect(config).To(MatchJSON(`{"runtime": {"nice": 5, "env": {"PLAIN": "a"}}}`))

		step := &fixtures.StepContext{WorkDir: dir, Scope: fixtures.NewStepScope(nil), Spec: fixtures.StepSpec{ID: "suite", Kind: "test",
			Config: json.RawMessage(`{"runtime": {"env": {"TOKEN": {"valueFrom": {"onePassword": "op://v/test/f"}}}}}`)}}
		opts, release, err := step.Reconnected(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(release(context.Background())).To(Succeed())
		opts.Scope = step.Scope
		runtime, err := fixtureStepRuntime(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(runtime.Env).To(HaveKeyWithValue("TOKEN", "value-of-v/test/f"))
	})

	It("fails the step that needs a value it cannot read, naming the variable", func() {
		results := run("missing.fixture.yaml", `
kind: Fixture
steps:
  - {id: bad, exec: "true", env: {TOKEN: {valueFrom: {onePassword: op://v/missing/f}}}}
`)
		Expect(results["bad"].Status).To(BeEquivalentTo("ERR"))
		Expect(results["bad"].Error).To(ContainSubstring("env TOKEN"))
	})

	It("is not read by a step that is skipped", func() {
		results := run("skipped.fixture.yaml", `
kind: Fixture
steps:
  - {id: off, if: "false", exec: "true", env: {TOKEN: {valueFrom: {onePassword: op://v/missing/f}}}}
`)
		Expect(results["off"].Status).To(BeEquivalentTo("SKIP"), results["off"].Error)
	})

	DescribeTable("checks the reference when the file is parsed", func(env, problem string) {
		_, err := fixtures.ParseFixtureDocuments("x.fixture.yaml", []byte("kind: Fixture\nsteps:\n  - {id: a, exec: \"true\", env: "+env+"}\n"), fixtures.ParseOptions{})
		if problem == "" {
			Expect(err).NotTo(HaveOccurred())
		} else {
			Expect(err).To(MatchError(ContainSubstring(problem)))
		}
	},
		Entry("a secret", `{A: {valueFrom: {secretKeyRef: {name: db, key: password}}}, B: 1}`, ""),
		Entry("no source", `{A: {valueFrom: {}}}`, "minProperties"),
		Entry("an unknown source", `{A: {valueFrom: {vault: x}}}`, "vault"),
	)
})
