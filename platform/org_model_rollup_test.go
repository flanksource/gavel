// Tests recounting Captain turns into the model usage rollups: each turn's calls by organization, UTC
// hour and model, with a rewritten, pruned or re-owned turn changing the hours by the difference only.
package platform_test

import (
	"strings"
	"testing"
	"time"

	"github.com/flanksource/gavel/platform"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// modelHour is one row of org_model_usage_hours or _days.
type modelHour struct {
	Start                                           time.Time
	Model                                           string
	Input, Output, Reasoning, CacheRead, CacheWrite int64
	CostUSD                                         float64
	Calls, OtherCurrencyCalls                       int
}

// modelRollup is org's rows of table, the hours or the days, by start then model.
func modelRollup(t *testing.T, db *gorm.DB, table string, org uuid.UUID) []modelHour {
	t.Helper()
	var rows []modelHour
	require.NoError(t, db.Raw(`SELECT start, model, input, output, reasoning, cache_read, cache_write, cost_usd, calls, other_currency_calls
		FROM `+table+` WHERE org_id = ? ORDER BY start, model`, org).Scan(&rows).Error)
	for i := range rows {
		rows[i].Start = rows[i].Start.UTC()
	}
	return rows
}

// turnOf is the turn call was filed in.
func turnOf(t *testing.T, db *gorm.DB, call uuid.UUID) uuid.UUID {
	t.Helper()
	var turn uuid.UUID
	require.NoError(t, db.Raw(`SELECT turn_id FROM captain_model_calls WHERE id = ?`, call).Row().Scan(&turn))
	return turn
}

func TestRecountTurnsRollsTheirCallsUpByOrganizationHourAndModel(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	hour := time.Now().UTC().Truncate(time.Hour).Add(-3 * time.Hour)

	owned := addSession(t, db, nil, &alpha)
	child := addSession(t, db, &owned, nil)
	unowned := addSession(t, db, nil, nil)
	other := addSession(t, db, nil, &beta)
	calls := []uuid.UUID{
		addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, output: 20, cacheRead: 5000, cacheW: 300, listCost: 0.5, at: hour.Add(10 * time.Minute)}),
		addCall(t, db, child, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 10, output: 5, listCost: 9, providerCostUSD: 0.25, at: hour.Add(50 * time.Minute)}),
		addCall(t, db, owned, modelCall{model: "gpt-5", provider: "openai", currency: "EUR", input: 7, reasoning: 3, listCost: 4, at: hour.Add(70 * time.Minute)}),
		addCall(t, db, unowned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 1, listCost: 1, at: hour}),
		addCall(t, db, other, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 2, listCost: 2, at: hour}),
	}
	var turns []uuid.UUID
	for _, call := range calls {
		turns = append(turns, turnOf(t, db, call))
	}

	require.NoError(t, store.RecountTurns(t.Context(), turns))

	sonnet := modelHour{Start: hour, Model: "claude-sonnet", Input: 110, Output: 25, CacheRead: 5000, CacheWrite: 300, CostUSD: 0.75, Calls: 2}
	euro := modelHour{Start: hour.Add(time.Hour), Model: "gpt-5", Input: 7, Reasoning: 3, Calls: 1, OtherCurrencyCalls: 1}
	assert.Equal(t, []modelHour{sonnet, euro}, modelRollup(t, db, "org_model_usage_hours", alpha),
		"a child session's call counts for its root's organization; a euro call's tokens count but not its cost")
	assert.Equal(t, []modelHour{{Start: hour, Model: "claude-sonnet", Input: 2, CostUSD: 2, Calls: 1}}, modelRollup(t, db, "org_model_usage_hours", beta))

	day := hour.Truncate(24 * time.Hour)
	days := modelRollup(t, db, "org_model_usage_days", alpha)
	require.NotEmpty(t, days)
	assert.Equal(t, day, days[0].Start)

	usage, err := store.OrgUsage(t.Context(), alpha, hour, time.Hour)
	require.NoError(t, err)
	var input, calls2 int64
	var cost float64
	for _, row := range modelRollup(t, db, "org_model_usage_hours", alpha) {
		input, calls2, cost = input+row.Input, calls2+int64(row.Calls), cost+row.CostUSD
	}
	assert.Equal(t, usage.Tokens.Input, input, "the hours add up to what OrgUsage counts")
	assert.Equal(t, int64(usage.Calls), calls2)
	assert.InDelta(t, usage.CostUSD, cost, 1e-9)
}

