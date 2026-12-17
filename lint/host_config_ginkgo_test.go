package lint

import (
	"github.com/flanksource/gavel/git/changeset"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("HostConfigChanges", func() {
	cfg := verify.GavelConfig{
		Commit:   verify.CommitConfig{Hooks: []verify.CommitHook{{Name: "build", Run: `sh ./scripts/hook.sh && make -f "build/rules.make"`}}},
		Fixtures: verify.FixturesConfig{Files: []string{"e2e/**/*.fixture.md"}},
		Lint: verify.LintConfig{Linters: map[string]verify.LintLinterConfig{
			"acme-lint": {Command: []string{"tools/acme-lint", "--strict"}, Prepare: []verify.PrepareStep{{Run: "node tools/prep.js"}}},
		}},
		Secrets: verify.SecretsConfig{Configs: []string{"security/extra.toml"}},
	}

	DescribeTable("names the changed files that decide what test, lint or commit execute on the host",
		func(change changeset.Change, want []string) {
			Expect(HostConfigChanges(&changeset.ChangeSet{Changes: []changeset.Change{change}}, cfg)).To(Equal(want))
		},
		Entry("a nested gavel config", changeset.Change{Path: "pkg/.gavel.yaml", Status: "modified"}, []string{"pkg/.gavel.yaml"}),
		Entry("a Makefile", changeset.Change{Path: "Makefile", Status: "modified"}, []string{"Makefile"}),
		Entry("an included make fragment", changeset.Change{Path: "build/go.mk", Status: "added"}, []string{"build/go.mk"}),
		Entry("a Taskfile", changeset.Change{Path: "Taskfile.yaml", Status: "untracked"}, []string{"Taskfile.yaml"}),
		Entry("package.json scripts", changeset.Change{Path: "web/package.json", Status: "modified"}, []string{"web/package.json"}),
		Entry("a deleted golangci config", changeset.Change{Path: ".golangci.yml", Status: "deleted"}, []string{".golangci.yml"}),
		Entry("an eslint config", changeset.Change{Path: "web/eslint.config.mjs", Status: "modified"}, []string{"web/eslint.config.mjs"}),
		Entry("a vitest config", changeset.Change{Path: "web/vitest.config.ts", Status: "modified"}, []string{"web/vitest.config.ts"}),
		Entry("a fixture", changeset.Change{Path: "e2e/login.fixture.md", Status: "added"}, []string{"e2e/login.fixture.md"}),
		Entry("a hook's script", changeset.Change{Path: "scripts/hook.sh", Status: "modified"}, []string{"scripts/hook.sh"}),
		Entry("a hook's quoted make file", changeset.Change{Path: "build/rules.make", Status: "modified"}, []string{"build/rules.make"}),
		Entry("a linter command", changeset.Change{Path: "tools/acme-lint", Status: "modified"}, []string{"tools/acme-lint"}),
		Entry("a linter prepare step's script", changeset.Change{Path: "tools/prep.js", Status: "modified"}, []string{"tools/prep.js"}),
		Entry("a secrets config", changeset.Change{Path: "security/extra.toml", Status: "modified"}, []string{"security/extra.toml"}),
		Entry("a config renamed away", changeset.Change{Path: "notes.txt", PreviousPath: "Makefile", Status: "renamed"}, []string{"Makefile"}),
		Entry("source code", changeset.Change{Path: "pkg/server.go", Status: "modified"}, []string(nil)),
		Entry("a file whose name only contains a hook's script", changeset.Change{Path: "scripts/hook.sh.bak", Status: "added"}, []string(nil)),
	)
})
