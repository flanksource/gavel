// A connection pull request's reviewers as the dashboard holds them, and its review decision from
// its required reviewers, blocking approval policies and reviewers' votes.
package provider

import (
	"fmt"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/pr/model"
)

// reviewStates are reviewer votes, on Azure DevOps's scale (which GitLab's review is read on too),
// as the dashboard spells a reviewer's state.
var reviewStates = map[int]string{
	10:  model.ReviewApproved,
	5:   model.ReviewApprovedWithSuggestions,
	0:   model.ReviewNoVote,
	-5:  model.ReviewWaitingForAuthor,
	-10: model.ReviewRejected,
}

// prReviewers are review's reviewers with their votes as review states.
func prReviewers(review git.PullRequestReview) ([]model.PRReviewer, error) {
	reviewers := make([]model.PRReviewer, 0, len(review.Reviewers))
	for _, reviewer := range review.Reviewers {
		state, ok := reviewStates[reviewer.Vote]
		if !ok {
			return nil, fmt.Errorf("unexpected reviewer vote %d for %q", reviewer.Vote, reviewer.ID)
		}
		reviewers = append(reviewers, model.PRReviewer{ID: reviewer.ID, State: state, Required: reviewer.Required,
			PRAuthor: model.PRAuthor{Login: reviewer.Login, Name: reviewer.Name, AvatarURL: reviewer.AvatarURL}})
	}
	return reviewers, nil
}

// approvalPolicy is a policy that waits on people approving: a minimum number of reviewers or a
// required reviewers policy.
func approvalPolicy(policy git.PullRequestPolicy) bool {
	return !policy.Build && (policy.RequiredReviewers || policy.MinimumApproverCount > 0)
}

// reviewDecision is REVIEW_REQUIRED while a required reviewer hasn't approved; else, with blocking
// approval policies, APPROVED once all of them are and REVIEW_REQUIRED until then; else from the
// reviewers' votes: CHANGES_REQUESTED when one rejected it, WAITING_FOR_AUTHOR when one waits for
// the author, APPROVED once one approved, NO_VOTE while none voted, and "" without reviewers.
func reviewDecision(reviewers []model.PRReviewer, policies []git.PullRequestPolicy) string {
	approved := func(state string) bool {
		return state == model.ReviewApproved || state == model.ReviewApprovedWithSuggestions
	}
	for _, reviewer := range reviewers {
		if reviewer.Required && !approved(reviewer.State) {
			return model.ReviewRequired
		}
	}
	gated := false
	for _, policy := range policies {
		if !policy.Required || !approvalPolicy(policy) {
			continue
		}
		gated = true
		if policy.Status != "approved" {
			return model.ReviewRequired
		}
	}
	if gated {
		return model.ReviewApproved
	}
	var anyApproved, waiting bool
	for _, reviewer := range reviewers {
		switch {
		case reviewer.State == model.ReviewRejected:
			return "CHANGES_REQUESTED"
		case reviewer.State == model.ReviewWaitingForAuthor:
			waiting = true
		case approved(reviewer.State):
			anyApproved = true
		}
	}
	switch {
	case waiting:
		return model.ReviewWaitingForAuthor
	case anyApproved:
		return model.ReviewApproved
	case len(reviewers) > 0:
		return model.ReviewNoVote
	}
	return ""
}
