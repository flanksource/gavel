package ui

import (
	"net/http"
	"path/filepath"

	gavelgit "github.com/flanksource/gavel/git"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("prepare an AI branch merge", func() {
	const path = "/api/projects/acme/branch/merge/prepare"

	It("checks out the selected branch at its tip without changing the target checkout", func() {
		f := newProjectGitFixture()
		server := &Server{}
		response := serveProjectGit(server, http.MethodPost, path, map[string]string{
			"branch": "solo", "target": "main", "source": "new",
		})
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		prepared := decodeProjectGit[map[string]string](response)
		Expect(prepared["repo"]).To(Equal(f.repo))
		Expect(filepath.IsAbs(prepared["executable"])).To(BeTrue())
		Expect(pgGit(prepared["worktree"], "branch", "--show-current")).To(Equal("solo"))
		Expect(pgGit(prepared["worktree"], "rev-parse", "HEAD")).To(Equal(f.soloHead))
		Expect(pgGit(prepared["worktree"], "status", "--porcelain")).To(BeEmpty())
		Expect(pgGit(f.repo, "rev-parse", "HEAD")).To(Equal(f.base))
		Expect(pgGit(f.repo, "status", "--porcelain")).To(BeEmpty())

		response = serveProjectGit(server, http.MethodPost, path, map[string]string{
			"branch": "solo", "target": "main", "source": "existing",
		})
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(decodeProjectGit[map[string]string](response)).To(Equal(prepared))
	})

	It("refuses a stale source choice or a dirty existing worktree", func() {
		f := newProjectGitFixture()
		server := &Server{}
		for _, request := range []map[string]string{
			{"branch": pgFeature, "target": "main", "source": "new"},
			{"branch": pgFeature, "target": "main", "source": "existing"},
			{"branch": "solo", "target": "main", "source": "existing"},
		} {
			response := serveProjectGit(server, http.MethodPost, path, request)
			Expect(response.Code).To(Equal(http.StatusConflict), response.Body.String())
		}
		worktrees, err := gavelgit.ListWorktrees(f.repo)
		Expect(err).NotTo(HaveOccurred())
		Expect(worktrees).To(HaveLen(2))
	})
})
