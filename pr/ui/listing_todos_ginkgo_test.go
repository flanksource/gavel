package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/registry"
	"github.com/flanksource/clicky/route"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"

	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/projects"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/native"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
)

// listedWorkspace is a running local dashboard whose todo and project listings are
// attached, over one project whose workspace was created before start-up.
type listedWorkspace struct {
	server     *Server
	listings   *Listings
	repository *native.Repository
	workspace  uuid.UUID
	dir        string
}

func startListedWorkspace(dbName string, before func(*native.Repository, uuid.UUID, *gorm.DB)) listedWorkspace {
	ctx, cancel := context.WithCancel(context.Background())
	DeferCleanup(cancel)
	useProjectsFile(filepath.Join(GinkgoT().TempDir(), "projects.json"))
	GinkgoT().Setenv(database.EnvDSN, dbtest.ForGinkgo(databasetest.Migrated(dbName)).DSN())
	opened, err := database.Open(ctx)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })
	dir := GinkgoT().TempDir()
	Expect(seedProjects([]projects.Project{{Name: "alpha", Dir: dir}})).To(Succeed())
	provider, err := todoruntime.NewForOrg(ctx, opened.Gorm(), todoruntime.WorkspaceOptions{Name: "alpha", RootPath: dir}, tenant.Local())
	Expect(err).NotTo(HaveOccurred())
	before(provider.Repository(), provider.Workspace().ID, opened.Gorm())

	store, err := listcache.OpenStore(ctx, "")
	Expect(err).NotTo(HaveOccurred())
	listings := &Listings{}
	listings.PRs, err = openPRListing(ctx, store, listings)
	Expect(err).NotTo(HaveOccurred())
	listings.Todos, err = openTodoListing(ctx, store, listings)
	Expect(err).NotTo(HaveOccurred())
	listings.Projects, err = openProjectListing(ctx, store, listings)
	Expect(err).NotTo(HaveOccurred())
	server := &Server{}
	server.SetListings(ctx, listings)
	Expect(server.StartWorkspaceData(ctx, opened.Gorm())).To(Succeed())
	// The organization's L0 answers only once its background seed proves it.
	Eventually(func() bool {
		w := listings.Todos.Stats(tenant.LocalOrgID.String()).Warm
		return w.Warming
	}).WithTimeout(10 * time.Second).Should(BeFalse())
	DeferCleanup(func(ctx SpecContext) {
		cancel()
		server.workspaceData.workers.Wait()
		Expect(listings.PRs.Close(ctx)).To(Succeed())
		Expect(listings.Todos.Close(ctx)).To(Succeed())
		Expect(listings.Projects.Close(ctx)).To(Succeed())
	})
	return listedWorkspace{server: server, listings: listings, repository: provider.Repository(), workspace: provider.Workspace().ID, dir: dir}
}

// recordChanges collects the changes a listing emits as "<kind> <id>".
// It reads the listing's change feed, as a subscribed browser does, from its
// end when called: each call returns the changes since the previous one.
func recordChanges[T any](l *listcache.Listing[T]) func() []string {
	feed := l.Changes()
	read := func(after string) ([]cache.ChangeEntry, string) {
		var entries []cache.ChangeEntry
		for {
			page, err := feed.Read(context.Background(), after, 100)
			Expect(err).NotTo(HaveOccurred())
			if len(page) == 0 {
				return entries, after
			}
			entries = append(entries, page...)
			after = page[len(page)-1].Cursor
		}
	}
	_, cursor := read("")
	return func() []string {
		entries, next := read(cursor)
		cursor = next
		var seen []string
		for _, entry := range entries {
			_, id, _ := strings.Cut(entry.Change.Key, "/")
			seen = append(seen, string(entry.Change.Kind)+" "+id)
		}
		return seen
	}
}

