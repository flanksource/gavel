package database

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"

	commonsdb "github.com/flanksource/commons-db/db"
	"github.com/flanksource/commons/logger"
)

// viewDefinition finds the view a schema script creates.
var viewDefinition = regexp.MustCompile(`(?i)CREATE\s+(?:OR\s+REPLACE\s+)?VIEW\s+public\.([a-z0-9_]+)`)

// rerunDroppedViews makes Gavel's schema re-create the views it lost since its scripts last ran.
// Its views read Captain's, and Captain re-creates a view whose columns change with
// DROP VIEW ... CASCADE, which drops Gavel's along with it. Gavel's scripts are hash-gated and
// unchanged, so without this they would not run again and the views would stay missing. Forgetting
// a script's recorded hash makes the next apply run it, and the scripts that depend on it.
func rerunDroppedViews(ctx context.Context, dsn string) (returnErr error) {
	scripts := map[string]string{}
	entries, err := fs.ReadDir(schemaFS, "schema")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if path.Ext(entry.Name()) != ".sql" {
			continue
		}
		data, err := fs.ReadFile(schemaFS, path.Join("schema", entry.Name()))
		if err != nil {
			return err
		}
		for _, match := range viewDefinition.FindAllSubmatch(data, -1) {
			scripts[string(match[1])] = entry.Name()
		}
	}

	pool, err := commonsdb.NewDB(dsn)
	if err != nil {
		return fmt.Errorf("open Gavel database to find dropped views: %w", err)
	}
	defer func() {
		if err := pool.Close(); err != nil {
			returnErr = errors.Join(returnErr, err)
		}
	}()
	// A database nothing migrated yet has no ledger, and nothing to forget.
	var ledger bool
	if err := pool.QueryRowContext(ctx, `SELECT to_regclass('public.schema_migration_scripts') IS NOT NULL`).Scan(&ledger); err != nil {
		return fmt.Errorf("look for the migration ledger: %w", err)
	}
	if !ledger {
		return nil
	}
	for view, script := range scripts {
		result, err := pool.ExecContext(ctx, `DELETE FROM schema_migration_scripts
			WHERE scope = 'gavel' AND path = $1 AND to_regclass($2) IS NULL`, script, "public."+view)
		if err != nil {
			return fmt.Errorf("forget %s, whose view %s was dropped: %w", script, view, err)
		}
		if n, _ := result.RowsAffected(); n > 0 {
			logger.Warnf("view %s was dropped since %s ran, likely with a Captain view it reads; re-creating it", view, script)
		}
	}
	return nil
}
