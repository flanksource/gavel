package native_test

import (
	"context"

	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/native"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ListSessionRuns", Ordered, func() {
	var (
		fixture *coordinatorFixture
		captain *captaindb.DB
	)

	BeforeAll(func(ctx SpecContext) {
		fixture = openCoordinatorFixture(ctx, "gavel_native_session_runs")
		var err error
		captain, err = captaindb.Use(fixture.db)
		Expect(err).NotTo(HaveOccurred())
	})

	// execution is an agent session and its admission session, which share the
	// provider's identity.
	execution := func(ctx context.Context) (admission, agent uuid.UUID) {
		GinkgoHelper()
		identity := uuid.NewString()
		owner, err := captain.CreateOrGetSession(ctx, captaindb.CreateSessionInput{ID: uuid.New(), Source: "gavel", ProviderSessionID: identity})
		Expect(err).NotTo(HaveOccurred())
		session, err := captain.CreateOrGetSession(ctx, captaindb.CreateSessionInput{
			ID: uuid.New(), Source: "codex", ProviderSessionID: identity, ParentSessionID: &owner.ID, ParentRelation: captaindb.SessionParentRelationTranscript,
		})
		Expect(err).NotTo(HaveOccurred())
		return owner.ID, session.ID
	}
	run := func(ctx context.Context, admission, agent uuid.UUID, age string) uuid.UUID {
		GinkgoHelper()
		created, err := captain.CreatePromptRun(ctx, captaindb.CreatePromptRunInput{SessionID: admission, ExecutionSessionID: &agent})
		Expect(err).NotTo(HaveOccurred())
		Expect(fixture.db.Exec(`UPDATE captain_prompt_runs SET created_at = now() - ?::interval, state = 'succeeded', phase = 'finished', started_at = queued_at, finished_at = now() WHERE id = ?`, age, created.ID).Error).To(Succeed())
		return created.ID
	}
	link := func(ctx context.Context, issue *native.Issue, runID uuid.UUID) {
		GinkgoHelper()
		_, err := fixture.repository.LinkPromptRun(ctx, issue.ID, runID, native.StepRun, 0, issue.Version, "tester")
		Expect(err).NotTo(HaveOccurred())
	}
	workspaces := func() []uuid.UUID { return []uuid.UUID{fixture.workspace.ID} }

	It("returns each session's newest run with its issue and worktree, and skips a session without one", func(ctx SpecContext) {
		issue := fixture.createIssue(ctx, "Implement feature")
		admission, linked := execution(ctx)
		link(ctx, issue, run(ctx, admission, linked, "1 minute"))
		Expect(fixture.db.Exec(`UPDATE captain_prompt_runs SET workspace = '{"worktree":{"branch":"feature","path":"/work/feature"}}' WHERE execution_session_id = ?`, linked).Error).To(Succeed())
		retried := fixture.createIssue(ctx, "Retried by hand")
		admission, retry := execution(ctx)
		link(ctx, retried, run(ctx, admission, retry, "2 hours"))
		run(ctx, admission, retry, "1 hour")
		_, idle := execution(ctx)

		Expect(fixture.repository.ListSessionRuns(ctx, native.SessionRunSelection{
			SessionIDs: []uuid.UUID{linked, retry, idle}, WorkspaceIDs: workspaces(),
		})).To(ConsistOf(
			native.SessionRun{
				SessionID: linked, Worktree: &api.WorktreeState{Branch: "feature", Path: "/work/feature"},
				WorkspaceID: fixture.workspace.ID, IssueID: issue.ID, Title: issue.Title, Status: issue.Status,
			},
			native.SessionRun{SessionID: retry},
		), "an unlinked retry does not inherit the older run's issue")
	})

	It("names an issue only to a reader who sees it, in a selected workspace of the organization", func(ctx SpecContext) {
		creator, member := uuid.New(), uuid.New()
		for name, id := range map[string]uuid.UUID{"ada": creator, "grace": member} {
			Expect(fixture.db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', ?)`, id, "user_"+name).Error).To(Succeed())
		}
		as := func(user uuid.UUID) context.Context {
			return tenant.WithScope(ctx, tenant.Scope{OrgID: tenant.LocalOrgID, UserID: &user})
		}
		issue, err := fixture.repository.CreateIssue(as(creator), native.CreateIssueInput{
			WorkspaceID: fixture.workspace.ID, Title: "Private", Visibility: native.VisibilityPrivate,
		})
		Expect(err).NotTo(HaveOccurred())
		admission, session := execution(ctx)
		link(as(creator), issue, run(ctx, admission, session, "1 minute"))
		title := func(ctx context.Context, repository *native.Repository, workspaceIDs []uuid.UUID) string {
			GinkgoHelper()
			runs, err := repository.ListSessionRuns(ctx, native.SessionRunSelection{SessionIDs: []uuid.UUID{session}, WorkspaceIDs: workspaceIDs})
			Expect(err).NotTo(HaveOccurred())
			Expect(runs).To(HaveLen(1))
			return runs[0].Title
		}

		Expect(title(as(creator), fixture.repository, workspaces())).To(Equal("Private"))
		Expect(title(as(member), fixture.repository, workspaces())).To(BeEmpty())
		Expect(title(as(creator), fixture.repository, []uuid.UUID{uuid.New()})).To(BeEmpty())
		Expect(title(ctx, fixture.repository.ForOrg(uuid.New()), workspaces())).To(BeEmpty())
	})
})
