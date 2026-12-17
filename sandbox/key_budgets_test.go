// Tests an LLM token's budget: once used up, it refuses an agent run that would use the token, for
// its model or a fallback's, and stops the running runs that started with it.
package sandbox

import (
	"context"
	"errors"
	"testing"

	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// spendOnKey files a call to an Anthropic model costing usd, now, by a run of org that started
// with key.
func spendOnKey(t *testing.T, db *gorm.DB, org uuid.UUID, key modelkeys.Summary, usd float64) {
	t.Helper()
	run, session, turn := uuid.New(), uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend) VALUES (?, ?, 'agent', 'succeeded', 'substrate')`, run, org).Error)
	require.NoError(t, modelkeys.Store{DB: db}.Pin(t.Context(), run, []modelkeys.Summary{key}))
	require.NoError(t, db.Exec(`INSERT INTO captain_sessions (id, source) VALUES (?, 'test')`, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO session_owners (session_id, org_id, run_id) VALUES (?, ?, ?)`, session, org, run).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, 0, 'ended')`, turn, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_model_calls (id, turn_id, call_index, model, provider, currency, input_tokens, input_cost, created_at)
		VALUES (?, ?, 0, 'claude-sonnet-5-5', 'anthropic', 'USD', 10, ?, now())`, uuid.New(), turn, usd).Error)
}

// budgetedTokens are a dispatcher whose organization has an Anthropic token Team with a model cost
// budget of $1.00 this month, and an OpenAI token.
func budgetedTokens(t *testing.T) (*Dispatcher, *gorm.DB, uuid.UUID, modelkeys.Summary) {
	t.Helper()
	dispatcher, db, org := newBudgetedDispatcher(t, &holdingExecutor{})
	withModelKeys(t, dispatcher)
	team, err := dispatcher.Keys.Add(t.Context(), org, nil, modelkeys.NewKey{Name: "Team", Kind: "anthropic-api-key", Value: "sk-ant-api01-dispatch-test", InUse: true})
	require.NoError(t, err)
	addModelKey(t, dispatcher.Keys, org, "openai-api-key", "sk-proj-dispatch-test-1234")
	team, err = dispatcher.Keys.SetBudget(t.Context(), org, team.ID, &modelkeys.Budget{Resource: budget.USD, Amount: 1, Window: "now/M"})
	require.NoError(t, err)
	return dispatcher, db, org, team
}

func TestAUsedUpTokenBudgetRefusesAnAgentRunThatWouldUseTheToken(t *testing.T) {
	dispatcher, db, org, team := budgetedTokens(t)
	ctx := context.Background()
	scope := tenant.Scope{OrgID: org}
	spendOnKey(t, db, org, team, 1.5)

	_, err := dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "agent", Provider: "anthropic"})
	require.ErrorIs(t, err, ErrBudgetUsedUp)
	assert.Regexp(t, `^budget used up: this organization's Anthropic LLM token "Team" has used \$1\.50 of its \$1\.00 model cost budget since \S+; `+
		`an organization admin can raise it under LLM tokens in the organization's Connections settings$`, err.Error())
	_, err = dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "agent", Provider: "openai", FallbackProviders: []string{"anthropic"}})
	require.ErrorIs(t, err, ErrBudgetUsedUp, "its fallback would call it")
	assert.Contains(t, err.Error(), `LLM token "Team" has used`)

	openAI, err := dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "agent", Provider: "openai"})
	require.NoError(t, err, "another token's run goes on")
	openAI.Finish(nil)
	lint, err := dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "lint"})
	require.NoError(t, err, "a run naming no model isn't held back, as the organization's model budgets don't hold it back")
	lint.Finish(nil)
}

func TestEnforceStopsTheRunsThatStartedWithATokenWhoseBudgetIsUsedUp(t *testing.T) {
	dispatcher, db, org, team := budgetedTokens(t)
	ctx := context.Background()
	scope := tenant.Scope{OrgID: org}
	onTeam, err := dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "agent", Provider: "anthropic"})
	require.NoError(t, err)
	onOpenAI, err := dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "agent", Provider: "openai"})
	require.NoError(t, err)
	defer onOpenAI.Finish(nil)
	lint, err := dispatcher.RecordRun(ctx, uuid.New(), scope, RunSpec{Kind: "lint"})
	require.NoError(t, err)
	defer lint.Finish(nil)

	require.NoError(t, dispatcher.Enforce(ctx, org))
	assert.NoError(t, onTeam.Context().Err(), "its token's budget has room")

	spendOnKey(t, db, org, team, 1)
	require.NoError(t, dispatcher.Enforce(ctx, org))
	require.Error(t, onTeam.Context().Err())
	assert.Contains(t, context.Cause(onTeam.Context()).Error(), `this organization's Anthropic LLM token "Team" has used $1.00 of its $1.00 model cost budget since `)
	onTeam.Finish(errors.New("the run failed"))
	assert.NoError(t, onOpenAI.Context().Err(), "another token's run goes on")
	assert.NoError(t, lint.Context().Err(), "a run naming no model goes on, as it was admitted")
}
