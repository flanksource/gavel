package lifecycle

import (
	"context"
	"os"
	"path/filepath"

	"github.com/flanksource/captain/pkg/ai/agent"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/todos/tools"
	"github.com/flanksource/gavel/todos/types"
	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

type closingPRClient struct {
	*localPRClient
	closed   []int
	comments []string
}

func (c *closingPRClient) ClosePR(_ context.Context, number int, comment string) error {
	c.closed = append(c.closed, number)
	c.comments = append(c.comments, comment)
	return nil
}

var _ = Describe("PR superseded upstream", func() {
	It("closes a PR whose every commit already landed in its base and records the run as superseded", func(ctx SpecContext) {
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
		git("commit", "-m", "test: base")
		git("checkout", "-b", "topic")
		stage("feature", "branch work")
		git("commit", "-m", "test: topic")
		landed := git("rev-parse", "HEAD")
		git("push", remote, "HEAD:refs/heads/topic")
		git("checkout", "main")
		stage("file", "upstream")
		git("commit", "-m", "test: upstream")
		git("cherry-pick", landed)
		base := git("rev-parse", "HEAD")

		client := &closingPRClient{localPRClient: &localPRClient{remote: remote, info: model.PRInfo{
			State: "OPEN", MergeState: "DIRTY", HeadRepositoryURL: remote, HeadRefName: "topic",
			BaseRefName: "main", BaseRefOID: base,
		}}}
		host := Host{PRs: func(context.Context, string) (provider.Client, int, error) { return client, 27, nil }}
		todo := &types.TODO{PR: &types.PR{Number: 27, URL: "https://github.com/acme/service/pull/27"}}
		pr, err := host.resolvePR(ctx, todo, types.ModeRun, work)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		pr.events = []string{"completed", "blocked"}
		pr.tools = &tools.Run{}

		// The turn rebased onto the base and found nothing left to replay.
		git("checkout", "--detach", base)
		hc := &agent.HookContext{Context: ctx, Phase: agent.PhaseTurn,
			Request:  &api.Spec{Setup: &shell.Setup{Cwd: work}},
			Response: &api.Response{Text: `{"success":true,"event":"completed","comment":"Rebased onto main; nothing left"}`}}
		gomega.Expect(pr.Post(hc, agent.PhaseTurn)).To(gomega.Succeed())

		gomega.Expect(client.closed).To(gomega.Equal([]int{27}))
		gomega.Expect(client.comments[0]).To(gomega.And(gomega.ContainSubstring(landed), gomega.ContainSubstring(base)))
		gomega.Expect(pr.tools.PRSuperseded()).To(gomega.BeTrue())
		pushed, err := prLoopGit(ctx, remote, "rev-parse", "refs/heads/topic")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(pushed).To(gomega.Equal(landed), "publishing the base would only empty the PR")
	})
})
