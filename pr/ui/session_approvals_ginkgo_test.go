package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"time"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/github"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A session on the Sessions page is read from the store /api/v1/sessions
// serves, so its pending requests are listed and answered there rather than
// through a TODO workspace's store, which need not hold them.
var _ = Describe("session approvals", Ordered, func() {
	var (
		ctx     context.Context
		db      *captaindb.DB
		mux     *http.ServeMux
		session uuid.UUID
		run     uuid.UUID
	)

	BeforeAll(func() {
		ctx = context.Background()
		handle := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_session_approvals"})
		var err error
		db, err = captaindb.Open(ctx, captaindb.WithDSN(handle.DSN()), captaindb.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(db.Close()).To(Succeed()) })
	})

	BeforeEach(func() {
		previous := sessionApprovalStore
		sessionApprovalStore = func(*Server, context.Context) (*captaindb.DB, error) { return db, nil }
		DeferCleanup(func() { sessionApprovalStore = previous })
		server := &Server{ghOpts: github.Options{WorkDir: GinkgoT().TempDir()}}
		mux = http.NewServeMux()
		mux.HandleFunc("GET /api/v1/sessions/{id}/approvals", server.handleSessionApprovals)
		mux.HandleFunc("POST /api/v1/sessions/{id}/approvals/{approval}", server.handleSessionApprove)

		created, err := db.CreateOrGetSession(ctx, captaindb.CreateSessionInput{ID: uuid.New(), Source: "gavel", Provider: "anthropic"})
		Expect(err).NotTo(HaveOccurred())
		session = created.ID
		promptRun, err := db.CreatePromptRun(ctx, captaindb.CreatePromptRunInput{SessionID: session})
		Expect(err).NotTo(HaveOccurred())
		run = promptRun.ID
	})

	const toolCall = "toolu_01EFfuRLpcFS4FEWGw9Yah9m"
	pending := func(command string) uuid.UUID {
		GinkgoHelper()
		request, err := db.CreateToolApprovalRequest(ctx, captaindb.CreateToolApprovalRequestInput{
			SessionID: session, PromptRunID: run, ToolCallID: toolCall, Tool: "Bash",
			Input: map[string]any{"command": command}, RequestedBy: "gavel-dashboard", ExpiresAt: time.Now().Add(time.Hour),
		})
		Expect(err).NotTo(HaveOccurred())
		_, _, err = db.HoldPromptRunForApprovals(ctx, run)
		Expect(err).NotTo(HaveOccurred())
		return request.ID
	}

	call := func(method, path string, body any) *httptest.ResponseRecorder {
		GinkgoHelper()
		var reader *bytes.Reader
		if body == nil {
			reader = bytes.NewReader(nil)
		} else {
			raw, err := json.Marshal(body)
			Expect(err).NotTo(HaveOccurred())
			reader = bytes.NewReader(raw)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, path, reader))
		return rec
	}

	listed := func() []todoApproval {
		GinkgoHelper()
		rec := call(http.MethodGet, "/api/v1/sessions/"+session.String()+"/approvals", nil)
		Expect(rec.Code).To(Equal(http.StatusOK), rec.Body.String())
		var body struct {
			Approvals []todoApproval `json:"approvals"`
		}
		Expect(json.Unmarshal(rec.Body.Bytes(), &body)).To(Succeed())
		return body.Approvals
	}

	It("lists a pending request with the tool call, tool and input its transcript row shows", func() {
		id := pending("git status --short")

		Expect(listed()).To(ConsistOf(SatisfyAll(
			HaveField("ID", id.String()),
			HaveField("SessionID", session.String()),
			HaveField("ToolUseID", toolCall),
			HaveField("Tool", "Bash"),
			HaveField("Input", HaveKeyWithValue("command", "git status --short")),
		)))
	})

	It("approves a pending request, which then leaves the list", func() {
		id := pending("git status --short")

		rec := call(http.MethodPost, "/api/v1/sessions/"+session.String()+"/approvals/"+id.String(), map[string]any{"action": "approve"})

		Expect(rec.Code).To(Equal(http.StatusOK), rec.Body.String())
		Expect(json.RawMessage(rec.Body.Bytes())).To(MatchJSON(`{"resolved":true,"approvalId":"` + id.String() + `","state":"approved"}`))
		Expect(listed()).To(BeEmpty())
	})

	It("denies with the reason the agent is told", func() {
		id := pending("git stash drop stash@{0}")

		rec := call(http.MethodPost, "/api/v1/sessions/"+session.String()+"/approvals/"+id.String(), map[string]any{"action": "deny", "message": "keep the stash"})

		Expect(rec.Code).To(Equal(http.StatusOK), rec.Body.String())
		request, err := db.GetTurnRequest(ctx, id)
		Expect(err).NotTo(HaveOccurred())
		Expect(request.State).To(Equal(captaindb.TurnRequestStateDenied))
	})

	It("refuses an unknown action before touching the request", func() {
		id := pending("git status --short")

		rec := call(http.MethodPost, "/api/v1/sessions/"+session.String()+"/approvals/"+id.String(), map[string]any{"action": "allow"})

		Expect(rec.Code).To(Equal(http.StatusBadRequest))
		Expect(listed()).To(HaveLen(1))
	})
})
