// Tests a key's budget against a migrated database: what an admin sets, what it refuses, and how
// much of it the calls of the runs that started with the key used in its window.
package modelkeys_test

import (
	"errors"
	"testing"
	"time"

	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// spend files a call of run's transcript to model of provider, costing usd for tokens input
// tokens, at.
func (f fixture) spend(t *testing.T, org, run uuid.UUID, provider, model string, usd float64, tokens int64, at time.Time) {
	t.Helper()
	session, turn := uuid.New(), uuid.New()
	require.NoError(t, f.db.Exec(`INSERT INTO captain_sessions (id, source) VALUES (?, 'test')`, session).Error)
	require.NoError(t, f.db.Exec(`INSERT INTO session_owners (session_id, org_id, run_id) VALUES (?, ?, ?)`, session, org, run).Error)
	require.NoError(t, f.db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, 0, 'ended')`, turn, session).Error)
	require.NoError(t, f.db.Exec(`INSERT INTO captain_model_calls (id, turn_id, call_index, model, provider, currency, input_tokens, input_cost, created_at)
		VALUES (?, ?, 0, ?, ?, 'USD', ?, ?, ?)`, uuid.New(), turn, model, provider, tokens, usd, at).Error)
}

func TestAKeysBudgetCountsTheCallsOfTheRunsThatStartedWithItInItsWindow(t *testing.T) {
	f := newFixture(t)
	team := f.add(t, f.acme, "Team", "anthropic-api-key", apiKey, true)
	spare := f.add(t, f.acme, "Spare", "anthropic-api-key", serviceKey, false)
	now := time.Now().UTC()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	run := f.run(t, f.acme, now)
	require.NoError(t, f.store.Pin(t.Context(), run, []modelkeys.Summary{team}))
	f.spend(t, f.acme, run, "anthropic", "claude-sonnet-5-5", 1.5, 300, now)
	f.spend(t, f.acme, run, "anthropic", "claude-sonnet-5-5", 9, 900, month.Add(-time.Hour))

	set, err := f.store.SetBudget(t.Context(), f.acme, team.ID, &modelkeys.Budget{Resource: budget.USD, Amount: 2, Window: " now/M "})
	require.NoError(t, err)
	assert.Equal(t, modelkeys.Budget{Resource: budget.USD, Amount: 2, Window: "now/M"}, set.Budget)
	_, err = f.store.SetBudget(t.Context(), f.acme, spare.ID, &modelkeys.Budget{Resource: budget.Tokens, Amount: 1000, Window: "now-7d"})
	require.NoError(t, err)

	keys, err := f.store.List(t.Context(), f.acme)
	require.NoError(t, err)
	require.Len(t, keys, 2)
	require.NotNil(t, keys[0].BudgetUse)
	assert.Equal(t, "Team", keys[0].Name)
	assert.InDelta(t, 1.5, keys[0].BudgetUse.Used, 1e-9, "this month's calls of the run that started with it")
	assert.Equal(t, month, keys[0].BudgetUse.Since.UTC())
	assert.False(t, keys[0].BudgetUse.Reached(keys[0].Budget))
	require.NotNil(t, keys[1].BudgetUse)
	assert.Zero(t, keys[1].BudgetUse.Used, "no run started with it")

	f.spend(t, f.acme, run, "anthropic", "claude-sonnet-5-5", 0.5, 100, now)
	use, err := f.store.BudgetUse(t.Context(), keys[0])
	require.NoError(t, err)
	require.NotNil(t, use)
	assert.True(t, use.Reached(keys[0].Budget), "$2.00 of its $2.00")

	cleared, err := f.store.SetBudget(t.Context(), f.acme, team.ID, nil)
	require.NoError(t, err)
	assert.Zero(t, cleared.Budget)
	use, err = f.store.BudgetUse(t.Context(), cleared)
	require.NoError(t, err)
	assert.Nil(t, use, "a key without a budget has nothing to use up")
}

func TestSetBudgetRefusesWhatCantBeAKeysBudget(t *testing.T) {
	f := newFixture(t)
	team := f.add(t, f.acme, "Team", "anthropic-api-key", apiKey, true)
	for _, test := range []struct {
		budget modelkeys.Budget
		want   string
	}{
		{modelkeys.Budget{Resource: budget.CPU, Amount: 2, Window: "now/M"}, "invalid budget: a model key's budget counts tokens or usd, got cpu"},
		{modelkeys.Budget{Resource: budget.USD, Amount: 0, Window: "now/M"}, "invalid budget: amount must be more than 0, got 0"},
		{modelkeys.Budget{Resource: budget.USD, Amount: 2}, "invalid budget: a cumulative budget needs a window, such as now/M for this month"},
		{modelkeys.Budget{Resource: budget.Tokens, Amount: 2, Window: "now/y"}, `invalid budget: budget window "now/y" reaches back up to 366 days`},
	} {
		_, err := f.store.SetBudget(t.Context(), f.acme, team.ID, &test.budget)
		require.ErrorIs(t, err, budget.ErrInvalid, test.want)
		assert.Contains(t, err.Error(), "set the budget of organization "+f.acme.String()+"'s anthropic key \"Team\": "+test.want)
	}

	_, err := f.store.SetBudget(t.Context(), f.other, team.ID, &modelkeys.Budget{Resource: budget.USD, Amount: 2, Window: "now/M"})
	require.True(t, errors.Is(err, modelkeys.ErrNotFound), "another organization's key: %v", err)
}
