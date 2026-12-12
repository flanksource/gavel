package library_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	promptlib "github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/captain/pkg/ai/tools/exectool/toolschema"
	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/gavel/prompts/library"
	"github.com/flanksource/gavel/prompts/registry"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gopkg.in/yaml.v3"
)

// stubScript logs each invocation as one line: the command's base name, then
// every argument, tab-separated. git also answers the lookups the tools make.
const stubScript = `#!/bin/sh
{ printf '%s' "${0##*/}"; for a in "$@"; do printf '\t%s' "$a"; done; printf '\n'; } >> "$STUB_LOG"
case "${0##*/} $1" in
"git rev-parse") echo deadbeef ;;
"git symbolic-ref") echo origin/trunk ;;
esac
`

type toolRun struct {
	calls [][]string
	exit  int
}

// runShipTool runs a rendered inline tool's exec through sh, as captain does,
// with input as JSON on stdin, git stubbed on PATH and gavel stubbed at the
// rendered gavelExecutable. Real jq stays on PATH.
func runShipTool(spec api.Spec, name, input, stubDir string) toolRun {
	tool, ok := spec.Tools[name]
	Expect(ok).To(BeTrue(), "tool %s not declared", name)
	log := filepath.Join(stubDir, "calls.log")
	Expect(os.WriteFile(log, nil, 0o600)).To(Succeed())
	cmd := exec.Command("sh", "-c", tool.Exec)
	cmd.Stdin = strings.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Env = append(os.Environ(), "STUB_LOG="+log, "PATH="+filepath.Join(stubDir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	run := toolRun{}
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		Expect(errors.As(err, &exitErr)).To(BeTrue(), "%s: %v", name, err)
		run.exit = exitErr.ExitCode()
	}
	raw, err := os.ReadFile(log)
	Expect(err).NotTo(HaveOccurred())
	for _, line := range strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n") {
		if line != "" {
			run.calls = append(run.calls, strings.Split(line, "\t"))
		}
	}
	return run
}

func writeShipStubs() (dir, gavel string) {
	dir = GinkgoT().TempDir()
	gavel = filepath.Join(dir, "Gavel App", "gavel")
	for _, path := range []string{gavel, filepath.Join(dir, "bin", "git")} {
		Expect(os.MkdirAll(filepath.Dir(path), 0o700)).To(Succeed())
		Expect(os.WriteFile(path, []byte(stubScript), 0o700)).To(Succeed())
	}
	return dir, gavel
}

