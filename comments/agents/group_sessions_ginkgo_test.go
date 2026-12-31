package agents_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"

	"github.com/flanksource/clicky/route"
	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/comments/agents"
	commentapi "github.com/flanksource/gavel/comments/clicky"
	"github.com/flanksource/gavel/projects"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Looking up a comment group's selected session", Ordered, func() {
	var f *fixture
	firstStarted := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	lastDelivered := firstStarted.Add(4 * time.Hour)
	BeforeAll(func(ctx SpecContext) {
		f = newFixture(ctx, "comment_group_selection", pageRoutes{})
		for i, entry := range []struct{ id, group string }{{"older", "shared"}, {"current", "shared"}, {"other", "another"}} {
			Expect(f.store.RecordSession(ctx, "tenant-agents", comments.ManagedSession{
				ID: entry.id, ScopeURI: scope, GroupKey: entry.group, Prompt: "editor-comments",
				Label: entry.id, CWD: f.dir, StartedAt: firstStarted.Add(time.Duration(i) * time.Minute), LastDeliveredAt: lastDelivered,
			})).To(Succeed())
		}
	})
	It("labels live sessions from other projects while keeping resumable sessions scoped", func(ctx SpecContext) {
		other := GinkgoT().TempDir()
		live := f.live("outside", "outside")
		live.Key = "captain-record"
		live.Live.CWD = other
		original := f.bridge.Sessions
		defer func() { f.bridge.Sessions = original }()
		f.bridge.Sessions = append(original, live)
		delivery, err := agents.Delivery(agents.Options{
			Bridge: f.bridge, Groups: f.store,
			Workdir: func(context.Context, comments.Target) (string, error) { return f.dir, nil },
			ProjectForDir: func(_ context.Context, dir string) (projects.Project, error) {
				if dir == other {
					return projects.Project{Name: "Docs"}, nil
				}
				return projects.Project{Name: "Store"}, nil
			},
		})
		Expect(err).NotTo(HaveOccurred())
		svc := f.service(comments.Options{Delivery: delivery})
		scoped, err := svc.AgentSessions(ctx, comments.SessionQuery{ScopeURI: scope})
		Expect(err).NotTo(HaveOccurred())
		Expect(scoped).NotTo(ContainElement(HaveField("ID", "outside")))
		all, err := svc.AgentSessions(ctx, comments.SessionQuery{ScopeURI: scope, All: true})
		Expect(err).NotTo(HaveOccurred())
		Expect(all).To(ContainElements(
			And(HaveField("ID", "outside"), HaveField("CaptainSessionID", "captain-record"), HaveField("Project", "Docs")),
			And(HaveField("ID", "current"), HaveField("Project", "Store"), HaveField("Resumable", true)),
		))
	})
	It("returns only the current group session, including an ended session that can resume", func(ctx SpecContext) {
		sessions, err := f.svc.AgentSessions(ctx, comments.SessionQuery{ScopeURI: scope, GroupKey: "shared"})
		Expect(err).NotTo(HaveOccurred())
		Expect(sessions).To(Equal([]comments.AgentSession{{
			ID: "current", Title: "current", CWD: f.dir, Status: "ended", Managed: true, Resumable: true,
			StartedAt: firstStarted.Add(time.Minute), LastUsedAt: lastDelivered,
		}}))
	})
	It("returns no sessions for a group that has not started", func(ctx SpecContext) {
		sessions, err := f.svc.AgentSessions(ctx, comments.SessionQuery{ScopeURI: scope, GroupKey: "unknown"})
		Expect(err).NotTo(HaveOccurred())
		Expect(sessions).To(BeEmpty())
	})
	It("requires a scope when looking up a group", func(ctx SpecContext) {
		_, err := f.svc.AgentSessions(ctx, comments.SessionQuery{GroupKey: "shared", All: true})
		Expect(err).To(MatchError(comments.ErrInvalid))
	})
	It("carries the group filter through HTTP and rejects a group without scope", func() {
		router := route.NewRouter(nil)
		commentapi.RegisterDeliveryRoutes(router, func(context.Context) (*comments.Service, error) { return f.svc, nil })
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/comments/agent-sessions?scope="+url.QueryEscape(scope)+"&group=shared", nil))
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		var sessions []comments.AgentSession
		Expect(json.Unmarshal(response.Body.Bytes(), &sessions)).To(Succeed())
		Expect(sessions).To(HaveLen(1))
		Expect(sessions[0].ID).To(Equal("current"))
		response = httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/comments/agent-sessions?group=shared", nil))
		Expect(response.Code).To(Equal(http.StatusBadRequest))
	})
})
