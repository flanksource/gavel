package database

import (
	"cmp"
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing/fstest"
	"time"

	"github.com/flanksource/captain/migrations"
	commonsdb "github.com/flanksource/commons-db/db"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/sqlglot-go/database/migrate"
	"github.com/flanksource/sqlglot-go/database/migrate/scripts"
	"github.com/zclconf/go-cty/cty"
)

// HCL under tables and SQL under definitions are desired state. SQL files under
// scripts run once.
//
//go:embed schema/tables/*.hcl schema/definitions/*.sql schema/scripts/*.sql schema/scripts/150_local/*.sql
var schemaFS embed.FS

//go:embed schema/tables/*.hcl schema/definitions/*.sql schema/scripts/*.sql
var hostedSchemaFS embed.FS

// schemaExclusions are objects the shared apply must neither compare nor drop,
// besides those Captain's bundle names: what the artifact store owns, and
// constraints and sequences installed by scripts because HCL cannot declare them.
//
// Functions, views and triggers in the schema that match no exclusion and that
// neither Captain nor schema/definitions declares are dropped.
var schemaExclusions = []string{
	"artifacts", // Managed by commons-db/artifact/schema.
	// Installed by 151_tenancy_local_org.sql.
	"todo_workspaces.todo_workspaces_org_id_fkey",
	"todo_labels.todo_labels_org_id_fkey",
	"session_owners.session_owners_org_id_fkey",
	"api_token_owners.api_token_owners_org_id_fkey",
	"runtime_profile_owners.runtime_profile_owners_org_id_fkey",
	"runtime_preset_owners.runtime_preset_owners_org_id_fkey",
	"git_agent_task_owners.git_agent_task_owners_org_id_fkey",
	"http_cache_entries", // Retired response cache. Leave existing installations untouched.
	"workflow_run_caches.workflow_run_caches_org_id_fkey",
	"job_log_caches.job_log_caches_org_id_fkey",
	"workflow_def_caches.workflow_def_caches_org_id_fkey",
	"seen_prs.seen_prs_org_id_fkey",
	"pull_requests.pull_requests_org_id_fkey",
	"test_run_caches.test_run_caches_org_id_fkey",
	"test_run_cursors.test_run_cursors_org_id_fkey",
	"file_scans.file_scans_org_id_fkey",
	"violations.violations_org_id_fkey",
	"linter_executions.linter_executions_org_id_fkey",
	"debounce_metadata.debounce_metadata_org_id_fkey",
	"task_run_history.task_run_history_org_id_fkey",
	"git_repos.git_repos_org_id_fkey",
	"git_repo_generation_seq", // Installed by 171_git_repo_overview.sql.
}

// scriptAliases names scripts whose dependents ask for them under another name.
// 115 depends on 110_todo_projection_functions.sql, which only existed to
// recreate the functions 090 drops and is now schema/definitions. Editing 115's
// header would change its hash, and so rerun it and every script after it:
// 120 would bring back labels people deleted and 141 would reopen issues.
// Resolving the old name to 090 keeps the order and the recorded hashes.
var scriptAliases = map[string]string{
	"090_prepare_runtime_state.sql": "110_todo_projection_functions.sql",
}

// schemaScope is the name schema_migration_scripts records Captain's and Gavel's
// scripts under since they share one apply. Before that Captain's had their own.
const schemaScope = "gavel"

// scriptHistoryTimeout bounds recording Captain's scripts after an apply, which
// still happens when the apply was cancelled.
const scriptHistoryTimeout = 15 * time.Second

// schemaBundle is what one migrate.Apply needs to bring Captain's and Gavel's
// tables, definitions and scripts up to date together.
type schemaBundle struct {
	Files   fstest.MapFS
	Sources map[string]scripts.Source
	Exclude []string
	// CaptainScripts are the names Captain's scripts are recorded under.
	CaptainScripts []string
}

// newSchemaBundle merges Captain's schema files with Gavel's. Neither may hold a
// path or a script name of the other, which would replace or skip a file.
func newSchemaBundle(hosted bool) (schemaBundle, error) {
	captain, err := migrations.Bundle(migrations.DefaultSchema)
	if err != nil {
		return schemaBundle{}, fmt.Errorf("read Captain schema: %w", err)
	}
	gavel, sources, err := gavelSchema(hosted)
	if err != nil {
		return schemaBundle{}, fmt.Errorf("read Gavel schema: %w", err)
	}
	bundle := schemaBundle{
		Files:   fstest.MapFS{},
		Sources: map[string]scripts.Source{},
		Exclude: slices.Concat(captain.Exclude, schemaExclusions),
	}
	for _, files := range []fs.FS{captain.FS, gavel} {
		if err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			if _, taken := bundle.Files[path]; taken {
				return fmt.Errorf("both Captain and Gavel have a schema file %s", path)
			}
			data, err := fs.ReadFile(files, path)
			bundle.Files[path] = &fstest.MapFile{Data: data}
			return err
		}); err != nil {
			return schemaBundle{}, err
		}
	}
	for _, source := range captain.ScriptSources {
		bundle.CaptainScripts = append(bundle.CaptainScripts, source.ID)
	}
	ids := map[string]string{}
	for _, part := range []map[string]scripts.Source{captain.ScriptSources, sources} {
		for path, source := range part {
			if other, taken := ids[source.ID]; taken {
				return schemaBundle{}, fmt.Errorf("schema scripts %s and %s are both recorded as %s", other, path, source.ID)
			}
			ids[source.ID] = path
			bundle.Sources[path] = source
		}
	}
	return bundle, nil
}

