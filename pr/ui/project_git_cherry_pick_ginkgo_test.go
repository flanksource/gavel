package ui

import (
	"context"
	"net/http"

	commitpkg "github.com/flanksource/gavel/commit"
	prcreate "github.com/flanksource/gavel/pr/create"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("project branch cherry-pick", func() {
	const path = "/api/projects/acme/branch/cherry-pick"
	var f *projectGitFixture
	var server *Server
	var created []model.CreatePRInput
	var featureFirst string

	BeforeEach(func() {
		f = newProjectGitFixture()
		featureFirst = pgGit(f.repo, "rev-parse", f.featureHead+"~1")
		created = nil
		server = &Server{prDeps: &prcreate.Deps{Preflight: func(context.Context, provider.Options) error { return nil },
			GenerateContent: func(_ context.Context, in commitpkg.PRContentInput) (commitpkg.PRContent, error) {
				return commitpkg.PRContent{Title: "feat: add b", Body: "Picks " + in.Commits[0].Message, Branch: "feat/b"}, nil
			},
			CreatePR: func(_ provider.Options, in model.CreatePRInput) (*model.CreatePRResult, error) {
				created = append(created, in)
				return &model.CreatePRResult{Number: 9, URL: "https://github.com/acme/acme/pull/9", Base: in.Base}, nil
			},
		}}
	})

	candidates := func(query string) (int, projectBranchCherryPickCandidates) {
		GinkgoHelper()
		recorder := serveProjectGit(server, http.MethodGet, path+"?branch="+pgFeature+query, nil)
		if recorder.Code != http.StatusOK {
			return recorder.Code, projectBranchCherryPickCandidates{}
		}
		return recorder.Code, decodeProjectGit[projectBranchCherryPickCandidates](recorder)
	}
	subjects := func(commits []projectCommit) []string {
		out := []string{}
		for _, commit := range commits {
			out = append(out, commit.Subject)
		}
		return out
	}

	DescribeTable("lists the branch's commits missing from the target, newest first", func(query string, remote bool) {
		code, response := candidates(query)

		Expect(code).To(Equal(http.StatusOK))
		Expect(response.Target).To(Equal("main"))
		Expect(response.Remote).To(Equal(remote))
		Expect(response.Targets).To(Equal([]string{"main"}))
		Expect(subjects(response.Commits)).To(Equal([]string{"feat: add b", "feat: add a"}))
	},
		Entry("local base by default", "", false),
		Entry("origin PR base", "&remote=true", true),
	)

	It("offers local branches checked out in another checkout", func() {
		pgGit(f.repo, "checkout", "-q", "solo")

		code, response := candidates("")

		Expect(code).To(Equal(http.StatusOK))
		Expect(response.Targets).To(Equal([]string{"main", "solo"}))
	})

	It("cherry-picks the chosen commit onto a local target and keeps the source branch", func() {
		recorder := serveProjectGit(server, http.MethodPost, path, map[string]any{"branch": pgFeature, "target": "main", "commits": []string{featureFirst}})

		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		Expect(decodeProjectGit[map[string]any](recorder)).To(Equal(map[string]any{
			"targetBranch": "main", "commits": float64(1), "landedSha": pgGit(f.repo, "rev-parse", "HEAD"),
		}))
		Expect(pgGit(f.repo, "log", "--format=%s", f.base+"..HEAD")).To(Equal("feat: add a"))
		Expect(pgGit(f.repo, "rev-parse", "refs/heads/"+pgFeature)).To(Equal(f.featureHead))
		Expect(created).To(BeEmpty())
	})

	It("opens a PR against the origin target carrying only the chosen commits", func() {
		recorder := serveProjectGit(server, http.MethodPost, path, map[string]any{"branch": pgFeature, "target": "main", "remote": true, "draft": true, "commits": []string{f.featureHead}})

		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		response := decodeProjectGit[projectBranchCherryPickResponse](recorder)
		Expect(response.TopicBranch).To(HavePrefix("feat/b"))
		Expect(response).To(Equal(projectBranchCherryPickResponse{
			TargetBranch: "main", Commits: 1, Number: 9, URL: "https://github.com/acme/acme/pull/9", TopicBranch: response.TopicBranch,
		}))
		Expect(created).To(Equal([]model.CreatePRInput{{Title: "feat: add b", Body: "Picks feat: add b", Head: response.TopicBranch, Base: "main", Draft: true}}))
		topicHead := pgGit(f.bare, "rev-parse", "refs/heads/"+response.TopicBranch)
		Expect(pgGit(f.bare, "log", "--format=%s", "main.."+topicHead)).To(Equal("feat: add b"))
		Expect(pgGit(f.repo, "rev-parse", "HEAD")).To(Equal(f.base), "an origin cherry-pick leaves the checkout alone")
	})

	It("applies the chosen commits in history order", func() {
		pgGit(f.worktree, "checkout", "--", "b.txt")

		recorder := serveProjectGit(server, http.MethodPost, path, map[string]any{"branch": pgFeature, "target": "main", "commits": []string{f.featureHead, featureFirst}})

		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		Expect(pgGit(f.repo, "log", "--format=%s", f.base+"..HEAD")).To(Equal("feat: add b\nfeat: add a"))
	})

	DescribeTable("rejects a bad cherry-pick", func(body map[string]any, status int, message string) {
		body["branch"] = pgFeature
		recorder := serveProjectGit(server, http.MethodPost, path, body)

		Expect(recorder.Code).To(Equal(status), recorder.Body.String())
		Expect(recorder.Body.String()).To(ContainSubstring(message))
		Expect(pgGit(f.repo, "rev-parse", "HEAD")).To(Equal(f.base))
	},
		Entry("no commits", map[string]any{"target": "main", "commits": []string{}}, http.StatusBadRequest, "choose at least one commit"),
		Entry("commit outside the branch's candidates", map[string]any{"target": "main", "commits": []string{"HEAD"}}, http.StatusBadRequest, "is not one of"),
		Entry("unknown target", map[string]any{"target": "nope", "commits": []string{"x"}}, http.StatusBadRequest, "branch nope does not exist"),
		Entry("unknown origin target", map[string]any{"target": "nope", "remote": true, "commits": []string{"x"}}, http.StatusBadRequest, "branch origin/nope does not exist"),
		Entry("target is the branch itself", map[string]any{"target": pgFeature, "commits": []string{"x"}}, http.StatusBadRequest, "onto itself"),
	)

	It("refuses a draft for a local target", func() {
		recorder := serveProjectGit(server, http.MethodPost, path, map[string]any{"branch": pgFeature, "target": "main", "draft": true, "commits": []string{featureFirst}})

		Expect(recorder.Code).To(Equal(http.StatusBadRequest), recorder.Body.String())
		Expect(recorder.Body.String()).To(ContainSubstring("draft only applies to an origin target"))
	})

	It("refuses a local target no checkout has checked out", func() {
		recorder := serveProjectGit(server, http.MethodPost, path, map[string]any{"branch": pgFeature, "target": "solo", "commits": []string{featureFirst}})

		Expect(recorder.Code).To(Equal(http.StatusConflict), recorder.Body.String())
		Expect(decodeProjectGit[map[string]any](recorder)["error"]).To(ContainSubstring(`"solo" is not checked out`))
	})
})
