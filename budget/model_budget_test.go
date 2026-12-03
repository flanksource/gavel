// Tests token and model cost budgets per model: a pattern beside the organization-wide budget,
// counting only the calls to models it matches, and refused on resources model calls don't spend.
package budget_test

import (
	"testing"
	"time"

	"github.com/flanksource/gavel/budget"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// addModelCall records a call of org's to model, with its tokens counted and its cost in USD.
func addModelCall(t *testing.T, db *gorm.DB, org uuid.UUID, model string, counted int64, costUSD float64) {
	t.Helper()
	session, turn := uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO captain_sessions (id, source) VALUES (?, 'test')`, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO session_owners (session_id, org_id) VALUES (?, ?)`, session, org).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, 0, 'ended')`, turn, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_model_calls (id, turn_id, call_index, model, currency, input_tokens, input_cost, created_at)
		VALUES (?, ?, 0, ?, 'USD', ?, ?, now())`, uuid.New(), turn, model, counted, costUSD).Error)
}

func TestABudgetPerModelSitsBesideTheOrganizationWideOne(t *testing.T) {
	db, org, user := openDB(t)
	store := budget.Store{DB: db}
	ctx := t.Context()

	for _, b := range []budget.Budget{
		{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 5000, Window: "now/M"},
		{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 1000, Window: "now/M", Model: "claude-opus-*"},
		{Resource: budget.USD, Kind: budget.Cumulative, Amount: 20, Window: "now/M", Model: " openai/gpt-5 "},
	} {
		_, err := store.Set(ctx, org, &user, b)
		require.NoError(t, err)
	}
	_, err := store.Set(ctx, org, &user, budget.Budget{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 2000, Window: "now/M", Model: "claude-opus-*"})
	require.NoError(t, err, "setting a model's budget again replaces it")

	budgets, err := store.List(ctx, org)
	require.NoError(t, err)
	require.Len(t, budgets, 3)
	assert.Equal(t, budget.Budget{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 5000, Window: "now/M"}, strip(budgets[0]))
	assert.Equal(t, budget.Budget{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 2000, Window: "now/M", Model: "claude-opus-*"}, strip(budgets[1]))
	assert.Equal(t, budget.Budget{Resource: budget.USD, Kind: budget.Cumulative, Amount: 20, Window: "now/M", Model: "openai/gpt-5"}, strip(budgets[2]),
		"a model ID may hold a slash; the pattern is trimmed")

	require.NoError(t, store.Remove(ctx, org, budget.Tokens, budget.Cumulative, "claude-opus-*"))
	budgets, err = store.List(ctx, org)
	require.NoError(t, err)
	require.Len(t, budgets, 2)
	assert.Empty(t, budgets[0].Model, "the organization-wide budget stays")
	err = store.Remove(ctx, org, budget.Tokens, budget.Cumulative, "claude-opus-*")
	require.ErrorIs(t, err, budget.ErrNotFound)
	assert.Contains(t, err.Error(), "organization "+org.String()+" has no cumulative tokens budget for claude-opus-*")
}

func TestOnlyTokenAndModelCostBudgetsArePerModel(t *testing.T) {
	db, org, _ := openDB(t)
	store := budget.Store{DB: db}

	_, err := store.Set(t.Context(), org, nil, budget.Budget{Resource: budget.CPU, Kind: budget.Cumulative, Amount: 1, Window: "now/M", Model: "claude*"})
	require.ErrorIs(t, err, budget.ErrInvalid)
	assert.Contains(t, err.Error(), "only token and model cost budgets can be per model: model calls don't spend cpu")
}

func TestAModelBudgetCountsOnlyTheCallsToModelsItMatches(t *testing.T) {
	db, org, _ := openDB(t)
	store := budget.Store{DB: db}
	ctx := t.Context()
	addModelCall(t, db, org, "claude-opus-4-1", 900, 9)
	addModelCall(t, db, org, "claude-sonnet-4-5", 100, 1)
	addModelCall(t, db, org, "openai/gpt-5", 50, 0.5)
	for _, b := range []budget.Budget{
		{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 5000, Window: "now-1d"},
		{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 5000, Window: "now-1d", Model: "claude-opus-*"},
		{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 5000, Window: "now-1d", Model: "claude*"},
		{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 5000, Window: "now-1d", Model: "CLAUDE-SONNET-4-5"},
		{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 5000, Window: "now-1d", Model: "claude-sonnet-4"},
		{Resource: budget.USD, Kind: budget.Cumulative, Amount: 5, Window: "now-1d", Model: "openai/gpt-5"},
		{Resource: budget.USD, Kind: budget.Cumulative, Amount: 5, Window: "now-1d", Model: "claude-opus-*"},
	} {
		_, err := store.Set(ctx, org, nil, b)
		require.NoError(t, err)
	}

	statuses, err := store.Status(ctx, org, time.Hour)
	require.NoError(t, err)
	used := map[string]float64{}
	reached := map[string]bool{}
	for _, s := range statuses {
		used[string(s.Resource)+" "+s.Model] = s.Used
		reached[string(s.Resource)+" "+s.Model] = s.Reached()
	}
	assert.Equal(t, 1050.0, used["tokens "], "the organization-wide budget counts every model")
	assert.Equal(t, 900.0, used["tokens claude-opus-*"])
	assert.Equal(t, 1000.0, used["tokens claude*"])
	assert.Equal(t, 100.0, used["tokens CLAUDE-SONNET-4-5"], "matched whatever its case; stored as entered")
	assert.Zero(t, used["tokens claude-sonnet-4"], "without * a pattern matches only that model")
	assert.Equal(t, 0.5, used["usd openai/gpt-5"])
	assert.Equal(t, 9.0, used["usd claude-opus-*"])
	assert.True(t, reached["usd claude-opus-*"])
	assert.False(t, reached["usd openai/gpt-5"])
}