func TestRecountTurnsCountsTheCallsARunMadeOnAMembersOwnKey(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	hour := time.Now().UTC().Truncate(time.Hour).Add(-time.Hour)

	run := addRunSession(t, db, alpha, runKey{provider: "anthropic", personal: true}, runKey{provider: "openai"})
	calls := []uuid.UUID{
		addCall(t, db, run, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, listCost: 1, at: hour}),
		addCall(t, db, run, modelCall{model: "gpt-5", provider: "openai", currency: "USD", input: 7, listCost: 0.25, at: hour}),
	}
	require.NoError(t, store.RecountTurns(t.Context(), []uuid.UUID{turnOf(t, db, calls[0]), turnOf(t, db, calls[1])}))

	assert.ElementsMatch(t, []modelHour{
		{Start: hour, Model: "claude-sonnet", Input: 100, CostUSD: 1, Calls: 1},
		{Start: hour, Model: "gpt-5", Input: 7, CostUSD: 0.25, Calls: 1},
	}, modelRollup(t, db, "org_model_usage_hours", alpha), "the organization's budgets count the calls on the member's own key")
}

func TestRecountingARewrittenTurnAppliesOnlyTheDifference(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	hour := time.Now().UTC().Truncate(time.Hour).Add(-time.Hour)
	session := addSession(t, db, nil, &alpha)
	call := addCall(t, db, session, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, listCost: 1, at: hour})
	turn := turnOf(t, db, call)
	require.NoError(t, store.RecountTurns(t.Context(), []uuid.UUID{turn}))

	// A replay updates the call in place and adds a second call to the turn.
	require.NoError(t, db.Exec(`UPDATE captain_model_calls SET input_tokens = 150, input_cost = 1.5 WHERE id = ?`, call).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_model_calls (turn_id, call_index, model, provider, currency, input_tokens, input_cost, created_at)
		VALUES (?, 1, 'claude-sonnet', 'anthropic', 'USD', 10, 0.1, ?)`, turn, hour.Add(time.Minute)).Error)
	require.NoError(t, store.RecountTurns(t.Context(), []uuid.UUID{turn}))
	require.NoError(t, store.RecountTurns(t.Context(), []uuid.UUID{turn}), "recounting an unchanged turn changes nothing")

	want := []modelHour{{Start: hour, Model: "claude-sonnet", Input: 160, CostUSD: 1.6, Calls: 2}}
	assert.Equal(t, want, modelRollup(t, db, "org_model_usage_hours", alpha))
	want[0].Start = hour.Truncate(24 * time.Hour)
	assert.Equal(t, want, modelRollup(t, db, "org_model_usage_days", alpha))

	// A later replay prunes the second call.
	require.NoError(t, db.Exec(`DELETE FROM captain_model_calls WHERE turn_id = ? AND call_index = 1`, turn).Error)
	require.NoError(t, store.RecountTurns(t.Context(), []uuid.UUID{turn}))
	assert.Equal(t, []modelHour{{Start: hour, Model: "claude-sonnet", Input: 150, CostUSD: 1.5, Calls: 1}}, modelRollup(t, db, "org_model_usage_hours", alpha))
}

func TestRecountingMovesATurnToTheOrganizationThatOwnsItNow(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	hour := time.Now().UTC().Truncate(time.Hour)
	session := addSession(t, db, nil, nil)
	turn := turnOf(t, db, addCall(t, db, session, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, listCost: 1, at: hour}))

	require.NoError(t, store.RecountTurns(t.Context(), []uuid.UUID{turn}))
	assert.Empty(t, modelRollup(t, db, "org_model_usage_hours", alpha), "a session no organization owns yet counts for none")

	require.NoError(t, db.Exec(`INSERT INTO session_owners (session_id, org_id) VALUES (?, ?)`, session, alpha).Error)
	require.NoError(t, store.RecountTurns(t.Context(), []uuid.UUID{turn}))
	assert.Equal(t, int64(100), modelRollup(t, db, "org_model_usage_hours", alpha)[0].Input)

	require.NoError(t, db.Exec(`UPDATE session_owners SET org_id = ? WHERE session_id = ?`, beta, session).Error)
	require.NoError(t, store.RecountTurns(t.Context(), []uuid.UUID{turn}))
	assert.Equal(t, int64(0), modelRollup(t, db, "org_model_usage_hours", alpha)[0].Input, "taken off the organization that owned it")
	assert.Equal(t, int64(100), modelRollup(t, db, "org_model_usage_hours", beta)[0].Input)
}

func TestRecountingLeavesCallsOlderThanBudgetsReachAlone(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	session := addSession(t, db, nil, &alpha)
	old := time.Now().UTC().Add(-platform.UsageHoursWindow)
	turn := turnOf(t, db, addCall(t, db, session, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, listCost: 1, at: old}))

	require.NoError(t, store.RecountTurns(t.Context(), []uuid.UUID{turn}))
	assert.Empty(t, modelRollup(t, db, "org_model_usage_hours", alpha),
		"retention may already have deleted that hour's turn rows, so recounting it could count it twice")
}

// The change feed recounts every turn changed in its overlap again, so an unchanged turn's recount
// must only read.
func TestRecountingAnUnchangedTurnWritesNothing(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	session := addSession(t, db, nil, &alpha)
	hour := time.Now().UTC().Truncate(time.Hour)
	turn := turnOf(t, db, addCall(t, db, session, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, listCost: 1, at: hour}))
	require.NoError(t, store.RecountTurns(t.Context(), []uuid.UUID{turn}))
	versions := func() []string {
		var xmins []string
		require.NoError(t, db.Raw(`SELECT xmin::text FROM org_model_turn_usage UNION ALL SELECT xmin::text FROM org_model_usage_hours
			UNION ALL SELECT xmin::text FROM org_model_usage_days`).Scan(&xmins).Error)
		return xmins
	}
	before := versions()

	require.NoError(t, store.RecountTurns(t.Context(), []uuid.UUID{turn}))
	assert.Equal(t, before, versions())
}

// progress is where the change feed has read Captain's model calls up to.
func progress(t *testing.T, db *gorm.DB) time.Time {
	t.Helper()
	var at time.Time
	require.NoError(t, db.Raw(`SELECT at FROM usage_rollup_progress WHERE name = 'captain_model_calls'`).Row().Scan(&at))
	return at
}

func TestRecountChangedCallsCountsWhatCaptainFiledOrChangedSinceItsLastRead(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	session := addSession(t, db, nil, &alpha)
	hour := time.Now().UTC().Truncate(time.Hour)
	batch := *platform.ChangedCallsBatch
	*platform.ChangedCallsBatch = 2
	t.Cleanup(func() { *platform.ChangedCallsBatch = batch })
	var calls []uuid.UUID
	for range 5 {
		calls = append(calls, addCall(t, db, session, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 10, listCost: 1, at: hour}))
	}

	turns, err := store.RecountChangedCalls(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 5, turns, "every turn, read two calls at a time")
	assert.Equal(t, int64(50), modelRollup(t, db, "org_model_usage_hours", alpha)[0].Input)
	read := progress(t, db)

	// Captain's trigger stamps updated_at when a replay changes a call.
	require.NoError(t, db.Exec(`UPDATE captain_model_calls SET input_tokens = 30 WHERE id = ?`, calls[0]).Error)
	_, err = store.RecountChangedCalls(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(70), modelRollup(t, db, "org_model_usage_hours", alpha)[0].Input)
	assert.True(t, progress(t, db).After(read))
}

func TestRecountChangedCallsRereadsCallsCommittedAfterItsLastRead(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	session := addSession(t, db, nil, &alpha)
	_, err := store.RecountChangedCalls(t.Context())
	require.NoError(t, err)

	// A call's updated_at is when its transaction began: one that began before the last read and
	// committed after it lands behind where that read ended.
	// Inserted with it set, as Captain's trigger restamps it on every update.
	turn := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, 0, 'ended')`, turn, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_model_calls (turn_id, call_index, model, provider, currency, input_tokens, input_cost, created_at, updated_at)
		VALUES (?, 0, 'claude-sonnet', 'anthropic', 'USD', 10, 1, now(), ?)`, turn, progress(t, db).Add(-time.Minute)).Error)

	_, err = store.RecountChangedCalls(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(10), modelRollup(t, db, "org_model_usage_hours", alpha)[0].Input)
}

func TestRecountChangedCallsReadsOnlyTheCallsChangedSinceItsLastRead(t *testing.T) {
	db := openDB(t)
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	session := addSession(t, db, nil, &alpha)
	turn := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, 0, 'ended')`, turn, session).Error)
	// A long history: 50000 calls over the last 35 days, of which the last read's overlap reaches a handful.
	require.NoError(t, db.Exec(`INSERT INTO captain_model_calls (id, turn_id, call_index, model, currency, input_tokens, created_at, updated_at)
		SELECT gen_random_uuid(), ?, i, 'claude-sonnet', 'USD', 1, now() - i * interval '1 minute', now() - i * interval '1 minute'
		FROM generate_series(1, 50000) AS i`, turn).Error)
	require.NoError(t, db.Exec(`ANALYZE captain_model_calls`).Error)
	var plan []string
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return tx.Raw(`EXPLAIN `+platform.ChangedCallsQuery, map[string]any{
			"until": time.Now(), "after": time.Now().Add(-platform.ModelCallsOverlap), "afterID": uuid.Nil, "batch": 1000}).Scan(&plan).Error
	}))
	joined := strings.Join(plan, "\n")
	assert.Contains(t, joined, "captain_model_calls_updated_at_idx", "Captain indexes its calls by when they last changed:\n%s", joined)
	assert.NotContains(t, joined, "Seq Scan", joined)
}
