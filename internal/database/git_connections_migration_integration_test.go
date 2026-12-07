// Tests the upgrade of a database migrated before git connections: testdata/schema_before_git_connections
// is internal/database/schema as of the commit before them, and the current schema applies over it.
package database

import (
	"os"
	"testing"

	captaindb "github.com/flanksource/captain/pkg/database"
	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/commons-db/migrate"
	"github.com/stretchr/testify/require"
)

func TestGitConnectionsMigrationFromTheSchemaBeforeThem(t *testing.T) {
	dsn := commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_git_connections"}).DSN()
	ctx := t.Context()
	require.NoError(t, captaindb.Migrate(ctx, dsn))
	require.NoError(t, migrate.Apply(ctx, dsn, os.DirFS("testdata"),
		migrate.WithDir("schema_before_git_connections"),
		migrate.WithName("gavel"),
		migrate.WithExclude(schemaExclusions...),
	))

	require.NoError(t, applyGavelSchema(ctx, dsn), "a repository's connection refers to a connection of its own organization by a key the same upgrade adds")
	require.NoError(t, applyGavelSchema(ctx, dsn), "a second apply finds nothing left to change")
}
