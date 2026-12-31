package lifecycle

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/flanksource/captain/pkg/ai/agent"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/sandbox/runclient"
	"github.com/flanksource/gavel/todos/types"
	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var _ = Describe("PR turn on a source branch that moved", func() {
	type moved int
	const (
		bySomeoneElse moved = iota
		byTheRunItself
	)
	DescribeTable("refreshes the PR and publishes the turn", func(ctx SpecContext, how moved, sandbox bool) {
		root := GinkgoT().TempDir()
		remote, work := filepath.Join(root, "fork.git"), filepath.Join(root, "work")
		git := func(dir string, args ...string) string {
			GinkgoHelper()
			out, err := prLoopGit(ctx, dir, args...)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			return out
		}
		commit := func(dir, file, content, message string) string {
			GinkgoHelper()
			gomega.Expect(os.WriteFile(filepath.Join(dir, file), []byte(content), 0600)).To(gomega.Succeed())
			git(dir, "add", file)
			git(dir, "commit", "-m", message)
			return git(dir, "rev-parse", "HEAD")
		}
		git(root, "init", "--bare", remote)
		git(root, "init", "-b", "topic", work)
		git(work, "config", "user.name", "Fixture")
		git(work, "config", "user.email", "fixture@example.com")
		commit(work, "file", "base", "test: published")
		git(work, "push", remote, "HEAD:refs/heads/topic")
		client := &localPRClient{remote: remote, info: model.PRInfo{State: "OPEN", HeadRepositoryURL: remote, HeadRefName: "topic"}}
		host := Host{PRs: func(context.Context, string) (provider.Client, int, error) { return client, 27, nil }}
		pr, err := host.resolvePR(ctx, &types.TODO{PR: &types.PR{Number: 27, URL: "https://github.com/acme/service/pull/27"}}, types.ModeRun, work)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		pr.events = []string{"completed", "blocked"}
		if sandbox {
			caller := filepath.Join(root, "caller")
			git(root, "clone", "-b", "topic", remote, caller)
			answer := runclient.AnswerHostCall(provider.LocalRunAPI(client, 27, *pr.target, caller), "local", "", runclient.PRReach)
			provider.UseRunAPI(runclient.OverHostCall(func(_ string, data json.RawMessage) (json.RawMessage, error) {
				return answer(ctx, data)
			}))
			DeferCleanup(func() { provider.UseRunAPI(nil) })
		}

		turn := commit(work, "turn", "turn work", "fix: turn work")
		var external string
		switch how {
		case bySomeoneElse:
			other := filepath.Join(root, "other")
			git(root, "clone", "-b", "topic", remote, other)
			git(other, "config", "user.name", "Other")
			git(other, "config", "user.email", "other@example.com")
			external = commit(other, "external", "external work", "test: pushed by someone else")
			git(other, "push", "origin", "HEAD:refs/heads/topic")
		case byTheRunItself:
			git(work, "push", remote, "HEAD:refs/heads/topic")
		}

		hc := &agent.HookContext{Context: ctx, Phase: agent.PhaseTurn,
			Request:  &api.Spec{Setup: &shell.Setup{Cwd: work}},
			Response: &api.Response{Text: `{"success":true,"event":"completed","comment":"Fixed"}`}}
		gomega.Expect(pr.Post(hc, agent.PhaseTurn)).To(gomega.Succeed())

		head := git(work, "rev-parse", "HEAD")
		gomega.Expect([]string{git(remote, "rev-parse", "refs/heads/topic"), pr.target.HeadSHA}).To(gomega.Equal([]string{head, head}))
		switch how {
		case bySomeoneElse:
			gomega.Expect(git(work, "rev-parse", "HEAD^")).To(gomega.Equal(external))
			gomega.Expect(git(work, "log", "-1", "--format=%s")).To(gomega.Equal("fix: turn work"))
		case byTheRunItself:
			gomega.Expect(head).To(gomega.Equal(turn))
		}
	},
		Entry("someone else pushed, directly", bySomeoneElse, false),
		Entry("the run's own push through a stale copy, directly", byTheRunItself, false),
		Entry("the run's own push through a stale copy, through the local run API", byTheRunItself, true),
	)

	It("starts the run's checkout from the head the branch moved to before dispatch", func(ctx SpecContext) {
		root := GinkgoT().TempDir()
		remote, work := filepath.Join(root, "fork.git"), filepath.Join(root, "work")
		git := func(dir string, args ...string) string {
			GinkgoHelper()
			out, err := prLoopGit(ctx, dir, args...)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			return out
		}
		git(root, "init", "--bare", remote)
		git(root, "init", "-b", "topic", work)
		git(work, "config", "user.name", "Fixture")
		git(work, "config", "user.email", "fixture@example.com")
		git(work, "commit", "--allow-empty", "-m", "test: published")
		git(work, "push", remote, "HEAD:refs/heads/topic")
		client := &localPRClient{remote: remote, info: model.PRInfo{State: "OPEN", HeadRepositoryURL: remote, HeadRefName: "topic"}}
		host := Host{PRs: func(context.Context, string) (provider.Client, int, error) { return client, 27, nil }}
		pr, err := host.resolvePR(ctx, &types.TODO{PR: &types.PR{Number: 27, URL: "https://github.com/acme/service/pull/27"}}, types.ModeRun, work)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		prepared := &preparedStep{class: types.ModeRun, request: api.Spec{Prompt: api.Prompt{User: "Fix it."}}}
		gomega.Expect(pr.configure(prepared)).To(gomega.Succeed())
		prepared.request.Setup.Checkout.Worktree.Path = filepath.Join(root, "run")
		git(work, "commit", "--allow-empty", "-m", "test: pushed after the run was prepared")
		git(work, "push", remote, "HEAD:refs/heads/topic")
		moved := git(work, "rev-parse", "HEAD")

		hc := &agent.HookContext{Context: ctx, Request: &prepared.request, Response: &api.Response{}}
		gomega.Expect(pr.PreRun(hc)).To(gomega.Succeed())

		checkout := hc.Request.Setup.Checkout
		gomega.Expect([]string{pr.target.HeadSHA, checkout.Worktree.Base, checkout.Worktree.Path}).To(gomega.Equal([]string{moved, moved, filepath.Join(root, "run")}))
	})
})
