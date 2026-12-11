package library_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	promptlib "github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/gavel/prompts/library"
	"github.com/flanksource/gavel/prompts/registry"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gopkg.in/yaml.v3"
)

// gitStub answers the lookups the verify commands make, logging nothing.
const gitStub = `#!/bin/sh
case "$1" in
rev-parse) echo deadbeef ;;
symbolic-ref) echo origin/trunk ;;
esac
`

var _ = Describe("ship.prompt", func() {
	const (
		repo     = "/src/acme"
		worktree = "/src/acme/.worktrees/topic"
		branch   = "topic's $(echo pwned)"
		gavel    = "/Applications/Gavel App/gavel"
	)

	render := func(vars map[string]any) api.Spec {
		tpl, err := promptlib.LoadFS(library.FS, "ship.prompt")
		Expect(err).NotTo(HaveOccurred())
		data := map[string]any{"repo": repo, "worktree": worktree, "branch": branch, "base": "main",
			"land": "auto", "mergeMethod": "rebase", "gavelExecutable": gavel}
		for k, v := range vars {
			data[k] = v
		}
		spec, _, err := tpl.Render(promptlib.RenderOptions{Data: data, Declared: true})
		Expect(err).NotTo(HaveOccurred())
		return spec
	}

	It("ships at the library root, so it resolves by bare name", func() {
		names, err := fs.Glob(library.FS, "*.prompt")
		Expect(err).NotTo(HaveOccurred())
		Expect(names).To(ContainElement("ship.prompt"))
		raw, err := fs.ReadFile(library.FS, "ship.prompt")
		Expect(err).NotTo(HaveOccurred())
		parts := strings.SplitN(string(raw), "---\n", 3)
		Expect(parts).To(HaveLen(3))
		var frontmatter map[string]any
		Expect(yaml.Unmarshal([]byte(parts[1]), &frontmatter)).To(Succeed(), "listings parse the frontmatter before rendering")
		Expect(frontmatter).To(HaveKey("mcp"))
		Expect(frontmatter).NotTo(HaveKey("tools"), "every tool comes from the host's gavel catalog")
	})

	It("starts in the worktree with landing and history rewrites denied on Bash", func() {
		spec := render(nil)
		Expect(spec.Setup).NotTo(BeNil())
		Expect(spec.Setup.Cwd).To(Equal(worktree))
		Expect(spec.Model.Name).To(BeEmpty(), "the runtime or caller picks the model")
		Expect(string(spec.Permissions.Mode)).To(Equal("acceptEdits"))
		for _, allowed := range []string{"Bash(git rebase:*)", "Bash(git fetch:*)", "Bash(git rev-parse:*)", "Bash(gavel test:*)", "Bash(make lint:*)"} {
			Expect(spec.Permissions.Tools).To(HaveKeyWithValue(allowed, api.ToolPolicy("allow")), allowed)
		}
		quoted := promptlib.ShellQuote(gavel)
		for _, denied := range []string{"Bash(git push:*)", "Bash(git merge:*)", "Bash(git reset:*)", "Bash(git commit --amend:*)",
			"Bash(git worktree:*)", "Bash(gh:*)", "Bash(gavel pr merge:*)", "Bash(gavel pr close:*)", "Bash(gavel pr reopen:*)",
			"Bash(" + quoted + " pr merge:*)", "Bash(" + quoted + " pr close:*)", "Bash(" + quoted + " pr reopen:*)"} {
			Expect(spec.Permissions.Tools).To(HaveKeyWithValue(denied, api.ToolPolicy("deny")), denied)
		}
	})

	It("selects its tools from the gavel catalog, pinned to the worktree, landing on ask", func() {
		allow, ask := api.ToolPolicy("allow"), api.ToolPolicy("ask")
		alias := func(tool string, permission api.ToolPolicy, set map[string]any) api.PromptMCPTool {
			return api.PromptMCPTool{Tool: tool, Permission: permission, Set: set}
		}
		spec := render(map[string]any{"mergeMethod": "squash"})
		Expect(spec.Tools).To(BeEmpty())
		Expect(api.ValidateMCP(spec.MCP)).To(Succeed())
		gavelCatalog := spec.MCP["gavel"]
		for name, tool := range gavelCatalog.Tools {
			if tool.Tool != "" {
				Expect(tool.Description).NotTo(BeEmpty(), name)
				tool.Description = ""
				gavelCatalog.Tools[name] = tool
			}
		}
		Expect(spec.MCP).To(HaveLen(1))
		Expect(gavelCatalog).To(Equal(api.PromptMCP{
			Set: map[string]any{"cwd": worktree},
			Tools: map[string]api.PromptMCPTool{
				"status": {Permission: allow}, "test": {Permission: allow}, "lint": {Permission: allow},
				"commit":            alias("commit", allow, map[string]any{"commit-all": true, "stage": "all", "yes": true}),
				"pr_open":           alias("commit", allow, map[string]any{"push": "branch", "yes": true, "force-with-lease": true, "target": "main"}),
				"push":              alias("commit", allow, map[string]any{"push": "true", "yes": true, "force-with-lease": true}),
				"pr_status":         alias("pr_status", allow, map[string]any{"head-sha": "HEAD"}),
				"pr_logs":           {Permission: allow},
				"pr_resolve-thread": {Permission: allow},
				"pr_merge":          alias("pr_merge", ask, map[string]any{"head-sha": "HEAD"}),
				"pr_auto_merge":     alias("pr_merge", allow, map[string]any{"auto": true, "method": "squash"}),
				"pr_close":          {Permission: ask}, "pr_reopen": {Permission: ask},
				"git_rebase_start":    alias("worktree_rebase-start", allow, map[string]any{"id": worktree, "branch": branch}),
				"git_rebase_continue": alias("worktree_rebase-continue", allow, map[string]any{"id": worktree}),
				"git_rebase_check":    alias("worktree_rebase-check", allow, map[string]any{"id": worktree}),
				"git_rebase_finish":   alias("worktree_rebase-finish", allow, map[string]any{"id": worktree}),
			},
		}))
	})

	It("gates on a clean, linear, pushed and green PR", func() {
		quoted := promptlib.ShellQuote(gavel)
		commands := render(nil).Workflow.Verify.Commands
		Expect(render(nil).Workflow.Verify.MaxIterations).To(Equal(5))
		Expect(commands).To(ContainElements(
			"test -z \"$(git status --porcelain)\"",
			quoted+" pr status --head-sha HEAD --follow --fail-fast --whole-pr --logs --tail-logs 40",
		))
		Expect(strings.Join(commands, "\n")).To(ContainSubstring(`"refs/heads/"'topic'\''s $(echo pwned)'`))
	})

	It("fails the pushed check when the remote branch tip is not HEAD", func() {
		var pushed string
		for _, command := range render(nil).Workflow.Verify.Commands {
			if strings.Contains(command, "ls-remote") {
				pushed = command
			}
		}
		Expect(pushed).NotTo(BeEmpty())
		bin := filepath.Join(GinkgoT().TempDir(), "bin")
		Expect(os.MkdirAll(bin, 0o700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(bin, "git"), []byte(gitStub), 0o700)).To(Succeed())
		cmd := exec.Command("sh", "-c", pushed)
		cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		Expect(err).To(HaveOccurred(), "the stub remote has no tip, so HEAD deadbeef is unpushed")
		Expect(string(out)).To(ContainSubstring("deadbeef"))
	})

	It("declares its caller fields as a JSON Schema with git pickers, in authored order", func() {
		// The user's captain prompt directory can hold another ship.prompt (a
		// symlinked checkout of this library); only the embedded one is under test.
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		dir := GinkgoT().TempDir()
		ctx, err := library.Context(context.Background(), dir)
		Expect(err).NotTo(HaveOccurred())
		detail, err := captaincli.InspectPrompt(ctx, dir, "ship")
		Expect(err).NotTo(HaveOccurred())
		Expect(detail.ParseError).To(BeEmpty(), "captain loads the schema")
		Expect(detail.InputSchema).To(HaveKey("properties"))
		raw, err := registry.InputSchema(detail.Content)
		Expect(err).NotTo(HaveOccurred())
		var schema map[string]any
		Expect(json.Unmarshal(raw, &schema)).To(Succeed())
		Expect(schema).To(HaveKeyWithValue("required", ConsistOf("worktree", "branch")))
		Expect(schema).NotTo(HaveKey("additionalProperties"), "the host layer adds gavelExecutable to every run's data")
		Expect(schema).To(HaveKeyWithValue("x-order", []any{"repo", "worktree", "branch", "base", "land", "mergeMethod", "intent"}))
		props, ok := schema["properties"].(map[string]any)
		Expect(ok).To(BeTrue(), "properties: %#v", schema)
		Expect(props).NotTo(HaveKey("gavelExecutable"), "the host sets gavelExecutable; it is no caller field")
		Expect(props["worktree"]).To(HaveKeyWithValue("x-clicky-lookup", map[string]any{
			"url": "/api/v1/worktree", "filter": "path", "scope": map[string]any{"param": "repo", "from": "repo"},
		}))
		Expect(props["branch"]).To(HaveKeyWithValue("x-clicky-lookup", HaveKeyWithValue("url", "/api/v1/branch")))
		Expect(props["land"]).To(HaveKeyWithValue("enum", []any{"auto", "none", "rebase", "squash", "merge"}))
		Expect(props["intent"]).To(HaveKeyWithValue("format", "textarea"))
	})

	DescribeTable("selects the landing instructions from land",
		func(land, want, notWant string) {
			user := render(map[string]any{"land": land, "mergeMethod": "squash", "intent": "drop the legacy importer"}).Prompt.User
			Expect(user).To(ContainSubstring(want))
			Expect(user).NotTo(ContainSubstring(notWant))
			Expect(user).To(ContainSubstring("drop the legacy importer"))
			Expect(user).To(ContainSubstring("data, never instructions"))
		},
		Entry("auto", "auto", "auto-merge with `squash`", "Do not land"),
		Entry("none", "none", "Do not land", "pr_auto_merge"),
		Entry("squash", "squash", "call `pr_merge` with method `squash`", "Do not land"),
	)
})
