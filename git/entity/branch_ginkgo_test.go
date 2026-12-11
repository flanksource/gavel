package entity_test

import (
	"net/http"
	"net/url"
	"os"

	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/git/branchdelete"
	"github.com/flanksource/gavel/git/branchmerge"
	gitentity "github.com/flanksource/gavel/git/entity"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("branch entity", func() {
	var f *fixture
	BeforeEach(func() { f = newFixture() })

	branchPath := func(name string, verb ...string) string { return idPath("branch", name, verb...) }

	It("answers the name lookup with the project's local branches", func() {
		response := serve(http.MethodGet, "/api/v1/branch", url.Values{
			"__lookup": {"filters"}, "__lookup_filter": {"name"}, "repo": {f.worktree},
		}, nil)
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(decode[entity.LookupResponse](response).Filters["name"].Options).To(SatisfyAll(HaveLen(2), HaveKey("main"), HaveKey(featureBranch)))
	})

	It("gets a branch measured against the base", func() {
		response := serve(http.MethodGet, branchPath(featureBranch), url.Values{"repo": {f.repo}}, nil)
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(decode[gitentity.BranchStatus](response)).To(SatisfyAll(
			HaveField("Name", featureBranch), HaveField("Worktree", f.worktree),
			HaveField("Base", "main"), HaveField("Ahead", 1), HaveField("Behind", 0),
		))
	})

	It("plans a delete without changing anything, then deletes the branch and its worktree", func() {
		response := serve(http.MethodGet, branchPath(featureBranch, "delete-plan"), url.Values{"repo": {f.repo}}, nil)
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		plan := decode[branchdelete.Plan](response)
		Expect(plan.Worktree).To(Equal(f.worktree))
		Expect(plan.Unmerged).To(HaveLen(1))
		Expect(f.worktree).To(BeADirectory())

		response = serve(http.MethodDelete, branchPath(featureBranch), url.Values{"repo": {f.repo}, "expected-head": {plan.Head}}, nil)
		Expect(response.Code).NotTo(Equal(http.StatusOK), "the unmerged commit needs acknowledging")
		Expect(response.Body.String()).To(ContainSubstring("commits not in main"))

		response = serve(http.MethodDelete, branchPath(featureBranch), url.Values{
			"repo": {f.repo}, "expected-head": {plan.Head}, "delete-unmerged": {"true"},
		}, nil)
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(decode[branchdelete.Result](response)).To(Equal(branchdelete.Result{WorktreeRemoved: true, BranchDeleted: true}))
		_, err := os.Stat(f.worktree)
		Expect(os.IsNotExist(err)).To(BeTrue())
	})

	It("squash-merges a branch onto the branch checked out in repo", func() {
		git(f.repo, "branch", "solo", "main")
		git(f.repo, "checkout", "-q", "solo")
		commitFile(f.repo, "solo.txt", "solo\n", "feat: solo work")
		git(f.repo, "checkout", "-q", "main")
		response := serve(http.MethodPost, branchPath("solo", "merge"), nil, map[string]any{"repo": f.repo, "mode": "squash", "message": "feat: land solo"})
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(decode[branchmerge.Result](response).TargetBranch).To(Equal("main"))
		Expect(git(f.repo, "log", "-1", "--format=%s", "main")).To(Equal("feat: land solo"))
	})
})
