package ui

import (
	"time"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

var _ = Describe("PR TODO index", func() {
	It("projects private links only to their owner", func(ctx SpecContext) {
		owner, other := uuid.New(), uuid.New()
		index := prTodoIndex{"acme/app#9": {
			{todo: todos.PRLinkedTODO{Title: "Public"}, visibility: string(native.VisibilityPublic)},
			{todo: todos.PRLinkedTODO{Title: "Private"}, visibility: string(native.VisibilityPrivate), creator: owner.String()},
		}}
		view := func(user uuid.UUID) []todos.PRLinkedTODO {
			return index.visible(tenant.WithScope(ctx, tenant.Scope{UserID: &user}), "Acme/App#9")
		}
		Expect(view(owner)).To(HaveLen(2))
		Expect(view(other)).To(Equal([]todos.PRLinkedTODO{{Title: "Public"}}))
	})

	It("keeps primary and related links in PR L0 across discovery, updates and unlink", func(ctx SpecContext) {
		pr := github.PRListItem{Repo: "Acme/App", Number: 9, URL: "https://github.com/acme/app/pull/9"}
		var issue *native.Issue
		w := startListedWorkspace("gavel_pr_todo_index", func(repo *native.Repository, workspace uuid.UUID, _ *gorm.DB) {
			var err error
			issue, err = repo.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: workspace, Title: "Tracked", PR: &types.PR{URL: pr.URL, Number: pr.Number}})
			Expect(err).NotTo(HaveOccurred())
		})
		key := listcache.Key(w.server.orgID(), prKey(pr))
		discover := func() {
			w.server.publishResults(github.PRSearchResults{pr})
			Expect(w.server.writePRListing(ctx, w.server.orgID(), github.PRSearchResults{pr}, false)).To(Succeed())
		}
		links := func() []string {
			row, ok := w.listings.PRs.PeekL0(key)
			Expect(ok).To(BeTrue())
			var titles []string
			for _, todo := range row.LinkedTodos {
				titles = append(titles, todo.Title)
			}
			return titles
		}
		discover()
		Expect(links()).To(Equal([]string{"Tracked"}))
		cold, err := readPRRow(w.listings, w.server.orgID(), prKey(pr))
		Expect(err).NotTo(HaveOccurred())
		Expect(cold.LinkedTodos).To(HaveLen(1))
		other, err := w.repository.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: w.workspace, Title: "Related"})
		Expect(err).NotTo(HaveOccurred())
		_, err = w.repository.LinkIssuePR(ctx, other.ID, other.Version, native.PRLinkInput{
			URL: pr.URL, Relation: types.PRRelationRelated, Source: types.PRLinkSourceManual, Actor: "test",
		})
		Expect(err).NotTo(HaveOccurred())
		Eventually(links).WithTimeout(10 * time.Second).Should(Equal([]string{"Tracked", "Related"}))
		Expect(w.repository.UnlinkIssuePR(ctx, issue.ID, issue.Version, pr.URL, "test")).To(Succeed())
		Eventually(links).WithTimeout(10 * time.Second).Should(Equal([]string{"Related"}))
		discover()
		Expect(links()).To(Equal([]string{"Related"}))
	})
})
