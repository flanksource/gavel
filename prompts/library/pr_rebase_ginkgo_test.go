package library_test

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	promptlib "github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/gavel/prompts/library"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// gitIn runs git in dir with a fixed identity and fails the spec on error.
func gitIn(dir string, args ...string) string {
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "git %s: %s", strings.Join(args, " "), out)
	return strings.TrimSpace(string(out))
}

// commitFile writes name and commits it, returning the new HEAD.
func commitFile(dir, name string) string {
	Expect(os.WriteFile(dir+"/"+name, []byte(name), 0o644)).To(Succeed())
	gitIn(dir, "add", name)
	gitIn(dir, "commit", "-m", name)
	return gitIn(dir, "rev-parse", "HEAD")
}

var _ = Describe("pr-rebase.prompt", func() {
	const (
		repo   = "/src/acme"
		branch = "topic's $(echo pwned)"
		head   = "1111111111111111111111111111111111111111"
	)

	render := func(baseSHA string) api.Spec {
		tpl, err := promptlib.LoadFS(library.FS, "pr-rebase.prompt")
		Expect(err).NotTo(HaveOccurred())
		req, _, err := tpl.Render(promptlib.RenderOptions{Declared: true, Data: map[string]any{
			"repo": repo, "remote": "origin", "number": 104, "url": "https://github.com/acme/widgets/pull/104",
			"branch": branch, "base": "main", "baseSha": baseSHA, "head": head,
		}})
		Expect(err).NotTo(HaveOccurred())
		return req
	}

	renderRefs := func(base string, refs ...string) api.Spec {
		tpl, err := promptlib.LoadFS(library.FS, "pr-rebase.prompt")
		Expect(err).NotTo(HaveOccurred())
		req, _, err := tpl.Render(promptlib.RenderOptions{Declared: true, Data: map[string]any{
			"baseSha": base, "refs": refs,
		}})
		Expect(err).NotTo(HaveOccurred())
		return req
	}

	It("isolates each replay at the base and checks the returned SHA without publishing", func() {
		req := renderRefs(head, "topic-a", "topic-b")
		Expect(req.Setup).NotTo(BeNil())
		Expect(req.Setup.Checkout.Worktree).To(Equal(&shell.Worktree{
			Mode: shell.WorktreeNew, Prefix: "gavel/replay", Base: head,
			Uncommitted: shell.CloneSkip, Ignored: shell.CloneSkip,
		}))
		Expect(req.Workflow.After).To(HaveLen(1))
		Expect(req.Workflow.After[0].Tool).To(Equal("verify_sha"))
		Expect(req.Workflow.After[0].With["sha"]).To(Equal("{{output.sha}}"))
		Expect(req.Prompt.SchemaJSON).To(ContainSubstring("sha"))
		Expect(req.Prompt.User).To(MatchRegexp("(?s)topic-a.*topic-b"))
		Expect(req.Prompt.System).To(ContainSubstring(head))
		Expect(req.Prompt.User).To(ContainSubstring("replay"))
		Expect(req.Permissions.Tools).To(HaveKeyWithValue("Bash(git cherry-pick:*)", api.ToolPolicy("deny")))
		Expect(req.Permissions.Tools).To(HaveKeyWithValue("Bash(git push:*)", api.ToolPolicy("deny")))
	})

	runTool := func(dir string, spec api.Spec, name, input string) (string, error) {
		Expect(spec.Tools).To(HaveKey(name))
		cmd := exec.Command("sh", "-c", spec.Tools[name].Exec)
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader(input)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	It("replays shared history once and stages only resolved paths in a linked checkout", func() {
		dir := GinkgoT().TempDir()
		gitIn(dir, "init", "-q", "-b", "main")
		gitIn(dir, "config", "user.name", "Test")
		gitIn(dir, "config", "user.email", "test@example.com")
		commitFile(dir, "root")
		gitIn(dir, "switch", "-q", "-c", "topic")
		first := commitFile(dir, "feature")
		commitFile(dir, "shared")
		commitFile(dir, "last")
		gitIn(dir, "switch", "-q", "main")
		commitFile(dir, "upstream")
		commitFile(dir, "feature")
		Expect(os.WriteFile(dir+"/shared", []byte("base"), 0o644)).To(Succeed())
		gitIn(dir, "add", "shared")
		gitIn(dir, "commit", "-m", "base")
		base := gitIn(dir, "rev-parse", "HEAD")
		spec := renderRefs(base, first, "topic")
		wt := GinkgoT().TempDir()
		gitIn(dir, "worktree", "add", "-b", "gavel/replay/test", wt, base)
		out, err := runTool(dir, spec, "replay", `{"action":"start"}`)
		Expect(err).To(HaveOccurred(), out)
		out, err = runTool(wt, spec, "replay", `{"action":"start"}`)
		Expect(err).NotTo(HaveOccurred(), out)
		Expect(out).To(ContainSubstring("shared"))
		out, err = runTool(wt, spec, "replay", `{"action":"continue"}`)
		Expect(err).To(HaveOccurred(), out)
		Expect(os.WriteFile(wt+"/shared", []byte("base and shared"), 0o644)).To(Succeed())
		Expect(os.WriteFile(wt+"/extra", []byte("local"), 0o644)).To(Succeed())
		out, err = runTool(wt, spec, "replay", `{"action":"continue"}`)
		Expect(err).NotTo(HaveOccurred(), out)
		sha := gitIn(wt, "rev-parse", "HEAD")
		Expect(out).To(ContainSubstring(sha))
		Expect(gitIn(wt, "log", "--reverse", "--format=%s", base+"..HEAD")).To(Equal("feature\nshared\nlast"))
		Expect(gitIn(wt, "status", "--porcelain")).To(Equal("?? extra"))
		Expect(gitIn(dir, "rev-parse", "HEAD")).To(Equal(base))
		_, err = runTool(wt, spec, "verify_sha", fmt.Sprintf(`{"sha":%q}`, base))
		Expect(err).To(HaveOccurred())
		out, err = runTool(wt, spec, "verify_sha", fmt.Sprintf(`{"sha":%q}`, sha))
		Expect(err).NotTo(HaveOccurred(), out)
	})

	// replayFixture is a repository whose topic adds first and second to main,
	// and a replay worktree at main.
	replayFixture := func() (dir, wt, base string) {
		GinkgoHelper()
		dir, wt = GinkgoT().TempDir(), GinkgoT().TempDir()
		gitIn(dir, "init", "-q", "-b", "main")
		gitIn(dir, "config", "user.name", "Test")
		gitIn(dir, "config", "user.email", "test@example.com")
		base = commitFile(dir, "base")
		gitIn(dir, "switch", "-q", "-c", "topic")
		commitFile(dir, "first")
		commitFile(dir, "second")
		gitIn(dir, "switch", "-q", "main")
		gitIn(dir, "worktree", "add", "-b", "gavel/replay/test", wt, base)
		return dir, wt, base
	}
	verify := func(wt string, spec api.Spec) error {
		for _, command := range spec.Workflow.Verify.Commands {
			cmd := exec.Command("sh", "-c", command)
			cmd.Dir = wt
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("%s: %w: %s", command, err, out)
			}
		}
		return nil
	}

	It("rejects an untouched base and a partial replay, counting shared history once", func() {
		dir, wt, base := replayFixture()
		spec := renderRefs(base, "topic~1", "topic")
		Expect(verify(wt, spec)).To(MatchError(ContainSubstring("incomplete replay: it was never started")))
		out, err := runTool(wt, spec, "replay", `{"action":"start"}`)
		Expect(err).NotTo(HaveOccurred(), out)
		Expect(verify(wt, spec)).To(Succeed())
		gitIn(wt, "reset", "-q", "--hard", "HEAD~1")
		Expect(verify(wt, spec)).To(MatchError(ContainSubstring("expected 2 commits, got 1")))
		Expect(gitIn(dir, "rev-parse", "HEAD")).To(Equal(base))
	})

	It("verifies what the refs named when it started, though they have moved since", func() {
		dir, wt, base := replayFixture()
		spec := renderRefs(base, "topic", "HEAD")
		out, err := runTool(wt, spec, "replay", `{"action":"start"}`)
		Expect(err).NotTo(HaveOccurred(), out)
		gitIn(dir, "switch", "-q", "topic")
		commitFile(dir, "later")
		Expect(verify(wt, spec)).To(Succeed())
	})

	It("accepts a replay of nothing", func() {
		_, wt, base := replayFixture()
		spec := renderRefs(base, "main")
		out, err := runTool(wt, spec, "replay", `{"action":"start"}`)
		Expect(err).NotTo(HaveOccurred(), out)
		Expect(verify(wt, spec)).To(Succeed())
	})

	It("continues after the commit of a staged resolution failed", func() {
		dir, wt, base := replayFixture()
		Expect(os.WriteFile(wt+"/first", []byte("base"), 0o644)).To(Succeed())
		gitIn(wt, "add", "first")
		gitIn(wt, "commit", "-m", "conflicting")
		base = gitIn(wt, "rev-parse", "HEAD")
		spec := renderRefs(base, "topic")
		out, err := runTool(wt, spec, "replay", `{"action":"start"}`)
		Expect(err).NotTo(HaveOccurred(), out)
		Expect(out).To(ContainSubstring("first"))
		Expect(os.WriteFile(wt+"/first", []byte("both"), 0o644)).To(Succeed())
		// The commit fails for want of an identity.
		gitIn(dir, "config", "user.useConfigOnly", "true")
		gitIn(dir, "config", "--unset", "user.email")
		GinkgoT().Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
		GinkgoT().Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
		out, err = runTool(wt, spec, "replay", `{"action":"continue"}`)
		Expect(err).To(HaveOccurred(), out)
		Expect(gitIn(wt, "diff", "--name-only", "--diff-filter=U")).To(BeEmpty())
		gitIn(dir, "config", "user.email", "test@example.com")
		out, err = runTool(wt, spec, "replay", `{"action":"continue"}`)
		Expect(err).NotTo(HaveOccurred(), out)
		Expect(gitIn(wt, "log", "--reverse", "--format=%s", base+"..HEAD")).To(Equal("first\nsecond"))
		Expect(verify(wt, spec)).To(Succeed())
	})

	It("ships at the library root, so it resolves by bare name", func() {
		Expect(library.FS.Open("pr-rebase.prompt")).NotTo(BeNil())
	})

	It("starts the agent in a new worktree of the checkout at the PR head", func() {
		spec := render("2222222222222222222222222222222222222222")
		Expect(spec.Setup).NotTo(BeNil())
		Expect(spec.Setup.Checkout).NotTo(BeNil())
		Expect(spec.Setup.Checkout.Path).To(Equal(repo))
		Expect(*spec.Setup.Checkout.Worktree).To(Equal(shell.Worktree{
			Mode: shell.WorktreeNew, Prefix: "gavel/pr-104-rebase", Base: head,
			Uncommitted: shell.CloneSkip, Ignored: shell.CloneClone,
		}))
	})

	It("denies the agent every way to merge, push or abandon the rebase", func() {
		tools := render("2222222222222222222222222222222222222222").Permissions.Tools
		Expect(tools).To(HaveKeyWithValue("Bash(git rebase:*)", api.ToolPolicy("allow")))
		for _, denied := range []string{"Bash(git merge:*)", "Bash(git pull:*)", "Bash(git push:*)", "Bash(git rebase --abort:*)", "Bash(git rebase --rebase-merges:*)", "Bash(git reset:*)"} {
			Expect(tools).To(HaveKeyWithValue(denied, api.ToolPolicy("deny")), denied)
		}
	})

	It("force-pushes only after verify, leased to the head the rebase started from", func() {
		after := render("2222222222222222222222222222222222222222").Workflow.After
		Expect(after).To(HaveLen(1))
		Expect(after[0].EffectiveWhen()).To(Equal(api.CommitWhen("onVerify")))
		Expect(landingGit(after[0].Commands)).To(Equal([]string{
			"push --force-with-lease=refs/heads/topic's $(echo pwned):" + head + " origin HEAD:refs/heads/topic's $(echo pwned)",
		}))
	})

	DescribeTable("verification fails on merge commits and passes on a rebased branch",
		func(merged bool) {
			dir := GinkgoT().TempDir()
			gitIn(dir, "init", "-q", "-b", "main")
			commitFile(dir, "root")
			gitIn(dir, "switch", "-q", "-c", "topic")
			commitFile(dir, "topic")
			gitIn(dir, "switch", "-q", "main")
			base := commitFile(dir, "base")
			gitIn(dir, "switch", "-q", "topic")
			if merged {
				gitIn(dir, "merge", "-q", "--no-edit", "main")
			} else {
				gitIn(dir, "rebase", "-q", "main")
			}

			var failed []string
			for _, command := range render(base).Workflow.Verify.Commands {
				cmd := exec.Command("sh", "-c", command)
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					failed = append(failed, string(out))
				}
			}
			if merged {
				Expect(failed).To(ConsistOf(ContainSubstring("merge commits on the branch")))
			} else {
				Expect(failed).To(BeEmpty())
			}
		},
		Entry("base merged into the branch", true),
		Entry("branch rebased onto the base", false),
	)
})
