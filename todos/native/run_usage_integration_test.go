package native_test

import (
	"strings"
	"testing"
	"time"

	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/native"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// meteredCall is one model call of a seeded transcript.
type meteredCall struct {
	session uuid.UUID
	run     *uuid.UUID
	at      time.Time
	cost    float64
	tokens  int
	context int
}

func insertTranscript(t *testing.T, db *gorm.DB, providerSessionID string, parent *uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.New()
	require.NoError(t, db.Exec(`
		INSERT INTO captain_sessions (id, source, provider, host_id, provider_session_id, parent_session_id, root_session_id, path)
		VALUES (?, 'claude', 'anthropic', 'local', ?, ?, ?, ?)`, id, providerSessionID, parent, parent, "/transcripts/"+id.String(),
	).Error)
	return id
}

func insertModelCall(t *testing.T, db *gorm.DB, call meteredCall) {
	t.Helper()
	turnID := uuid.New()
	require.NoError(t, db.Exec(`
		INSERT INTO captain_turns (id, session_id, turn_index, status, started_at, ended_at)
		VALUES (?, ?, (SELECT count(*) FROM captain_turns WHERE session_id = ?), 'ended', ?, ?)`,
		turnID, call.session, call.session, call.at, call.at,
	).Error)
	require.NoError(t, db.Exec(`
		INSERT INTO captain_model_calls (turn_id, prompt_run_id, call_index, model, input_tokens, input_cost, currency, started_at,
			context_tokens, context_window_tokens, context_free_percent)
		VALUES (?, ?, 0, 'claude-opus-5-6', ?, ?, 'USD', ?, ?, 200000, 50)`,
		turnID, call.run, call.tokens, call.cost, call.at, call.context,
	).Error)
}

// linkTranscriptRun links a run whose agent session is providerSessionID.
func linkTranscriptRun(t *testing.T, db *gorm.DB, issueID uuid.UUID, ordinal int, providerSessionID string, started time.Time, took time.Duration) uuid.UUID {
	t.Helper()
	runID := linkPhaseRun(t, db, issueID, native.StepRun, ordinal)
	require.NoError(t, db.Exec(`
		UPDATE captain_sessions SET provider_session_id = ?
		WHERE id = (SELECT session_id FROM captain_prompt_runs WHERE id = ?)
		  AND NOT EXISTS (SELECT 1 FROM captain_sessions WHERE source = 'test' AND provider_session_id = ?)`,
		providerSessionID, runID, providerSessionID).Error)
	// A run that continues a session is admitted on that session's own row.
	require.NoError(t, db.Exec(`
		UPDATE captain_prompt_runs AS run SET session_id = admission.id, root_session_id = admission.id
		FROM captain_sessions AS admission
		WHERE run.id = ? AND admission.source = 'test' AND admission.provider_session_id = ?`, runID, providerSessionID).Error)
	require.NoError(t, db.Exec(`
		UPDATE captain_prompt_runs SET state = 'succeeded', phase = 'finished', queued_at = ?, started_at = ?, finished_at = ?
		WHERE id = ?`, started, started, started.Add(took), runID).Error)
	return runID
}

func TestRunUsage(t *testing.T) {
	repo, db, _ := openExecutionRepository(t)
	ctx := t.Context()
	workspace, err := repo.CreateWorkspace(ctx, native.CreateWorkspaceInput{
		RepoKey: "github.com/flanksource/gavel-run-usage", RootPath: "/workspace/gavel-run-usage",
	})
	require.NoError(t, err)
	f := runUsageFixture{repo: repo, db: db, workspaceID: workspace.ID, start: time.Now().UTC().Add(-3 * time.Hour).Truncate(time.Second)}
	f.checkSessionCosts(t)
	f.checkWaitTimes(t)
	f.checkResumedTurns(t)

	t.Run("totals only the issues asked for", func(t *testing.T) {
		asked, other := createIssue(t, repo, workspace.ID, "asked for"), createIssue(t, repo, workspace.ID, "filtered out")
		linkPhaseRun(t, db, asked.ID, native.StepRun, 0)
		linkPhaseRun(t, db, other.ID, native.StepRun, 0)
		totals, err := repo.ListRunTotals(ctx, []uuid.UUID{asked.ID})
		require.NoError(t, err)
		assert.Len(t, totals, 1)
		assert.Contains(t, totals, asked.ID)
	})

	t.Run("omits an issue that never ran", func(t *testing.T) {
		issue := createIssue(t, repo, workspace.ID, "no runs")
		totals, err := repo.ListRunTotals(ctx, []uuid.UUID{issue.ID})
		require.NoError(t, err)
		assert.NotContains(t, totals, issue.ID)
	})
}

type runUsageFixture struct {
	repo        *native.Repository
	db          *gorm.DB
	workspaceID uuid.UUID
	start       time.Time
}

func (f runUsageFixture) usageOf(t *testing.T, issueID uuid.UUID) map[uuid.UUID]native.RunUsage {
	t.Helper()
	rows, err := f.repo.ListRunUsage(t.Context(), issueID)
	require.NoError(t, err)
	byRun := map[uuid.UUID]native.RunUsage{}
	for _, row := range rows {
		require.NotContains(t, byRun, row.PromptRunID, "one row per run")
		byRun[row.PromptRunID] = row
	}
	// The table's rows and the list's total are two queries over one history.
	totals, err := f.repo.ListRunTotals(t.Context(), []uuid.UUID{issueID})
	require.NoError(t, err)
	var cost float64
	var duration int64
	for _, row := range byRun {
		cost += row.CostUSD
		duration += row.DurationMS
	}
	assert.Equal(t, len(byRun), totals[issueID].Runs)
	assert.InDelta(t, totals[issueID].CostUSD, cost, 1e-9, "the rows add up to the total")
	assert.Equal(t, totals[issueID].DurationMS, duration)
	return byRun
}

func (f runUsageFixture) checkSessionCosts(t *testing.T) {
	t.Helper()
	t.Run("gives each run its own session's cost, sub-agents included", func(t *testing.T) {
		issue := createIssue(t, f.repo, f.workspaceID, "separate sessions")
		first := linkTranscriptRun(t, f.db, issue.ID, 0, "usage-separate-1", f.start, 10*time.Minute)
		second := linkTranscriptRun(t, f.db, issue.ID, 1, "usage-separate-2", f.start.Add(time.Hour), 5*time.Minute)
		one := insertTranscript(t, f.db, "usage-separate-1", nil)
		two := insertTranscript(t, f.db, "usage-separate-2", nil)
		child := insertTranscript(t, f.db, "usage-separate-2-agent", &two)
		insertModelCall(t, f.db, meteredCall{session: one, at: f.start.Add(time.Minute), cost: 1.5, tokens: 100, context: 40})
		insertModelCall(t, f.db, meteredCall{session: one, at: f.start.Add(2 * time.Minute), cost: 0.5, tokens: 50, context: 70})
		insertModelCall(t, f.db, meteredCall{session: two, at: f.start.Add(61 * time.Minute), cost: 2, tokens: 10, context: 20})
		insertModelCall(t, f.db, meteredCall{session: child, at: f.start.Add(62 * time.Minute), cost: 4, tokens: 5, context: 999})

		usage := f.usageOf(t, issue.ID)
		assert.InDelta(t, 2, usage[first].CostUSD, 1e-9)
		assert.EqualValues(t, 150, usage[first].TotalTokens)
		assert.EqualValues(t, 70, usage[first].ContextTokens, "the last call's context")
		assert.EqualValues(t, 200000, usage[first].ContextWindow)
		assert.EqualValues(t, 600_000, usage[first].DurationMS)
		assert.InDelta(t, 6, usage[second].CostUSD, 1e-9)
		assert.EqualValues(t, 20, usage[second].ContextTokens, "a sub-agent's context is not the run's")
	})

	t.Run("splits a session two runs share", func(t *testing.T) {
		issue := createIssue(t, f.repo, f.workspaceID, "resumed session")
		first := linkTranscriptRun(t, f.db, issue.ID, 0, "usage-shared", f.start, 10*time.Minute)
		second := linkTranscriptRun(t, f.db, issue.ID, 1, "usage-shared", f.start.Add(time.Hour), 10*time.Minute)
		session := insertTranscript(t, f.db, "usage-shared", nil)
		// The agent's clock can read earlier than the run's own start.
		insertModelCall(t, f.db, meteredCall{session: session, at: f.start.Add(-time.Second), cost: 1, tokens: 1})
		insertModelCall(t, f.db, meteredCall{session: session, at: f.start.Add(time.Minute), cost: 2, tokens: 2})
		insertModelCall(t, f.db, meteredCall{session: session, at: f.start.Add(61 * time.Minute), cost: 4, tokens: 4})
		// A call that names its run belongs to it whenever it was made.
		insertModelCall(t, f.db, meteredCall{session: session, run: &first, at: f.start.Add(62 * time.Minute), cost: 8, tokens: 8})

		usage := f.usageOf(t, issue.ID)
		assert.InDelta(t, 11, usage[first].CostUSD, 1e-9)
		assert.InDelta(t, 4, usage[second].CostUSD, 1e-9)

		var admission uuid.UUID
		require.NoError(t, f.db.Raw(`SELECT session_id FROM captain_prompt_runs WHERE id = ?`, first).Row().Scan(&admission))
		for runID, want := range usage {
			costs, err := f.repo.ListRunCosts(t.Context(), admission, runID)
			require.NoError(t, err)
			require.Len(t, costs, 1)
			assert.Equal(t, "claude-opus-5-6", costs[0].Model)
			assert.InDelta(t, want.CostUSD, costs.Sum().Total(), 1e-9, "the breakdown adds up to the run's row")
			assert.EqualValues(t, want.TotalTokens, costs[0].TotalTokens)
		}
		_, err := f.repo.ListRunCosts(t.Context(), uuid.New(), first)
		assert.ErrorIs(t, err, native.ErrNotFound, "a session the run did not run in")
		_, err = f.repo.ForOrg(uuid.New()).ListRunCosts(t.Context(), admission, first)
		assert.ErrorIs(t, err, native.ErrNotFound, "another organization's run")
	})

	t.Run("prices only what was billed in dollars", func(t *testing.T) {
		issue := createIssue(t, f.repo, f.workspaceID, "euros")
		runID := linkTranscriptRun(t, f.db, issue.ID, 0, "usage-euros", f.start, time.Minute)
		session := insertTranscript(t, f.db, "usage-euros", nil)
		insertModelCall(t, f.db, meteredCall{session: session, at: f.start, cost: 4, tokens: 7})
		require.NoError(t, f.db.Exec(`UPDATE captain_model_calls SET currency = 'EUR' WHERE turn_id IN (SELECT id FROM captain_turns WHERE session_id = ?)`, session).Error)
		var admission uuid.UUID
		require.NoError(t, f.db.Raw(`SELECT session_id FROM captain_prompt_runs WHERE id = ?`, runID).Row().Scan(&admission))
		costs, err := f.repo.ListRunCosts(t.Context(), admission, runID)
		require.NoError(t, err)
		assert.Zero(t, f.usageOf(t, issue.ID)[runID].CostUSD)
		assert.Zero(t, costs.Sum().Total())
		assert.Equal(t, 7, costs.Sum().TotalTokens)
	})

	t.Run("lists a run that never reported a session", func(t *testing.T) {
		issue := createIssue(t, f.repo, f.workspaceID, "never started")
		runID := linkPhaseRun(t, f.db, issue.ID, native.StepRun, 0)
		usage := f.usageOf(t, issue.ID)
		assert.Equal(t, native.RunUsage{PromptRunID: runID}, usage[runID])
	})
}

func (f runUsageFixture) checkWaitTimes(t *testing.T) {
	t.Helper()
	t.Run("stops the clock while a run waits for an answer", func(t *testing.T) {
		issue := createIssue(t, f.repo, f.workspaceID, "waiting")
		runID := linkTranscriptRun(t, f.db, issue.ID, 0, "usage-waiting", f.start, time.Minute)
		require.NoError(t, f.db.Exec(`UPDATE captain_prompt_runs SET state = 'waiting', phase = 'generate', finished_at = NULL WHERE id = ?`, runID).Error)
		before := f.usageOf(t, issue.ID)[runID].DurationMS
		time.Sleep(20 * time.Millisecond)
		assert.Equal(t, before, f.usageOf(t, issue.ID)[runID].DurationMS)
	})

	t.Run("leaves out the time a run waited, however it went on", func(t *testing.T) {
		approval := func(runID uuid.UUID, from, to time.Duration) {
			t.Helper()
			require.NoError(t, f.db.Exec(`
				INSERT INTO captain_turn_requests (session_id, prompt_run_id, tool_call_id, kind, state, created_at, resolved_at)
				SELECT session_id, id, ?, 'tool_approval', 'approved', ?, ? FROM captain_prompt_runs WHERE id = ?`,
				uuid.NewString(), f.start.Add(from), f.start.Add(to), runID).Error)
		}
		event := func(issueID, runID uuid.UUID, kind, status string, at time.Duration) {
			t.Helper()
			require.NoError(t, f.db.Exec(`
				INSERT INTO todo_issue_events (issue_id, sequence, kind, payload, created_at)
				VALUES (?, (SELECT COALESCE(max(sequence), 0) + 1 FROM todo_issue_events WHERE issue_id = ?), ?,
				        jsonb_build_object('promptRunId', ?::text, 'status', ?::text), ?)`,
				issueID, issueID, kind, runID.String(), status, f.start.Add(at)).Error)
		}
		issue := createIssue(t, f.repo, f.workspaceID, "waited")
		approved := linkTranscriptRun(t, f.db, issue.ID, 0, "usage-approved", f.start, time.Hour)
		approval(approved, 10*time.Minute, 30*time.Minute)
		approval(approved, 20*time.Minute, 40*time.Minute) // overlaps the first
		approval(approved, 50*time.Minute, 2*time.Hour)    // ends after the run does

		answered := linkTranscriptRun(t, f.db, issue.ID, 1, "usage-answered", f.start, time.Hour)
		event(issue.ID, answered, lifecycle.EventLifecycleOutcome, "ask", 5*time.Minute)
		event(issue.ID, answered, native.EventAskAnswered, "", 45*time.Minute)
		event(issue.ID, answered, lifecycle.EventLifecycleOutcome, "completed", time.Hour)

		cancelled := linkTranscriptRun(t, f.db, issue.ID, 2, "usage-cancelled", f.start, time.Hour)
		event(issue.ID, cancelled, lifecycle.EventLifecycleOutcome, "ask", time.Minute)
		require.NoError(t, f.db.Exec(`UPDATE captain_prompt_runs SET state = 'cancelled' WHERE id = ?`, cancelled).Error)

		usage := f.usageOf(t, issue.ID)
		for runID, worked := range map[uuid.UUID]time.Duration{approved: 20 * time.Minute, answered: 20 * time.Minute, cancelled: time.Minute} {
			assert.Equal(t, worked.Milliseconds(), usage[runID].DurationMS)
			assert.Equal(t, (time.Hour - worked).Milliseconds(), usage[runID].WaitedMS)
		}
	})
}

func (f runUsageFixture) checkResumedTurns(t *testing.T) {
	t.Helper()
	// Gavel learns of an answer given in Captain when it next reads the run, which is also when it
	// ends the run: both times say when gavel looked, not when the agent worked.
	for name, at := range map[string]struct{ noticed, recorded time.Duration }{
		"while the turn ran":                      {noticed: 12 * time.Minute, recorded: 11 * time.Minute},
		"after the turn ended":                    {noticed: 2 * time.Hour, recorded: 11 * time.Minute},
		"with the answer recorded after the turn": {noticed: 2 * time.Hour, recorded: 17 * time.Minute},
	} {
		t.Run("counts a turn resumed from Captain, noticed "+name, func(t *testing.T) {
			provider := "usage-external-" + strings.ReplaceAll(name, " ", "-")
			issue := createIssue(t, f.repo, f.workspaceID, provider)
			runID := linkTranscriptRun(t, f.db, issue.ID, 0, provider, f.start, 2*time.Hour)
			session, message, turn := insertTranscript(t, f.db, provider, nil), uuid.New(), uuid.New()
			require.NoError(t, f.db.Exec(`UPDATE captain_prompt_runs SET execution_session_id = ? WHERE id = ?`, session, runID).Error)
			require.NoError(t, f.db.Exec(`
				INSERT INTO captain_messages (id, session_id, provider_message_id, sequence, role, parts, recorded_at)
				VALUES (?, ?, 'answer', 5, 'user', '[{"type":"text","text":"use the second"}]', ?)`,
				message, session, f.start.Add(at.recorded)).Error)
			require.NoError(t, f.db.Exec(`
				INSERT INTO captain_prompt_runs (id, session_id, root_session_id, origin, prompt_markdown, runtime, state, phase, queued_at, started_at, finished_at, created_at)
				SELECT ?, ?, ?, 'captain', E'use the second\n', runtime, 'succeeded', 'finished', ?, ?, ?, ? FROM captain_prompt_runs WHERE id = ?`,
				turn, session, session, f.start.Add(11*time.Minute), f.start.Add(11*time.Minute), f.start.Add(16*time.Minute), f.start.Add(16*time.Minute), runID).Error)
			for i, event := range []struct {
				kind, status, source, sourceID, body string
				at                                   time.Duration
			}{
				{kind: lifecycle.EventLifecycleOutcome, status: "ask", source: "gavel", at: time.Minute},
				{kind: native.EventAskAnswered, source: "captain", sourceID: "ask-answer:" + runID.String() + ":" + message.String(), body: "**Answer (Captain):** use the second", at: at.noticed},
				{kind: lifecycle.EventLifecycleOutcome, status: "completed", source: "gavel", at: 2 * time.Hour},
			} {
				require.NoError(t, f.db.Exec(`
					INSERT INTO todo_issue_events (issue_id, sequence, kind, source, source_id, body, payload, created_at)
					VALUES (?, (SELECT max(sequence) + 1 FROM todo_issue_events WHERE issue_id = ?), ?, ?, NULLIF(?, ''), ?,
					        jsonb_build_object('promptRunId', ?::text, 'status', ?::text), ?)`,
					issue.ID, issue.ID, event.kind, event.source, event.sourceID, event.body, runID.String(), event.status, f.start.Add(event.at)).Error, "event %d", i)
			}
			assert.Equal(t, (6 * time.Minute).Milliseconds(), f.usageOf(t, issue.ID)[runID].DurationMS, "one minute before the ask, five after the answer")
		})
	}
}
