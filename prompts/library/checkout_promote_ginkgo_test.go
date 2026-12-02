package library_test

import (
	"os/exec"

	promptlib "github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/gavel/prompts/library"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("checkout-promote.prompt", func() {
	const (
		repo       = "/src/acme"
		branch     = "main's $(echo pwned)"
		head       = "1111111111111111111111111111111111111111"
		branchHead = "3333333333333333333333333333333333333333"
		executable = "/opt/Gavel App/gavel"
	)

	const upstreamSHA = "2222222222222222222222222222222222222222"

	render := func(vars map[string]any) api.Spec {
		tpl, err := promptlib.LoadFS(library.FS, "checkout-promote.prompt")
		Expect(err).NotTo(HaveOccurred())
		data := map[string]any{
			"repo": repo, "branch": branch, "current": "topic", "head": head, "branchHead": branchHead,
			"upstream": "origin/main", "upstreamSha": upstreamSHA, "branchOnly": true, "gavelExecutable": executable,
		}
		for k, v := range vars {
			data[k] = v
		}
		req, _, err := tpl.Render(promptlib.RenderOptions{Declared: true, Data: data})
		Expect(err).NotTo(HaveOccurred())
		return req
	}

	It("starts the agent in a new worktree of the primary checkout at the current branch head", func() {
		spec := render(nil)
		Expect(spec.Setup).NotTo(BeNil())
		Expect(spec.Setup.Checkout).NotTo(BeNil())
		Expect(spec.Setup.Checkout.Path).To(Equal(repo))
		Expect(*spec.Setup.Checkout.Worktree).To(Equal(shell.Worktree{
			Mode: shell.WorktreeNew, Prefix: "gavel/promote-" + branch, Base: head,
			Uncommitted: shell.CloneSkip, Ignored: shell.CloneClone,
		}))
	})

	DescribeTable("asks for the rebase onto the branch only when the branch holds commits the current branch lacks",
		func(branchOnly bool) {
			user := render(map[string]any{"branchOnly": branchOnly}).Prompt.User
			step := "run `git rebase " + branchHead + "` first"
			if branchOnly {
				Expect(user).To(ContainSubstring(step))
			} else {
				Expect(user).NotTo(ContainSubstring(step))
			}
			Expect(user).To(ContainSubstring("git rebase " + upstreamSHA))
		},
		Entry("branch has its own commits", true),
		Entry("branch has none", false),
	)

	It("denies the agent every way to merge, push or abandon the rebase", func() {
		tools := render(nil).Permissions.Tools
		Expect(tools).To(HaveKeyWithValue("Bash(git rebase:*)", api.ToolPolicy("allow")))
		for _, denied := range []string{"Bash(git merge:*)", "Bash(git pull:*)", "Bash(git push:*)", "Bash(git rebase --abort:*)", "Bash(git rebase --rebase-merges:*)", "Bash(git reset:*)", "Bash(git branch:*)"} {
			Expect(tools).To(HaveKeyWithValue(denied, api.ToolPolicy("deny")), denied)
		}
	})

	It("promotes only after verify, compare-and-swapped against the planned heads", func() {
		after := render(nil).Workflow.After
		Expect(after).To(HaveLen(1))
		Expect(after[0].EffectiveWhen()).To(Equal(api.CommitWhen("onVerify")))
		Expect(after[0].Commands).To(Equal([]string{
			`'/opt/Gavel App/gavel' git promote --repo='/src/acme' --branch='main'\''s $(echo pwned)' --expected-head='` + head +
				`' --expected-branch-head='` + branchHead + `' --tip="$(git rev-parse HEAD)"`,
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
			upstream := commitFile(dir, "upstream")
			gitIn(dir, "switch", "-q", "topic")
			if merged {
				gitIn(dir, "merge", "-q", "--no-edit", "main")
			} else {
				gitIn(dir, "rebase", "-q", "main")
			}

			var failed []string
			for _, command := range render(map[string]any{"upstreamSha": upstream}).Workflow.Verify.Commands {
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
		Entry("upstream merged into the branch", true),
		Entry("branch rebased onto the upstream", false),
	)
})
