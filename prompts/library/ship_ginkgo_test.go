package library_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
		allowed := map[string]api.ToolPolicy{}
		for tool, policy := range spec.Permissions.Tools {
			if policy == "allow" {
				allowed[tool] = policy
			}
		}
		Expect(slices.Sorted(maps.Keys(allowed))).To(Equal([]string{
			"Bash(gavel status:*)",
			"Bash(git add:*)", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git rev-parse:*)", "Bash(git rm:*)", "Bash(git show:*)", "Bash(git status:*)",
			"Edit", "Glob", "Grep", "Read", "Write",
		}), "no allow reaches a rebase, a fetch or a ref write, or runs repository config on the host past git_worktree_test's guard")
		denied := []string{"Bash(git push:*)", "Bash(git merge:*)", "Bash(git reset:*)", "Bash(git commit:*)", "Bash(git rebase:*)",
			"Bash(git fetch:*)", "Bash(git symbolic-ref:*)", "Bash(git -c:*)", "Bash(git config:*)",
			"Bash(git diff --output:*)", "Bash(git log --output:*)", "Bash(git show --output:*)", "Bash(git worktree:*)", "Bash(gh:*)"}
		for _, command := range []string{"commit", "git", "pr", "worktree", "branch"} {
			for _, executable := range []string{"gavel", promptlib.ShellQuote(gavel), gavel} {
				denied = append(denied, "Bash("+executable+" "+command+":*)")
			}
		}
		for _, rule := range denied {
			Expect(spec.Permissions.Tools).To(HaveKeyWithValue(rule, api.ToolPolicy("deny")), rule)
		}
	})

	It("selects worktree and pr entity tools, each pinned to the worktree, landing and closing on ask", func() {
		allow, ask := api.ToolPolicy("allow"), api.ToolPolicy("ask")
		alias := func(tool string, permission api.ToolPolicy, set map[string]any) api.PromptMCPTool {
			return api.PromptMCPTool{Tool: tool, Permission: permission, Set: set}
		}
		id := map[string]any{"id": worktree}
		pr := func(extra map[string]any) map[string]any {
			set := map[string]any{"id": "", "worktree": worktree, "expected-branch": branch, "repo": ""}
			for k, v := range extra {
				set[k] = v
			}
			return set
		}
		push := func(whole bool) map[string]any {
			return map[string]any{"id": worktree, "expected-branch": branch, "branch": whole, "target": "main", "force-with-lease": true, "auto-merge": false, "merge-type": "squash"}
		}
		spec := render(map[string]any{"mergeMethod": "squash"})
		Expect(spec.Tools).To(BeEmpty())
		Expect(api.ValidateMCP(spec.MCP)).To(Succeed())
		gavelCatalog := spec.MCP["gavel"]
		for name, tool := range gavelCatalog.Tools {
			Expect(tool.Description).NotTo(BeEmpty(), name)
			tool.Description = ""
			gavelCatalog.Tools[name] = tool
		}
		Expect(spec.MCP).To(HaveLen(1))
		Expect(gavelCatalog).To(Equal(api.PromptMCP{
			Tools: map[string]api.PromptMCPTool{
				"git_worktree_get":    alias("git_worktree_get", allow, id),
				"git_worktree_test":   alias("git_worktree_test", allow, id),
				"git_worktree_lint":   alias("git_worktree_lint", allow, id),
				"git_worktree_commit": alias("git_worktree_commit", allow, map[string]any{"id": worktree, "expected-branch": branch, "stage": "all", "commit-all": true}),
				"pr_open":             alias("git_worktree_push", allow, push(true)),
				"git_worktree_push":   alias("git_worktree_push", allow, push(false)),
				"pr_status":           alias("pr_status", allow, pr(map[string]any{"head-sha": "HEAD"})),
				"pr_logs":             alias("pr_logs", allow, pr(map[string]any{"dir": ".gavel/pr-logs"})),
				"pr_resolve-thread":   alias("pr_resolve-thread", allow, pr(nil)),
				"pr_merge":            alias("pr_merge", ask, pr(map[string]any{"head-sha": "HEAD", "auto": false})),
				"pr_auto_merge":       alias("pr_merge", allow, pr(map[string]any{"auto": true, "method": "squash"})),
				"pr_close":            alias("pr_close", ask, pr(nil)),
				"pr_reopen":           alias("pr_reopen", ask, pr(nil)),
				"git_worktree_rebase-start": alias("git_worktree_rebase-start", allow, map[string]any{
					"id": worktree, "branch": branch, "target": "refs/remotes/origin/main", "strategy": "rebase", "rebase-merges": false, "no-ff": false,
				}),
				"git_worktree_rebase-continue": alias("git_worktree_rebase-continue", allow, id),
				"git_worktree_rebase-check":    alias("git_worktree_rebase-check", allow, id),
				"git_worktree_rebase-finish":   alias("git_worktree_rebase-finish", allow, id),
			},
		}))
	})

	DescribeTable("exposes auto-merge only when land is auto, keeping the merge on ask for every land",
		func(land string, autoMerge bool) {
			tools := render(map[string]any{"land": land}).MCP["gavel"].Tools
			if autoMerge {
				Expect(tools).To(HaveKeyWithValue("pr_auto_merge", HaveField("Permission", api.ToolPolicy("allow"))))
			} else {
				Expect(tools).NotTo(HaveKey("pr_auto_merge"))
			}
			Expect(tools).To(HaveKeyWithValue("pr_merge", HaveField("Permission", api.ToolPolicy("ask"))))
			Expect(tools["pr_merge"].Set).To(HaveKeyWithValue("auto", false))
		},
		Entry("auto", "auto", true),
		Entry("none", "none", false),
		Entry("rebase", "rebase", false),
		Entry("squash", "squash", false),
		Entry("merge", "merge", false),
	)

	It("pins the rebase target to origin's base, or leaves it to the worktree's base when base is empty", func() {
		Expect(render(map[string]any{"base": "release/1.x"}).MCP["gavel"].Tools["git_worktree_rebase-start"].Set).To(HaveKeyWithValue("target", "refs/remotes/origin/release/1.x"))
		Expect(render(map[string]any{"base": ""}).MCP["gavel"].Tools["git_worktree_rebase-start"].Set).To(HaveKeyWithValue("target", ""))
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
			"url": "/api/v1/git/worktree", "filter": "path", "scope": map[string]any{"param": "repo", "from": "repo"},
		}))
		Expect(props["branch"]).To(HaveKeyWithValue("x-clicky-lookup", HaveKeyWithValue("url", "/api/v1/git/branch")))
		Expect(props["land"]).To(HaveKeyWithValue("enum", []any{"auto", "none", "rebase", "squash", "merge"}))
		Expect(props["intent"]).To(HaveKeyWithValue("format", "textarea"))
	})

	It("renders through the host sources with the host's gavelExecutable and the schema defaults", func(ctx SpecContext) {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		sources, err := library.HostSources(nil)
		Expect(err).NotTo(HaveOccurred())
		promptCtx, err := captaincli.PromptContext(captaincli.ContextWithPromptSources(ctx, sources), GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		vars, err := json.Marshal(map[string]any{"worktree": worktree, "branch": branch})
		Expect(err).NotTo(HaveOccurred())
		rendered, err := captaincli.RenderPrompt(promptCtx, captaincli.PromptInvocation{
			Reference: "ship",
			Options:   captaincli.AIPromptOptions{Spec: &api.Spec{Name: "agent:claude-sonnet-5"}, Vars: string(vars)},
		})
		Expect(err).NotTo(HaveOccurred())
		spec := rendered.Input
		Expect(spec.Variables).To(SatisfyAll(
			HaveKeyWithValue("gavelExecutable", executable), HaveKeyWithValue("land", "auto"), HaveKeyWithValue("mergeMethod", "rebase")))
		Expect(spec.Workflow.Verify.Commands).To(ContainElement(
			promptlib.ShellQuote(executable) + " pr status --head-sha HEAD --follow --fail-fast --whole-pr --logs --tail-logs 40"))
		tools := spec.MCP["gavel"].Tools
		Expect(tools["pr_auto_merge"].Set).To(HaveKeyWithValue("method", "rebase"))
		Expect(tools["pr_open"].Set).To(HaveKeyWithValue("target", ""), "an empty base leaves the PR on origin's default branch")
		Expect(spec.Prompt.User).To(ContainSubstring("auto-merge with `rebase`"))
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
