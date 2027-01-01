package types

import (
	"context"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

var _ = Describe("variables in what a shell runs", func() {
	const hostile = `$(touch pwned) ; "x" 'y'`
	run := func(name, document string) ([]fixtures.FixtureResult, string) {
		GinkgoHelper()
		dir := GinkgoT().TempDir()
		path := filepath.Join(dir, name)
		Expect(os.WriteFile(path, []byte(document), 0o600)).To(Succeed())
		runner, err := fixtures.NewRunner(fixtures.RunnerOptions{Paths: []string{path}, WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		tree, _ := runner.Run()
		Expect(tree).NotTo(BeNil())
		var results []fixtures.FixtureResult
		tree.Walk(func(node *fixtures.FixtureNode) {
			if node.Results != nil && node.Test != nil {
				results = append(results, *node.Results)
			}
		})
		return results, dir
	}
	step := func(body string) (fixtures.FixtureResult, string) {
		GinkgoHelper()
		results, dir := run("a.fixture.yaml", "kind: Fixture\nenv:\n  VALUE: |-\n    "+hostile+"\nsteps:\n  - id: a\n    kind: exec\n    "+body+"\n")
		Expect(results).To(HaveLen(1))
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error+results[0].Stderr)
		return results[0], dir
	}

	DescribeTable("are data, whatever they hold", func(body string) {
		result, dir := step(body)
		Expect(result.Stdout).To(Equal(hostile))
		Expect(filepath.Join(dir, "pwned")).NotTo(BeAnExistingFile())
	},
		Entry("in a script", `script: printf '%s' "$VALUE"`),
		Entry("in a one-line exec", `exec: printf '%s' "$VALUE"`),
		Entry("after a shell's other options", "exec: bash\n    args: [-eo, pipefail, -c, 'printf %s \"$VALUE\"']"),
		Entry("as an argument of a shell's script", "exec: sh\n    args: [-c, 'printf %s \"$1\"', _, $VALUE]"),
		Entry("in a Python script", "exec: /usr/bin/python3\n    script: import os; print(os.environ['VALUE'] if '$VALUE'[0] == '$' else 'pasted', end='')"),
		Entry("as an argument of a program", "exec: printf\n    args: ['%s', '$VALUE']"),
		Entry("in arguments that only a shell can join", "exec: printf '%s'\n    args: ['\"$VALUE\"']"),
		Entry("already resolved, in arguments a shell joins", "exec: printf '%s'\n    args: [{$cel: env.VALUE}]"),
	)

	It("are not read as templates", func() {
		results, _ := run("a.fixture.yaml", `kind: Fixture
steps:
  - {id: a, kind: exec, script: "printf '%s' '{{ print \"{\" \"{.name}}\" }}'", export: {VALUE: "{{.outputs.stdout}}"}}
  - {id: b, kind: exec, exec: printf, args: ['%s', $VALUE]}
  - {id: c, kind: exec, exec: printf, args: ['%s', "{{.steps.a.stdout}}"]}
`)
		Expect(results).To(HaveLen(3))
		for _, result := range results {
			Expect(result.Stdout).To(Equal("{{.name}}"), result.Error)
		}
	})

	It("follow the shell's own quoting", func() {
		result, _ := step(`script: printf '%s' '$VALUE'`)
		Expect(result.Stdout).To(Equal("$VALUE"))
	})

	It("give the shell the names that only gavel knows", func() {
		results, dir := run("columns.fixture.md", `---
env:
  URL: "http://localhost/{{.path}}"
---

| Name | Command | path | note | CEL |
|------|---------|------|------|-----|
| column | printf '%s:%s:%s' "$path" "$note" "$workDir" | a b | $(touch pwned) | exitCode == 0 |
| env template | printf '%s' "$URL" | x | y | stdout == "http://localhost/x" |
`)
		Expect(results).To(HaveLen(2))
		Expect(results[0].Stdout).To(HavePrefix("a b:$(touch pwned):"), results[0].Error)
		Expect(results[0].Stdout).To(ContainSubstring(filepath.Base(dir)))
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error+results[1].Stdout)
		Expect(filepath.Join(dir, "pwned")).NotTo(BeAnExistingFile())
	})

	It("run a program named by a variable directly", func() {
		dir := GinkgoT().TempDir()
		program := filepath.Join(dir, "a program")
		Expect(os.WriteFile(program, []byte("#!/bin/sh\nprintf '%s' \"$#\"\n"), 0o700)).To(Succeed())
		nodes := parseYAMLDocument("kind: Fixture\nenv: {PROGRAM: '" + program + "'}\nsteps:\n  - {id: a, kind: exec, exec: $PROGRAM, args: ['one two', three]}\n  - {id: b, kind: exec, exec: $PROGRAM}\n")
		results, _, err := fixtures.RunNodes(context.Background(), nodes, fixtures.RunOptions{WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{results[0].Stdout, results[1].Stdout}).To(Equal([]string{"2", "0"}), results[0].Error)
	})

	It("reach build and daemon commands as data", func() {
		parent := GinkgoT().TempDir()
		dir := filepath.Join(parent, "$(touch pwned) dir")
		Expect(os.Mkdir(dir, 0o700)).To(Succeed())
		path := filepath.Join(dir, "build.fixture.md")
		Expect(os.WriteFile(path, []byte("---\nbuild: printf '%s' \"$WorkDir\" > built\n---\n\n| Name | Command | CEL |\n|---|---|---|\n| built | cat built | stdout.contains(\"touch pwned\") |\n"), 0o600)).To(Succeed())
		runner, err := fixtures.NewRunner(fixtures.RunnerOptions{Paths: []string{path}, WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		_, err = runner.Run()
		Expect(err).NotTo(HaveOccurred())
		Expect(filepath.Join(dir, "pwned")).NotTo(BeAnExistingFile())
	})
})
