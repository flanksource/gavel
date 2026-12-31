package ui

import (
	"context"
	"errors"
	"net/http"
	"strings"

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
	"gorm.io/gorm"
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
		after := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)
		Expect(after.Code).To(Equal(http.StatusOK), after.Body.String())
		Expect(after.Header()).To(HaveKey("X-Change-Cursor"))
		Expect(after.Body.String()).To(MatchJSON(before.Body.String()))
		head := serveProjectGit(tracked.server, http.MethodHead, "/api/v1/sessions/changes", nil)
		Expect(head.Header().Get("Content-Type")).To(Equal("text/event-stream"))
	})

	It("nests a cached subagent and re-reads neither subagents nor git state once both are warm", func(ctx SpecContext) {
		provider, err := openTodoProvider(ctx, f.repo)
		Expect(err).NotTo(HaveOccurred())
		captain := provider.(sessionLinkSource).Captain()
		page, err := captain.ListSessionSummaries(ctx, dashboardSessions())
		Expect(err).NotTo(HaveOccurred())
		Expect(page.Rows).To(HaveLen(1))
		parent := page.Rows[0].ID
		_, err = captain.CreateOrGetSession(ctx, captaindb.CreateSessionInput{
			ID: uuid.New(), Source: "claude", Provider: "anthropic", CWD: f.worktree, Title: "Look into b", InitialPrompt: "Find b",
			ParentSessionID: &parent, ParentRelation: captaindb.SessionParentRelationAgent,
		})
		Expect(err).NotTo(HaveOccurred())
		cold := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)
		Expect(cold.Code).To(Equal(http.StatusOK), cold.Body.String())
		store, err := listcache.OpenStore(ctx, "")
		Expect(err).NotTo(HaveOccurred())
		service, err := tracked.server.newSessionCache(ctx, tracked.db, store)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func(ctx SpecContext) { Expect(service.Close(ctx)).To(Succeed()) })
		_, err = service.Warm(ctx)
		Expect(err).NotTo(HaveOccurred())
		tracked.server.sessionCache = service
		tracked.tracker.StartSnapshots()
		Expect(serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil).Code).To(Equal(http.StatusOK))

		var statements []string
		callback := tracked.db.Callback().Row()
		Expect(callback.Before("gorm:row").Register("test:session-reads", func(tx *gorm.DB) {
			statements = append(statements, tx.Statement.SQL.String())
		})).To(Succeed())
		DeferCleanup(func() { Expect(callback.Remove("test:session-reads")).To(Succeed()) })
		warm := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)
		Expect(warm.Code).To(Equal(http.StatusOK), warm.Body.String())
		Expect(warm.Body.String()).To(MatchJSON(cold.Body.String()))
		Expect(decodeProjectGit[sessionsResponse](warm).Sessions).To(ConsistOf(
			HaveField("Title", "Add b"), And(HaveField("Title", "Look into b"), HaveField("ParentID", parent.String())),
		))
		Expect(statements).To(ConsistOf(ContainSubstring("user_filters"), ContainSubstring("o.activity_at")),
			"only the hidden projects, and the sessions older than the cached window that fill the page")
	})

	It("joins sessions to their runs' todos in one query, through the workspaces already resolved", func(ctx SpecContext) {
		provider, err := openTodoProvider(ctx, f.repo)
		Expect(err).NotTo(HaveOccurred())
		source := provider.(sessionLinkSource)
		var linked []sessionTodo
		for _, title := range []string{"First feature", "Second feature"} {
			identity := uuid.NewString()
			owner, err := source.Captain().CreateOrGetSession(ctx, captaindb.CreateSessionInput{ID: uuid.New(), Source: "gavel", ProviderSessionID: identity})
			Expect(err).NotTo(HaveOccurred())
			execution, err := source.Captain().CreateOrGetSession(ctx, captaindb.CreateSessionInput{
				ID: uuid.New(), Source: "codex", ProviderSessionID: identity, InitialPrompt: title,
				ParentSessionID: &owner.ID, ParentRelation: captaindb.SessionParentRelationTranscript,
			})
			Expect(err).NotTo(HaveOccurred())
			run, err := source.Captain().CreatePromptRun(ctx, captaindb.CreatePromptRunInput{SessionID: owner.ID, ExecutionSessionID: &execution.ID})
			Expect(err).NotTo(HaveOccurred())
			issue, err := source.Repository().CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: source.Workspace().ID, Title: title})
			Expect(err).NotTo(HaveOccurred())
			_, err = source.Repository().LinkPromptRun(ctx, issue.ID, run.ID, native.StepRun, 0, issue.Version, "fixture")
			Expect(err).NotTo(HaveOccurred())
			linked = append(linked, sessionTodo{ID: issue.ID.String(), Title: title, Status: string(issue.Status)})
		}
		root, stop := context.WithCancel(tracked.ctx)
		Expect(tracked.server.StartWorkspaceData(root, tracked.db)).To(Succeed())
		DeferCleanup(func() { stop(); tracked.server.workspaceData.workers.Wait() })
		openTodoProvider = func(context.Context, string) (todos.Provider, error) {
			return nil, errors.New("a session list opened a todo provider")
		}
		joins := 0
		callback := tracked.db.Callback().Row()
		Expect(callback.Before("gorm:row").Register("test:session-joins", func(tx *gorm.DB) {
			if strings.Contains(tx.Statement.SQL.String(), "DISTINCT ON (execution_session_id)") {
				joins++
			}
		})).To(Succeed())
		DeferCleanup(func() { Expect(callback.Remove("test:session-joins")).To(Succeed()) })

		page := serveProjectGit(tracked.server, http.MethodGet, "/api/v1/sessions", nil)
		Expect(page.Code).To(Equal(http.StatusOK), page.Body.String())
		response := decodeProjectGit[sessionsResponse](page)
		Expect(response.Errors).To(BeEmpty())
		Expect(response.Sessions).To(ContainElements(HaveField("Todo", Equal(&linked[0])), HaveField("Todo", Equal(&linked[1]))))
		Expect(joins).To(Equal(1))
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
