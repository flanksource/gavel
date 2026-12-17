package ui

import (
	"context"
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"

	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/native"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
)

var _ = Describe("project listing", func() {
	It("keeps private counts out of the shared hosted row and projects them only to its creator", func(ctx SpecContext) {
		f := newAuthFixture()
		owner, member, org := uuid.New(), uuid.New(), uuid.New()
		Expect(f.db.Exec(`INSERT INTO orgs (id,issuer,clerk_org_id,name) VALUES (?, 'https://example.com', ?, 'Example')`, org, org.String()).Error).To(Succeed())
		for _, user := range []uuid.UUID{owner, member} {
			Expect(f.db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://example.com', ?)`, user, user.String()).Error).To(Succeed())
		}
		as := func(id uuid.UUID) context.Context {
			return tenant.WithScope(ctx, tenant.Scope{OrgID: org, UserID: &id, Role: "org:admin"})
		}
		opts := todoruntime.WorkspaceOptions{Name: "app", RootPath: GinkgoT().TempDir()}
		p, err := todoruntime.NewForOrg(ctx, f.db, opts, tenant.Scope{OrgID: org})
		Expect(err).NotTo(HaveOccurred())
		for _, visibility := range []native.Visibility{native.VisibilityPrivate, native.VisibilityPublic} {
			_, err = p.Repository().CreateIssue(as(owner), native.CreateIssueInput{WorkspaceID: p.Workspace().ID, Visibility: visibility, Title: string(visibility)})
			Expect(err).NotTo(HaveOccurred())
		}
		s := &Server{hosted: true, workspaceData: &workspaceData{db: f.db, org: org, entries: map[string]workspaceEntry{
			opts.RootPath: {Project: projectInfo{Name: opts.Name, Dir: opts.RootPath}, Options: opts, Workspace: p.Workspace()},
		}}}
		s.SetOrg(org, f.db)
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		listings := &Listings{}
		listings.Todos, err = openTodoListing(ctx, store, listings)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listings.Todos.Close)
		s.SetListings(ctx, listings)
		Expect(s.syncTodoListing(ctx, p.Workspace().ID)).To(Succeed())
		for _, scope := range []string{org.String(), org.String() + "/user/" + owner.String()} {
			Eventually(func() int { return listings.Todos.Stats(scope).Warm.Reached.Count }).Should(Equal(1), scope)
		}
		row, err := s.projectRow(ctx, opts.Name)
		Expect(err).NotTo(HaveOccurred())
		Expect(row.TodoCounts).To(BeNil())
		for user, want := range map[uuid.UUID]int{owner: 2, member: 1} {
			view, err := s.projectView(as(user))
			Expect(err).NotTo(HaveOccurred())
			Expect(view(row).TodoCounts.Total).To(Equal(want))
		}
	})

	It("refreshes a project's TODO counts when a todo of its workspace changes", func(ctx SpecContext) {
		w := startListedWorkspace("listing_projects_counts", func(repository *native.Repository, workspace uuid.UUID, db *gorm.DB) {
			_, err := repository.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: workspace, Title: "Existing"})
			Expect(err).NotTo(HaveOccurred())
		})
		key := listcache.Key(tenant.LocalOrgID, "alpha")
		Expect(w.listings.Projects.Stats(key.Scope).Warm.Reached.Count).To(Equal(1))
		counts := func() *todoCounts {
			row, err := w.listings.Projects.Get(ctx, key)
			Expect(err).NotTo(HaveOccurred())
			return row.TodoCounts
		}
		row, err := w.listings.Projects.Get(ctx, key)
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{row.Name, row.Dir}).To(Equal([]string{"alpha", w.dir}))
		Expect(counts()).To(Equal(&todoCounts{Total: 1, Open: 1, Pending: 1}))
		Expect(w.listings.Projects.Stats(key.Scope).Hits.L0).To(BeNumerically(">=", 2))
		changes := recordChanges(w.listings.Projects)

		_, err = w.repository.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: w.workspace, Title: "Added", Status: native.StatusDraft})
		Expect(err).NotTo(HaveOccurred())
		Eventually(counts, 5*time.Second).Should(Equal(&todoCounts{Total: 2, Open: 2, Pending: 1, Draft: 1}))
		Expect(changes()).To(ContainElement(string(cache.Updated) + " alpha"))
	})
})
