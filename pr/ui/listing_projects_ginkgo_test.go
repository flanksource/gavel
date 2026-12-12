package ui

import (
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"

	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/native"
)

var _ = Describe("project listing", func() {
	It("refreshes a project's TODO counts when a todo of its workspace changes", func(ctx SpecContext) {
		w := startListedWorkspace("listing_projects_counts", func(repository *native.Repository, workspace uuid.UUID, db *gorm.DB) {
			_, err := repository.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: workspace, Title: "Existing"})
			Expect(err).NotTo(HaveOccurred())
		})
		key := listcache.Key(tenant.LocalOrgID, "alpha")
		counts := func() *todoCounts {
			row, err := w.listings.Projects.Get(ctx, key)
			Expect(err).NotTo(HaveOccurred())
			return row.TodoCounts
		}
		row, err := w.listings.Projects.Get(ctx, key)
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{row.Name, row.Dir}).To(Equal([]string{"alpha", w.dir}))
		Expect(counts()).To(Equal(&todoCounts{Total: 1, Open: 1, Pending: 1}))
		changes := recordChanges(w.listings.Projects)

		_, err = w.repository.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: w.workspace, Title: "Added", Status: native.StatusDraft})
		Expect(err).NotTo(HaveOccurred())
		Eventually(counts, 5*time.Second).Should(Equal(&todoCounts{Total: 2, Open: 2, Pending: 1, Draft: 1}))
		Expect(changes()).To(ContainElement(string(cache.Updated) + " alpha"))
	})
})
