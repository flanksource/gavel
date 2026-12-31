package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"

	captaincli "github.com/flanksource/captain/pkg/cli"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/session"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
	"github.com/flanksource/gavel/todos/runtime/runtimetest"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

// The Session tab reads a run's transcript from Captain's own session handler,
// mounted on the dashboard's mux and backed by the pool Gavel shares with
// Captain's CLI registry. Gavel's own endpoint shrank to the attempt list that
// names those sessions.
var _ = Describe("todo sessions served through Captain", Ordered, func() {
	const (
		providerSessionID = "0199f0aa-0000-7000-8000-00000000c0de"
		transcriptText    = "shadow activities by age"
	)
	var (
		handler http.Handler
		workDir string
		todo    *types.TODO
		promptR uuid.UUID
		execID  uuid.UUID
		emptyID uuid.UUID
		captain *captaindb.DB
		db      *gorm.DB
	)

	BeforeAll(func(ctx SpecContext) {
		handle := dbtest.ForGinkgo(databasetest.Migrated("gavel_captain_sessions"))
		GinkgoT().Setenv(database.EnvDSN, handle.DSN())
		GinkgoT().Setenv(database.EnvDisable, "")
		GinkgoT().Setenv(database.LegacyEnvDisable, "")
		opened, err := database.Open(ctx)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })
		// The same wiring internal/database.Shared performs for `gavel serve`:
		// Captain's CLI registry reads through Gavel's pool. It is process-wide
		// and refuses a second pool, so this is the only spec that configures it;
		// TestMain clears the DSN environment so nothing else in the run can have
		// configured it first.
		Expect(captaincli.ConfigureNativeDatabase(opened.Gorm())).To(Succeed())

		workDir = GinkgoT().TempDir()
		provider, err := todoruntime.New(ctx, opened.Gorm(), todoruntime.WorkspaceOptions{
			Name: "captain-sessions", RootPath: workDir, Repositories: []string{"acme/captain-sessions"},
		})
		Expect(err).NotTo(HaveOccurred())
		previous := openTodoProvider
		openTodoProvider = func(context.Context, string) (todos.Provider, error) { return provider, nil }
		previousGlobal := openGlobalTodoProvider
		openGlobalTodoProvider = func(context.Context) (todos.GlobalReferenceProvider, error) {
			return todoruntime.NewGlobalForOrg(opened.Gorm(), tenant.Local().OrgID)
		}
		DeferCleanup(func() { openTodoProvider, openGlobalTodoProvider = previous, previousGlobal })

		todo, err = provider.Create(ctx, todos.CreateRequest{Title: "Plan the shadow report", Status: types.StatusPending})
		Expect(err).NotTo(HaveOccurred())
		// Transcript binding looks the provider's log up under the agent's home;
		// an empty one keeps this spec off the developer's real session logs.
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		admission, err := runtimetest.Admit(ctx, provider, todo,
			todos.RunPreparation{Mode: types.ModePlan, Prompt: "plan", ExecutorName: "claude"},
			runtimetest.Started(providerSessionID))
		Expect(err).NotTo(HaveOccurred())
		promptR, captain, db = admission.PromptRunID, provider.Captain(), opened.Gorm()
		// The admitted run stays running for every spec here; ending it afterwards stops this
		// process's heartbeat on it before the database closes.
		DeferCleanup(func(ctx SpecContext) {
			failed := types.StatusFailed
			Expect(provider.UpdateState(ctx, todo, todos.StateUpdate{Status: &failed})).To(Succeed())
		})
		run, err := provider.Captain().GetPromptRun(ctx, promptR)
		Expect(err).NotTo(HaveOccurred())
		Expect(run.ExecutionSessionID).NotTo(BeNil())
		execID = *run.ExecutionSessionID
		Expect(provider.Captain().PutChatMessage(ctx, captaindb.PutChatMessageInput{
			SessionID: execID, ProviderMessageID: "assistant-1", Role: "assistant",
			Parts: json.RawMessage(`[{"type":"text","text":"` + transcriptText + `"}]`),
		})).To(Succeed())
		empty, err := provider.Captain().CreateOrGetSession(ctx, captaindb.CreateSessionInput{
			Source: "claude", Provider: "anthropic", HostID: "empty-session-test", CWD: workDir,
		})
		Expect(err).NotTo(HaveOccurred())
		emptyID = empty.ID

		handler = (&Server{ghOpts: github.Options{WorkDir: workDir}}).Handler()
	})

	get := func(path string) *httptest.ResponseRecorder {
		GinkgoHelper()
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		return recorder
	}

	It("lists the todo's attempts with the session ids the Session tab loads", func() {
		recorder := get("/api/todos/session/detail?ref=" + url.QueryEscape(todo.ID) + "&dir=" + url.QueryEscape(workDir))

		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		var body map[string]json.RawMessage
		Expect(json.Unmarshal(recorder.Body.Bytes(), &body)).To(Succeed())
		Expect(body).To(HaveLen(1), "the response is the attempt list and nothing else: %s", recorder.Body.String())
		var attempts []struct {
			PromptRunID        string `json:"promptRunId"`
			Ordinal            int    `json:"ordinal"`
			Step               string `json:"step"`
			ProviderSessionID  string `json:"providerSessionId"`
			ExecutionSessionID string `json:"executionSessionId"`
		}
		Expect(json.Unmarshal(body["attempts"], &attempts)).To(Succeed())
		Expect(attempts).To(HaveLen(1))
		Expect(attempts[0].PromptRunID).To(Equal(promptR.String()))
		Expect(attempts[0].Ordinal).To(Equal(1))
		Expect(attempts[0].Step).To(Equal("plan"))
		Expect(attempts[0].ProviderSessionID).To(Equal(providerSessionID))
		Expect(attempts[0].ExecutionSessionID).To(Equal(execID.String()))
	})

	It("serves the attempt's unified session from the mounted Captain handler", func() {
		recorder := get("/api/v1/sessions/" + execID.String())

		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		var detail session.Session
		Expect(json.Unmarshal(recorder.Body.Bytes(), &detail)).To(Succeed())
		texts := []string{}
		for _, message := range detail.Messages {
			for _, part := range message.Parts {
				texts = append(texts, part.Text)
			}
		}
		Expect(texts).To(ContainElement(transcriptText))
	})

	It("serves a run's own cost, not that of every run in its session", func(ctx SpecContext) {
		run, err := captain.GetPromptRun(ctx, promptR)
		Expect(err).NotTo(HaveOccurred())
		costOf := func(query string) session.Session {
			GinkgoHelper()
			recorder := get("/api/v1/sessions/" + run.SessionID.String() + query)
			Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
			var detail session.Session
			Expect(json.Unmarshal(recorder.Body.Bytes(), &detail)).To(Succeed())
			Expect(detail.Messages).NotTo(BeEmpty())
			return detail
		}
		// The run that resumed this session made the second call.
		resumed := uuid.New()
		Expect(db.Exec(`INSERT INTO captain_prompt_runs (id, session_id, root_session_id, execution_session_id, origin, state, phase, queued_at, started_at, finished_at)
			SELECT ?, session_id, root_session_id, execution_session_id, origin, 'succeeded', 'finished', now() + interval '1 hour', now() + interval '1 hour', now() + interval '2 hours'
			FROM captain_prompt_runs WHERE id = ?`, resumed, promptR).Error).To(Succeed())
		Expect(db.Exec(`INSERT INTO todo_issue_prompt_runs (issue_id, prompt_run_id, step_kind, ordinal) VALUES (?, ?, 'plan', 1)`, todo.ID, resumed).Error).To(Succeed())
		for index, cost := range []float64{0.16, 0.05} {
			turn := uuid.New()
			Expect(db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, ?, 'ended')`, turn, execID, 100+index).Error).To(Succeed())
			Expect(db.Exec(`INSERT INTO captain_model_calls (turn_id, call_index, model, input_tokens, input_cost, currency, started_at)
				VALUES (?, 0, 'claude-opus-5-5', 10, ?, 'USD', now() + ? * interval '90 minutes')`, turn, cost, index).Error).To(Succeed())
		}

		Expect(costOf("").Cost.Total()).To(BeNumerically("~", 0.21, 1e-9))
		for id, want := range map[uuid.UUID]float64{promptR: 0.16, resumed: 0.05} {
			detail := costOf("?tail=100&run=" + id.String())
			Expect(detail.Cost.Total()).To(BeNumerically("~", want, 1e-9))
			Expect(detail.Usage.InputTokens).To(Equal(10))
			Expect(detail.ToolCosts).To(HaveLen(1))
			Expect(detail.ToolCosts[0].Total()).To(BeNumerically("~", want, 1e-9))
		}
		Expect(get("/api/v1/sessions/" + run.SessionID.String() + "?run=" + uuid.NewString()).Code).To(Equal(http.StatusNotFound))
	})

	It("answers an unknown session with Captain's 404", func() {
		recorder := get("/api/v1/sessions/" + uuid.NewString())

		Expect(recorder.Code).To(Equal(http.StatusNotFound), recorder.Body.String())
	})

	It("serves an existing metadata-only direct link with unavailable transcript detail", func() {
		recorder := get("/api/v1/sessions/" + emptyID.String())
		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		var detail map[string]any
		Expect(json.Unmarshal(recorder.Body.Bytes(), &detail)).To(Succeed())
		Expect(detail).To(HaveKeyWithValue("id", emptyID.String()))
		Expect(detail).To(HaveKeyWithValue("cwd", workDir))
		Expect(detail).To(HaveKeyWithValue("detailAvailable", false))
	})

	It("no longer serves the retired session stream route", func() {
		recorder := get("/api/todos/session/stream?sessionId=" + providerSessionID)

		Expect(recorder.Code).To(Equal(http.StatusNotFound), recorder.Body.String())
	})
})
