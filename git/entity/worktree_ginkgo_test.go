package entity_test

import (
	"net/http"
	"net/url"
	"path/filepath"

	"github.com/flanksource/clicky/entity"
	gitentity "github.com/flanksource/gavel/git/entity"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("worktree entity", func() {
	var f *fixture
	BeforeEach(func() { f = newFixture() })

	It("lists the project's worktrees from any of its worktrees", func() {
		response := serve(http.MethodGet, "/api/v1/git/worktree", url.Values{"repo": {f.worktree}}, nil)
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		items := decode[[]gitentity.Worktree](response)
		Expect(items).To(ConsistOf(
			And(HaveField("Path", f.repo), HaveField("Branch", "main"), HaveField("Primary", true)),
			And(HaveField("Path", f.worktree), HaveField("Branch", featureBranch), HaveField("Primary", false)),
		))
	})

	It("answers the path lookup natively, scoped by repo", func() {
		response := serve(http.MethodGet, "/api/v1/git/worktree", url.Values{
			"__lookup": {"filters"}, "__lookup_filter": {"path"}, "repo": {f.repo},
		}, nil)
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		lookup := decode[entity.LookupResponse](response)
		Expect(lookup.Filters).To(HaveKey("path"))
		Expect(lookup.Filters["path"].Options).To(SatisfyAll(HaveLen(2), HaveKey(f.repo), HaveKey(f.worktree)))
	})

	DescribeTable("refuses a repo that is not a registered checkout or one of its worktrees, before running git",
		func(repo func() string, want string) {
			for _, query := range []url.Values{
				{"repo": {repo()}},
				{"repo": {repo()}, "__lookup": {"filters"}, "__lookup_filter": {"path"}},
			} {
				response := serve(http.MethodGet, "/api/v1/git/worktree", query, nil)
				Expect(response.Code).To(Equal(http.StatusBadRequest), response.Body.String())
				Expect(response.Body.String()).To(ContainSubstring(want))
			}
		},
		Entry("an unregistered repository", func() string { return GinkgoT().TempDir() }, "not a registered project checkout or one of its worktrees"),
		Entry("a plain directory inside the project", func() string { return filepath.Join(f.repo, ".git") }, "neither its checkout nor one of its worktrees"),
		Entry("a relative path", func() string { return "acme" }, "expected an absolute directory"),
	)

	It("gets a worktree's live git state: branch, ahead of base and uncommitted changes", func() {
		Expect(writeFile(f.worktree, "a.txt", "a\nmore\n")).To(Succeed())
		response := serve(http.MethodGet, idPath("git/worktree", f.worktree), nil, nil)
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		status := decode[gitentity.WorktreeStatus](response)
		Expect(status.Path).To(Equal(f.worktree))
		Expect(status.Branch).To(Equal(featureBranch))
		Expect(status.Base).To(Equal("main"))
		Expect(status.Ahead).To(Equal(1))
		Expect(status.Changes.Unstaged).To(Equal(1))
		Expect(status.Files).To(ContainElement(HaveField("Path", "a.txt")))
	})
})
