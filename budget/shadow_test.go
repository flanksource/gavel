// Tests budgets reading usage from the rollups beside the raw tables: each budget's use still comes
// from the raw tables, and where the rollups disagree it is logged, so they can be checked.
package budget_test

import (
	"testing"
	"time"

	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/internal/logtest"
	"github.com/flanksource/gavel/platform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusLogsWhereTheUsageRollupsDisagreeWithTheRawTables(t *testing.T) {
	db, org, _ := openDB(t)
	store := budget.Store{DB: db}
	ctx := t.Context()
	_, err := store.Set(ctx, org, nil, budget.Budget{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 5000, Window: "now/d"})
	require.NoError(t, err)
	addModelCall(t, db, org, "claude-sonnet", 100, 1)
	rollups := platform.Store{DB: db}
	_, err = rollups.RecountChangedCalls(ctx)
	require.NoError(t, err)
	_, err = rollups.RollClosedHours(ctx, time.Hour)
	require.NoError(t, err)
	logs := logtest.Capture(t)

	statuses, err := store.Status(ctx, org, time.Hour)
	require.NoError(t, err)
	require.Len(t, statuses, 1)
	assert.Equal(t, 100.0, statuses[0].Used)
	assert.Empty(t, logs.String(), "the rollups agree")

	// Filed after the rollups last recounted calls.
	addModelCall(t, db, org, "claude-sonnet", 900, 1)
	statuses, err = store.Status(ctx, org, time.Hour)
	require.NoError(t, err)
	assert.Equal(t, 1000.0, statuses[0].Used, "the raw tables decide")
	assert.Contains(t, logs.String(), "organization "+org.String()+"'s cumulative tokens budget uses 1000 since")
	assert.Contains(t, logs.String(), "but 100 by the usage rollups")
}
