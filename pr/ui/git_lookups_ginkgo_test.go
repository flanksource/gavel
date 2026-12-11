package ui

import (
	"encoding/json"
	"net/http"
	"net/url"
	"path/filepath"

	"github.com/flanksource/clicky/entity"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("git lookups", func() {
	var f *projectGitFixture
	BeforeEach(func() { f = newProjectGitFixture() })

	// lookupOptions calls a lookup the way clicky-ui's operation lookup fetcher
	// does and returns its filter's options as value → label/description.
	lookupOptions := func(path, filter string, query url.Values) map[string][2]string {
		GinkgoHelper()
		query.Set("__lookup", "filters")
		query.Set("__lookup_filter", filter)
		rec := serveProjectGit(&Server{}, http.MethodGet, path+"?"+query.Encode(), nil)
		Expect(rec.Code).To(Equal(http.StatusOK), rec.Body.String())
		var response entity.LookupResponse
		Expect(json.Unmarshal(rec.Body.Bytes(), &response)).To(Succeed())
		Expect(response.Filters).To(HaveKey(filter))
		options := map[string][2]string{}
		for value, node := range response.Filters[filter].Options {
			options[value] = [2]string{node.Text, node.Description}
		}
		return options
	}

	It("lists the project's worktrees by path, described by their branch", func() {
		options := lookupOptions("/api/lookups/git/worktrees", "path", url.Values{"repo": {f.repo}})
		Expect(options).To(Equal(map[string][2]string{
			f.repo:     {f.repo, "main"},
			f.worktree: {f.worktree, pgFeature},
		}))
		Expect(lookupOptions("/api/lookups/git/worktrees", "path", url.Values{"repo": {f.repo}, "__lookup_q": {"FEATURE"}})).
			To(HaveLen(1), "the search matches path or branch, case-insensitively")
	})

	It("lists local branches by name, noting the worktree that has one checked out, from a worktree inside the project", func() {
		nested := filepath.Join(f.repo, ".worktrees", "nested")
		pgGit(f.repo, "worktree", "add", "-q", "-b", "nested", nested, f.base)
		options := lookupOptions("/api/lookups/git/branches", "name", url.Values{"repo": {nested}})
		Expect(options).To(Equal(map[string][2]string{
			"main":    {"main", "checked out in " + f.repo},
			pgFeature: {pgFeature, "checked out in " + f.worktree},
			"nested":  {"nested", "checked out in " + nested},
			"solo":    {"solo", ""},
		}))
		Expect(lookupOptions("/api/lookups/git/branches", "name", url.Values{"repo": {f.repo}, "__lookup_q": {"sol"}})).To(HaveKey("solo"))
	})

	DescribeTable("refuses a repo that is not a registered checkout or one of its worktrees, before running git",
		func(repo func() string, want string) {
			for _, path := range []string{"/api/lookups/git/worktrees", "/api/lookups/git/branches"} {
				rec := serveProjectGit(&Server{}, http.MethodGet, path+"?"+url.Values{"repo": {repo()}}.Encode(), nil)
				Expect(rec.Code).To(Equal(http.StatusBadRequest), rec.Body.String())
				Expect(rec.Body.String()).To(ContainSubstring(want))
			}
		},
		Entry("an unregistered repository", func() string { return GinkgoT().TempDir() }, "not a registered project checkout"),
		Entry("a plain directory inside the project", func() string { return filepath.Join(f.repo, ".git") }, "neither its checkout nor one of its worktrees"),
		Entry("a relative path", func() string { return "acme" }, "absolute directory"),
		Entry("no repo", func() string { return "" }, "absolute directory"),
	)
})
