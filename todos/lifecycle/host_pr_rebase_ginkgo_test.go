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

var _ = Describe("PR rebase publication", func() {
	DescribeTable("publishes a resolved conflict only after rebase finishes", func(ctx SpecContext, sandbox bool) {
		work := GinkgoT().TempDir()
		remote := filepath.Join(GinkgoT().TempDir(), "fork.git")
		git := func(args ...string) string {
			GinkgoHelper()
			out, err := prLoopGit(ctx, work, args...)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			return out
		}
		stage := func(path, content string) {
			gomega.Expect(os.WriteFile(filepath.Join(work, path), []byte(content), 0600)).To(gomega.Succeed())
			git("add", path)
		}
		git("init", "--bare", remote)
		git("init", "-b", "main")
		git("config", "user.name", "Fixture")
		git("config", "user.email", "fixture@example.com")
		stage("file", "base")
		stage("shared", "original")
		git("commit", "-m", "test: base")
		git("checkout", "-b", "topic")
		stage("shared", "old solution")
		git("commit", "-am", "test: superseded upstream")
		stage("file", "topic")
		stage("feature", "branch only")
		git("commit", "-m", "test: topic")
		git("push", remote, "HEAD:refs/heads/topic")
		original := git("rev-parse", "HEAD")
		git("checkout", "main")
		stage("file", "upstream")
		stage("shared", "new solution")
		git("commit", "-am", "test: upstream")
		client := &localPRClient{remote: remote, info: model.PRInfo{
			State: "OPEN", MergeState: "DIRTY", HeadRepositoryURL: remote, HeadRefName: "topic",
			BaseRefName: "main", BaseRefOID: git("rev-parse", "HEAD"),
		}}
		host := Host{PRs: func(context.Context, string) (provider.Client, int, error) { return client, 27, nil }}
		todo := &types.TODO{PR: &types.PR{Number: 27, URL: "https://github.com/acme/service/pull/27"}}
		pr, err := host.resolvePR(ctx, todo, types.ModeRun, work)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		pr.events = []string{"completed", "blocked"}
		if sandbox {
			caller := filepath.Join(GinkgoT().TempDir(), "caller")
			git("clone", "-b", "topic", remote, caller)
			answer := runclient.AnswerHostCall(provider.LocalRunAPI(client, 27, *pr.target, caller), "local", "", runclient.PRReach)
			provider.UseRunAPI(runclient.OverHostCall(func(_ string, data json.RawMessage) (json.RawMessage, error) {
				return answer(ctx, data)
			}))
			DeferCleanup(func() { provider.UseRunAPI(nil) })
		}
		hc := &agent.HookContext{Context: ctx, Phase: agent.PhaseTurn,
			Request:  &api.Spec{Setup: &shell.Setup{Cwd: work}},
			Response: &api.Response{Text: `{"success":true,"event":"completed","comment":"Resolved locally"}`}}
		gomega.Expect(pr.Post(hc, agent.PhaseTurn)).To(gomega.MatchError(gomega.ContainSubstring("replay")))
		git("checkout", "-b", "incomplete")
		stage("file", "partial resolution")
		git("commit", "-m", "test: omitted feature")
		gomega.Expect(pr.Post(hc, agent.PhaseTurn)).To(gomega.MatchError(gomega.ContainSubstring("feature")))
		git("checkout", "topic")
		gomega.Expect(pr.Post(hc, agent.PhaseTurn)).To(gomega.Succeed(), "a no-op turn leaves the rebase for the retry")
		_, err = prLoopGit(ctx, work, "rebase", "main")
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(git("diff", "--name-only", "--diff-filter=U")).To(gomega.Equal("shared"))
		_, err = prLoopGit(ctx, work, "rebase", "--skip")
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(git("diff", "--name-only", "--diff-filter=U")).To(gomega.Equal("file"))
		gomega.Expect(pr.Post(hc, agent.PhaseTurn)).To(gomega.MatchError(gomega.ContainSubstring("rebase in progress")))
		gomega.Expect(git("--git-dir", remote, "rev-parse", "topic")).To(gomega.Equal(original))
		stage("file", "upstream and topic")
		git("-c", "core.editor=true", "rebase", "--continue")
		gomega.Expect(pr.Post(hc, agent.PhaseTurn)).To(gomega.Succeed())
		gomega.Expect(git("--git-dir", remote, "rev-parse", "topic")).To(gomega.Equal(git("rev-parse", "HEAD")))
	}, Entry("directly", false), Entry("through the local run API", true))
})