var _ = Describe("todo listing", func() {
	todoTitles := func(ctx context.Context, l *listcache.Listing[TodoRow], org uuid.UUID) map[string]string {
		held, err := l.Held(ctx, org, nil)
		Expect(err).NotTo(HaveOccurred())
		out := map[string]string{}
		for _, row := range held {
			out[row.ID] = row.Title
		}
		return out
	}

	It("warms the organization's todos and follows their changes through the workspace notifications", func(ctx SpecContext) {
		var warm *native.Issue
		w := startListedWorkspace("listing_todos_lifecycle", func(repository *native.Repository, workspace uuid.UUID, db *gorm.DB) {
			var err error
			warm, err = repository.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: workspace, Title: "Warm", Labels: []string{"bug"}})
			Expect(err).NotTo(HaveOccurred())
		})
		org := tenant.LocalOrgID
		row, err := w.listings.Todos.Get(ctx, listcache.Key(org, warm.ID.String()))
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{row.Title, row.Dir, row.WorkspaceID}).To(Equal([]string{"Warm", w.dir, w.workspace.String()}))
		Expect(row.Labels).To(Equal([]string{"bug"}))
		Expect(w.listings.Todos.Stats(org.String()).Hits.L0).To(BeNumerically(">", 0))
		changes := recordChanges(w.listings.Todos)

		added, err := w.repository.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: w.workspace, Title: "Added"})
		Expect(err).NotTo(HaveOccurred())
		Eventually(func() map[string]string { return todoTitles(ctx, w.listings.Todos, org) }, 5*time.Second).
			Should(Equal(map[string]string{warm.ID.String(): "Warm", added.ID.String(): "Added"}))
		Expect(changes()).To(Equal([]string{string(cache.Added) + " " + added.ID.String()}), "an unchanged todo emits nothing")

		renamed := "Renamed"
		_, err = w.repository.UpdateIssue(ctx, added.ID, added.Version, native.IssuePatch{Title: &renamed, Actor: "test"})
		Expect(err).NotTo(HaveOccurred())
		Eventually(func() string { return todoTitles(ctx, w.listings.Todos, org)[added.ID.String()] }, 5*time.Second).Should(Equal(renamed))
		Expect(changes()).To(ContainElement(string(cache.Updated) + " " + added.ID.String()))

		Expect(w.repository.DeleteIssue(ctx, warm.ID, warm.Version)).To(Succeed())
		Eventually(func() map[string]string { return todoTitles(ctx, w.listings.Todos, org) }, 5*time.Second).
			Should(Equal(map[string]string{added.ID.String(): renamed}))
		Expect(changes()).To(ContainElement(string(cache.Removed) + " " + warm.ID.String()))
	})

	It("serves a todo only to its own organization", func(ctx SpecContext) {
		var issue *native.Issue
		w := startListedWorkspace("listing_todos_isolation", func(repository *native.Repository, workspace uuid.UUID, db *gorm.DB) {
			var err error
			issue, err = repository.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: workspace, Title: "Mine"})
			Expect(err).NotTo(HaveOccurred())
		})
		reg := &registry.Registry{}
		Expect(listcache.Register(reg, w.listings.Todos)).To(Succeed())
		router := route.NewRouter(nil)
		reg.RegisterRoutes(router, cacheDataPrefix)
		list := func(org uuid.UUID) []string {
			res := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, cacheDataPrefix+"/todos?"+url.Values{"updatedAt": {"gte." + time.Now().Add(-todoWindow+time.Hour).UTC().Format(time.RFC3339)}}.Encode(), nil)
			router.ServeHTTP(res, req.WithContext(tenant.WithScope(ctx, tenant.Scope{OrgID: org})))
			Expect(res.Code).To(Equal(http.StatusOK), res.Body.String())
			var rows []TodoRow
			Expect(json.Unmarshal(res.Body.Bytes(), &rows)).To(Succeed())
			ids := []string{}
			for _, row := range rows {
				ids = append(ids, row.ID)
			}
			return ids
		}
		// Every request reaches the listing through its organization's running dashboard;
		// the window's bound, as the list sends by default, is answered from L0.
		other := &Server{org: uuid.New()}
		attached, detach := context.WithCancel(context.Background())
		DeferCleanup(detach)
		other.SetListings(attached, w.listings)
		Expect(other.StartWorkspaceData(attached, w.server.workspaceData.db)).To(Succeed())
		DeferCleanup(func() { detach(); other.workspaceData.workers.Wait() })
		Expect(list(tenant.LocalOrgID)).To(Equal([]string{issue.ID.String()}))
		Expect(list(other.org)).To(BeEmpty())
	})

	It("lists the todos updated within the window by default, and older ones from the database", func(ctx SpecContext) {
		var fresh, stale *native.Issue
		w := startListedWorkspace("listing_todos_window", func(repository *native.Repository, workspace uuid.UUID, db *gorm.DB) {
			var err error
			fresh, err = repository.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: workspace, Title: "Fresh"})
			Expect(err).NotTo(HaveOccurred())
			stale, err = repository.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: workspace, Title: "Stale"})
			Expect(err).NotTo(HaveOccurred())
			Expect(db.Exec(`UPDATE todo_issues SET updated_at = ? WHERE id = ?`, time.Now().Add(-30*24*time.Hour), stale.ID).Error).To(Succeed())
		})
		reg := &registry.Registry{}
		Expect(listcache.Register(reg, w.listings.Todos)).To(Succeed())
		router := route.NewRouter(nil)
		reg.RegisterRoutes(router, cacheDataPrefix)
		list := func(since time.Time) []string {
			query := url.Values{"select": {"id"}}
			if !since.IsZero() {
				query.Set("updatedAt", "gte."+since.UTC().Format(time.RFC3339))
			}
			res := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, cacheDataPrefix+"/todos?"+query.Encode(), nil)
			router.ServeHTTP(res, req.WithContext(tenant.WithScope(ctx, tenant.Scope{OrgID: tenant.LocalOrgID})))
			Expect(res.Code).To(Equal(http.StatusOK), res.Body.String())
			var rows []TodoRow
			Expect(json.Unmarshal(res.Body.Bytes(), &rows)).To(Succeed())
			ids := []string{}
			for _, row := range rows {
				ids = append(ids, row.ID)
			}
			slices.Sort(ids)
			return ids
		}
		held := func() map[string]string { return todoTitles(ctx, w.listings.Todos, tenant.LocalOrgID) }
		renamed := "Fresh again"
		_, err := w.repository.UpdateIssue(ctx, fresh.ID, fresh.Version, native.IssuePatch{Title: &renamed, Actor: "test"})
		Expect(err).NotTo(HaveOccurred())
		Eventually(held, 5*time.Second).Should(Equal(map[string]string{fresh.ID.String(): renamed}), "a workspace change re-reads only the todos in the window")
		inWindow := time.Now().Add(-todoWindow + time.Hour)
		Eventually(func() []string { return list(inWindow) }).WithTimeout(10 * time.Second).Should(Equal([]string{fresh.ID.String()}))
		Consistently(func() []string { return list(inWindow) }).WithTimeout(time.Second).Should(Equal([]string{fresh.ID.String()}))
		Expect(w.listings.Todos.Stats(tenant.LocalOrgID.String()).Hits.QueryL0).To(BeNumerically(">", 0))
		all := []string{fresh.ID.String(), stale.ID.String()}
		slices.Sort(all)
		Expect(list(time.Time{})).To(Equal(all))
		Expect(list(time.Now().Add(-60 * 24 * time.Hour))).To(Equal(all))
	})

	It("holds a todo updated before the window once its run finishes within it", func(ctx SpecContext) {
		old := time.Now().UTC().Add(-30 * 24 * time.Hour)
		issues := map[string]uuid.UUID{}
		runs := map[string]uuid.UUID{}
		w := startListedWorkspace("listing_todos_run_window", func(repository *native.Repository, workspace uuid.UUID, db *gorm.DB) {
			for _, title := range []string{"Finishing", "Finished long ago"} {
				issue, err := repository.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: workspace, Title: title})
				Expect(err).NotTo(HaveOccurred())
				session, run := uuid.New(), uuid.New()
				issues[title], runs[title] = issue.ID, run
				Expect(db.Exec(`INSERT INTO captain_sessions (id, source, provider, host_id, updated_at) VALUES (?, 'gavel', 'test', 'local', ?)`, session, old).Error).To(Succeed())
				Expect(db.Exec(`INSERT INTO captain_prompt_runs (id, session_id, root_session_id, origin, phase, state, version, queued_at, started_at, updated_at)
					VALUES (?, ?, ?, 'gavel-test', 'generate', 'running', 0, ?, ?, ?)`, run, session, session, old, old, old).Error).To(Succeed())
				Expect(db.Exec(`INSERT INTO todo_issue_prompt_runs (issue_id, prompt_run_id, step_kind, ordinal) VALUES (?, ?, 'run', 0)`, issue.ID, run).Error).To(Succeed())
				Expect(db.Exec(`UPDATE todo_issues SET active_prompt_run_id = ?, updated_at = ? WHERE id = ?`, run, old, issue.ID).Error).To(Succeed())
			}
		})
		finish := func(title string, at time.Time) {
			Expect(w.server.workspaceData.db.Exec(`UPDATE captain_prompt_runs SET state = 'succeeded', finished_at = ?, updated_at = ? WHERE id = ?`, at, at, runs[title]).Error).To(Succeed())
		}
		finish("Finished long ago", old.Add(time.Hour))
		Expect(w.server.syncTodoListing(ctx, w.workspace)).To(Succeed())
		Expect(todoTitles(ctx, w.listings.Todos, tenant.LocalOrgID)).To(BeEmpty())

		finish("Finishing", time.Now().UTC())
		Expect(w.server.syncTodoListing(ctx, w.workspace)).To(Succeed())
		Expect(todoTitles(ctx, w.listings.Todos, tenant.LocalOrgID)).To(Equal(map[string]string{issues["Finishing"].String(): "Finishing"}))
	})
})
