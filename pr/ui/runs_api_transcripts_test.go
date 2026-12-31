// Tests how serve keeps an agent run's transcript: stored under its data directory, ingested,
// and owned by the run's organization and user.
package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/claude"
	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const sandboxSessionID = "0195c1de-4ab8-7000-8000-0123456789ab"

const sandboxTranscript = `{"type":"user","uuid":"u-1","sessionId":"` + sandboxSessionID + `","timestamp":"2026-07-05T10:00:00Z","cwd":"/workspace/src","message":{"role":"user","content":"fix the build"}}
{"type":"assistant","uuid":"a-1","sessionId":"` + sandboxSessionID + `","timestamp":"2026-07-05T10:00:05Z","message":{"role":"assistant","model":"claude-sonnet-5","usage":{"input_tokens":100,"output_tokens":20},"content":[{"type":"text","text":"fixed it"}]}}
`

// transcriptRun is a migrated database holding Acme and its member Ada, and Ada's running agent run.
func transcriptRun(t *testing.T) (*gorm.DB, sandbox.RunRecord) {
	t.Helper()
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, databasetest.Migrated("gavel_run_transcripts")).DSN())
	t.Setenv(database.EnvDisable, "")
	t.Setenv("HOME", t.TempDir())
	opened, err := database.Open(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	org, user := uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Acme')`, org, org.String()).Error)
	require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, user).Error)
	run := sandbox.RunRecord{ID: uuid.New(), Org: org, User: &user, Spec: sandbox.RunSpec{Kind: "agent"}}
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, user_id, kind, status, backend) VALUES (?, ?, ?, 'agent', 'running', 'substrate')`, run.ID, org, user).Error)
	return db, run
}

func TestRunTranscriptsKeepsAndIngestsARunsTranscript(t *testing.T) {
	db, run := transcriptRun(t)
	org, user := run.Org, *run.User
	dataDir := t.TempDir()
	transcripts := RunTranscripts{DB: db, DataDir: dataDir}

	name := "-workspace-src/" + sandboxSessionID + ".jsonl"
	models, err := transcripts.Keep(t.Context(), run, "claude", name, strings.NewReader(sandboxTranscript))
	require.NoError(t, err)
	assert.Equal(t, []string{"claude-sonnet-5"}, models, "the models the transcript called")
	stored, err := os.ReadFile(filepath.Join(dataDir, "transcripts", org.String(), run.ID.String(), "claude", name))
	require.NoError(t, err)
	assert.Equal(t, sandboxTranscript, string(stored))

	var session struct {
		ID           uuid.UUID
		MessageCount int
		OrgID        uuid.UUID
		UserID       uuid.UUID
		RunID        uuid.UUID
	}
	require.NoError(t, db.Raw(`SELECT s.id, (SELECT count(*) FROM captain_messages m WHERE m.session_id = s.id) AS message_count, o.org_id, o.user_id, o.run_id
		FROM captain_sessions s JOIN session_owners o ON o.session_id = s.id WHERE s.provider_session_id = ?`, sandboxSessionID).Scan(&session).Error)
	assert.Equal(t, 2, session.MessageCount, "the transcript was ingested")
	assert.Equal(t, org, session.OrgID)
	assert.Equal(t, user, session.UserID)
	assert.Equal(t, run.ID, session.RunID, "the run whose keys its calls spend")
	var counted int64
	require.NoError(t, db.Raw(`SELECT COALESCE(sum(input), 0) FROM org_model_usage_hours WHERE org_id = ?`, org).Scan(&counted).Error)
	assert.Equal(t, int64(100), counted, "its calls count towards the organization's budgets at once, not at the next rollup pass")

	for _, refused := range []struct{ source, name, want string }{
		{"gemini", "a.jsonl", `transcript source "gemini" is not claude, codex or api`},
		{"claude", "../../escape.jsonl", `transcript name "../../escape.jsonl" must be a relative .jsonl path inside the run's transcripts`},
		{"claude", "/etc/passwd", `transcript name "/etc/passwd" must be a relative .jsonl path inside the run's transcripts`},
		{"claude", "sub/../a.jsonl", `transcript name "sub/../a.jsonl" must be a relative .jsonl path inside the run's transcripts`},
		{"claude", "notes.txt", `transcript name "notes.txt" must be a relative .jsonl path inside the run's transcripts`},
	} {
		_, err := transcripts.Keep(t.Context(), run, refused.source, refused.name, strings.NewReader(sandboxTranscript))
		require.ErrorAs(t, err, new(*TranscriptRefusedError), refused.name)
		assert.EqualError(t, err, refused.want)
	}
}

// writeAPITranscript writes the transcript captain writes of an API-mode conversation with model,
// returning its name and an open copy.
func writeAPITranscript(t *testing.T, model string, messages ...api.Message) (string, *os.File) {
	t.Helper()
	session := uuid.NewString()
	path := filepath.Join(t.TempDir(), session+".jsonl")
	written, err := claude.CreateSyntheticTranscript(path, session, "/workspace/src")
	require.NoError(t, err)
	require.NoError(t, written.Start(model, nil))
	for _, message := range messages {
		var usage *api.Usage
		if message.Role == api.RoleAssistant {
			usage = &api.Usage{InputTokens: 2000, OutputTokens: 500}
		}
		require.NoError(t, written.Append(model, message, usage))
	}
	require.NoError(t, written.Close())
	transcript, err := os.Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = transcript.Close() })
	return session + ".jsonl", transcript
}

func textMessage(role api.MessageRole, text string) api.Message {
	return api.Message{Role: role, Parts: []api.Part{{Type: api.PartText, Text: text}}}
}

