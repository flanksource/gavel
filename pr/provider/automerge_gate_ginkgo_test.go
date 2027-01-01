package provider

import (
	"context"
	"errors"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// autoMerging is a git provider with one open pull request, whose branch tip is head.
type autoMerging struct {
	git.Provider
	head   string
	reads  int
	merged []string
}

func (a *autoMerging) Type() string { return "azure_devops" }

func (a *autoMerging) GetPullRequest(context.Context, git.RepoURL, int) (git.PullRequest, error) {
	a.reads++
	return git.PullRequest{Number: 9, State: git.PullRequestOpen, HeadSHA: "stale"}, nil
}

func (a *autoMerging) PullRequestMergeSnapshot(context.Context, git.RepoURL, int) (git.MergeSnapshot, error) {
	return git.MergeSnapshot{Head: a.head}, nil
}

func (a *autoMerging) AutoMergePullRequest(_ context.Context, _ git.RepoURL, _ int, options git.MergePullRequestOptions) error {
	a.merged = append(a.merged, options.HeadSHA)
	return nil
}

var _ = Describe("Verifying a connection's pull request before its auto-merge", func() {
	var remote *autoMerging
	merge := func(ctx context.Context, dir, head string, verify func(context.Context, AutoMergeCheck) error) error {
		previous := autoMergeVerifier
		RegisterAutoMergeVerifier(verify)
		DeferCleanup(RegisterAutoMergeVerifier, previous)
		client := connectionClient{remote: &git.Repository{Provider: remote}, workDir: dir}
		return client.MergePR(ctx, 9, model.MergeInput{Method: "squash", Auto: true, HeadSHA: head})
	}
	reads := func(verdict error) func(context.Context, AutoMergeCheck) error {
		return func(_ context.Context, check AutoMergeCheck) error {
			if _, err := check.PR(); err != nil {
				return err
			}
			return verdict
		}
	}

	BeforeEach(func() { remote = &autoMerging{head: "tip"} })

	It("merges only the branch tip that was verified", func(ctx SpecContext) {
		Expect(merge(ctx, "/repo", "", reads(nil))).To(Succeed())
		Expect(remote.merged).To(Equal([]string{"tip"}))
	})

	It("leaves auto-merge off when verification fails or the head moved", func(ctx SpecContext) {
		Expect(merge(ctx, "/repo", "", reads(errors.New("smoke failed")))).To(MatchError("PR #9 verification: smoke failed"))
		Expect(merge(ctx, "/repo", "older", reads(nil))).To(MatchError(ContainSubstring("PR head changed from older to tip")))
		Expect(remote.merged).To(BeEmpty())
	})

	It("reads no pull request for a project that verifies nothing, and asks nothing without a checkout", func(ctx SpecContext) {
		Expect(merge(ctx, "/repo", "reviewed", func(context.Context, AutoMergeCheck) error { return nil })).To(Succeed())
		Expect(merge(ctx, "", "reviewed", reads(errors.New("not asked")))).To(Succeed())
		Expect(remote.merged).To(Equal([]string{"reviewed", "reviewed"}))
		Expect(remote.reads).To(BeZero())
	})
})