// gavelSchema returns the files of Gavel's schema (tables, definitions and
// scripts) and the name each script is recorded under in
// schema_migration_scripts: its path below scripts/, as before the scripts moved
// there. A script recorded under another name runs again.
func gavelSchema(hosted bool) (fs.FS, map[string]scripts.Source, error) {
	bundle := schemaFS
	if hosted {
		bundle = hostedSchemaFS
	}
	files, err := fs.Sub(bundle, "schema")
	if err != nil {
		return nil, nil, err
	}
	sources := map[string]scripts.Source{}
	err = fs.WalkDir(files, "scripts", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		id := strings.TrimPrefix(path, "scripts/")
		// Scripts run in name order. The prefix keeps Gavel's after Captain's,
		// whose backfills some of them read: "102_" sorts before "50_".
		sources[path] = scripts.Source{ID: id, Name: cmp.Or(scriptAliases[id], "gavel/"+id), Path: id}
		return nil
	})
	return files, sources, err
}

// applySchema brings Captain's and Gavel's schema up to date in one apply, so
// that a change to a Captain table rebuilds the Gavel views reading it. It holds
// Captain's own migration lock, against a Captain migrating the same database by
// itself, and ends with the check Captain makes after its own migrations.
func applySchema(ctx context.Context, dsn string) (returnErr error) {
	bundle, err := newSchemaBundle(tenant.Hosted())
	if err != nil {
		return err
	}
	request := migrations.ApplyRequest{Connection: dsn, Schema: migrations.DefaultSchema}
	lock, err := migrations.AcquireMigrationLock(ctx, request)
	if err != nil {
		return fmt.Errorf("acquire Captain migration lock: %w", err)
	}
	defer func() {
		if err := lock.Close(); err != nil {
			returnErr = errors.Join(returnErr, fmt.Errorf("release Captain migration lock: %w", err))
		}
	}()
	if err := copyScriptHistory(ctx, dsn, migrations.Scope, schemaScope, bundle.CaptainScripts); err != nil {
		return err
	}
	// Also when the apply fails: the scripts that ran before it did are recorded.
	defer func() {
		copyCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), scriptHistoryTimeout)
		defer cancel()
		returnErr = errors.Join(returnErr, copyScriptHistory(copyCtx, dsn, schemaScope, migrations.Scope, bundle.CaptainScripts))
	}()
	if err := migrate.Apply(ctx, dsn, bundle.Files,
		migrate.WithVariables(map[string]cty.Value{"hosted": cty.BoolVal(tenant.Hosted())}),
		migrate.WithName(schemaScope),
		migrate.WithDefinitions("definitions"),
		migrate.WithScriptSources(bundle.Sources),
		migrate.WithExclude(bundle.Exclude...),
	); err != nil {
		return fmt.Errorf("migrate Captain and Gavel database: %w", err)
	}
	if err := migrations.VerifyToolApprovalIdentity(ctx, request); err != nil {
		return fmt.Errorf("verify Captain database: %w", err)
	}
	return nil
}

// copyScriptHistory records the scripts run under one scope under another too,
// unless that one has a record at least as new.
//
// Captain's scripts are recorded twice, because Gavel's apply and a Captain that
// migrates this database by itself, or an older Gavel after a rollback, each look
// under their own scope. applySchema copies the records in before its apply and
// back out after it, so that neither repeats what the other ran. ids limits this to
// Captain's scripts: any other name belongs to one scope only.
func copyScriptHistory(ctx context.Context, dsn, from, to string, ids []string) (returnErr error) {
	pool, err := commonsdb.NewDB(dsn)
	if err != nil {
		return fmt.Errorf("open database to copy the script history: %w", err)
	}
	defer func() {
		if err := pool.Close(); err != nil {
			returnErr = errors.Join(returnErr, err)
		}
	}()
	var exists bool
	if err := pool.QueryRowContext(ctx, `SELECT to_regclass('public.schema_migration_scripts') IS NOT NULL`).Scan(&exists); err != nil {
		return fmt.Errorf("look for the script history: %w", err)
	}
	if !exists {
		return nil
	}
	if _, err := pool.ExecContext(ctx, `
		INSERT INTO public.schema_migration_scripts AS recorded (scope, path, hash, updated_at)
		SELECT $1, path, hash, updated_at FROM public.schema_migration_scripts WHERE scope = $2 AND path = ANY($3)
		ON CONFLICT (scope, path) DO UPDATE SET hash = EXCLUDED.hash, updated_at = EXCLUDED.updated_at
		WHERE EXCLUDED.updated_at > recorded.updated_at`, to, from, ids); err != nil {
		return fmt.Errorf("copy the script history of %s to %s: %w", from, to, err)
	}
	return nil
}
