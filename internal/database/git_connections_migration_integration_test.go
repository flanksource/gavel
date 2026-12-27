// Tests the upgrade of a database migrated before git connections: testdata/schema_before_git_connections
// is internal/database/schema as of the commit before them, and the current schema applies over it.
package database

import (
	"os"
	"slices"
	"testing"

	captaindb "github.com/flanksource/captain/pkg/database"
	commonsdb "github.com/flanksource/commons-db/db"
	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/commons-db/migrate"
	"github.com/flanksource/gavel/tenant"
	"github.com/stretchr/testify/require"
)

func applySchemaBeforeGitConnections(t *testing.T, dsn string) {
	t.Helper()
	// This snapshot still creates the HTTP cache and adds its tenant constraint in SQL.
	exclusions := slices.Clone(schemaExclusions)
	index := slices.Index(exclusions, "http_cache_entries")
	require.GreaterOrEqual(t, index, 0)
	exclusions[index] = "http_cache_entries.http_cache_entries_org_id_fkey"
	// It is applied without Captain's schema, and creates its views and its git overview tables in SQL.
	exclusions = append(exclusions, "captain_*", "todo_issue_plan_revision_details", "todo_issue_runtime", "git_repo_overview", "git_worktree_overview")
	ctx := t.Context()
	require.NoError(t, captaindb.Migrate(ctx, dsn))
	require.NoError(t, migrate.Apply(ctx, dsn, os.DirFS("testdata"),
		migrate.WithDir("schema_before_git_connections"),
		migrate.WithName("gavel"),
		migrate.WithExclude(exclusions...),
	))
}

func TestGitConnectionsMigrationFromTheSchemaBeforeThem(t *testing.T) {
	dsn := commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_git_connections"}).DSN()
	ctx := t.Context()
	applySchemaBeforeGitConnections(t, dsn)
	pool, err := commonsdb.NewDB(dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	_, err = pool.ExecContext(ctx, `
		INSERT INTO seen_prs (repo, number, seen_at) VALUES ('a/b', 1, now());
		INSERT INTO todo_workspaces (repo_key) VALUES ('github.com/a/b');
		INSERT INTO git_repos (root_dir, common_dir) VALUES ('/src/repo', '/src/repo/.git')`)
	require.NoError(t, err)

	require.NoError(t, Migrate(ctx, dsn), "a repository's connection refers to a connection of its own organization by a key the same upgrade adds")
	require.NoError(t, Migrate(ctx, dsn), "a second apply finds nothing left to change")
	for _, table := range []string{"seen_prs", "todo_workspaces", "git_repos"} {
		var owned int
		require.NoError(t, pool.QueryRowContext(ctx, `SELECT count(*) FROM `+table+` WHERE org_id = $1`, tenant.LocalOrgID).Scan(&owned))
		require.Equal(t, 1, owned, "the row in %s stays with the local org", table)
	}
}
