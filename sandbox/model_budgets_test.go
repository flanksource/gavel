// Tests budgets per model: a used-up one refuses up front a run whose step asks for a model it
// matches, stops only the runs that called such a model, never refuses the organization's model
// keys, and caps the spend of a run of a model it matches; none holds back a run on its member's
// own keys.
package sandbox

import (
	"context"
	"errors"
	"testing"

	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// spendOn files a call of org's to model costing usd with tokens input tokens, now.
func spendOn(t *testing.T, db *gorm.DB, org uuid.UUID, model string, usd float64, tokens int64) {
	t.Helper()
	session, turn := uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO captain_sessions (id, source) VALUES (?, 'test')`, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO session_owners (session_id, org_id) VALUES (?, ?)`, session, org).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, 0, 'ended')`, turn, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_model_calls (id, turn_id, call_index, model, currency, input_tokens, input_cost, created_at)
		VALUES (?, ?, 0, ?, 'USD', ?, ?, now())`, uuid.New(), turn, model, tokens, usd).Error)
}

func TestAUsedUpModelBudgetRefusesUpFrontOnlyARunOfAModelItMatches(t *testing.T) {
	a, db, org := newAdmission(t)
	spendOn(t, db, org, "claude-opus-4-1", 10, 1000)
	setBudget(t, a, org, budget.Budget{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 1000, Window: "now-1d", Model: "claude-opus-*"})

	_, err := a.Enter(context.Background(), org, Demand{Size: cores(1), ModelCalls: true, Models: []string{"opus", "claude-opus-4-1"}})
	require.ErrorIs(t, err, ErrBudgetUsedUp)
	assert.Contains(t, err.Error(), "this organization has used 1000 tokens of its 1000 tokens budget for claude-opus-* since ")
	assert.Contains(t, err.Error(), "which counts claude-opus-4-1")
	require.ErrorIs(t, a.Check(context.Background(), org, Demand{ModelCalls: true, Models: []string{"claude-opus-4-1"}}), ErrBudgetUsedUp,
		"a run in a sticky sandbox is refused alike")

	other, err := a.Enter(context.Background(), org, Demand{Size: cores(1), ModelCalls: true, Models: []string{"claude-sonnet-4-5"}})
	require.NoError(t, err, "another model's run goes on")
	other.Release()
	unknown, err := a.Enter(context.Background(), org, Demand{Size: cores(1), ModelCalls: true})
	require.NoError(t, err, "a run whose model isn't known up front is stopped once it calls a matching one")
	unknown.Release()
}

func TestEnforceStopsOnlyTheRunsThatCalledAModelOfAUsedUpBudget(t *testing.T) {
	dispatcher, db, org := newBudgetedDispatcher(t, &holdingExecutor{})
	ctx := context.Background()
	scope := tenant.Scope{OrgID: org}
	opus, err := dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "agent", Models: []string{"claude-opus-4-1"}})
	require.NoError(t, err)
	sonnet, err := dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "agent", Models: []string{"claude-sonnet-4-5"}})
	require.NoError(t, err)
	defer sonnet.Finish(nil)
	unknown, err := dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "agent"})
	require.NoError(t, err)

	spendOn(t, db, org, "claude-opus-4-1", 3, 100)
	_, err = dispatcher.Admission.Budgets.Set(ctx, org, nil, budget.Budget{Resource: budget.USD, Kind: budget.Cumulative, Amount: 2, Window: "now-1d", Model: "claude-opus-*"})
	require.NoError(t, err)
	require.NoError(t, dispatcher.Enforce(ctx, org))

	require.Error(t, opus.Context().Err(), "its step asked for a model the budget matches")
	assert.Contains(t, context.Cause(opus.Context()).Error(), "this organization has used $3.00 of its $2.00 model cost budget for claude-opus-*")
	opus.Finish(errors.New("the run failed"))
	assert.NoError(t, unknown.Context().Err(), "it hasn't called a model the budget matches")

	dispatcher.Called(unknown.ID, []string{"claude-opus-4-1"})
	require.NoError(t, dispatcher.Enforce(ctx, org))
	require.Error(t, unknown.Context().Err(), "its transcript shows it called one")
	unknown.Finish(errors.New("the run failed"))
	assert.NoError(t, sonnet.Context().Err(), "another model's run goes on")
}

