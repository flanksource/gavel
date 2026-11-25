// Tests a connection pull request's review decision: its required reviewers, then its blocking
// approval policies, then its reviewers' votes.
package provider

import (
	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A connection pull request's review decision", func() {
	voted := func(states ...string) []model.PRReviewer {
		reviewers := make([]model.PRReviewer, 0, len(states))
		for _, state := range states {
			reviewers = append(reviewers, model.PRReviewer{State: state})
		}
		return reviewers
	}
	approvals := func(status string) git.PullRequestPolicy {
		return git.PullRequestPolicy{Name: "Minimum number of reviewers", Status: status, Required: true, MinimumApproverCount: 2}
	}
	DescribeTable("is its required reviewers, then its blocking approval policies, then its reviewers' votes",
		func(reviewers []model.PRReviewer, policies []git.PullRequestPolicy, want string) {
			Expect(reviewDecision(reviewers, policies)).To(Equal(want))
		},
		Entry("nobody reviewed", nil, nil, ""),
		Entry("someone approved", voted(model.ReviewApproved), nil, model.ReviewApproved),
		Entry("approved with suggestions", voted(model.ReviewApprovedWithSuggestions), nil, model.ReviewApproved),
		Entry("someone rejected it, whoever approved", voted(model.ReviewApproved, model.ReviewRejected), nil, "CHANGES_REQUESTED"),
		Entry("someone waits for the author", voted(model.ReviewApproved, model.ReviewWaitingForAuthor), nil, model.ReviewWaitingForAuthor),
		Entry("reviewers who haven't voted", voted(model.ReviewNoVote), nil, model.ReviewNoVote),
		Entry("a required reviewer hasn't approved", []model.PRReviewer{{State: model.ReviewApproved}, {State: model.ReviewNoVote, Required: true}}, nil, model.ReviewRequired),
		Entry("required approvals aren't met", voted(model.ReviewApproved), []git.PullRequestPolicy{approvals("rejected")}, model.ReviewRequired),
		Entry("required approvals are met, whoever rejected it", voted(model.ReviewRejected), []git.PullRequestPolicy{approvals("approved")}, model.ReviewApproved),
		Entry("a required reviewers policy waits", nil, []git.PullRequestPolicy{{Name: "Required reviewers", Status: "queued", Required: true, RequiredReviewers: true}}, model.ReviewRequired),
		Entry("an optional approval policy isn't a requirement", voted(model.ReviewRejected), []git.PullRequestPolicy{{Name: "Approvals", Status: "rejected", MinimumApproverCount: 2}}, "CHANGES_REQUESTED"),
		Entry("a build policy isn't a review", nil, []git.PullRequestPolicy{{Name: "CI", Status: "rejected", Required: true, Build: true}}, ""),
	)
})
