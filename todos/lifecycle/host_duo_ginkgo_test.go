package lifecycle

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"time"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons-db/dbtest"
	cdbtypes "github.com/flanksource/commons-db/types"
	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"
	g "github.com/onsi/ginkgo/v2"
	o "github.com/onsi/gomega"

	"github.com/flanksource/gavel/duo"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/types"
	"github.com/flanksource/gavel/verify"
)

// phone answers as a person would, once the request is seen to wait; before runs first.
type phone struct {
	answer duo.Answer
	before func()
	pushes []duo.Push
}

func (p *phone) Ask(ctx context.Context, push duo.Push, pending func(context.Context) (bool, error)) (duo.Answer, string, error) {
	if waiting, err := pending(ctx); err != nil {
		return duo.Unanswered, "", err
	} else if !waiting {
		return duo.Unanswered, "", duo.ErrAnswered
	}
	p.pushes = append(p.pushes, push)
	if p.before != nil {
		p.before()
	}
	return p.answer, "Login timed out.", nil
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

var _ = g.Describe("asking for an approval by phone", func() {
	command := &api.ApprovalRequest{Tool: "exec_command", Kind: api.ApprovalKindCommand, Reason: "needs the network",
		Command: &api.CommandApproval{Command: "make deploy && echo ok", Cwd: "/src/shop", Unsandboxed: true}}
	id := uuid.MustParse("0b6fb4c3-6a5b-4c2b-9f0c-0d7f5f6f1a11")

	g.It("shows the tool, the project and every part of the request", func() {
		got, push, ok := duoPush(captainai.Event{Kind: captainai.EventPermission, ApprovalID: id.String(), Tool: "exec_command",
			Input: map[string]any{"command": "make deploy &&\n echo ok", "env": map[string]any{"STAGE": "a&b"}}, Request: command}, "/src/shop")

		o.Expect(ok).To(o.BeTrue())
		o.Expect(got).To(o.Equal(id))
		o.Expect(push).To(o.Equal(duo.Push{
			Title: "Gavel exec_command: make deploy && echo ok",
			Details: []duo.Field{
				{Name: "Tool", Value: "exec_command"}, {Name: "Project", Value: "shop"}, {Name: "Agent's reason", Value: "needs the network"},
				{Name: "command", Value: "make deploy && echo ok"}, {Name: "cwd", Value: "/src/shop"}, {Name: "unsandboxed", Value: "true"},
				{Name: "input.command", Value: "make deploy &&\n echo ok"}, {Name: "input.env", Value: `{"STAGE":"a&b"}`},
			},
		}))
	})

	g.DescribeTable("leaves to the dashboard what approve or deny alone does not answer",
		func(event captainai.Event) {
			event.Kind = captainai.EventPermission
			_, _, ok := duoPush(event, "/src/shop")
			o.Expect(ok).To(o.BeFalse())
		},
		g.Entry("a question", captainai.Event{ApprovalID: id.String(), Request: &api.ApprovalRequest{Kind: api.ApprovalKindQuestion}}),
		g.Entry("a form", captainai.Event{ApprovalID: id.String(), Request: &api.ApprovalRequest{Kind: api.ApprovalKindElicitation}}),
		g.Entry("a plan", captainai.Event{ApprovalID: id.String(), Request: &api.ApprovalRequest{Kind: api.ApprovalKindPlan}}),
		g.Entry("a choice of permissions", captainai.Event{ApprovalID: id.String(), Request: &api.ApprovalRequest{Kind: api.ApprovalKindPermissions}}),
		g.Entry("a request that already ended", captainai.Event{ApprovalID: id.String(), Reason: "expired", Request: command}),
		g.Entry("a request answered at the terminal", captainai.Event{Request: command}),
	)

	g.It("reads the person to ask from the home config, for a local run with the dashboard's broker", func() {
		home := g.GinkgoT().TempDir()
		g.GinkgoT().Setenv("HOME", home)
		o.Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("approvals:\n  duo:\n    host: api-1234abcd.duosecurity.com\n"+
			"    integrationKey: DIEXAMPLE\n    secretKey: {value: example-secret}\n    user: ada\n"), 0o600)).To(o.Succeed())
		exec := todos.NewExecutorContext(context.Background(), logger.StandardLogger(), nil)
		prepared := &preparedStep{agent: "claude", class: types.ModeRun, workDir: home, timeout: time.Minute,
			request: api.Spec{Model: api.Model{Name: "claude-sonnet-5", Provider: api.Anthropic, Mode: api.ModeAgent}}}
		asked := func(host *Host, opts RunOptions) *verify.DuoConfig {
			return mustRunInput(host.runInput(exec, &types.TODO{ID: "example"}, prepared, opts)).duo
		}

		o.Expect(asked(&Host{}, RunOptions{Approvals: true})).To(o.HaveField("User", "ada"))
		o.Expect(asked(&Host{hosted: true}, RunOptions{Approvals: true})).To(o.BeNil())
		o.Expect(asked(&Host{}, RunOptions{})).To(o.BeNil())
	})

	g.Describe("with a request waiting in Captain's store", g.Ordered, func() {
		var (
			ctx     context.Context
			db      *captaindb.DB
			request uuid.UUID
		)
		g.BeforeAll(func() {
			ctx = context.Background()
			handle := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_duo_approvals"})
			var err error
			db, err = captaindb.Open(ctx, captaindb.WithDSN(handle.DSN()), captaindb.WithMigrations())
			o.Expect(err).NotTo(o.HaveOccurred())
			g.DeferCleanup(func() { o.Expect(db.Close()).To(o.Succeed()) })
		})
		g.BeforeEach(func() {
			session, err := db.CreateOrGetSession(ctx, captaindb.CreateSessionInput{ID: uuid.New(), Source: "gavel", Provider: "anthropic"})
			o.Expect(err).NotTo(o.HaveOccurred())
			run, err := db.CreatePromptRun(ctx, captaindb.CreatePromptRunInput{SessionID: session.ID})
			o.Expect(err).NotTo(o.HaveOccurred())
			created, err := db.CreateToolApprovalRequest(ctx, captaindb.CreateToolApprovalRequestInput{
				SessionID: session.ID, PromptRunID: run.ID, ToolCallID: "toolu_example", Tool: "Bash",
				Input: map[string]any{"command": "make deploy"}, RequestedBy: "gavel-dashboard", ExpiresAt: time.Now().Add(time.Hour),
			})
			o.Expect(err).NotTo(o.HaveOccurred())
			_, _, err = db.HoldPromptRunForApprovals(ctx, run.ID)
			o.Expect(err).NotTo(o.HaveOccurred())
			request = created.ID
		})
		stored := func() *captaindb.TurnRequest {
			g.GinkgoHelper()
			row, err := db.GetTurnRequest(ctx, request)
			o.Expect(err).NotTo(o.HaveOccurred())
			return row
		}

		g.It("records an approval and who gave it", func() {
			o.Expect(answerByPhone(ctx, db, &phone{answer: duo.Approved}, "ada", request, duo.Push{})).To(o.Succeed())
			o.Expect(stored()).To(o.And(o.HaveField("State", captaindb.TurnRequestStateApproved), o.HaveField("ResolvedBy", "duo:ada")))
		})

		g.It("records a denial", func() {
			o.Expect(answerByPhone(ctx, db, &phone{answer: duo.Denied}, "ada", request, duo.Push{})).To(o.Succeed())
			o.Expect(stored()).To(o.HaveField("State", captaindb.TurnRequestStateDenied))
		})

		g.It("asks Duo when the run raises the request, and records the answer", func() {
			previous := http.DefaultTransport
			g.DeferCleanup(func() { http.DefaultTransport = previous })
			answers := map[string]string{
				"/auth/v2/preauth":     `{"result":"auth"}`,
				"/auth/v2/auth":        `{"txid":"example"}`,
				"/auth/v2/auth_status": `{"result":"allow","status":"allow","status_msg":"Success."}`,
			}
			http.DefaultTransport = roundTrip(func(r *http.Request) (*http.Response, error) {
				rec := httptest.NewRecorder()
				fmt.Fprintf(rec, `{"stat":"OK","response":%s}`, answers[r.URL.Path])
				return rec.Result(), nil
			})
			input := &stepInput{runCtx: ctx, input: promptrun.Input{Record: &promptrun.Recording{DB: db}}, duo: &verify.DuoConfig{
				Host: "api-1234abcd.duosecurity.com", IntegrationKey: "DIEXAMPLE", SecretKey: cdbtypes.EnvVar{ValueStatic: "example-secret"}, User: "ada"}}

			input.askByPhone(todos.NewExecutorContext(ctx, logger.StandardLogger(), nil), captainai.Event{
				Kind: captainai.EventPermission, ApprovalID: request.String(), Tool: "Bash", Input: map[string]any{"command": "make deploy"},
				Request: &api.ApprovalRequest{Tool: "Bash", Kind: api.ApprovalKindTool},
			}, "/src/shop")

			o.Eventually(stored).WithTimeout(10 * time.Second).Should(o.And(
				o.HaveField("State", captaindb.TurnRequestStateApproved), o.HaveField("ResolvedBy", "duo:ada")))
		})

		g.It("leaves an unanswered request waiting", func() {
			o.Expect(answerByPhone(ctx, db, &phone{answer: duo.Unanswered}, "ada", request, duo.Push{})).
				To(o.MatchError("ada did not answer Duo: Login timed out."))
			o.Expect(stored()).To(o.HaveField("State", captaindb.TurnRequestStatePending))
		})

		g.It("keeps the first answer when the dashboard's comes during the push", func() {
			late := &phone{answer: duo.Approved, before: func() {
				o.Expect(answerByPhone(ctx, db, &phone{answer: duo.Denied}, "grace", request, duo.Push{})).To(o.Succeed())
			}}
			o.Expect(answerByPhone(ctx, db, late, "ada", request, duo.Push{})).To(o.MatchError(duo.ErrAnswered))
			o.Expect(stored()).To(o.And(o.HaveField("State", captaindb.TurnRequestStateDenied), o.HaveField("ResolvedBy", "duo:grace")))
		})

		g.It("does not push for a request answered already", func() {
			o.Expect(answerByPhone(ctx, db, &phone{answer: duo.Denied}, "grace", request, duo.Push{})).To(o.Succeed())
			second := &phone{answer: duo.Approved}
			o.Expect(answerByPhone(ctx, db, second, "ada", request, duo.Push{})).To(o.MatchError(duo.ErrAnswered))
			o.Expect(second.pushes).To(o.BeEmpty())
		})
	})
})
