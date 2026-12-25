package database

import (
	"cmp"
	"context"
	"embed"
	"fmt"
	"io/fs"
	"strings"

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

// schemaExclusions are objects Gavel's schema must neither compare nor drop:
// those Captain and the artifact store own, and constraints and sequences
// installed by scripts because HCL cannot declare them.
//
// Functions, views and triggers in the schema that match no exclusion and are
// not declared in schema/definitions are dropped. captain_* also covers every
// trigger on a Captain table, whatever its name.
var schemaExclusions = []string{
	"captain_*",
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
		sources[path] = scripts.Source{ID: id, Name: cmp.Or(scriptAliases[id], id), Path: id}
		return nil
	})
	return files, sources, err
}

func applyGavelSchema(ctx context.Context, dsn string) error {
	files, sources, err := gavelSchema(tenant.Hosted())
	if err != nil {
		return fmt.Errorf("read gavel schema: %w", err)
	}
	if err := migrate.Apply(ctx, dsn, files,
		migrate.WithVariables(map[string]cty.Value{"hosted": cty.BoolVal(tenant.Hosted())}),
		migrate.WithName("gavel"),
		migrate.WithDefinitions("definitions"),
		migrate.WithScriptSources(sources),
		migrate.WithExclude(schemaExclusions...),
	); err != nil {
		return fmt.Errorf("migrate gavel database: %w", err)
	}
	return nil
}
