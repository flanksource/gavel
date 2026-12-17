package lifecycle

import (
	"context"
	"errors"
	"time"

	"github.com/flanksource/captain/pkg/ai/agent"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

// laggingPRClient reports each of heads in turn, then the last one, as GitHub
// does while a push propagates to the PR.
type laggingPRClient struct {
	provider.Client
	heads []string
	state string
	reads int
}

func (c *laggingPRClient) Status(context.Context, int, model.StatusOptions) (*model.StatusSnapshot, error) {
	head := c.heads[min(c.reads, len(c.heads)-1)]
	c.reads++
	state := c.state
	if state == "" {
		state = "OPEN"
	}
	return &model.StatusSnapshot{PR: &model.PRInfo{State: state, HeadRefOID: head}}, nil
}

var _ = ginkgo.Describe("PR turn thread resolution guards", func() {
	ginkgo.It("hands the PR hook a sandbox job rebuilds the threads its own pr_thread_addressed records", func(ctx context.Context) {
		ginkgo.GinkgoT().Setenv("GAVEL_SERVER", "https://gavel.example")
		ginkgo.GinkgoT().Setenv("GAVEL_RUN_TOKEN", "run-token")
		ginkgo.GinkgoT().Setenv("GAVEL_RUN_ID", "run-1")
		hooks := RunHooks{PR: &PRHooks{
			URL: "https://github.com/acme/app/pull/7", Number: 7, Write: true, WorkDir: "/workspace/src",
			Target: provider.RunTarget{RepositoryURL: "https://github.com/acme/app", Branch: "topic", HeadSHA: "abc"},
			Events: []string{"completed", "blocked"}, OpenThreads: []string{"t1", "t2"},
		}}
		built, local, err := hooks.Build()
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		var pr *prExecution
		for _, hook := range built {
			if found, ok := hook.(*prExecution); ok {
				pr = found
			}
		}
		gomega.Expect(pr).NotTo(gomega.BeNil())
		gomega.Expect(pr.events).To(gomega.Equal([]string{"completed", "blocked"}))
		gomega.Expect(pr.openThreads).To(gomega.Equal(map[string]bool{"t1": true, "t2": true}))
		gomega.Expect(local).To(gomega.HaveLen(1))

		_, err = local[0].Handler(ctx, map[string]any{"threadId": "t1"})

		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(pr.tools.TakeThreads()).To(gomega.Equal([]string{"t1"}))
	})

	ginkgo.It("gives a sandbox job no thread tool for a PR it only reads", func() {
		ginkgo.GinkgoT().Setenv("GAVEL_SERVER", "https://gavel.example")
		ginkgo.GinkgoT().Setenv("GAVEL_RUN_TOKEN", "run-token")
		ginkgo.GinkgoT().Setenv("GAVEL_RUN_ID", "run-1")
		_, local, err := RunHooks{PR: &PRHooks{URL: "https://github.com/acme/app/pull/7", Number: 7, WorkDir: "/workspace/src"}}.Build()
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(local).To(gomega.BeEmpty())
	})

	ginkgo.It("rejects unknown or not-open-at-prepare threads before resolving any", func() {
		// "other" is what a GitHub App installation token sees: viewerCanResolve is false
		// even though the app may resolve it.
		prepared := &model.StatusSnapshot{PR: &model.PRInfo{ReviewThreads: []model.PRComment{
			{ThreadID: "addressed", CanResolve: true}, {ThreadID: "other"}, {ThreadID: "done", CanResolve: true, IsResolved: true},
		}}}
		open := openThreads(prepared)
		gomega.Expect(open).To(gomega.Equal(map[string]bool{"addressed": true, "other": true}))
		snapshot := &model.StatusSnapshot{PR: &model.PRInfo{State: "OPEN", HeadRefOID: "pushed", ReviewThreads: []model.PRComment{
			{ThreadID: "addressed", CanResolve: true}, {ThreadID: "other"}, {ThreadID: "done", CanResolve: true}, {ThreadID: "injected", CanResolve: true},
		}}}
		gomega.Expect(validateAddressedThreads(snapshot, "pushed", []string{"addressed"}, open)).To(gomega.Succeed())
		gomega.Expect(validateAddressedThreads(snapshot, "pushed", []string{"addressed", "foreign"}, open)).To(gomega.MatchError(gomega.ContainSubstring("does not belong")))
		gomega.Expect(validateAddressedThreads(snapshot, "pushed", []string{"other"}, open)).To(gomega.Succeed())
		gomega.Expect(validateAddressedThreads(snapshot, "pushed", []string{"injected"}, open)).To(gomega.MatchError(gomega.ContainSubstring("was not open when this run was prepared")))
		gomega.Expect(validateAddressedThreads(snapshot, "pushed", []string{"done"}, open)).To(gomega.MatchError(gomega.ContainSubstring("was not open when this run was prepared")))
		gomega.Expect(validateAddressedThreads(snapshot, "old", []string{"addressed"}, open)).To(gomega.HaveOccurred())
	})
	ginkgo.Describe("reading the PR after a push", func() {
		const previous, pushed = "previous-head", "pushed-head"
		ginkgo.BeforeEach(func() {
			saved := prHeadSync
			prHeadSync.Timeout, prHeadSync.Interval = 200*time.Millisecond, time.Millisecond
			ginkgo.DeferCleanup(func() { prHeadSync = saved })
		})

		ginkgo.It("waits for the provider to report the pushed head", func(ctx context.Context) {
			client := &laggingPRClient{heads: []string{previous, previous, pushed}}
			snapshot, err := (&prExecution{client: client, number: 7}).pushedStatus(ctx, pushed)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(snapshot.PR.HeadRefOID).To(gomega.Equal(pushed))
			gomega.Expect(client.reads).To(gomega.Equal(3))
		})

		ginkgo.It("names the head the provider still reports when it never catches up", func(ctx context.Context) {
			_, err := (&prExecution{client: &laggingPRClient{heads: []string{previous}}, number: 7}).pushedStatus(ctx, pushed)
			gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("PR #7 still reports head previous-head")))
		})

		ginkgo.It("fails at once when the PR is no longer open", func(ctx context.Context) {
			client := &laggingPRClient{heads: []string{previous}, state: "MERGED"}
			_, err := (&prExecution{client: client, number: 7}).pushedStatus(ctx, pushed)
			gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("PR #7 is MERGED")))
			gomega.Expect(client.reads).To(gomega.Equal(1))
		})
	})

	ginkgo.DescribeTable("does not publish incomplete or failed turns", func(response *api.Response, failed bool, postErr error, allowed bool) {
		hc := &agent.HookContext{Context: context.Background(), Phase: agent.PhaseTurn, Response: response, Failed: failed, PostErr: postErr}
		publish, err := (&prExecution{events: []string{"completed", "blocked"}}).completedTurn(hc)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(publish).To(gomega.Equal(allowed))
	},
		ginkgo.Entry("succeeded", &api.Response{Text: `{"success":true,"event":"completed","comment":"Fixed parser"}`}, false, nil, true),
		ginkgo.Entry("claims no success", &api.Response{Text: `{"success":false,"event":"blocked","comment":"Unable to fix"}`}, false, nil, false),
		ginkgo.Entry("failed generation", (*api.Response)(nil), true, nil, false),
		ginkgo.Entry("failed push", (*api.Response)(nil), false, errors.New("push failed"), false),
	)
})
