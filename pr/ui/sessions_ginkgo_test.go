package ui

import (
	"context"
	"net/http"

	captaindb "github.com/flanksource/captain/pkg/database"
	gavelctx "github.com/flanksource/gavel/context"
	"github.com/flanksource/gavel/git/gitstate"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/native"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("GET /api/v1/sessions", func() {
	var (
		f       *projectGitFixture
		tracked trackedGitServer
	)

	BeforeEach(func(ctx SpecContext) {
		f = newProjectGitFixture()
		tracked = newTrackedGitServer()
		provider, err := todoruntime.New(ctx, tracked.db, todoruntime.WorkspaceOptions{
			Name: "acme", RootPath: f.repo, Repositories: []string{"acme/acme"},
		})
		Expect(err).NotTo(HaveOccurred())
		previous := openTodoProvider
		openTodoProvider = func(context.Context, string) (todos.Provider, error) { return provider, nil }
		DeferCleanup(func() { openTodoProvider = previous })

		_, err = provider.Captain().CreateOrGetSession(ctx, captaindb.CreateSessionInput{
			ID: uuid.New(), Source: "claude", Provider: "anthropic", CWD: f.worktree, Title: "Add b", InitialPrompt: "Add b to the example",
		})
		Expect(err).NotTo(HaveOccurred())
		_, err = provider.Captain().CreateOrGetSession(ctx, captaindb.CreateSessionInput{
			ID: uuid.New(), Source: "claude", Provider: "anthropic", CWD: f.worktree, Title: "Metadata only",
		})
		Expect(err).NotTo(HaveOccurred())
	})

	It("answers 503 naming the missing database when the process has no git state tracker", func() {
		recorder := serveProjectGit(&Server{ctx: gavelctx.New(context.Background())}, http.MethodGet, "/api/v1/sessions", nil)

		Expect(recorder.Code).To(Equal(http.StatusServiceUnavailable))
		Expect(decodeProjectGit[map[string]string](recorder)).To(Equal(map[string]string{"error": gavelctx.ErrNoGitTracker.Error()}))
	})

	It("serves the same session snapshot and a resumable change feed after warmup", func(ctx SpecContext) {
		before := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)
		Expect(before.Code).To(Equal(http.StatusOK))
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		service, err := tracked.server.newSessionCache(ctx, tracked.db, store)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func(ctx SpecContext) { Expect(service.Close(ctx)).To(Succeed()) })
		_, err = service.Warm(ctx)
		Expect(err).NotTo(HaveOccurred())
		tracked.server.sessionCache = service
		loads := 0
		open := openTodoProvider
		openTodoProvider = func(ctx context.Context, dir string) (todos.Provider, error) {
			loads++
			return open(ctx, dir)
		}
		after := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)
		Expect(after.Code).To(Equal(http.StatusOK), after.Body.String())
		Expect(after.Header()).To(HaveKey("X-Change-Cursor"))
		Expect(after.Body.String()).To(MatchJSON(before.Body.String()))
		Expect(loads).To(Equal(1))
		warm := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)
		Expect(warm.Body.String()).To(MatchJSON(after.Body.String()))
		Expect(warm.Header().Get("X-Change-Cursor")).To(Equal(after.Header().Get("X-Change-Cursor")))
		Expect(loads).To(Equal(1))
		provider, err := open(ctx, f.repo)
		Expect(err).NotTo(HaveOccurred())
		child, err := provider.(sessionLinkSource).Captain().CreateOrGetSession(ctx, captaindb.CreateSessionInput{
			ID: uuid.New(), Source: "claude", Provider: "anthropic", CWD: f.worktree, Title: "New session", InitialPrompt: "Another task",
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(service.Refresh(ctx, child.ID)).To(Succeed())
		changed := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)
		Expect(decodeProjectGit[sessionsResponse](changed).Sessions).To(HaveLen(2))
		Expect(loads).To(Equal(1), "activity changes must reuse project sources")
		Expect(tracked.server.NotifyGitChange(uuid.Nil)).To(Succeed())
		refresh := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)
		Expect(refresh.Code).To(Equal(http.StatusOK))
		Expect(loads).To(Equal(2))
		head := serveProjectGit(tracked.server, http.MethodHead, "/api/v1/sessions/changes", nil)
		Expect(head.Header().Get("Content-Type")).To(Equal("text/event-stream"))
	})

	It("joins the visible issue and recorded worktree to its execution session", func(ctx SpecContext) {
		provider, err := openTodoProvider(ctx, f.repo)
		Expect(err).NotTo(HaveOccurred())
		source := provider.(sessionLinkSource)
		identity := uuid.NewString()
		owner, err := source.Captain().CreateOrGetSession(ctx, captaindb.CreateSessionInput{ID: uuid.New(), Source: "gavel", ProviderSessionID: identity})
		Expect(err).NotTo(HaveOccurred())
		execution, err := source.Captain().CreateOrGetSession(ctx, captaindb.CreateSessionInput{
			ID: uuid.New(), Source: "codex", ProviderSessionID: identity, ParentSessionID: &owner.ID, ParentRelation: captaindb.SessionParentRelationTranscript,
		})
		Expect(err).NotTo(HaveOccurred())
		run, err := source.Captain().CreatePromptRun(ctx, captaindb.CreatePromptRunInput{SessionID: owner.ID, ExecutionSessionID: &execution.ID})
		Expect(err).NotTo(HaveOccurred())
		Expect(tracked.db.Exec(`UPDATE captain_prompt_runs SET workspace = '{"worktree":{"branch":"feature","path":"/work/feature"}}' WHERE id = ?`, run.ID).Error).To(Succeed())
		issue, err := source.Repository().CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: source.Workspace().ID, Title: "Implement feature"})
		Expect(err).NotTo(HaveOccurred())
		_, err = source.Repository().LinkPromptRun(ctx, issue.ID, run.ID, native.StepRun, 0, issue.Version, "fixture")
		Expect(err).NotTo(HaveOccurred())
		page := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)
		Expect(page.Code).To(Equal(http.StatusOK), page.Body.String())
		Expect(decodeProjectGit[sessionsResponse](page).Sessions).To(ContainElement(And(
			HaveField("Todo", Equal(&sessionTodo{ID: issue.ID.String(), Title: issue.Title, Status: string(issue.Status)})),
			HaveField("Worktree", HaveField("Branch", "feature")),
		)))
	})

	It("joins a session to its worktree's stored git state without running git", func() {
		first := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)
		Expect(first.Code).To(Equal(http.StatusOK), first.Body.String())

		withoutGit()
		recorder := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)

		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		Expect(recorder.Body.String()).To(Equal(first.Body.String()))
		response := decodeProjectGit[sessionsResponse](recorder)
		Expect(response.Errors).To(BeEmpty())
		Expect(response.Sessions).To(HaveLen(1))
		row := response.Sessions[0]
		Expect(row.Title).To(Equal("Add b"))
		Expect(row.Project).To(Equal("acme"))
		Expect(row.Worktree).To(Equal(&sessionWorktree{Path: f.worktree, Branch: pgFeature, Base: "main"}))
		Expect(row.Git).To(Equal(&sessionGit{
			Changes: gitstate.Changes{Unstaged: 1, Adds: 1}, Ahead: 2, WorktreeLive: true, BaseCheckedOut: true,
		}))
	})
})
