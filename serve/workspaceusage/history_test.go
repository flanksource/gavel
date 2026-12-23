// Checks which checkpoints of an organization's stream its usage history takes: every one from the
// first it reads, whatever that one's sequence is, and none after a gap.
package workspaceusage

import (
	"encoding/json"
	"testing"
	"time"

	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/database"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHistoryStartsAtTheOldestCheckpointLeft(t *testing.T) {
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_workspace_history"}).DSN())
	db, err := database.Open(t.Context(), database.WithMigrations())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	org := uuid.New()
	require.NoError(t, db.Gorm().Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Acme')`, org, org.String()).Error)
	checkpoint := func(sequence int64) redis.XMessage {
		event, err := json.Marshal(Event{Organization: org.String(), Sequence: sequence, Time: time.Unix(100, 0), Change: Change{Epoch: "first"}})
		require.NoError(t, err)
		return redis.XMessage{Values: map[string]any{"event": string(event), "snapshot": "{}"}}
	}

	history := History{DB: db.Gorm()}
	require.NoError(t, history.Store(t.Context(), org, []redis.XMessage{checkpoint(501), checkpoint(502)}))
	assert.EqualError(t, history.Store(t.Context(), org, []redis.XMessage{checkpoint(504)}), "checkpoint gap after 502")
	var sequence int64
	require.NoError(t, db.Gorm().Raw(`SELECT sequence FROM proxy_usage_checkpoints WHERE org_id = ?`, org).Scan(&sequence).Error)
	assert.Equal(t, int64(502), sequence)
}