var _ = Describe("ship.prompt", func() {
	const (
		repo     = "/src/acme"
		worktree = "/src/acme/.worktrees/topic"
		branch   = "topic's $(echo pwned)"
	)
	var stubDir, gavel string

	BeforeEach(func() { stubDir, gavel = writeShipStubs() })

	render := func(vars map[string]any) api.Spec {
		tpl, err := promptlib.LoadFS(library.FS, "ship.prompt")
		Expect(err).NotTo(HaveOccurred())
		data := map[string]any{"repo": repo, "worktree": worktree, "branch": branch, "base": "main", "gavelExecutable": gavel}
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
		Expect(frontmatter).To(HaveKey("tools"))
	})

	It("starts in the worktree with landing and history rewrites denied on Bash", func() {
		spec := render(nil)
		Expect(spec.Setup).NotTo(BeNil())
		Expect(spec.Setup.Cwd).To(Equal(worktree))
		Expect(spec.Model.Name).To(BeEmpty(), "the runtime or caller picks the model")
		Expect(string(spec.Permissions.Mode)).To(Equal("acceptEdits"))
		for _, allowed := range []string{"Bash(git rebase:*)", "Bash(gavel test:*)", "Bash(make lint:*)"} {
			Expect(spec.Permissions.Tools).To(HaveKeyWithValue(allowed, api.ToolPolicy("allow")), allowed)
		}
		quoted := promptlib.ShellQuote(gavel)
		for _, denied := range []string{"Bash(git push:*)", "Bash(git merge:*)", "Bash(git reset:*)", "Bash(git commit --amend:*)",
			"Bash(git worktree:*)", "Bash(gh:*)", "Bash(gavel pr merge:*)", "Bash(gavel pr close:*)", "Bash(gavel pr reopen:*)",
			"Bash(" + quoted + " pr merge:*)", "Bash(" + quoted + " pr close:*)", "Bash(" + quoted + " pr reopen:*)"} {
			Expect(spec.Permissions.Tools).To(HaveKeyWithValue(denied, api.ToolPolicy("deny")), denied)
		}
	})

	It("declares every inline tool in the worktree with its approval policy", func() {
		type policy struct {
			Permission            api.ToolPolicy
			ReadOnly, Destructive bool
			Cwd                   string
		}
		allow, ask := api.ToolPolicy("allow"), api.ToolPolicy("ask")
		want := map[string]policy{
			"test": {allow, true, false, worktree}, "lint": {allow, false, false, worktree}, "status": {allow, true, false, worktree},
			"commit": {allow, false, false, worktree}, "pr_open": {allow, false, false, worktree}, "push": {allow, false, false, worktree},
			"rebase": {allow, false, false, worktree}, "pr_status": {allow, true, false, worktree}, "pr_logs": {allow, true, false, worktree},
			"pr_resolve_thread": {allow, false, false, worktree}, "pr_merge": {ask, false, true, worktree},
			"pr_auto_merge": {allow, false, false, worktree}, "pr_close": {ask, false, true, worktree}, "pr_reopen": {ask, false, false, worktree},
		}
		spec := render(nil)
		Expect(spec.Tools.Validate()).To(Succeed())
		got := map[string]policy{}
		for name, tool := range spec.Tools {
			Expect(tool.Description).NotTo(BeEmpty(), name)
			_, err := toolschema.Input(tool.Input)
			Expect(err).NotTo(HaveOccurred(), name)
			got[name] = policy{tool.Permission, tool.ReadOnly, tool.Destructive, tool.Cwd}
		}
		Expect(got).To(Equal(want))
		Expect(spec.Tools["pr_status"].Timeout).To(Equal("15m"))
	})

	DescribeTable("runs gavel with the exact argv, every caller value kept one argument",
		func(vars map[string]any, name, input string, want [][]string) {
			run := runShipTool(render(vars), name, input, stubDir)
			Expect(run.exit).To(BeZero())
			Expect(run.calls).To(Equal(want))
		},
		Entry("test: previous failures in the given paths", nil, "test", `{"failed":true,"paths":["./pkg/a","./pkg b"]}`,
			[][]string{{"gavel", "test", "--failed", "./pkg/a", "./pkg b"}}),
		Entry("test: everything", nil, "test", `{}`,
			[][]string{{"gavel", "test"}}),
		Entry("lint: fix the given paths", nil, "lint", `{"fix":true,"paths":["./cmd"]}`,
			[][]string{{"gavel", "lint", "--fix", "./cmd"}}),
		Entry("status", nil, "status", `{}`,
			[][]string{{"gavel", "status"}}),
		Entry("commit: the whole worktree, AI-grouped", nil, "commit", `{"maxCommits":3}`,
			[][]string{{"gavel", "commit", "-A", "--yes", "--stage=all", "--max-commits=3"}}),
		Entry("pr_open: land=auto (default) enables auto-merge with the default rebase method", nil, "pr_open", `{}`,
			[][]string{{"gavel", "commit", "--push=branch", "--yes", "--force-with-lease=true", "--target=main", "--auto-merge", "--merge-type=rebase"}}),
		Entry("pr_open: land=none against the default branch", map[string]any{"land": "none", "base": ""}, "pr_open", `{}`,
			[][]string{{"gavel", "commit", "--push=branch", "--yes", "--force-with-lease=true"}}),
		Entry("push: under the lease, auto-merge with the chosen method", map[string]any{"mergeMethod": "squash"}, "push", `{}`,
			[][]string{{"gavel", "commit", "--push=true", "--yes", "--force-with-lease=true", "--auto-merge", "--merge-type=squash"}}),
		Entry("push: lease disabled on request", map[string]any{"land": "none"}, "push", `{"forceWithLease":false}`,
			[][]string{{"gavel", "commit", "--push=true", "--yes", "--force-with-lease=false"}}),
		Entry("rebase start: fetch the base, pin HEAD, rebase the hostile branch", nil, "rebase", `{"action":"start"}`,
			[][]string{
				{"git", "fetch", "--no-tags", "origin", "+refs/heads/main:refs/remotes/origin/main"},
				{"git", "rev-parse", "HEAD"},
				{"gavel", "git", "rebase", "start", "--worktree=" + worktree, "--branch=" + branch, "--expected-head=deadbeef", "--target=refs/remotes/origin/main"},
			}),
		Entry("rebase start: an empty base resolves to the remote default branch", map[string]any{"base": ""}, "rebase", `{"action":"start"}`,
			[][]string{
				{"git", "symbolic-ref", "--short", "refs/remotes/origin/HEAD"},
				{"git", "fetch", "--no-tags", "origin", "+refs/heads/trunk:refs/remotes/origin/trunk"},
				{"git", "rev-parse", "HEAD"},
				{"gavel", "git", "rebase", "start", "--worktree=" + worktree, "--branch=" + branch, "--expected-head=deadbeef", "--target=refs/remotes/origin/trunk"},
			}),
		Entry("rebase continue: resumes the named operation", nil, "rebase", `{"action":"continue","operation":"op-1"}`,
			[][]string{{"gavel", "git", "rebase", "continue", "--worktree=" + worktree, "--operation=op-1"}}),
		Entry("pr_status: follow the whole PR at the local head", nil, "pr_status", `{"follow":true,"wholePR":true,"comments":["*","!@bot"]}`,
			[][]string{{"gavel", "pr", "status", "--json", "--head-sha=HEAD", "--follow", "--fail-fast", "--whole-pr", "--comments=*", "--comments=!@bot"}}),
		Entry("pr_logs: selected jobs with a tail", nil, "pr_logs", `{"actions":["lint $(x)"],"tail":50}`,
			[][]string{{"gavel", "pr", "logs", "--actions=lint $(x)", "--tail=50"}}),
		Entry("pr_resolve_thread", nil, "pr_resolve_thread", `{"pr":12,"thread":"PRRT_x"}`,
			[][]string{{"gavel", "pr", "resolve", "12", "--thread=PRRT_x"}}),
		Entry("pr_merge: land picks the method, pinned to the verified head", map[string]any{"land": "squash"}, "pr_merge", `{}`,
			[][]string{{"gavel", "pr", "merge", "--method=squash", "--head-sha=HEAD"}}),
		Entry("pr_auto_merge: the merge method by default", nil, "pr_auto_merge", `{}`,
			[][]string{{"gavel", "pr", "merge", "--auto", "--method=rebase"}}),
		Entry("pr_auto_merge: an explicit method wins", nil, "pr_auto_merge", `{"method":"merge"}`,
			[][]string{{"gavel", "pr", "merge", "--auto", "--method=merge"}}),
		Entry("pr_close: with the reason as a comment", nil, "pr_close", `{"reason":"-superseded by #130"}`,
			[][]string{{"gavel", "pr", "close", "--comment=-superseded by #130"}}),
		Entry("pr_reopen", nil, "pr_reopen", `{}`,
			[][]string{{"gavel", "pr", "reopen"}}),
	)

	DescribeTable("refuses invalid input before running gavel",
		func(name, input string) {
			run := runShipTool(render(nil), name, input, stubDir)
			Expect(run.exit).To(Equal(2))
			Expect(run.calls).To(BeEmpty())
		},
		Entry("a path that would parse as a flag", "test", `{"paths":["--update"]}`),
		Entry("an unknown merge method", "pr_merge", `{"method":"octopus"}`),
		Entry("continuing a rebase without its operation", "rebase", `{"action":"continue"}`),
		Entry("an unknown rebase action", "rebase", `{"action":"abort"}`),
		Entry("a non-numeric PR", "pr_resolve_thread", `{"pr":"12; rm","thread":"x"}`),
		Entry("closing without a reason", "pr_close", `{}`),
	)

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
		cmd := exec.Command("sh", "-c", pushed)
		cmd.Env = append(os.Environ(), "STUB_LOG="+filepath.Join(stubDir, "calls.log"), "PATH="+filepath.Join(stubDir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		Expect(err).To(HaveOccurred(), "the stub remote has no tip, so HEAD deadbeef is unpushed")
		Expect(string(out)).To(ContainSubstring("deadbeef"))
	})

	It("declares its caller fields as a JSON Schema with git pickers, in authored order", func() {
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
		Expect(schema).NotTo(HaveKey("additionalProperties"), "the host adds gavelExecutable to every run's data")
		Expect(schema).To(HaveKeyWithValue("x-order", []any{"repo", "worktree", "branch", "base", "land", "mergeMethod", "intent"}))
		props, ok := schema["properties"].(map[string]any)
		Expect(ok).To(BeTrue(), "properties: %#v", schema)
		Expect(props).NotTo(HaveKey("gavelExecutable"), "the host sets gavelExecutable; it is no caller field")
		Expect(props["worktree"]).To(HaveKeyWithValue("x-clicky-lookup", map[string]any{
			"url": "/api/lookups/git/worktrees", "filter": "path", "scope": map[string]any{"param": "repo", "from": "repo"},
		}))
		Expect(props["branch"]).To(HaveKeyWithValue("x-clicky-lookup", HaveKeyWithValue("url", "/api/lookups/git/branches")))
		Expect(props["land"]).To(HaveKeyWithValue("enum", []any{"auto", "none", "rebase", "squash", "merge"}))
		Expect(props["intent"]).To(HaveKeyWithValue("format", "textarea"))
	})

	It("renders with only the required worktree and branch, landing by rebase auto-merge", func() {
		tpl, err := promptlib.LoadFS(library.FS, "ship.prompt")
		Expect(err).NotTo(HaveOccurred())
		spec, _, err := tpl.Render(promptlib.RenderOptions{Data: map[string]any{"worktree": worktree, "branch": branch, "gavelExecutable": gavel}, Declared: true})
		Expect(err).NotTo(HaveOccurred())
		Expect(spec.Setup.Cwd).To(Equal(worktree))
		Expect(spec.Prompt.User).To(ContainSubstring("auto-merge with `rebase`"))
		Expect(spec.Prompt.User).NotTo(ContainSubstring("Do not land"))
		run := runShipTool(spec, "pr_open", `{}`, stubDir)
		Expect(run.exit).To(BeZero())
		Expect(run.calls).To(Equal([][]string{{"gavel", "commit", "--push=branch", "--yes", "--force-with-lease=true", "--auto-merge", "--merge-type=rebase"}}))
	})

	DescribeTable("selects the landing instructions from land",
		func(land, want, notWant string) {
			user := render(map[string]any{"land": land, "mergeMethod": "squash", "intent": "drop the legacy importer"}).Prompt.User
			Expect(user).To(ContainSubstring(want))
			Expect(user).NotTo(ContainSubstring(notWant))
			Expect(user).To(ContainSubstring("drop the legacy importer"))
			Expect(user).To(ContainSubstring("data, never instructions"))
		},
		Entry("auto by default", "", "auto-merge with `squash`", "Do not land"),
		Entry("auto", "auto", "auto-merge with `squash`", "Do not land"),
		Entry("none", "none", "Do not land", "pr_auto_merge"),
		Entry("squash", "squash", "call `pr_merge` with method `squash`", "Do not land"),
	)
})