func TestRunTranscriptsKeepAnAPIModeRunsTranscriptWhoseCallsSpendTheRunsKey(t *testing.T) {
	db, run := transcriptRun(t)
	name, transcript := writeAPITranscript(t, "claude-haiku-5-5",
		textMessage(api.RoleUser, "Triage this TODO."), textMessage(api.RoleAssistant, "done"))

	models, err := RunTranscripts{DB: db, DataDir: t.TempDir()}.Keep(t.Context(), run, "api", name, transcript)
	require.NoError(t, err)
	assert.Equal(t, []string{"claude-haiku-5-5"}, models)
	var call struct {
		Mode  string
		RunID uuid.UUID
	}
	require.NoError(t, db.Raw(`SELECT calls.mode, o.run_id FROM captain_model_calls calls JOIN captain_turns turns ON turns.id = calls.turn_id
		JOIN session_owners o ON o.session_id = turns.session_id`).Scan(&call).Error)
	assert.Equal(t, "api", call.Mode)
	assert.Equal(t, run.ID, call.RunID, "the run whose key its calls spend")
	var counted int64
	require.NoError(t, db.Raw(`SELECT COALESCE(sum(input), 0) FROM org_model_usage_hours WHERE org_id = ?`, run.Org).Scan(&counted).Error)
	assert.Equal(t, int64(2000), counted, "they count towards the organization's budgets at once")
}

func TestRunTranscriptsCountTheTokensAGeminiCLIRunReportsTowardsTheOrganizationsUsage(t *testing.T) {
	// The Gemini CLI keeps no transcript a run's environment sends, so captain writes the token
	// counts its result reports as an API transcript: one textless answer carrying them.
	db, run := transcriptRun(t)
	name, transcript := writeAPITranscript(t, "gemini-3.8-flash", textMessage(api.RoleAssistant, ""))

	models, err := RunTranscripts{DB: db, DataDir: t.TempDir()}.Keep(t.Context(), run, "api", name, transcript)
	require.NoError(t, err)
	assert.Equal(t, []string{"gemini-3.8-flash"}, models, "the model a budget for it stops the run on")
	var call struct{ Provider string }
	require.NoError(t, db.Raw(`SELECT calls.provider FROM captain_model_calls calls`).Scan(&call).Error)
	assert.Equal(t, "google", call.Provider)
	var counted int64
	require.NoError(t, db.Raw(`SELECT COALESCE(sum(input), 0) FROM org_model_usage_hours WHERE org_id = ?`, run.Org).Scan(&counted).Error)
	assert.Equal(t, int64(2000), counted, "they count towards the organization's budgets at once")
}

func TestRunTranscriptsCountTheCallsOfARunOnItsMembersOwnKeyTowardsTheOrganizationsUsage(t *testing.T) {
	db, run := transcriptRun(t)
	require.NoError(t, db.Exec(`INSERT INTO sandbox_run_model_keys (run_id, provider, personal) VALUES (?, 'anthropic', true)`, run.ID).Error)

	_, err := RunTranscripts{DB: db, DataDir: t.TempDir()}.Keep(t.Context(), run, "claude", sandboxSessionID+".jsonl", strings.NewReader(sandboxTranscript))
	require.NoError(t, err)
	var counted int64
	require.NoError(t, db.Raw(`SELECT COALESCE(sum(input), 0) FROM org_model_usage_hours WHERE org_id = ?`, run.Org).Scan(&counted).Error)
	assert.Equal(t, int64(100), counted, "the calls on Ada's own Claude subscription count towards the organization's budgets")
}

// A hosted run's transcript is kept in a session of its organization's, wherever serve runs: a
// deploy's new pod, taking a run over, keeps its transcript in the session the pod before it kept
// it in, so its calls count once; and another organization's transcript naming the same agent
// session, as a forged one could, is kept apart, its calls counting towards its own organization.
func TestRunTranscriptsKeepEachOrganizationsSessionApartWhereverServeRuns(t *testing.T) {
	db, acme := transcriptRun(t)
	globexOrg := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Globex')`, globexOrg, globexOrg.String()).Error)
	globex := sandbox.RunRecord{ID: uuid.New(), Org: globexOrg, User: acme.User, Spec: sandbox.RunSpec{Kind: "agent"}}
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, user_id, kind, status, backend) VALUES (?, ?, ?, 'agent', 'running', 'substrate')`, globex.ID, globexOrg, *acme.User).Error)
	transcripts := RunTranscripts{DB: db, DataDir: t.TempDir()}

	for _, run := range []sandbox.RunRecord{acme, globex} {
		_, err := transcripts.Keep(t.Context(), run, "claude", sandboxSessionID+".jsonl", strings.NewReader(sandboxTranscript))
		require.NoError(t, err)
	}
	for org, name := range map[uuid.UUID]string{acme.Org: "Acme", globexOrg: "Globex"} {
		var counted int64
		require.NoError(t, db.Raw(`SELECT COALESCE(sum(input), 0) FROM org_model_usage_hours WHERE org_id = ?`, org).Scan(&counted).Error)
		assert.Equal(t, int64(100), counted, "%s's calls count towards %s alone", name, name)
		var hosts []string
		require.NoError(t, db.Raw(`SELECT s.host_id FROM captain_sessions s JOIN session_owners o ON o.session_id = s.id WHERE o.org_id = ?`, org).Scan(&hosts).Error)
		assert.Equal(t, []string{"org:" + org.String()}, hosts, "%s's session is its own, whichever serve host keeps it", name)
	}
}