func TestOnlyOrganizationWideModelBudgetsRefuseTheModelKeys(t *testing.T) {
	a, db, org := newAdmission(t)
	spendOn(t, db, org, "claude-opus-4-1", 3, 100)
	setBudget(t, a, org, budget.Budget{Resource: budget.USD, Kind: budget.Cumulative, Amount: 2, Window: "now-1d", Model: "claude-opus-*"})
	statuses, err := a.Budgets.Status(context.Background(), org, a.RunLifetime)
	require.NoError(t, err)
	assert.Empty(t, UsedUpModelBudgets(statuses), "a key serves every model, so a model's budget can't refuse it")

	setBudget(t, a, org, budget.Budget{Resource: budget.USD, Kind: budget.Cumulative, Amount: 2, Window: "now-1d"})
	statuses, err = a.Budgets.Status(context.Background(), org, a.RunLifetime)
	require.NoError(t, err)
	assert.Equal(t, []string{"this organization has used $3.00 of its $2.00 model cost budget since " + statuses[0].Since.UTC().Format("2006-01-02T15:04:05Z07:00")},
		UsedUpModelBudgets(statuses))
}

func TestRemainingModelCostIsTheLeastAMatchingBudgetLeaves(t *testing.T) {
	dispatcher, db, org := newBudgetedDispatcher(t, &holdingExecutor{})
	ctx := context.Background()
	spendOn(t, db, org, "claude-sonnet-4-5", 1.25, 10)
	spendOn(t, db, org, "claude-opus-4-1", 1.5, 10)
	for _, b := range []budget.Budget{
		{Resource: budget.USD, Kind: budget.Cumulative, Amount: 5, Window: "now/M"},
		{Resource: budget.USD, Kind: budget.Cumulative, Amount: 2, Window: "now/M", Model: "claude-opus-*"},
	} {
		_, err := dispatcher.Admission.Budgets.Set(ctx, org, nil, b)
		require.NoError(t, err)
	}

	remaining, capped, err := dispatcher.RemainingModelCost(ctx, org, []string{"opus", "claude-opus-4-1"})
	require.NoError(t, err)
	assert.True(t, capped)
	assert.InDelta(t, 0.5, remaining, 1e-9, "what the Opus budget leaves, less than the organization's")
	remaining, capped, err = dispatcher.RemainingModelCost(ctx, org, []string{"claude-sonnet-4-5"})
	require.NoError(t, err)
	assert.True(t, capped)
	assert.InDelta(t, 2.25, remaining, 1e-9, "what the organization's budget leaves")
}

func TestTheOrganizationsModelBudgetsDontHoldBackARunOnlyOnItsMembersOwnKeys(t *testing.T) {
	dispatcher, db, org := newBudgetedDispatcher(t, &holdingExecutor{})
	withModelKeys(t, dispatcher)
	ctx := context.Background()
	addModelKey(t, dispatcher.Keys, org, "openai-api-key", "sk-proj-dispatch-test-1234")
	user := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, user).Error)
	_, err := dispatcher.Keys.SetPersonal(ctx, user, "claude-code-oauth-token", "sk-ant-oat01-dispatch-test-9876")
	require.NoError(t, err)
	spendOn(t, db, org, "gpt-5", 3, 100)
	_, err = dispatcher.Admission.Budgets.Set(ctx, org, nil, budget.Budget{Resource: budget.USD, Kind: budget.Cumulative, Amount: 2, Window: "now-1d"})
	require.NoError(t, err)
	scope := tenant.Scope{OrgID: org, UserID: &user}

	own, err := dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "agent", Provider: "anthropic", Models: []string{"claude-sonnet-4-5"}})
	require.NoError(t, err, "Ada pays for its calls on her own Claude subscription")
	defer own.Finish(nil)
	assert.True(t, own.OwnKeys, "no organization budget caps its spend")
	require.NoError(t, dispatcher.Enforce(ctx, org))
	assert.NoError(t, own.Context().Err(), "the used-up budget doesn't stop it")

	_, err = dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "agent", Provider: "openai", Models: []string{"gpt-5"}})
	require.ErrorIs(t, err, ErrBudgetUsedUp, "a run on the organization's OpenAI key is held back")
	_, err = dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "agent", Provider: "anthropic", Models: []string{"claude-sonnet-4-5"}, FallbackProviders: []string{"openai"}})
	require.ErrorIs(t, err, ErrBudgetUsedUp, "so is one whose fallback calls it")
}
