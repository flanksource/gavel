// Tests the upgrade of an organization's model keys to named keys, several per provider: each key the
// organization had gets an id, its kind's label as its name, and is the key its runs use.
package database

import (
	"os"
	"testing"

	captaindb "github.com/flanksource/captain/pkg/database"
	commonsdb "github.com/flanksource/commons-db/db"
	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/commons-db/migrate"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModelKeysMigrationNamesEachKeyAfterItsKindAndUsesIt(t *testing.T) {
	dsn := commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_named_model_keys"}).DSN()
	ctx := t.Context()
	require.NoError(t, captaindb.Migrate(ctx, dsn))
	// schema_before_git_connections has one key per provider, keyed by the organization and provider.
	require.NoError(t, migrate.Apply(ctx, dsn, os.DirFS("testdata"),
		migrate.WithDir("schema_before_git_connections"),
		migrate.WithName("gavel"),
		migrate.WithExclude(schemaExclusions...),
	))
	db, err := commonsdb.NewGorm(dsn, commonsdb.DefaultGormConfig())
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	})
	acme, other := uuid.New(), uuid.New()
	for _, org := range []uuid.UUID{acme, other} {
		require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Org')`, org, org.String()).Error)
	}
	require.NoError(t, db.Exec(`INSERT INTO org_model_keys (org_id, provider, kind, ciphertext, hint) VALUES
		(?, 'anthropic', 'claude-code-oauth-token', 'x', '7f3c'),
		(?, 'anthropic', 'anthropic-api-key', 'y', '91ab')`, acme, other).Error)

	require.NoError(t, applyGavelSchema(ctx, dsn))
	require.NoError(t, applyGavelSchema(ctx, dsn), "a second apply finds nothing left to change")

	var keys []struct {
		ID    uuid.UUID
		OrgID uuid.UUID
		Name  string
		InUse bool
	}
	require.NoError(t, db.Raw(`SELECT id, org_id, name, in_use FROM org_model_keys ORDER BY hint`).Scan(&keys).Error)
	require.Len(t, keys, 2)
	assert.Equal(t, acme, keys[0].OrgID)
	assert.Equal(t, "Claude Code OAuth token", keys[0].Name)
	assert.True(t, keys[0].InUse)
	assert.Equal(t, other, keys[1].OrgID)
	assert.Equal(t, "Anthropic API key", keys[1].Name)
	assert.True(t, keys[1].InUse)
	assert.NotEqual(t, uuid.Nil, keys[0].ID)
	assert.NotEqual(t, keys[0].ID, keys[1].ID)

	require.NoError(t, db.Exec(`INSERT INTO org_model_keys (org_id, provider, kind, ciphertext, hint, name) VALUES
		(?, 'anthropic', 'anthropic-api-key', 'z', '0c2e', 'Console fallback')`, acme).Error, "a second key of a provider is a spare")
	err = db.Exec(`INSERT INTO org_model_keys (org_id, provider, kind, ciphertext, hint, name, in_use) VALUES
		(?, 'anthropic', 'anthropic-api-key', 'z', '0c2e', 'Another', true)`, acme).Error
	require.ErrorContains(t, err, "org_model_keys_in_use_idx", "runs use one key of a provider")
	err = db.Exec(`INSERT INTO org_model_keys (org_id, provider, kind, ciphertext, hint, name) VALUES
		(?, 'anthropic', 'anthropic-api-key', 'z', '0c2e', 'Console fallback')`, acme).Error
	require.ErrorContains(t, err, "org_model_keys_org_name_idx", "no two keys of an organization share a name")
}
